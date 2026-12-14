package artifact

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 语料是唯一的测试数据来源：文件名前缀即期望触发的规则号。
func TestCorpus(t *testing.T) {
	// 静态语料中的 base 是示例值。隔离到临时目录，避免把源码仓库的
	// 提交历史当成语料的历史。真实 Git 基线由 TestBaseMustExist 验证。
	root := filepath.Join(t.TempDir(), "corpus")
	src := os.DirFS(filepath.Join("..", "..", "corpus"))
	if err := fs.WalkDir(src, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(root, filepath.FromSlash(path))
		if entry.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := fs.ReadFile(src, path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	}); err != nil {
		t.Fatal(err)
	}

	valid, err := filepath.Glob(filepath.Join(root, "valid", "*"))
	if err != nil || len(valid) == 0 {
		t.Fatalf("正例语料缺失：%v", err)
	}
	for _, path := range valid {
		findings, err := Check(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if len(findings) != 0 {
			t.Errorf("%s 应当零发现，实际：%v", path, findings)
		}
	}

	levels := ruleLevels(t)

	bad, err := filepath.Glob(filepath.Join(root, "violations", "*"))
	if err != nil || len(bad) == 0 {
		t.Fatalf("违约语料缺失：%v", err)
	}
	for _, path := range bad {
		want := strings.SplitN(filepath.Base(path), "-", 2)[0]
		opts := Options{}
		if strings.Contains(filepath.Base(path), "close") {
			opts.Close = true
		}
		findings, err := CheckWith(path, opts)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if len(findings) == 0 {
			t.Errorf("%s 应当触发 %s，实际零发现", path, want)
			continue
		}
		hit := false
		for _, f := range findings {
			if f.Rule == want {
				hit = true
			}
		}
		if !hit {
			t.Errorf("%s 期望触发 %s，实际：%v", path, want, findings)
		}
		// 硬拦规则必须真的挡住；提示规则不应改变退出码。
		if levels[want] == "hint" && Blocking(findings) {
			t.Errorf("%s 触发的是提示规则 %s，不应有硬拦发现：%v", path, want, findings)
		}
		if levels[want] == "block" && !Blocking(findings) {
			t.Errorf("%s 触发的是硬拦规则 %s，但没有硬拦发现：%v", path, want, findings)
		}
	}
}

// ruleLevels 从 schema/rules.json 读规则级别，避免测试与规则表脱节。
func ruleLevels(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "schema", "rules.json"))
	if err != nil {
		t.Fatalf("读取规则表失败：%v", err)
	}
	var f struct {
		Rules []struct {
			ID    string `json:"id"`
			Level string `json:"level"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("解析规则表失败：%v", err)
	}
	out := make(map[string]string, len(f.Rules))
	for _, r := range f.Rules {
		out[r.ID] = r.Level
	}
	return out
}

func TestSplitRejectsMissingFrontmatter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.md")
	if err := os.WriteFile(path, []byte("# 没有 frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(path); err == nil {
		t.Fatal("缺少 frontmatter 时应报错，而不是静默通过")
	}
}

func TestBaseMustBeSHA(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.md")
	content := "---\n{\"id\":\"CHG-001\",\"level\":\"light\",\"base\":\"不是sha\",\"scope\":[\"a\"]}\n---\n\n- **反例**：x\nAC-001\n## 允许改哪\n\n```text\na\n```\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Rule != "R15" {
		t.Fatalf("期望仅 R15，实际 %v", findings)
	}
}

func TestDispositionDoesNotLeakIntoNextLine(t *testing.T) {
	// 空归宿行后面紧跟标题时，不能把标题当成归宿值。
	body := "### AC-001 · 覆盖 FR-001\n\n- **归宿**：\n\n## 边界与失败路径\n"
	if got := Dispositions(body)["AC-001"]; got != "" {
		t.Fatalf("空归宿应解析为空串，实际 %q", got)
	}
}

func TestDispositionWithSpacesIsTrimmed(t *testing.T) {
	body := "### AC-001 · 覆盖 FR-001\n\n- **归宿**：   `verified`  \n"
	if got := Dispositions(body)["AC-001"]; got != "`verified`" {
		t.Fatalf("期望带反引号的值，实际 %q", got)
	}
}

// 轻档的判据写在 task.md 里。
//
// `new` 提示用户传的是**目录**，若目录形态只认 acceptance.md，整类轻档的
// R14/R8 就永远不检查——这正是它的前身 bug（实测：同一个工件传目录零发现、
// 传文件报 R14+R8）。阶段判定不能依赖只有中·重档才有的文件名（I2）。
func TestLightChangeDirCountsAsHavingAcceptance(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "CHG-950-x")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\n{\"id\":\"CHG-950\",\"level\":\"light\",\"base\":\"df1fb37\",\"scope\":[]}\n---\n\n" +
		"### AC-001\n\n- **判据**：系统运行稳定。\n- **验证**：`true`\n"
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	if !HasAcceptance(dir) {
		t.Fatal("含 task.md 的目录应视为已有判据")
	}
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !rulesOf(got)["R14"] {
		t.Fatalf("目录形态下缺反例应报 R14：%v", got)
	}
	if !rulesOf(got)["R8"] {
		t.Fatalf("目录形态下不可观察的判据应报 R8：%v", got)
	}
}

// 中档早期只有 spec.md，此时确实还没有判据：仍应跳过判据类检查。
func TestSpecOnlyDirStillSkipsCriteria(t *testing.T) {
	dir := t.TempDir()
	content := "---\n{\"id\":\"CHG-951\",\"level\":\"medium\",\"base\":\"df1fb37\",\"scope\":[]}\n---\n\n## 4 需求\n\n### FR-001 x\n"
	if err := os.WriteFile(filepath.Join(dir, "spec.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if HasAcceptance(dir) {
		t.Fatal("只有 spec.md 时不应视为已有判据")
	}
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rulesOf(got)["R14"] || rulesOf(got)["R8"] {
		t.Fatalf("还没有判据时不应报 R14/R8：%v", got)
	}
}

func TestSingleFileFindsContract(t *testing.T) {
	// 契约在文件同目录时，单文件检查不应报"尚未批准"。
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "contract.json"), []byte(`{"schema":"vibeflow-contract-1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "task.md")
	if err := os.WriteFile(file, []byte("---\n{\"id\":\"CHG-900\",\"level\":\"light\",\"base\":\"df1fb37\",\"scope\":[]}\n---\n\n# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !HasContract(file) {
		t.Fatal("单文件应能找到同目录的 contract.json")
	}
	if HasContract(dir) != true {
		t.Fatal("目录形态也应能找到")
	}
	if HasContract(filepath.Join(dir, "nope.md")) {
		t.Fatal("不存在的路径不应报有契约")
	}
}

// 模板占位符不是声明。
//
// `vibeflow new` 生成的工件：frontmatter 的 scope 是空数组，正文代码块里是
// `<一行一个路径>`。两处都"还没写"，不是"两处不一致"——在创建第一分钟
// 报一条阻断，用户看到的是"工具坏了"，而不是"请填这一节"。
func TestPlaceholderScopeIsNotADeclaration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "task.md")
	content := "---\n{\"id\":\"CHG-900\",\"level\":\"light\",\"base\":\"df1fb37\",\"scope\":[]}\n---\n\n" +
		"# CHG-900 x\n\n### AC-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n- **验证**：`true`\n\n" +
		"## 允许改哪\n\n```text\n<一行一个路径>\n```\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if rulesOf(got)["R13"] {
		t.Fatalf("占位符不应算作授权声明，不应报 R13：%v", got)
	}
}

// 但真的填了一边、另一边没填，仍必须报：过滤占位符不能把真不一致也放过。
func TestPlaceholderScopeStillReportsRealMismatch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "task.md")
	content := "---\n{\"id\":\"CHG-901\",\"level\":\"light\",\"base\":\"df1fb37\",\"scope\":[\"src/a.go\"]}\n---\n\n" +
		"# CHG-901 x\n\n### AC-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n- **验证**：`true`\n\n" +
		"## 允许改哪\n\n```text\n<一行一个路径>\n```\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if !rulesOf(got)["R13"] {
		t.Fatalf("frontmatter 写了路径而正文没写，应报 R13：%v", got)
	}
}
