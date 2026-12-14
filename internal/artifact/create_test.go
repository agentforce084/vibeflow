package artifact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

func TestDirNameKeepsChinese(t *testing.T) {
	if got := dirName("加健康检查接口"); got != "加健康检查接口" {
		t.Fatalf("中文应保留，实际 %q", got)
	}
}

func TestDirNameReplacesSeparators(t *testing.T) {
	// 空白转短横线，但已有的连续短横线要保留（`--var` 不能被合并成 `-var`）。
	if got := dirName("加 --json 输出"); got != "加--json-输出" {
		t.Fatalf("期望 加--json-输出，实际 %q", got)
	}
}

func TestDirNameKeepsDoubleDashParameter(t *testing.T) {
	got := dirName("支持 --var key=value")
	if got != "支持--var-key-value" {
		t.Fatalf("期望 支持--var-key-value，实际 %q", got)
	}
	if containsSlash(got) || containsRune(got, '=') {
		t.Fatalf("不应含分隔符或等号：%q", got)
	}
}

func TestDirNameBlocksTraversal(t *testing.T) {
	for _, title := range []string{"../../逃逸/尝试", "/etc/passwd", "..", "///:::"} {
		got := dirName(title)
		if got == "" {
			t.Fatalf("%q 生成了空名", title)
		}
		if containsSlash(got) {
			t.Fatalf("%q 生成的 %q 仍含路径分隔符", title, got)
		}
		if got[0] == '.' || got[0] == '-' {
			t.Fatalf("%q 生成的 %q 以危险字符开头", title, got)
		}
	}
}

func TestDirNameEmptyFallsBack(t *testing.T) {
	if got := dirName("///:::"); got != "change" {
		t.Fatalf("全标点应退化为 change，实际 %q", got)
	}
	if got := dirName("   "); got != "change" {
		t.Fatalf("全空白应退化为 change，实际 %q", got)
	}
}

func TestDirNameTruncates(t *testing.T) {
	long := ""
	for i := 0; i < 100; i++ {
		long += "字"
	}
	got := dirName(long)
	if len([]rune(got)) > 60 {
		t.Fatalf("应截断到 60 字符，实际 %d", len([]rune(got)))
	}
}

func containsRune(s string, want rune) bool {
	for _, r := range s {
		if r == want {
			return true
		}
	}
	return false
}

func containsSlash(s string) bool {
	for _, r := range s {
		if r == '/' || r == '\\' {
			return true
		}
	}
	return false
}

func TestDirNameModuleSafe(t *testing.T) {
	// 全角标点、符号、空白都必须折叠：Go 模块 zip 只认字母/数字与 -._~
	cases := map[string]string{
		"开源发布准备：许可与版本":          "开源发布准备-许可与版本",
		"R20-改为承诺投影，输出标注范围":     "R20-改为承诺投影-输出标注范围",
		"补-skill-入口、收敛与-bug-流程": "补-skill-入口-收敛与-bug-流程",
		// 连续空白会留下两个短横线（沿用既有行为：合并会破坏 `--var` 的可读性）。
		"加 +号 与 （括号）": "加--号-与--括号",
		"多  空格":       "多--空格",
		"末尾标点。":       "末尾标点",
	}
	for title, want := range cases {
		if got := dirName(title); got != want {
			t.Errorf("dirName(%q) = %q，期望 %q", title, got, want)
		}
	}
}

func TestChangeDirsModuleSafe(t *testing.T) {
	// 真实仓库里的变更目录也必须合规，否则整个模块无法 go install。
	root := filepath.Join("..", "..", ".vibeflow", "changes")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Skip("不在仓库根目录下运行，跳过")
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if bad := moduleUnsafeRune(e.Name()); bad != "" {
			t.Errorf("目录名 %q 含模块不安全的字符 %q；go install 会失败", e.Name(), bad)
		}
	}
}

func TestModuleZipPathSafe(t *testing.T) {
	// 全仓库路径检查：任何非法的相对路径都会让模块 zip 无效。
	root := filepath.Join("..", "..")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.Contains(path, string(filepath.Separator)+".git") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." {
			return nil
		}
		if bad := moduleUnsafeRune(filepath.ToSlash(rel)); bad != "" {
			t.Errorf("路径 %q 含模块不安全的字符 %q", rel, bad)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// moduleUnsafeRune 返回第一个模块 zip 不接受的字符；全部合法时返回空。
func moduleUnsafeRune(s string) string {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '/' || r == '-' || r == '_' || r == '.' {
			continue
		}
		return string(r)
	}
	return ""
}
