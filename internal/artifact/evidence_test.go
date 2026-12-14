package artifact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ac 造一段带证据的 AC 块。
func ac(evidence string) string {
	return "### AC-001 · 覆盖 FR-001\n\n" +
		"- **判据**：当 A 时，应 B。\n" +
		"- **反例**：不是 B。\n" +
		"- **验证**：`go test ./x`\n" +
		"- **证据**：" + evidence + "\n" +
		"- **归宿**：`verified`\n"
}

func TestEvidenceShapeReported(t *testing.T) {
	cases := map[string]string{
		"空":   "",
		"泛词":  "已测试",
		"泛词2": "通过",
		"占位符": "ev:xxxx",
		"尖括号": "<贴输出>",
		"待填":  "TODO",
		"太短":  "还行",
	}
	for name, ev := range cases {
		got := checkEvidenceShape(ac(ev))
		if len(got) != 1 || got[0].Rule != "R26" {
			t.Errorf("%s：应报 1 条 R26，实际 %v", name, got)
			continue
		}
		if got[0].Level != "hint" {
			t.Errorf("%s：R26 必须是提示级，实际 %q", name, got[0].Level)
		}
	}
}

func TestEvidenceShapeSilent(t *testing.T) {
	good := []string{
		"`ok  vibeflow/internal/artifact  0.62s`",
		"TestCreateLink PASS；exit=0",
		"跑 `go test ./...`，两个包 ok，耗时 0.37s",
		"3 个用例通过：201、403、404；`curl -o /dev/null -w '%{http_code}'` 输出 200",
	}
	for _, ev := range good {
		if got := checkEvidenceShape(ac(ev)); len(got) != 0 {
			t.Errorf("真实证据不应提示：%q → %v", ev, got)
		}
	}
}

func TestEvidenceShapeIgnoresMissingLine(t *testing.T) {
	// 没有「证据」行时不归 R26 管（模板已要求写，缺行由评审发现）。
	block := "### AC-001\n\n- **判据**：当 A 时，应 B。\n- **归宿**：`verified`\n"
	if got := checkEvidenceShape(block); len(got) != 0 {
		t.Fatalf("缺「证据」行不应报 R26，实际 %v", got)
	}
}

func TestEvidenceShapeOnlyAtClose(t *testing.T) {
	// 写作阶段不检查：写作模式下 body 里通常还没有证据。
	path := writeTempChange(t, "已测试")
	got, err := CheckWith(path, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range got {
		if f.Rule == "R26" {
			t.Fatalf("写作阶段不应报 R26：%v", got)
		}
	}
	got, err = CheckWith(path, Options{Close: true})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range got {
		if f.Rule == "R26" {
			found = true
		}
	}
	if !found {
		t.Fatalf("收口阶段应报 R26，实际 %v", got)
	}
}

// writeTempChange 写一份最小轻档工件，证据固定为 weak。
func writeTempChange(t *testing.T, evidence string) string {
	t.Helper()
	dir := t.TempDir()
	p := dir + "/task.md"
	body := "---\n" +
		`{"id":"CHG-900","level":"light","base":"df1fb37","scope":["a/"],"created":"2026-11-14"}` + "\n---\n\n" +
		"# CHG-900 探测\n\n## 怎么做\n\n" + ac(evidence) + "\n## 允许改哪\n\n```text\na/\n```\n\n" +
		"## 沉淀\n\n- **行为变化**：无\n- **规格更新**：无（理由：探测）\n- **教训**：无\n"
	if err := writeFile(p, body); err != nil {
		t.Fatal(err)
	}
	return p
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func TestEvidenceShapePlaceholders(t *testing.T) {
	// 占位符形态：ev:xxxx 与 ev:abcd1234 都应被识别（早期正则只认字面 xxxx）
	for _, ev := range []string{"ev:xxxx", "ev:abcd1234", "ev:3f2a91"} {
		got := checkEvidenceShape(ac(ev))
		if len(got) != 1 || got[0].Rule != "R26" {
			t.Errorf("占位符 %q 应报 R26，实际 %v", ev, got)
		}
	}
	// 多行真实证据不应被误判为空
	multi := "`ok  pkg  0.31s`\n  `ok  pkg2  0.12s`\n  exit=0"
	if got := checkEvidenceShape(ac(multi)); len(got) != 0 {
		t.Fatalf("多行真实证据不应提示：%v", got)
	}
}

func TestEvidenceMultilineRead(t *testing.T) {
	body := "### AC-001 · 覆盖 FR-001\n\n- **证据**：`ok  pkg  0.3s`\n  exit=0\n- **归宿**：`verified`\n"
	raw, ok := evidenceOf(body)
	if !ok || !strings.Contains(raw, "exit=0") {
		t.Fatalf("证据应读取续行，实际 ok=%v raw=%q", ok, raw)
	}
}

func TestEvidenceFenceNotReported(t *testing.T) {
	// 走完整 Check 而不是直接调函数：要能抓住"调用点传错正文"的回归。
	fenced := "```text\nok  pkg  0.31s\nPASS\n```"
	task := "---\n" +
		`{"id":"CHG-900","level":"light","base":"df1fb37","scope":["a/"],"created":"2026-11-14"}` + "\n---\n\n" +
		"# CHG-900 围栏证据\n\n## 做什么\n\n探测。\n\n## 怎么算做到\n\n### AC-001\n\n" +
		"- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n- **验证**：`true`\n" +
		"- **证据**：\n  " + strings.ReplaceAll(fenced, "\n", "\n  ") + "\n" +
		"- **归宿**：`verified`\n\n## 允许改哪\n\n```text\na/\n```\n\n" +
		"## 沉淀\n\n- **行为变化**：无\n- **规格更新**：无（理由：探测）\n- **教训**：无\n"

	dir := t.TempDir()
	file := filepath.Join(dir, "task.md")
	if err := os.WriteFile(file, []byte(task), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := CheckWith(file, Options{Close: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range got {
		if f.Rule == "R26" {
			t.Fatalf("围栏证据不应报 R26，实际：%v", f)
		}
	}
}
