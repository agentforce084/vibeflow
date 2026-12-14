package artifact

import "testing"

// R10：SC 缺少可度量单位。口径窄——只抓"一个能量化的词都没有"的。
func TestUnmeasurableSCIsR10(t *testing.T) {
	for _, value := range []string{"用户体验要好。", "系统运行稳定。", "整体感觉更顺畅。"} {
		body := "## 7 成功标准\n\n- **SC-001**：" + value + "\n"
		got := checkMeasure(body)
		if !rulesOf(got)["R10"] {
			t.Errorf("SC %q 不可度量，应报 R10，实际 %v", value, got)
		}
		if Blocking(got) {
			t.Errorf("R10 是提示级，不应产生硬拦发现：%v", got)
		}
	}
}

func TestMeasurableSCPasses(t *testing.T) {
	for _, value := range []string{
		"峰值 10 倍流量下，正常用户登录成功率 ≥ 99%。",
		"响应时间低于 200ms。",
		"首屏加载 2 秒内完成。",
		"包体积不超过 30MB。",
		"错误率不高于 0.1%。",
	} {
		body := "## 7 成功标准\n\n- **SC-001**：" + value + "\n"
		if got := checkMeasure(body); len(got) != 0 {
			t.Errorf("SC %q 可度量，不应报 R10：%v", value, got)
		}
	}
}

// 模板占位符不是声明：`<含数字或阈值的结果>` 不该被当成一条不可度量的 SC。
func TestPlaceholderSCSkippedByMeasure(t *testing.T) {
	body := "## 7 成功标准\n\n- **SC-001**：<含数字或阈值的结果>\n"
	if got := checkMeasure(body); len(got) != 0 {
		t.Fatalf("占位符不应报 R10：%v", got)
	}
}

// 标题写法也要认：`### SC-001 …` 与列表项是同一个判定口径。
func TestMeasureReadsHeadingForm(t *testing.T) {
	bad := "### SC-001 用户体验要好\n"
	if !rulesOf(checkMeasure(bad))["R10"] {
		t.Fatalf("标题写法的不可度量 SC 应报 R10：%v", checkMeasure(bad))
	}
	good := "### SC-001 响应时间 ≤ 200ms\n"
	if got := checkMeasure(good); len(got) != 0 {
		t.Fatalf("标题写法的可度量 SC 不应报 R10：%v", got)
	}
}

// R4/R5/R10/R18 必须共用"什么算一条 SC"的口径。
func TestSCEntriesIsSingleSourceOfTruth(t *testing.T) {
	body := "## 7 成功标准\n\n- **SC-001**：响应 ≤ 200ms。\n- **SC-002**：<含数字或阈值的结果>\n"
	entries := scEntries(body)
	if len(entries) != 1 || entries[0].ID != "SC-001" {
		t.Fatalf("占位符不应算声明，实际 %v", entries)
	}
	if ids := declaredSCs(body); len(ids) != 1 || ids[0] != "SC-001" {
		t.Fatalf("declaredSCs 应与 scEntries 一致，实际 %v", ids)
	}
}
