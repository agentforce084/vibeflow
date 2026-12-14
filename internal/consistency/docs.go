package consistency

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Problem 是一处文档漂移：文档里引用的东西与仓库现状不一致。
type Problem struct {
	// File 是出问题的文档（相对仓库根）。
	File string
	// Kind 是问题类别：链接失效 / 计数不符 / 路径不存在。
	Kind string
	// Detail 是人读的说明。
	Detail string
}

func (p Problem) String() string {
	return fmt.Sprintf("%s：%s —— %s", p.File, p.Kind, p.Detail)
}

// 只看相对链接：http(s)、mailto、纯锚点跳过。
var (
	mdLink     = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)`)
	codePath   = regexp.MustCompile("`((?:internal|cmd|schema|corpus|docs)/[^`\\s]*)`")
	ruleCount  = regexp.MustCompile(`(\d+)\s*条校验规则`)
	ruleRatio  = regexp.MustCompile(`规则\s*(\d+)\s*/\s*(\d+)\s*条`)
	corpusWord = regexp.MustCompile(`(\d+)\s*正例\s*\+\s*(\d+)\s*违约`)
)

// CheckDocs 检查文档漂移：相对链接、README 计数、仓库内路径引用。
//
// 只做机械可判定的事。"描述是否准确"仍然靠人——那是语义判断。
func CheckDocs(root string) ([]Problem, error) {
	files, err := docFiles(root)
	if err != nil {
		return nil, err
	}
	var problems []Problem

	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return nil, err
		}
		text := string(raw)
		problems = append(problems, checkLinks(root, rel, text)...)
		problems = append(problems, checkCodePaths(root, rel, text)...)
	}
	countProblems, err := checkCounts(root)
	if err != nil {
		return nil, err
	}
	problems = append(problems, countProblems...)

	sort.Slice(problems, func(i, j int) bool {
		if problems[i].File != problems[j].File {
			return problems[i].File < problems[j].File
		}
		return problems[i].Detail < problems[j].Detail
	})
	return problems, nil
}

// docFiles 列出要检查的文档：README 与 docs 下的全部 Markdown。
func docFiles(root string) ([]string, error) {
	out := []string{"README.md"}
	docsDir := filepath.Join(root, "docs")
	err := filepath.Walk(docsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// checkLinks 检查相对 Markdown 链接是否指向存在的文件。
func checkLinks(root, rel, text string) []Problem {
	var out []Problem
	dir := filepath.Dir(filepath.Join(root, rel))
	for _, m := range mdLink.FindAllStringSubmatch(text, -1) {
		target := strings.TrimSpace(m[1])
		if target == "" || strings.HasPrefix(target, "#") ||
			strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		// 去掉锚点与查询串再判断
		if i := strings.IndexAny(target, "#?"); i >= 0 {
			target = target[:i]
		}
		if target == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(target))); err != nil {
			out = append(out, Problem{File: rel, Kind: "链接失效",
				Detail: fmt.Sprintf("指向 %s，但文件不存在", m[1])})
		}
	}
	return out
}

// checkCodePaths 检查反引号里引用的仓库内路径是否存在。
//
// 允许前缀指代（`docs/00` 指 docs/00-artifacts-and-ids.md），
// `.vibeflow/` 开头的路径指向目标项目，不在本仓库，跳过。
func checkCodePaths(root, rel, text string) []Problem {
	var out []Problem
	seen := map[string]bool{}
	for _, m := range codePath.FindAllStringSubmatch(text, -1) {
		p := strings.TrimSuffix(m[1], "/")
		// 含占位符的是"模式"而不是真实路径，例如 internal/artifact/<规则>.go
		if strings.ContainsAny(p, "<>*") {
			continue
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		if pathExists(root, p) {
			continue
		}
		out = append(out, Problem{File: rel, Kind: "路径不存在",
			Detail: fmt.Sprintf("引用了 %s，但仓库里没有这个路径", p)})
	}
	return out
}

// pathExists 判断路径存在：精确命中，或以它为前缀的文件（允许简称）。
func pathExists(root, p string) bool {
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err == nil {
		return true
	}
	matches, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(p)) + "*")
	return err == nil && len(matches) > 0
}

// checkCounts 检查 README 里写死的计数是否与事实一致。
func checkCounts(root string) ([]Problem, error) {
	raw, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		return nil, err
	}
	text := string(raw)

	rules, err := ParseSchema(filepath.Join(root, jsonPath))
	if err != nil {
		return nil, err
	}
	wantRules := len(rules)
	wantValid := countFiles(filepath.Join(root, "corpus", "valid"))
	wantViol := countFiles(filepath.Join(root, "corpus", "violations"))

	const file = "README.md"
	var out []Problem

	for _, m := range ruleCount.FindAllStringSubmatch(text, -1) {
		if got := atoi(m[1]); got != wantRules {
			out = append(out, Problem{File: file, Kind: "计数不符",
				Detail: fmt.Sprintf("「%s 条校验规则」与实际 %d 条不符", m[1], wantRules)})
		}
	}
	wantDone, err := implementedRules(root)
	if err != nil {
		return nil, err
	}
	// 「规则 N / M 条」：N 是已实现数，M 是总数。
	for _, m := range ruleRatio.FindAllStringSubmatch(text, -1) {
		if got := atoi(m[1]); got != wantDone {
			out = append(out, Problem{File: file, Kind: "计数不符",
				Detail: fmt.Sprintf("「规则 %s 条」中的已实现数，与规范表格标 ✅ 的 %d 条不符", m[1], wantDone)})
		}
		if got := atoi(m[2]); got != wantRules {
			out = append(out, Problem{File: file, Kind: "计数不符",
				Detail: fmt.Sprintf("「规则 / %s 条」中的总数与实际 %d 条不符", m[2], wantRules)})
		}
	}
	for _, m := range corpusWord.FindAllStringSubmatch(text, -1) {
		v, d := atoi(m[1]), atoi(m[2])
		if v != wantValid || d != wantViol {
			out = append(out, Problem{File: file, Kind: "计数不符",
				Detail: fmt.Sprintf("语料写的是 %d 正例 + %d 违约，实际是 %d + %d", v, d, wantValid, wantViol)})
		}
	}
	return out, nil
}

// implementedRules 数出规范表格里「实现」列标 ✅ 的条数。
//
// README 的「规则 N / M 条」中的 N 必须与它一致——分母好数，分子才是会骗人的那个。
func implementedRules(root string) (int, error) {
	rules, err := ParseDoc(filepath.Join(root, docPath))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, r := range rules {
		if r.ImplementedState == ImplDone {
			n++
		}
	}
	return n, nil
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func countFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	// 正例是目录、违约是单文件，统一按"条目数"统计。
	return len(entries)
}
