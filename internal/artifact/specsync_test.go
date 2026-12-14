package artifact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFake(t *testing.T, capability, delta, spec string) string {
	t.Helper()
	root := t.TempDir()
	changeDir := filepath.Join(root, ".vibeflow", "changes", "CHG-900-x")
	if err := os.MkdirAll(changeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if delta != "" {
		if err := os.WriteFile(filepath.Join(changeDir, "delta.md"), []byte(delta), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if capability != "" {
		specDir := filepath.Join(root, ".vibeflow", "specs", capability)
		if err := os.MkdirAll(specDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte(spec), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return changeDir
}

func TestParseDelta(t *testing.T) {
	d, err := ParseDelta("---\n{\"capability\":\"cap\"}\n---\n\n## ADDED\n\n### FR-101 a\n\n## MODIFIED\n\n### FR-102 b\n\n## REMOVED\n\n### FR-103（已移除）\n")
	if err != nil {
		t.Fatal(err)
	}
	if d.Capability != "cap" {
		t.Fatalf("capability=%q", d.Capability)
	}
	if len(d.Added) != 1 || d.Added[0] != "FR-101" {
		t.Fatalf("added=%v", d.Added)
	}
	if len(d.Modified) != 1 || d.Modified[0] != "FR-102" {
		t.Fatalf("modified=%v", d.Modified)
	}
	if len(d.Removed) != 1 || d.Removed[0] != "FR-103" {
		t.Fatalf("removed=%v", d.Removed)
	}
}

func TestParseDeltaRequiresCapability(t *testing.T) {
	_, err := ParseDelta("## ADDED\n\n### FR-101 a\n")
	if err == nil {
		t.Fatal("缺 capability 时应报错")
	}
}

func TestSpecSyncDetectsMissingAdded(t *testing.T) {
	dir := writeFake(t, "cap", "---\n{\"capability\":\"cap\"}\n---\n\n## ADDED\n\n### FR-900 新\n", "# spec\n\n### FR-001 旧\n")
	d, _, _ := LoadDelta(dir)
	got := checkSpecSync(dir, d)
	if len(got) != 1 || got[0].Rule != "R22" {
		t.Fatalf("期望 1 条 R22，实际 %v", got)
	}
}

func TestSpecSyncPassesWhenMerged(t *testing.T) {
	dir := writeFake(t, "cap", "---\n{\"capability\":\"cap\"}\n---\n\n## ADDED\n\n### FR-900 新\n", "# spec\n\n### FR-001 旧\n\n### FR-900 新\n")
	d, _, _ := LoadDelta(dir)
	if got := checkSpecSync(dir, d); len(got) != 0 {
		t.Fatalf("应通过，实际 %v", got)
	}
}

func TestSpecSyncDetectsStillPresentRemoved(t *testing.T) {
	dir := writeFake(t, "cap", "---\n{\"capability\":\"cap\"}\n---\n\n## REMOVED\n\n### FR-001（已移除）\n", "# spec\n\n### FR-001 还在\n")
	d, _, _ := LoadDelta(dir)
	if got := checkSpecSync(dir, d); len(got) != 1 {
		t.Fatalf("期望 1 条 R22，实际 %v", got)
	}
}

func TestSpecSyncDetectsMissingSpecFile(t *testing.T) {
	dir := writeFake(t, "", "---\n{\"capability\":\"nope\"}\n---\n\n## ADDED\n\n### FR-900 新\n", "")
	d, _, _ := LoadDelta(dir)
	if got := checkSpecSync(dir, d); len(got) != 1 {
		t.Fatalf("期望 1 条 R22，实际 %v", got)
	}
}

func TestDeltaAcceptsSuffix(t *testing.T) {
	// 仓库早期模板写 `## ADDED Requirements`；只认 `## ADDED` 会让 R22 静默失效。
	for _, heading := range []string{"## ADDED", "## ADDED Requirements", "## MODIFIED Requirements"} {
		d, err := ParseDelta("---\n{\"capability\":\"cap\"}\n---\n\n" + heading + "\n\n### FR-101 x\n\n当 A 时，应 B。\n")
		if err != nil {
			t.Fatalf("%q 解析失败：%v", heading, err)
		}
		n := len(d.Added) + len(d.Modified)
		if n != 1 {
			t.Fatalf("%q 应收录 1 条，实际 %d（%+v）", heading, n, d)
		}
	}
}

// R22 的两种「没有」必须分开报：真的没写 vs 写了但标题级别不对。
//
// 实测盲测中，把 FR 写成 `## FR-002` 的人被告知"spec.md 里没有"，
// 于是去别处找内容——其实文件里就有、内容也对，只是标题级别不符合要求。
// 这种报错会让人白走一趟。
func TestR22DistinguishesWrongHeadingLevel(t *testing.T) {
	// 情形 1：写了，但用 H2。
	changeDir := writeFake(t, "cap",
		"---\n{\"capability\":\"cap\"}\n---\n\n## ADDED\n\n### FR-101 a\n",
		"# cap\n\n## FR-101 写在 H2 下\n\n当 A 时，应 B。\n")
	got := checkSpecSync(changeDir, Delta{Capability: "cap", Added: []string{"FR-101"}})
	if len(got) != 1 {
		t.Fatalf("应报 1 条 R22，实际 %d 条：%v", len(got), got)
	}
	msg := got[0].Message
	if !strings.Contains(msg, "## FR-101") || !strings.Contains(msg, "### FR-101") {
		t.Fatalf("报错要同时指出实际级别与要求级别，实际：%s", msg)
	}
	if strings.Contains(msg, "里没有") {
		t.Fatalf("标题级别不对时不该说「里没有」（会让人白找），实际：%s", msg)
	}

	// 情形 2：真的没写——仍报「里没有」。
	changeDir2 := writeFake(t, "cap",
		"---\n{\"capability\":\"cap\"}\n---\n\n## ADDED\n\n### FR-101 a\n",
		"# cap\n\n### FR-999 别的东西\n\n当 A 时，应 B。\n")
	got2 := checkSpecSync(changeDir2, Delta{Capability: "cap", Added: []string{"FR-101"}})
	if len(got2) != 1 || !strings.Contains(got2[0].Message, "里没有") {
		t.Fatalf("真没写时应报「里没有」，实际 %v", got2)
	}
}
