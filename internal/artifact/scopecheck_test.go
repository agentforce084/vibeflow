package artifact

import (
	"os"
	"path/filepath"
	"testing"
)

// scopeRepo 建一个仓库：a/ 与 b/ 各有一个文件，返回根目录与变更目录。
func scopeRepo(t *testing.T, scope string) (root, changeDir string) {
	t.Helper()
	root = t.TempDir()
	gitInit(t, root)
	for _, dir := range []string{"a", "b"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, dir, "x.txt"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commitAll(t, root, "base")

	changeDir = filepath.Join(root, ".vibeflow", "changes", "CHG-900-x")
	if err := os.MkdirAll(changeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	spec := "---\n{\"id\":\"CHG-900\",\"level\":\"light\",\"base\":\"" + headOf(t, root) +
		"\",\"scope\":" + scope + ",\"created\":\"2026-11-14\"}\n---\n\n# CHG-900\n"
	if err := os.WriteFile(filepath.Join(changeDir, "task.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, changeDir
}

func TestScopeCoverageBlocksOutOfScope(t *testing.T) {
	root, changeDir := scopeRepo(t, `["a/"]`)
	if err := os.WriteFile(filepath.Join(root, "b", "y.txt"), []byte("改了\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkScopeCoverage(changeDir, root, []string{"a/"})
	if len(got) != 1 || got[0].Rule != "R25" {
		t.Fatalf("越界应报 1 条 R25，实际 %v", got)
	}
	if !contains(got[0].Message, "b/y.txt") {
		t.Fatalf("消息应指出越界路径，实际 %q", got[0].Message)
	}
}

func TestScopeCoverageAllows(t *testing.T) {
	root, changeDir := scopeRepo(t, `["a/"]`)

	// 1) scope 内改动
	if err := os.WriteFile(filepath.Join(root, "a", "x.txt"), []byte("改过\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkScopeCoverage(changeDir, root, []string{"a/"}); len(got) != 0 {
		t.Fatalf("scope 内改动不应报 R25：%v", got)
	}

	// 2) .vibeflow/ 下的改动永远放行
	if err := os.WriteFile(filepath.Join(root, ".vibeflow", "specs-note.md"), []byte("记录\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkScopeCoverage(changeDir, root, []string{"a/"}); len(got) != 0 {
		t.Fatalf(".vibeflow/ 改动不应报 R25：%v", got)
	}
}

// scope 为空：不能静默放行。
//
// `new` 生成的默认就是空 scope；把它当"跳过"意味着用户只要不填「允许改哪」，
// 越界检查就永远不执行。所以收口时它是跳过级——既不说通过，也不假装拦过。
func TestScopeCoverageEmptyScopeIsNotSilent(t *testing.T) {
	root, changeDir := scopeRepo(t, `[]`)
	if err := os.WriteFile(filepath.Join(root, "b", "y.txt"), []byte("改了\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkScopeCoverage(changeDir, root, nil)
	if len(got) != 1 {
		t.Fatalf("空 scope 应播报跳过，实际 %v", got)
	}
	if got[0].Level != "skip" {
		t.Fatalf("应为跳过级（不是阻断也不是提示），实际 %q", got[0].Level)
	}
	if !contains(got[0].Message, "R25") || !contains(got[0].Message, "scope") {
		t.Fatalf("消息应点名 R25 与 scope，实际 %q", got[0].Message)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}

func TestScopeCoverageMessageIsActionable(t *testing.T) {
	root, changeDir := scopeRepo(t, `["a/"]`)
	if err := os.WriteFile(filepath.Join(root, "b", "y.txt"), []byte("改了\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkScopeCoverage(changeDir, root, []string{"a/"})
	if len(got) != 1 {
		t.Fatalf("应报 1 条 R25，实际 %v", got)
	}
	if !contains(got[0].Message, "另一条在途变更") {
		t.Fatalf("消息应提示并行变更的处理方式，实际 %q", got[0].Message)
	}
}
