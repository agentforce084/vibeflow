package artifact

import (
	"strings"
	"testing"
)

func TestListStyleACReportedAtClose(t *testing.T) {
	// 列表式判据不被引用图识别；收口必须报出来，而不是静默通过。
	body := "## 怎么算做到\n\n- **AC-001**：当 A 时，应 B。\n- **归宿**：`verified`\n"
	g := Build(body, false)
	if len(g.ListACs) != 1 || g.ListACs[0] != "AC-001" {
		t.Fatalf("列表式判据未记录：%v", g.ListACs)
	}
	got := CheckGraph(g, true, map[string]string{"AC-001": "`verified`"})
	hit := false
	for _, f := range got {
		if f.Rule == "R7" && strings.Contains(f.Message, "列表项") {
			hit = true
		}
	}
	if !hit {
		t.Fatalf("收口应报 R7 列表项，实际 %v", got)
	}
}

func TestListStyleACNotReportedAtAuthoring(t *testing.T) {
	// 写作阶段不新增发现：此时还没有归宿，报出来只会制造噪音。
	body := "## 怎么算做到\n\n- **AC-001**：当 A 时，应 B。\n"
	g := Build(body, false)
	if got := CheckGraph(g, false, nil); len(got) != 0 {
		t.Fatalf("写作阶段不应报列表项：%v", got)
	}
}

func TestSectionACDedupesList(t *testing.T) {
	// 同一编号已有小节时，列表项只是正文，不重复报。
	body := "### AC-001\n\n- **归宿**：`verified`\n\n- **AC-001**：重复的列表项\n"
	g := Build(body, false)
	if len(g.ListACs) != 0 {
		t.Fatalf("已有小节时不应记录列表项：%v", g.ListACs)
	}
	for _, f := range CheckGraph(g, true, map[string]string{"AC-001": "`verified`"}) {
		if strings.Contains(f.Message, "列表项") {
			t.Fatalf("重复报列表项：%v", f)
		}
	}
}

func TestDispositionInlineReason(t *testing.T) {
	cases := []struct {
		line string
		want string
	}{
		{"- **归宿**：`verified`", "verified"},
		{"- **归宿**：`waived`（理由：本机没有 PHP 环境）", "waived"},
		{"- **归宿**：not-run（理由：等下个迭代）", "not-run"},
		{"- **归宿**：waived （理由：范围外）", "waived"},
	}
	for _, c := range cases {
		body := "### AC-001 · 覆盖 FR-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n- **自检**：改动 a；观察 FAIL；恢复 PASS\n" + c.line + "\n"
		d := Dispositions(body)
		if got := dispositionValue(d["AC-001"]); got != c.want {
			t.Fatalf("%q 应取值 %q，实际 %q", c.line, c.want, got)
		}
		for _, f := range CheckGraph(Build(body, false), true, d) {
			if f.Rule == "R7" || f.Rule == "R16" {
				t.Fatalf("%q 不应触发 %s：%v", c.line, f.Rule, f)
			}
		}
		for _, f := range checkACCompleteness(body) {
			if strings.Contains(f.Message, "没有写原因") {
				t.Fatalf("%q 已写理由，R27 不应再报：%v", c.line, f)
			}
		}
	}
}

// R18：每条 SC 至少被一条 AC 覆盖。与 R1 是同一段检查，看的前缀不同。
func TestSCWithoutACCoverageIsR18(t *testing.T) {
	body := "## 需求\n\n### FR-001 有判据\n\n" +
		"### AC-001 · 覆盖 FR-001\n\n- **反例**：x\n\n" +
		"## 成功标准\n\n- **SC-001**：响应低于 200ms。\n"
	g := Build(body, false)
	if len(g.SCs) != 1 || g.SCs[0] != "SC-001" {
		t.Fatalf("应识别出 SC-001，实际 %v", g.SCs)
	}
	if !rulesOf(CheckGraph(g, false, nil))["R18"] {
		t.Fatalf("SC 没有 AC 覆盖时应报 R18：%v", CheckGraph(g, false, nil))
	}
}

func TestSCCoveredByACPassesR18(t *testing.T) {
	body := "## 需求\n\n### FR-001 有判据\n\n" +
		"### AC-001 · 覆盖 FR-001、SC-001\n\n- **反例**：x\n\n" +
		"## 成功标准\n\n- **SC-001**：响应低于 200ms。\n"
	if got := CheckGraph(Build(body, false), false, nil); rulesOf(got)["R18"] {
		t.Fatalf("SC 已被 AC 覆盖，不应报 R18：%v", got)
	}
}

// 模板占位符不是声明：否则刚填完验收就被一条示例挡住。
func TestSCPlaceholderIsNotDeclared(t *testing.T) {
	body := "## 7 成功标准\n\n- **SC-001**：<含数字或阈值的结果>\n"
	if g := Build(body, false); len(g.SCs) != 0 {
		t.Fatalf("占位符不应算作声明，实际 %v", g.SCs)
	}
}

// R18 要求 AC 引用 SC；引用必须同时被 R4 认作"已定义"，
// 否则每一条正确的覆盖关系都会被报成悬空引用——那样 R18 一上线就自相矛盾。
func TestSCReferenceIsNotDangling(t *testing.T) {
	body := "### AC-001 · 覆盖 SC-001\n\n- **反例**：x\n\n- **SC-001**：响应低于 200ms。\n"
	if got := checkDangling(body, "CHG-001"); len(got) != 0 {
		t.Fatalf("AC 覆盖 SC 不应算悬空引用：%v", got)
	}
}

// 只写了占位符的 SC 被引用时仍算悬空：没有真声明就是没有。
func TestSCPlaceholderReferenceIsDangling(t *testing.T) {
	body := "### AC-001 · 覆盖 SC-001\n\n- **反例**：x\n\n- **SC-001**：<含数字或阈值的结果>\n"
	if got := checkDangling(body, "CHG-001"); len(got) == 0 {
		t.Fatal("引用了只有占位符的 SC，应当报悬空引用")
	}
}
