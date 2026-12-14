package artifact

import (
	"strings"
	"testing"
)

func TestStripFencesRemovesExampleArtifacts(t *testing.T) {
	body := "# 验收\n\n- **归宿**：`verified`\n\n```bash\ncat > x.md <<ACC\n- **归宿**：`failed`\n## 沉淀\nACC\n```\n\n## 沉淀\n\n- **行为变化**：无\n- **规格更新**：无（理由：x）\n- **教训**：无\n"
	got := stripFences(body)
	if strings.Count(got, "## 沉淀") != 1 {
		t.Fatalf("代码块里的标题未被剥离：%q", got)
	}
	if strings.Count(got, "- **归宿**") != 1 {
		t.Fatalf("代码块里的归宿未被剥离：%q", got)
	}
	if !strings.Contains(got, "`verified`") {
		t.Fatalf("正文里的归宿被误删：%q", got)
	}
}

func TestStripFencesTilde(t *testing.T) {
	body := "正文\n~~~\n## 沉淀\n~~~\n尾巴\n"
	got := stripFences(body)
	if strings.Contains(got, "## 沉淀") || !strings.Contains(got, "尾巴") {
		t.Fatalf("~~~ 围栏处理错误：%q", got)
	}
}

func TestDispositionsIgnoresFencedExample(t *testing.T) {
	body := "### AC-001 · 覆盖 FR-001\n\n- **归宿**：`verified`\n\n```bash\ncat > a.md <<ACC\n- **归宿**：`bogus`\nACC\n```\n"
	if got := Dispositions(stripFences(body))["AC-001"]; got != "`verified`" {
		t.Fatalf("应取正文里的归宿，实际 %q", got)
	}
}

func TestStripComments(t *testing.T) {
	body := "- **归宿**：<!-- 填 verified -->\n正文\n"
	got := stripComments(body)
	if strings.Contains(got, "<!--") || strings.Contains(got, "填 verified") {
		t.Fatalf("注释未被剥离：%q", got)
	}
	if !strings.Contains(got, "正文") {
		t.Fatalf("正文被误删：%q", got)
	}
}

func TestStripCommentsUnclosed(t *testing.T) {
	body := "前<!-- 未闭合"
	if got := stripComments(body); strings.Contains(got, "未闭合") {
		t.Fatalf("未闭合注释应截断：%q", got)
	}
}

func TestSedimentClaimDoesNotLeakNextLine(t *testing.T) {
	// 规格更新为空时，不能把下一行当成值（\s* 会吃换行）。
	body := "## 沉淀\n\n- **行为变化**：x\n- **规格更新**：\n- **教训**：无\n"
	got := checkSedimentClaim(body, false)
	if len(got) != 1 {
		t.Fatalf("空值应报 1 条 R23，实际 %v", got)
	}
	if strings.Contains(got[0].Message, "教训") {
		t.Fatalf("把下一行当成值了：%v", got[0])
	}
}

func TestLightACHeadingIsRecognized(t *testing.T) {
	// 轻档改成 ### AC-001 后，引用图必须能看见它。
	body := "### AC-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：C。\n- **归宿**：`verified`\n"
	g := Build(body, false)
	if len(g.ACs) != 1 || g.ACs[0] != "AC-001" {
		t.Fatalf("轻档 AC 未被识别：%v", g.ACs)
	}
	if got := Dispositions(body)["AC-001"]; got != "`verified`" {
		t.Fatalf("归宿未解析：%q", got)
	}
}
