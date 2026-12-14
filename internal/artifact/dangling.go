package artifact

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	frHeading   = regexp.MustCompile(`(?m)^###\s+(FR-[0-9]{3})`)
	stepHeading = regexp.MustCompile(`(?m)^- \[[ xX]\]\s+(STEP-[0-9]{3})`)
	// 引用位置的编号：CHG 有新旧两种形态，其余前缀仍是三位数字（见 artifact.go 的说明）。
	bracketAny = regexp.MustCompile(`\[\s*((?:C|FR|AC|SC|STEP|REG)-[0-9]{3}|` + chgIDPattern + `)\s*\]`)
)

// checkDangling 实现 R4：引用了不存在的编号。
//
// 定义来源：`### FR-xxx` / `### AC-xxx` / `- [ ] STEP-xxx` / SC（列表项或标题），
// 加上本变更自己的 CHG 号。SC 必须算进来：R18 要求 AC 覆盖 SC，
// 一旦 AC 开始引用 SC，不算定义就会把每一条正确的覆盖关系都报成悬空引用。
// 引用来源：`covers:[...]`、方括号引用、AC 标题里「覆盖 FR-xxx / SC-xxx」。
func checkDangling(body string, selfID string) []Finding {
	// 证据与归宿是记录，不是承诺：里面的方括号是叙述，不当作引用。
	body = stripRecordLines(body)
	defined := map[string]bool{}
	for _, m := range frHeading.FindAllStringSubmatch(body, -1) {
		defined[m[1]] = true
	}
	for _, m := range acHeading2.FindAllStringSubmatch(body, -1) {
		if id := acID.FindString(m[1]); id != "" {
			defined[id] = true
		}
	}
	for _, m := range stepHeading.FindAllStringSubmatch(body, -1) {
		defined[m[1]] = true
	}
	for _, id := range declaredSCs(body) {
		defined[id] = true
	}
	if selfID != "" {
		defined[selfID] = true
	}

	referenced := map[string]bool{}
	for _, m := range bracketAny.FindAllStringSubmatch(body, -1) {
		referenced[m[1]] = true
	}
	for _, m := range acHeading2.FindAllStringSubmatch(body, -1) {
		for _, fr := range frID.FindAllString(m[1], -1) {
			referenced[fr] = true
		}
		for _, sc := range scID.FindAllString(m[1], -1) {
			referenced[sc] = true
		}
	}
	for _, m := range coversTag.FindAllStringSubmatch(body, -1) {
		for _, id := range acID.FindAllString(m[1], -1) {
			referenced[id] = true
		}
	}

	var dangling []string
	for id := range referenced {
		if !defined[id] {
			dangling = append(dangling, id)
		}
	}
	sort.Strings(dangling)

	out := make([]Finding, 0, len(dangling))
	for _, id := range dangling {
		out = append(out, Finding{
			Rule: "R4", Level: "block",
			Message: fmt.Sprintf("引用了 %s，但这条变更里没有定义它。检查是否笔误；若已删除，写墓碑（%s（已移除 → 继任者））。", id, id),
		})
	}
	return out
}

var recordPrefix = []string{"- **证据**：", "- **归宿**：", "- **自检**："}

func stripRecordLines(body string) string {
	lines := strings.Split(body, "\n")
	out := lines[:0]
	for _, line := range lines {
		skip := false
		for _, p := range recordPrefix {
			if strings.HasPrefix(strings.TrimSpace(line), p) {
				skip = true
				break
			}
		}
		if !skip {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
