package artifact

import (
	"fmt"
	"regexp"
	"sort"
)

// 墓碑：行首就是编号，紧跟「（已作废 / 已移除 / 已删除」。
//
// 行首锚定很重要：正文里说"写墓碑（FR-009（已移除 → …））"这种叙述不算墓碑，
// 只有真的以编号开头的墓碑行才算。
// CHG 有新旧两种形态，其余前缀仍是三位数字（见 artifact.go 的说明）。
var tombstoneLine = regexp.MustCompile(`(?m)^(?:#{2,4}\s+)?-?\s*\*{0,2}((?:C|FR|AC|SC|STEP|REG)-[0-9]{3}|` +
	chgIDPattern + `)\*{0,2}（已(?:作废|移除|删除)`)

// definitions 统计"活定义"的次数，并返回墓碑编号集合。
//
// 注意：墓碑要按**行**排除，不能按编号排除。同一编号可能既有墓碑又有现行定义
// （比如合并后旧号作废、新定义沿用），按编号排除会把活定义一起吞掉。
func definitions(body string) (map[string]int, map[string]bool) {
	tombCount := map[string]int{}
	tomb := map[string]bool{}
	for _, m := range tombstoneLine.FindAllStringSubmatch(body, -1) {
		tomb[m[1]] = true
		tombCount[m[1]]++
	}

	raw := map[string]int{}
	for _, m := range frHeading.FindAllStringSubmatch(body, -1) {
		raw[m[1]]++
	}
	for _, m := range acHeading2.FindAllStringSubmatch(body, -1) {
		if id := acID.FindString(m[1]); id != "" {
			raw[id]++
		}
	}
	for _, m := range stepHeading.FindAllStringSubmatch(body, -1) {
		raw[m[1]]++
	}
	// SC 与 R4 用同一个"什么算声明"的判定（declaredSCs），
	// 否则会出现"R4 认它是定义、R5 不认它是重复"这种两套口径。
	for _, id := range declaredSCs(body) {
		raw[id]++
	}

	counts := map[string]int{}
	for id, n := range raw {
		if live := n - tombCount[id]; live > 0 {
			counts[id] = live
		}
	}
	return counts, tomb
}

// checkIDHygiene 实现 R5（同一编号定义两次）与 R6（引用了已作废的编号）。
//
// R4 管"引用了从没存在过的编号"；R6 管"引用了曾经存在、但已经作废的编号"。
// 两者合起来才让 I3「引用只增不改」有意义。
func checkIDHygiene(body, selfID string) []Finding {
	counts, tomb := definitions(body)
	var out []Finding

	var dups []string
	for id, n := range counts {
		if n > 1 {
			dups = append(dups, id)
		}
	}
	sort.Strings(dups)
	for _, id := range dups {
		out = append(out, Finding{Rule: "R5", Level: "block",
			Message: fmt.Sprintf("%s 定义了 %d 次。编号必须唯一——重复会让历史证据指向错误的承诺。给新的一条换号。", id, counts[id])})
	}

	if len(tomb) == 0 {
		return out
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
	if selfID != "" {
		delete(referenced, selfID)
	}

	var dead []string
	for id := range referenced {
		if tomb[id] {
			dead = append(dead, id)
		}
	}
	sort.Strings(dead)
	for _, id := range dead {
		out = append(out, Finding{Rule: "R6", Level: "block",
			Message: fmt.Sprintf("%s 已作废，但仍被当作有效编号引用。改成指向继任者的编号，或在引用处注明它已作废。", id)})
	}
	return out
}
