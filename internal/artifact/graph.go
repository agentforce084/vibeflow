package artifact

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Graph 是一条变更的引用图：需求、成功标准、判据、步骤之间的覆盖关系。
type Graph struct {
	FRs   []string            // 出现过的 FR 编号
	SCs   []string            // 出现过的 SC 编号（成功标准）
	ACs   []string            // 出现过的 AC 编号
	AC2FR map[string][]string // AC -> 它覆盖的 FR（可能多个，通常一个）
	FR2AC map[string][]string // FR -> 覆盖它的 AC
	SC2AC map[string][]string // SC -> 覆盖它的 AC
	AC2ST map[string][]string // AC -> 认领它的 STEP
	Steps []string            // 出现过的 STEP 编号
	// ListACs 是以 `- **AC-001**：` 列表项书写、未被引用图识别的编号。
	// 收口时按 R7 阻断：不能让"看不见的判据"静默通过。
	ListACs  []string
	hasTasks bool // 是否存在 tasks.md 内容
}

var (
	frID       = regexp.MustCompile(`FR-[0-9]{3}`)
	scID       = regexp.MustCompile(`SC-[0-9]{3}`)
	acID       = regexp.MustCompile(`AC-[0-9]{3}`)
	acHeading2 = regexp.MustCompile(`(?m)^###\s+(AC-[0-9]{3}[^\n]*)$`)
	// SC 在模板里写成列表项（`- **SC-001**：`），也接受标题写法。
	// 两种都认，是因为文档 §4.1 把 SC 与 FR/AC 并列，用户没理由知道它俩写法不同。
	scBullet   = regexp.MustCompile(`(?m)^- \*\*(SC-[0-9]{3})\*\*：[ \t]*(.*)$`)
	scHeading  = regexp.MustCompile(`(?m)^###\s+(SC-[0-9]{3})([^\n]*)$`)
	listACLine = regexp.MustCompile(`(?m)^- \*\*(AC-[0-9]{3})\*\*`)
	stepLine   = regexp.MustCompile(`^- \[[ x]\] (STEP-[0-9]{3})(.*)$`)
	coversTag  = regexp.MustCompile(`covers:\s*\[([^\]]*)\]`)
	// 只用 [ \t]* 不用 \s*：\s* 会吃掉换行，让空归宿行把下一行标题当成值。
	dispoLine = regexp.MustCompile(`(?m)^- \*\*归宿\*\*：[ \t]*(.*)$`)
)

// Build 从合并后的正文与"是否含 tasks 内容"建图。
func Build(body string, hasTasks bool) Graph {
	g := Graph{
		AC2FR:    map[string][]string{},
		FR2AC:    map[string][]string{},
		SC2AC:    map[string][]string{},
		AC2ST:    map[string][]string{},
		hasTasks: hasTasks,
	}
	seenFR, seenAC, seenST := map[string]bool{}, map[string]bool{}, map[string]bool{}

	// 只把 `### FR-xxx` 标题算作"定义了一条需求"。
	// 正文里提到 FR-002（比如引用或举例）不算——否则一句叙述就会生成一条幽灵需求，
	// R1 会要求它为每条幽灵需求配一条 AC。
	for _, m := range frHeading.FindAllStringSubmatch(body, -1) {
		if !seenFR[m[1]] {
			seenFR[m[1]] = true
			g.FRs = append(g.FRs, m[1])
		}
	}

	// SC 同理：只算真正写了内容的。模板里的 `<含数字或阈值的结果>`
	// 是占位符，不是"声明了一条成功标准"。
	seenSC := map[string]bool{}
	for _, id := range declaredSCs(body) {
		if seenSC[id] {
			continue
		}
		seenSC[id] = true
		g.SCs = append(g.SCs, id)
	}

	// AC → FR：优先看 AC 标题，退回看该 AC 块的正文。
	for _, m := range acHeading2.FindAllStringSubmatchIndex(body, -1) {
		hdr := body[m[2]:m[3]]
		ac := acID.FindString(hdr)
		if ac == "" {
			continue
		}
		if !seenAC[ac] {
			seenAC[ac] = true
			g.ACs = append(g.ACs, ac)
		}
		targets := frID.FindAllString(hdr, -1)
		if len(targets) == 0 {
			targets = frID.FindAllString(blockAt(body, m[0]), -1)
		}
		for _, fr := range targets {
			g.AC2FR[ac] = appendUnique(g.AC2FR[ac], fr)
			g.FR2AC[fr] = appendUnique(g.FR2AC[fr], ac)
		}
		// SC 覆盖与 FR 同一套判定：先看标题，再退到该 AC 的正文。
		scTargets := scID.FindAllString(hdr, -1)
		if len(scTargets) == 0 {
			scTargets = scID.FindAllString(blockAt(body, m[0]), -1)
		}
		for _, sc := range scTargets {
			g.SC2AC[sc] = appendUnique(g.SC2AC[sc], ac)
		}
	}

	// 列表式判据：引用图看不见，但收口时要报出来（R7）。
	// 只认行首的 `- **AC-001**`；正文里的加粗引用不算。
	seenList := map[string]bool{}
	for _, m := range listACLine.FindAllStringSubmatch(body, -1) {
		ac := m[1]
		if seenAC[ac] || seenList[ac] {
			continue
		}
		seenList[ac] = true
		g.ListACs = append(g.ListACs, ac)
	}

	// STEP → AC：读 `covers:[...]`。
	for _, line := range strings.Split(body, "\n") {
		m := stepLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		step := m[1]
		if !seenST[step] {
			seenST[step] = true
			g.Steps = append(g.Steps, step)
		}
		if c := coversTag.FindStringSubmatch(m[2]); c != nil {
			for _, fr := range acID.FindAllString(c[1], -1) {
				g.AC2ST[fr] = appendUnique(g.AC2ST[fr], step)
			}
		}
	}

	sort.Strings(g.FRs)
	sort.Strings(g.SCs)
	sort.Strings(g.ACs)
	sort.Strings(g.ListACs)
	sort.Strings(g.Steps)
	return g
}

// declaredSCs 返回正文里"真正声明了"的 SC 编号。
//
// 判定统一走 scEntries（见 measure.go）：R4（悬空引用）、R5（重复定义）、
// R10（可度量）、R18（覆盖）共用同一份口径。
// 同一件事不许有多份口径，否则哪天改了一处，另一处就开始说谎。
func declaredSCs(body string) []string {
	entries := scEntries(body)
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.ID)
	}
	return out
}

// blockAt 取 pos 处标题之后的文本，直到下一个二级或三级标题。
func blockAt(body string, pos int) string {
	rest := body[pos:]
	nl := strings.Index(rest, "\n")
	if nl < 0 {
		return rest
	}
	rest = rest[nl+1:]
	cut := len(rest)
	for _, marker := range []string{"\n### ", "\n## "} {
		if i := strings.Index(rest, marker); i >= 0 && i < cut {
			cut = i
		}
	}
	return rest[:cut]
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// CheckGraph 跑 R1 / R2 / R7 / R18。
//
// R1：每条 FR 至少被一条 AC 覆盖。
// R18：每条 SC 至少被一条 AC 覆盖——与 R1 是同一段检查，只是看的前缀不同。
// 两条规则号分开保留（对外语义不变），实现共用一处，避免"改了一条忘了另一条"。
// R2：每条 AC 至少被一个 STEP 认领（无 tasks 内容时不适用）。
// R7：每条 AC 的归宿非空且合法（仅在要求收口时检查）。
func CheckGraph(g Graph, requireDisposition bool, disposals map[string]string) []Finding {
	var out []Finding

	for _, fr := range g.FRs {
		if len(g.FR2AC[fr]) == 0 {
			out = append(out, Finding{
				Rule: "R1", Level: "block",
				Message: fmt.Sprintf("%s 没有任何 AC 覆盖。在 acceptance.md 里写一条「### AC-00x · 覆盖 %s」，或删掉这条需求。", fr, fr),
			})
		}
	}

	for _, sc := range g.SCs {
		if len(g.SC2AC[sc]) == 0 {
			out = append(out, Finding{
				Rule: "R18", Level: "block",
				Message: fmt.Sprintf("%s 没有任何 AC 覆盖。在 acceptance.md 里写一条「### AC-00x · 覆盖 %s」，或删掉这条成功标准。", sc, sc),
			})
		}
	}

	if g.hasTasks {
		for _, ac := range g.ACs {
			if len(g.AC2ST[ac]) == 0 {
				out = append(out, Finding{
					Rule: "R2", Level: "block",
					Message: fmt.Sprintf("%s 没有被任何 STEP 认领。在 tasks.md 的步骤行加 covers:[%s]，或删掉这条判据。", ac, ac),
				})
			}
		}
	}

	if requireDisposition {
		for _, ac := range g.ListACs {
			out = append(out, Finding{
				Rule: "R7", Level: "block",
				Message: fmt.Sprintf("%s 写成了列表项（`- **%s**：`），引用图看不到它，归宿不会被检查。改成 `### %s` 小节。", ac, ac, ac),
			})
		}
		valid := map[string]bool{"verified": true, "failed": true, "waived": true, "not-run": true}
		for _, ac := range g.ACs {
			v := dispositionValue(disposals[ac])
			switch {
			case v == "":
				out = append(out, Finding{
					Rule: "R7", Level: "block",
					Message: fmt.Sprintf("%s 的归宿为空。收口前必须填 verified / failed / waived / not-run；留空等于把它偷偷丢掉。", ac),
				})
			case !valid[v]:
				out = append(out, Finding{
					Rule: "R16", Level: "block",
					Message: fmt.Sprintf("%s 的归宿是 %q，不在四值内。验了不通过写 failed，没验写 not-run。", ac, v),
				})
			}
		}
	}
	return out
}

// dispositionValue 从归宿行内容里取出值词。
//
// 允许行内尾注：`waived`（理由：…） / not-run（理由：…）。
// 此前整串参与校验，照 R27 提示补理由反而被判 R16 非法值——两个规则互相打架。
func dispositionValue(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "`")
	if i := strings.IndexAny(s, "` \t（("); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// Dispositions 从正文提取每条 AC 的归宿值。
func Dispositions(body string) map[string]string {
	out := map[string]string{}
	idx := acHeading2.FindAllStringSubmatchIndex(body, -1)
	for i, m := range idx {
		ac := acID.FindString(body[m[2]:m[3]])
		if ac == "" {
			continue
		}
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		block := body[m[0]:end]
		if d := dispoLine.FindStringSubmatch(block); d != nil {
			out[ac] = strings.TrimSpace(d[1])
		}
	}
	return out
}
