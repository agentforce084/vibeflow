package artifact

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// lightTask 是一份最小可用的轻档工件。
func lightTask(base string) string {
	return "---\n" +
		`{"id": "CHG-900", "level": "light", "base": "` + base + `", "scope": ["a/"], "created": "2026-11-14"}` + "\n" +
		"---\n\n# CHG-900 探测\n\n## 做什么\n\n演示。\n\n" +
		"## 怎么算做到\n\n### AC-001\n\n" +
		"- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n- **验证**：`true`\n" +
		"- **证据**：无\n- **归宿**：verified\n\n" +
		"## 允许改哪\n\n```text\na/\n```\n\n" +
		"## 沉淀\n\n- **行为变化**：无\n- **规格更新**：无（理由：探测）\n- **教训**：无\n"
}

func rulesOf(fs []Finding) map[string]bool {
	out := map[string]bool{}
	for _, f := range fs {
		out[f.Rule] = true
	}
	return out
}

func TestCheckHandlesCRLF(t *testing.T) {
	dir := t.TempDir()

	lf := filepath.Join(dir, "lf.md")
	if err := os.WriteFile(lf, []byte(lightTask("df1fb37")), 0o644); err != nil {
		t.Fatal(err)
	}
	gotLF, err := Check(lf)
	if err != nil {
		t.Fatalf("LF 版本不应报错：%v", err)
	}

	crlfPath := filepath.Join(dir, "crlf.md")
	crlf := strings.ReplaceAll(lightTask("df1fb37"), "\n", "\r\n")
	if err := os.WriteFile(crlfPath, []byte(crlf), 0o644); err != nil {
		t.Fatal(err)
	}
	gotCRLF, err := Check(crlfPath)
	if err != nil {
		t.Fatalf("CRLF 版本不应报错（这正是要修的 bug）：%v", err)
	}

	if len(gotLF) != len(gotCRLF) {
		t.Fatalf("LF 与 CRLF 的发现数应一致：LF=%v CRLF=%v", gotLF, gotCRLF)
	}
	a, b := rulesOf(gotLF), rulesOf(gotCRLF)
	for rule := range a {
		if !b[rule] {
			t.Fatalf("CRLF 少了 %s：LF=%v CRLF=%v", rule, gotLF, gotCRLF)
		}
	}
	for rule := range b {
		if !a[rule] {
			t.Fatalf("CRLF 多了 %s：LF=%v CRLF=%v", rule, gotLF, gotCRLF)
		}
	}
}

// writeChange 在 root 下写一条变更，base 由调用方给。
func writeChange(t *testing.T, root, base string) string {
	t.Helper()
	dir := filepath.Join(root, ".vibeflow", "changes", "CHG-900-x")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(lightTask(base)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func headOf(t *testing.T, root string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.TrimSpace(string(out))
	if len(sha) > 40 {
		sha = sha[:40]
	}
	return sha
}

func TestBaseMustExist(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	commitAll(t, root, "base")
	head := headOf(t, root)

	// 合法格式但不存在
	dir := writeChange(t, root, "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef")
	findings, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !rulesOf(findings)["R15"] {
		t.Fatalf("不存在的 base 应报 R15，实际 %v", findings)
	}

	// 真实提交：不应报 R15
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(lightTask(head)), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err = Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rulesOf(findings)["R15"] {
		t.Fatalf("存在的 base 不应报 R15，实际 %v", findings)
	}
}

func TestBaseOutsideRepo(t *testing.T) {
	// 不在任何仓库里：格式合法即可，不因无法验证而报错。
	dir := writeChange(t, t.TempDir(), "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef")
	findings, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rulesOf(findings)["R15"] {
		t.Fatalf("仓库外不应报 R15，实际 %v", findings)
	}
}
