package artifact

import "testing"

func TestCoveredByScope(t *testing.T) {
	cases := []struct {
		scope []string
		path  string
		want  bool
	}{
		{[]string{"internal/auth/"}, "internal/auth/limiter.go", true},
		{[]string{"internal/auth/"}, "internal/auth", true},
		{[]string{"internal/auth/"}, "internal/other/x.go", false},
		{[]string{"main.go"}, "main.go", true},
		{[]string{"main.go"}, "sub/main.go", false},
		{[]string{"internal/*/x.go"}, "internal/auth/x.go", true},
		{[]string{"internal/*/x.go"}, "internal/auth/y.go", false},
		{[]string{"*"}, "any/path.txt", true},
	}
	for _, c := range cases {
		if got := coveredByScope(c.scope, c.path); got != c.want {
			t.Errorf("coveredByScope(%v,%q)=%v，期望 %v", c.scope, c.path, got, c.want)
		}
	}
}

func TestCheckStepScope(t *testing.T) {
	body := "- [ ] STEP-001 covers:[AC-001] files:[internal/auth/a.go] ok\n" +
		"- [ ] STEP-002 files:[cmd/main.go] 越界\n" +
		"- [ ] STEP-003 没有声明文件\n"
	got := checkStepScope(body, []string{"internal/auth/"})
	if len(got) != 1 || got[0].Rule != "R3" {
		t.Fatalf("期望 1 条 R3，实际 %v", got)
	}
}

func TestCheckStepScopeNoScopeSkips(t *testing.T) {
	// 没有 scope 时 R13 会报，这里不该再叠一条 R3。
	body := "- [ ] STEP-001 files:[x.go] a\n"
	if got := checkStepScope(body, nil); len(got) != 0 {
		t.Fatalf("无 scope 时应跳过，实际 %v", got)
	}
}
