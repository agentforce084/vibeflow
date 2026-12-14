package artifact

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// defaultHighRisk 是未配置时的高危路径。
//
// 这些文件的改动影响面远大于普通代码：依赖升级、数据结构变更、
// CI 行为、容器构建。路径在 scope 内不足以证明改动合理。
var defaultHighRisk = []string{
	"go.mod", "go.sum", "package.json", "package-lock.json", "pnpm-lock.yaml",
	"yarn.lock", "requirements.txt", "poetry.lock", "Cargo.toml", "Cargo.lock",
	// 只认"数据库 schema"的常见位置，不用 schema/ 这种泛目录：
	// 很多项目把 JSON Schema、规则定义也放在 schema/ 下，那是普通代码。
	"migrations/", "migration/", "db/migrate/", "prisma/", "*.sql",
	"Dockerfile", "docker-compose.yml",
	"compose.yaml", ".github/", ".gitlab-ci.yml", "Jenkinsfile",
}

// 兼容模板里的带编号标题（`## 4.1 高危变更`）。中档模板写的就是这种形式；
// 只认裸标题会让"按模板声明"的人仍被判违规。
var highRiskSection = regexp.MustCompile(`(?m)^##[ \t]*(?:[0-9]+(?:\.[0-9]+)*[ \t]+)?高危变更[ \t]*$`)

// checkHighRisk 实现 R24：高危路径的改动必须在规格里逐项声明。
func checkHighRisk(changeDir, specRoot string, patterns []string) []Finding {
	base := readBase(changeDir)
	if base == "" {
		return nil
	}
	changed, err := changedSince(specRoot, base)
	if err != nil {
		// 不能静默跳过：R24 是硬拦级，没查却不说等于假绿。
		return []Finding{skipFinding("无法比对改动（" + err.Error() + "）：R24 高危路径检查已跳过，收口不算通过。")}
	}
	if len(changed) == 0 {
		return nil
	}

	var hits []string
	for _, p := range changed {
		if matchAnyPath(patterns, p) {
			hits = append(hits, p)
		}
	}
	if len(hits) == 0 {
		return nil
	}

	declared := readHighRiskDeclarations(changeDir)
	var out []Finding
	for _, p := range hits {
		if !declared[p] {
			out = append(out, Finding{Rule: "R24", Level: "block",
				Message: fmt.Sprintf("%s 有改动，但规格没有声明。在 spec.md 里加「## 高危变更」一节并逐条写明理由。", p)})
		}
	}
	return out
}

// readHighRiskDeclarations 读「## 高危变更」节里以反引号标出的路径。
func readHighRiskDeclarations(changeDir string) map[string]bool {
	out := map[string]bool{}
	for _, name := range []string{"spec.md", "task.md"} {
		raw, err := os.ReadFile(filepath.Join(changeDir, name))
		if err != nil {
			continue
		}
		body := string(raw)
		loc := highRiskSection.FindStringIndex(body)
		if loc == nil {
			continue
		}
		section := sectionAfter(body, loc[1])
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(section, -1) {
			out[strings.TrimSpace(m[1])] = true
		}
	}
	return out
}

// readBase 从 spec.md / task.md 的 frontmatter 取 base。
func readBase(changeDir string) string {
	fm, err := ReadFrontmatter(changeDir)
	if err != nil {
		return ""
	}
	return fm.Base
}

// changedSince 列出 base 之后所有改动路径（含未跟踪文件）。
func changedSince(root, base string) ([]string, error) {
	sha, err := resolveBase(root, base)
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}

	// -z：NUL 分隔。按换行切分会在"文件名含换行"时错位（Linux 合法），
	// 让 R25 漏判或错判。换行在 NUL 分隔下不再有歧义。
	// -c core.quotepath=false：中文路径默认会被 git 加引号转义，
	// 那样 ".vibeflow/..." 的前缀判断和 scope 比对全都会失效。
	d, err := exec.Command("git", "-c", "core.quotepath=false", "-C", root,
		"diff", "--name-only", "-z", sha, "--", ".").Output()
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(d), "\x00") {
		add(line)
	}
	// 未跟踪的新文件
	st, err := exec.Command("git", "-c", "core.quotepath=false", "-C", root,
		"ls-files", "--others", "--exclude-standard", "-z").Output()
	if err == nil {
		for _, line := range strings.Split(string(st), "\x00") {
			add(line)
		}
	}
	return out, nil
}

// resolveBase 把 frontmatter 里的 base 变成一个安全的提交 SHA。
//
// base 是**不可信输入**（工件可能来自别人的分支/PR），直接当参数传给 git
// 就是参数注入：base = "--output=/some/path" 会让 git diff 创建或截断任意文件。
// 两道闸：
//  1. 只接受 7–40 位十六进制——选项一定以 - 开头，这一步就堵死了注入；
//  2. 让 git 确认它真的是一个提交，并归一成完整 SHA（tree/blob 的 SHA 不行）。
func resolveBase(root, base string) (string, error) {
	if !baseSHA.MatchString(base) {
		return "", fmt.Errorf("base %q 不是提交 SHA，拒绝当作 git 参数使用", base)
	}
	out, err := exec.Command("git", "-C", root, "rev-parse", "--verify", "--quiet", base+"^{commit}").Output()
	if err != nil {
		return "", fmt.Errorf("base %s 无法解析成提交", base)
	}
	sha := strings.TrimSpace(string(out))
	if sha == "" {
		return "", fmt.Errorf("base %s 无法解析成提交", base)
	}
	return sha, nil
}

func jsonUnmarshal(raw []byte, v any) error { return json.Unmarshal(raw, v) }

func matchAnyPath(patterns []string, path string) bool {
	for _, pat := range patterns {
		if matchPath(pat, path) {
			return true
		}
	}
	return false
}

func matchPath(pattern, path string) bool {
	// 扩展名形式：*.sql 命中任意层级的 .sql
	if strings.HasPrefix(pattern, "*.") {
		return strings.HasSuffix(path, pattern[1:])
	}
	pattern = strings.TrimSuffix(pattern, "/")
	if strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}
	if pattern == path {
		return true
	}
	// 目录前缀：migrations/ 命中 migrations/001.sql
	if strings.HasPrefix(path, pattern+"/") {
		return true
	}
	// 路径任意层级出现：Dockerfile 命中 sub/Dockerfile
	if strings.Contains(path, "/") && strings.HasSuffix(path, "/"+pattern) {
		return true
	}
	return false
}

// repoRootOf 从 .vibeflow/changes/<id> 回溯到仓库根。
func repoRootOf(changeDir string) string {
	return filepath.Clean(filepath.Join(changeDir, "..", "..", ".."))
}

// configFile 与 config.json 的结构（只取本规则用到的字段）。
type projectConfig struct {
	HighRisk []string `json:"high_risk"`
}

// highRiskPatterns 读 config.json 的 high_risk；未配置则用内置默认值。
//
// 是"替换"不是"合并"：避免项目配置与内置默认之间产生隐含继承。
func highRiskPatterns(changeDir string) []string {
	root := repoRootOf(changeDir)
	raw, err := os.ReadFile(filepath.Join(root, ".vibeflow", "config.json"))
	if err != nil {
		return defaultHighRisk
	}
	var c projectConfig
	if err := jsonUnmarshal(raw, &c); err != nil || len(c.HighRisk) == 0 {
		return defaultHighRisk
	}
	return c.HighRisk
}
