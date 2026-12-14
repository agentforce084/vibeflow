package artifact

import (
	"fmt"
	"strings"
)

// 豁免类归宿：必须写清理由，否则等于悄悄放弃承诺。
var exemptDispositions = map[string]bool{"not-run": true, "waived": true}

// checkACCompleteness 实现 R27：判据齐不齐、豁免有没有理由。
//
// 这是纯形态检查，不判断内容好坏：
//   - 缺「自检」行 → 提示（写不写得出自检，是"有没有验过"的最低门槛）；
//   - 归宿是 not-run/waived，行内没有理由、证据也为空 → 提示。
//
// 因此是提示级：自检可以写在别处，硬拦会误杀。
func checkACCompleteness(body string) []Finding {
	var out []Finding
	for _, ac := range splitACs(body) {
		if !hasSelfCheck(ac.body) {
			out = append(out, Finding{Rule: "R27", Level: "hint",
				Message: ac.title + "：没有「自检」行。写清把什么改错、期望看到什么失败；" +
					"写不出来，通常说明这条判据还没法验。"})
		}
		v, rest, evidence := dispositionAndRest(ac.body)
		if !exemptDispositions[v] {
			continue
		}
		if strings.TrimSpace(rest) == "" && strings.TrimSpace(evidence) == "" {
			out = append(out, Finding{Rule: "R27", Level: "hint",
				Message: fmt.Sprintf("%s：归宿是 %s，但没有写原因。在归宿行里加「（理由：…）」，或把原因写进证据。", ac.title, v)})
		}
	}
	return out
}

// hasSelfCheck 判断 AC 块里有没有自检行。容忍行内追加说明（`（探针）` 之类）。
func hasSelfCheck(block string) bool {
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "- **自检**") {
			return true
		}
	}
	return false
}

// dispositionAndRest 取归宿值、值之后的剩余文字、以及证据内容。
func dispositionAndRest(block string) (value, rest, evidence string) {
	lines := strings.Split(block, "\n")
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "- **归宿**：") {
			continue
		}
		raw := strings.TrimSpace(strings.TrimPrefix(t, "- **归宿**："))
		// 值可能带反引号：`verified`（理由：…）
		trimmed := strings.TrimLeft(raw, "`")
		end := strings.IndexAny(trimmed, "` \t（(")
		if end < 0 {
			value, rest = trimmed, ""
		} else {
			value = trimmed[:end]
			rest = strings.TrimLeft(trimmed[end:], "`")
		}
		break
	}
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "- **证据**：") {
			evidence = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- **证据**："))
			break
		}
	}
	return value, rest, evidence
}
