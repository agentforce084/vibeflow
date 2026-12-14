package artifact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// R12：UTF-8 无 BOM。
//
// 检查器自己会剥 BOM（见 Split）才能读出 frontmatter，所以这条规则只能
// 从**原始字节**判断——用 Check 的发现来验，而不是看解析结果。
func TestCheckRejectsBOM(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bom.md")
	raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte(lightTask("df1fb37"))...)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Check(path)
	if err != nil {
		t.Fatalf("带 BOM 的文件不应读取失败（检查器要容错，规则要报警）：%v", err)
	}
	if !rulesOf(got)["R12"] {
		t.Fatalf("应报 R12，实际 %v", got)
	}
}

func TestCheckRejectsInvalidUTF8(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gbk.md")
	// "中文" 的 GBK 编码（D6 D0 CE C4）不是合法 UTF-8。
	raw := append([]byte(lightTask("df1fb37")), 0xD6, 0xD0, 0xCE, 0xC4)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if !rulesOf(got)["R12"] {
		t.Fatalf("应报 R12，实际 %v", got)
	}
}

// 目录形态要逐文件报：一条发现必须能指出该改哪个文件，
// 而不是只说"这堆文件里有问题"。
func TestCheckReportsEncodingPerFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "spec.md"), []byte(lightTask("df1fb37")), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := append([]byte{0xEF, 0xBB, 0xBF}, []byte("### AC-001\n\n- **反例**：x\n")...)
	if err := os.WriteFile(filepath.Join(dir, "acceptance.md"), bad, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range got {
		if f.Rule != "R12" {
			continue
		}
		n++
		if !strings.Contains(f.Message, "acceptance.md") {
			t.Errorf("R12 应指出具体文件名，实际：%s", f.Message)
		}
	}
	if n != 1 {
		t.Fatalf("只应报带 BOM 的那一个文件，实际 %d 条：%v", n, got)
	}
}

func TestCleanFileHasNoEncodingFinding(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ok.md")
	if err := os.WriteFile(path, []byte(lightTask("df1fb37")), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if rulesOf(got)["R12"] {
		t.Fatalf("干净的 UTF-8 不应报 R12：%v", got)
	}
}
