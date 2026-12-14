package artifact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func acText(title, extra string) string {
	return "### " + title + "\n\n" +
		"- **判据**：当 A 时，应 B。\n" +
		"- **反例**：不是 B。\n" +
		"- **验证**：`true`\n" +
		extra +
		"- **证据**：`ok  0.1s`\n" +
		"- **归宿**：`verified`\n"
}

func TestMissingSelfCheckHinted(t *testing.T) {
	// 有自检：不提示
	with := acText("AC-001 · 覆盖 FR-001", "- **自检**：改动 a.go:1；观察 FAIL；恢复 PASS\n")
	if got := checkACCompleteness(with); len(got) != 0 {
		t.Fatalf("有自检不应提示：%v", got)
	}
	// 缺自检：提示一条，且是 hint
	without := acText("AC-001 · 覆盖 FR-001", "")
	got := checkACCompleteness(without)
	if len(got) != 1 || got[0].Rule != "R27" || got[0].Level != "hint" {
		t.Fatalf("缺自检应出 1 条 R27 提示，实际 %v", got)
	}
	if !strings.Contains(got[0].Message, "自检") {
		t.Errorf("消息应提到自检：%q", got[0].Message)
	}
}

func TestExemptionNeedsReason(t *testing.T) {
	for _, v := range []string{"not-run", "waived"} {
		block := "### AC-001 · 覆盖 FR-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n" +
			"- **验证**：`true`\n- **自检**：改动 a；观察 FAIL；恢复 PASS\n- **归宿**：`" + v + "`\n"
		got := checkACCompleteness(block)
		if len(got) != 1 || got[0].Rule != "R27" {
			t.Fatalf("%s 无理由应提示，实际 %v", v, got)
		}
	}
}

func TestExemptionWithReasonSilent(t *testing.T) {
	// 行内括号理由
	inline := "### AC-001 · 覆盖 FR-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n" +
		"- **验证**：`true`\n- **自检**：改动 a；观察 FAIL；恢复 PASS\n- **归宿**：`not-run`（理由：环境不具备）\n"
	if got := checkACCompleteness(inline); len(got) != 0 {
		t.Fatalf("行内理由不应提示：%v", got)
	}
	// 证据非空也算有理由
	withEvidence := "### AC-001 · 覆盖 FR-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n" +
		"- **验证**：`true`\n- **自检**：改动 a；观察 FAIL；恢复 PASS\n- **证据**：环境没有 PHP，无法运行\n- **归宿**：`not-run`\n"
	if got := checkACCompleteness(withEvidence); len(got) != 0 {
		t.Fatalf("证据给了原因不应提示：%v", got)
	}
}

func TestR27OnlyAtClose(t *testing.T) {
	dir := t.TempDir()
	task := "---\n" +
		`{"id":"CHG-900","level":"light","base":"df1fb37","scope":["a/"],"created":"2026-11-14"}` + "\n---\n\n" +
		"# CHG-900 缺自检\n\n## 做什么\n\n探测。\n\n## 怎么算做到\n\n" +
		acText("AC-001", "") + "\n## 允许改哪\n\n```text\na/\n```\n\n" +
		"## 沉淀\n\n- **行为变化**：无\n- **规格更新**：无（理由：探测）\n- **教训**：无\n"
	path := filepath.Join(dir, "task.md")
	if err := os.WriteFile(path, []byte(task), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := CheckWith(path, Options{}); err != nil {
		t.Fatal(err)
	} else {
		for _, f := range got {
			if f.Rule == "R27" {
				t.Fatalf("写作阶段不应报 R27：%v", got)
			}
		}
	}
	got, err := CheckWith(path, Options{Close: true})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range got {
		if f.Rule == "R27" {
			found = true
		}
	}
	if !found {
		t.Fatalf("收口应报 R27，实际 %v", got)
	}
}
