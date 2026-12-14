package artifact

import (
	"regexp"
	"strings"
)

// scEntry 是一条真正声明了的成功标准：编号 + 内容。
type scEntry struct {
	ID    string
	Value string
}

// scEntries 返回正文里"真正声明了"的 SC，带上它的内容。
//
// 这是 SC 的唯一判定口径：R4（悬空引用）、R5（重复定义）、R10（可度量）、
// R18（被 AC 覆盖）全都走这里。同一件事不许有第二份口径。
//
// 两种写法都认：`- **SC-001**：内容`（模板用法）与 `### SC-001 内容`。
// 占位符（`<含数字或阈值的结果>`）不算声明——它是"待填写"的提示。
func scEntries(body string) []scEntry {
	var out []scEntry
	for _, m := range scBullet.FindAllStringSubmatch(body, -1) {
		value := strings.TrimSpace(m[2])
		if isPlaceholder(value) {
			continue
		}
		out = append(out, scEntry{ID: m[1], Value: value})
	}
	for _, m := range scHeading.FindAllStringSubmatch(body, -1) {
		out = append(out, scEntry{ID: m[1], Value: strings.TrimSpace(m[2])})
	}
	return out
}

// measurableSignal 是"这条成功标准可以被判定"的词面信号。
//
// 只认能落到刻度上的东西：数字、比较符、百分比、时间与容量单位。
// 「体验要好」「运行稳定」这类一个都没有，就判定为不可度量。
//
// 与 R8 一样，口径刻意窄：真实世界里「登录成功率不低于原有水平」也算可度量
// （原文给了参照系），但它不在词表里，会被漏掉。漏报可接受，误报不可——误报会
// 让人开始整张忽略提示。
var measurableSignal = regexp.MustCompile(`[0-9]|[≤≥<>]|%|` +
	`低于|高于|小于|大于|不超过|至少|至多|不少于|不低于|不高于|` +
	`毫秒|ms|秒|分钟|小时|天|周|月|倍|` +
	`KB|MB|GB|TB|B/s|QPS|TPS|RPS`)

// checkMeasure 实现 R10：`SC` 缺少可度量单位。
//
// 为什么只提示：SC 的可度量性有合法例外——「与上一版持平」这类必须有参照系的写法，
// 机械层判不了。提示的作用是提醒作者复核，不是替他做决定。
func checkMeasure(body string) []Finding {
	var out []Finding
	for _, sc := range scEntries(body) {
		if measurableSignal.MatchString(sc.Value) {
			continue
		}
		out = append(out, Finding{Rule: "R10", Level: "hint",
			Message: sc.ID + "：「" + trimEndPunct(sc.Value) + "」里没有可度量的东西（没有数字、没有阈值、没有单位）。" +
				"成功标准要能被判定达成没达成，例如「响应时间 ≤ 200ms」「成功率 ≥ 99%」。"})
	}
	return out
}
