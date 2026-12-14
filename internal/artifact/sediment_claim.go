package artifact

import (
	"fmt"
	"regexp"
	"strings"
)

// 只用 [ \t]* 不用 \s*：\s* 会吃掉换行，把下一行当成值（R16 当年也栽在这里）。
var specClaim = regexp.MustCompile(`(?m)^-\s+\*\*规格更新\*\*：[ \t]*(.*)$`)

// checkSedimentClaim 实现 R23：沉淀里「规格更新」的声称必须与 delta.md 的存在与否一致。
//
// 为什么需要它：R22 只在有 delta.md 时生效。如果允许"写一句『规格更新：无』就收口"，
// 那 ⑤ 实际上有一条免检通道——而且是最容易被走的那条。
//
// 这条规则挡不住撒谎（机器判断不了"这次改动到底有没有改变行为"），
// 但能挡住结构性逃避：说了要更新就必须有 delta，说了不更新就不许有 delta。
func checkSedimentClaim(body string, hasDelta bool) []Finding {
	loc := sedimentHeading.FindStringIndex(body)
	if loc == nil {
		return nil // 没有沉淀节交给 R21 报
	}
	section := sectionAfter(body, loc[1])
	m := specClaim.FindStringSubmatch(section)
	if m == nil {
		return []Finding{{Rule: "R23", Level: "block",
			Message: "「沉淀」里没有「规格更新」这一项。要么写 `specs/<capability>/spec.md`，要么写 `无（理由：…）`。"}}
	}
	claim := strings.TrimSpace(m[1])
	if claim == "" || strings.HasPrefix(claim, "<") {
		return []Finding{{Rule: "R23", Level: "block",
			Message: "「规格更新」是空的。写 `specs/<capability>/spec.md` 或 `无（理由：…）`，不要留空。"}}
	}

	saysNone := strings.HasPrefix(claim, "无")
	switch {
	case saysNone && hasDelta:
		return []Finding{{Rule: "R23", Level: "block",
			Message: "沉淀说「规格更新：无」，但目录里有 delta.md。两者矛盾，删掉 delta.md 或改正声称。"}}
	case saysNone && !strings.Contains(claim, "理由"):
		return []Finding{{Rule: "R23", Level: "block",
			Message: "「规格更新：无」必须写明理由。没有理由的『无』和没写是一样的。"}}
	case !saysNone && !hasDelta:
		return []Finding{{Rule: "R23", Level: "block",
			Message: fmt.Sprintf("沉淀声称更新了 `%s`，但目录里没有 delta.md。⑤ 的载体是 delta.md，不能只在散文里声称。", truncate(claim, 40))}}
	case !saysNone && !strings.Contains(claim, "specs/"):
		return []Finding{{Rule: "R23", Level: "block",
			Message: "「规格更新」应指向 `specs/<capability>/spec.md`，便于 R22 核对。"}}
	}
	return nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
