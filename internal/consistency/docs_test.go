package consistency

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDoc(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// minimalRoot 造一个能被 CheckDocs 扫描的最小仓库。
//
// 规范表格有 25 条规则，其中 19 条标 ✅（与 README 的「规则 19 / 25 条」对应），
// 6 条标「未实现」。这样计数、路径、链接三类检查都有真实底座。
func minimalRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeDoc(t, root, "README.md", "# 项目\n\n规则 19 / 25 条；共 25 条校验规则；语料：7 正例 + 17 违约。\n")

	table := "# 规范\n\n## 8. 校验规则\n\n| # | 规则 | 级别 | 档位 | 时机 | 实现 |\n|---|---|---|---|---|---|\n"
	for i := 1; i <= 25; i++ {
		mark := "未实现"
		if i <= 19 {
			mark = "✅"
		}
		table += "| " + itoa(i) + " | 规则" + itoa(i) + " | 硬拦 | 全部 | 写作 | " + mark + " |\n"
	}
	writeDoc(t, root, "docs/00-artifacts-and-ids.md", table)

	for i := 0; i < 7; i++ {
		if err := os.MkdirAll(filepath.Join(root, "corpus", "valid", "c"+itoa(i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 17; i++ {
		writeDoc(t, root, "corpus/violations/v"+itoa(i)+".md", "x\n")
	}
	rules := `{"rules":[`
	for i := 1; i <= 25; i++ {
		if i > 1 {
			rules += ","
		}
		rules += `{"id":"R` + itoa(i) + `","level":"block","applies":["light","medium","heavy"],"when":["authoring"],"message":"m"}`
	}
	rules += `]}`
	writeDoc(t, root, "schema/rules.json", rules)
	return root
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

func TestDocLinks(t *testing.T) {
	root := minimalRoot(t)
	// 有效链接
	writeDoc(t, root, "docs/01-b.md", "# B\n\n见 [规范](./00-artifacts-and-ids.md)。\n")
	problems, err := CheckDocs(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("干净的仓库不应有问题：%v", problems)
	}

	// 失效链接
	writeDoc(t, root, "docs/01-b.md", "# B\n\n见 [A](./nonexistent.md)。\n")
	problems, _ = CheckDocs(root)
	if len(problems) != 1 || problems[0].Kind != "链接失效" {
		t.Fatalf("应报 1 处链接失效，实际 %v", problems)
	}
}

func TestDocCounts(t *testing.T) {
	root := minimalRoot(t)
	if problems, _ := CheckDocs(root); len(problems) != 0 {
		t.Fatalf("计数正确时不应报错：%v", problems)
	}

	// 规则数写错
	writeDoc(t, root, "README.md", "# 项目\n\n共 24 条校验规则；语料：7 正例 + 17 违约。\n")
	problems, _ := CheckDocs(root)
	if len(problems) != 1 || problems[0].Kind != "计数不符" {
		t.Fatalf("应报 1 处计数不符，实际 %v", problems)
	}

	// 语料数写错
	writeDoc(t, root, "README.md", "# 项目\n\n共 25 条校验规则；语料：6 正例 + 17 违约。\n")
	problems, _ = CheckDocs(root)
	if len(problems) != 1 || !strings.Contains(problems[0].Detail, "语料") {
		t.Fatalf("应报语料计数不符，实际 %v", problems)
	}
}

func TestDocPaths(t *testing.T) {
	root := minimalRoot(t)
	// 前缀指代应被接受
	writeDoc(t, root, "docs/02-c.md", "# C\n\n见 `docs/00-artifacts-and-ids.md` 与 `docs/00`。\n")
	if problems, _ := CheckDocs(root); len(problems) != 0 {
		t.Fatalf("前缀指代不应报错：%v", problems)
	}

	// 不存在的路径
	writeDoc(t, root, "docs/02-c.md", "# C\n\n见 `internal/parse`。\n")
	problems, _ := CheckDocs(root)
	if len(problems) != 1 || problems[0].Kind != "路径不存在" {
		t.Fatalf("应报 1 处路径不存在，实际 %v", problems)
	}

	// .vibeflow/ 指向目标项目，跳过；占位符路径跳过
	writeDoc(t, root, "docs/02-c.md", "# C\n\n见 `.vibeflow/commands` 与 `internal/artifact/<规则>.go`。\n")
	if problems, _ := CheckDocs(root); len(problems) != 0 {
		t.Fatalf(".vibeflow/ 与占位符不应报错：%v", problems)
	}
}

func TestDocImplementedCount(t *testing.T) {
	root := minimalRoot(t)
	// minimalRoot 的 README 只写了总数；加一句带分子的
	writeDoc(t, root, "README.md", "# 项目\n\n规则 25 / 25 条；共 25 条校验规则；语料：7 正例 + 17 违约。\n")
	// minimalRoot 的 docs/00-a.md 没有规则表，implementedRules 会解析失败——补一张表
	writeDoc(t, root, "docs/00-artifacts-and-ids.md", "# A\n\n## 8. 校验规则\n\n| # | 规则 | 级别 | 档位 | 时机 | 实现 |\n|---|---|---|---|---|---|\n"+
		"| 1 | 甲 | 硬拦 | 全部 | 写作 | ✅ |\n| 2 | 乙 | 提示 | 全部 | 写作 | 未实现 |\n")
	// rules.json 是 25 条，表格只有 2 条会触发规则表比对，这里只关心分子逻辑，所以单独调 checkCounts
	if _, err := checkCounts(root); err != nil {
		t.Fatal(err)
	}
	// 分子 25 vs 实际 1 条 ✅
	problems, err := checkCounts(root)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range problems {
		if strings.Contains(p.Detail, "已实现数") {
			found = true
		}
	}
	if !found {
		t.Fatalf("分子与 ✅ 条数不符时应报出，实际 %v", problems)
	}
}
