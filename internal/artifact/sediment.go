package artifact

import (
	"regexp"
	"strings"
)

var (
	sedimentHeading = regexp.MustCompile(`(?m)^##\s*沉淀\s*$`)
	deltaHeading    = regexp.MustCompile(`(?m)^##\s*(ADDED|MODIFIED|REMOVED)\b`)
	sedimentField   = regexp.MustCompile(`(?m)^-\s+\*\*(行为变化|规格更新|教训)\*\*：\s*(.*)$`)
)

// checkSediment 实现 R21：收口时必须留下"系统变成了什么样"的记录。
//
// 三种形态等价：轻档 task.md 的「沉淀」节、中档 acceptance.md 的「沉淀」节、
// 重档独立文件 delta.md。任一存在且非空即通过。
func checkSediment(body string, hasDelta bool) []Finding {
	if hasDelta && deltaHeading.MatchString(body) {
		return nil
	}
	loc := sedimentHeading.FindStringIndex(body)
	if loc == nil {
		return []Finding{{Rule: "R21", Level: "block",
			Message: "没有「沉淀」节，也没有 delta.md。收口前必须写清：系统从什么样变成了什么样。"}}
	}
	section := sectionAfter(body, loc[1])
	filled := 0
	for _, m := range sedimentField.FindAllStringSubmatch(section, -1) {
		v := strings.TrimSpace(m[2])
		if v != "" && !strings.HasPrefix(v, "<") {
			filled++
		}
	}
	if filled == 0 {
		return []Finding{{Rule: "R21", Level: "block",
			Message: "「沉淀」节是空的。至少写「行为变化」「规格更新」「教训」中的一项；没有就写「无」并说明理由。"}}
	}
	return nil
}

// sectionAfter 取 pos 之后到下一个二级标题前的文本。
func sectionAfter(body string, pos int) string {
	rest := body[pos:]
	if i := strings.Index(rest, "\n## "); i >= 0 {
		return rest[:i]
	}
	return rest
}
