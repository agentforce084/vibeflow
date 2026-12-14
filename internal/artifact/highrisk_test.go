package artifact

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func gitInit(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.name", "t"},
		{"config", "user.email", "t@t"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
}

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "--allow-empty", "-m", msg}} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
}

func setupRepo(t *testing.T) (root, changeDir, base string) {
	t.Helper()
	root = t.TempDir()
	gitInit(t, root)
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commitAll(t, root, "base")

	changeDir = filepath.Join(root, ".vibeflow", "changes", "CHG-900-x")
	if err := os.MkdirAll(changeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	spec := "---\n{\"id\":\"CHG-900\",\"level\":\"medium\",\"base\":\"BASE\",\"scope\":[\"go.mod\"]}\n---\n\n# CHG-900\n"
	if err := os.WriteFile(filepath.Join(changeDir, "spec.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("git", "-C", root, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	base = string(out[:len(out)-1])
	spec = replaceAll(spec, "BASE", base)
	if err := os.WriteFile(filepath.Join(changeDir, "spec.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, changeDir, base
}

func replaceAll(s, old, new string) string {
	for {
		i := indexOf(s, old)
		if i < 0 {
			return s
		}
		s = s[:i] + new + s[i+len(old):]
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestHighRiskDetectsGoMod(t *testing.T) {
	root, changeDir, _ := setupRepo(t)
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n// dep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkHighRisk(changeDir, root, defaultHighRisk)
	if len(got) != 1 || got[0].Rule != "R24" {
		t.Fatalf("期望 1 条 R24，实际 %v", got)
	}
}

func TestHighRiskDeclaredPasses(t *testing.T) {
	root, changeDir, _ := setupRepo(t)
	spec := filepath.Join(changeDir, "spec.md")
	body, _ := os.ReadFile(spec)
	os.WriteFile(spec, append(body, []byte("\n## 高危变更\n\n- `go.mod`：加一行注释\n")...), 0o644)
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n// dep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkHighRisk(changeDir, root, defaultHighRisk); len(got) != 0 {
		t.Fatalf("声明后应通过，实际 %v", got)
	}
}

func TestHighRiskIgnoresNormalFiles(t *testing.T) {
	root, changeDir, _ := setupRepo(t)
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkHighRisk(changeDir, root, defaultHighRisk); len(got) != 0 {
		t.Fatalf("普通文件不应报，实际 %v", got)
	}
}

func TestHighRiskCustomConfigReplacesDefaults(t *testing.T) {
	root, changeDir, _ := setupRepo(t)
	cfgDir := filepath.Join(root, ".vibeflow")
	os.MkdirAll(cfgDir, 0o755)
	os.WriteFile(filepath.Join(cfgDir, "config.json"), []byte(`{"high_risk":["custom/"]}`), 0o644)
	os.MkdirAll(filepath.Join(root, "custom"), 0o755)
	os.WriteFile(filepath.Join(root, "custom", "x.txt"), []byte("hi"), 0o644)
	os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n// dep\n"), 0o644)

	pats := highRiskPatterns(changeDir)
	got := checkHighRisk(changeDir, root, pats)
	if len(got) != 1 {
		t.Fatalf("应只报 custom/x.txt，实际 %v", got)
	}
	if indexOf(got[0].Message, "custom/x.txt") < 0 {
		t.Fatalf("报的不是 custom/x.txt：%v", got[0])
	}
}

func TestMatchPathVariants(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"go.mod", "go.mod", true},
		{"go.mod", "sub/go.mod", true},
		{"migrations/", "migrations/001.sql", true},
		{"migrations/", "internal/migrations/x.sql", false},
		{"*.sql", "db/001.sql", true},
		{"*.sql", "db/001.go", false},
		{".github/", ".github/workflows/ci.yml", true},
		{"Dockerfile", "Dockerfile", true},
	}
	for _, c := range cases {
		if got := matchPath(c.pattern, c.path); got != c.want {
			t.Errorf("matchPath(%q,%q)=%v，期望 %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestHighRiskNumberedHeadingDeclared(t *testing.T) {
	root, changeDir, _ := setupRepo(t)
	spec := filepath.Join(changeDir, "spec.md")
	body, _ := os.ReadFile(spec)
	os.WriteFile(spec, append(body, []byte("\n## 4.1 高危变更\n\n- `go.mod`：加一行注释\n")...), 0o644)
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n// dep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkHighRisk(changeDir, root, defaultHighRisk); len(got) != 0 {
		t.Fatalf("带编号的高危小节应被识别，实际 %v", got)
	}
}
