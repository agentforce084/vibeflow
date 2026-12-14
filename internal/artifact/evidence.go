package artifact

import (
	"fmt"
	"regexp"
	"strings"
)

// 泛词证据：只有结论、不含任何输出特征。
var genericEvidence = regexp.MustCompile(`^(已测试|已验|已验证|测试通过|全部通过|通过|没问题|ok|okay|yes|done|verified|无|同上|见上)[。.!！,，]*$`)

// 占位符证据：明显是模板没填。
var placeholderEvidence = regexp.MustCompile(`(ev:[0-9a-zA-Z]+|<[^>]*>|TODO|待填|xxx+)`)

// 输出特征：出现这些就认为像执行输出，不再提示。
var outputSignal = regexp.MustCompile("(`|\\bok\\b|PASS|FAIL|exit=|\\$\\s|\\d+ms|\\d+\\.\\d+s|\\d{3})")

// checkEvidenceShape 实现 R26：对"看起来不是执行输出"的证据给出提示。
//
// 它只做形态判断，不判断真伪：
//   - 能抓：空、只有泛词、模板占位符；
//   - 抓不到：写得像样但没真跑的证据——那只能靠评审。
//
// 因此是提示级，不阻断。
func checkEvidenceShape(body string) []Finding {
	var out []Finding
	for _, ac := range splitACs(body) {
		raw, ok := evidenceOf(ac.body)
		if !ok {
			// 没有「证据」行：不归本条管（R7 管归宿，模板已要求写证据）
			continue
		}
		v := strings.TrimSpace(strings.Trim(raw, "`"))
		switch {
		case v == "":
			out = append(out, hint(ac.title, "证据是空的"))
		case placeholderEvidence.MatchString(v):
			out = append(out, hint(ac.title, "证据里还是占位符"))
		case genericEvidence.MatchString(v):
			out = append(out, hint(ac.title, fmt.Sprintf("证据只有结论 %q", v)))
		case !outputSignal.MatchString(v) && len([]rune(v)) < 12:
			out = append(out, hint(ac.title, "证据太短，看不出跑了什么"))
		}
	}
	return out
}

func hint(title, why string) Finding {
	return Finding{Rule: "R26", Level: "hint",
		Message: title + "：" + why + "。贴命令输出的关键行（如 `ok  包  0.3s`、" +
			"`exit=1`）；写不出输出，说明这条还没跑。"}
}

// evidenceOf 取 AC 块里「证据」的内容（含缩进续行）；没有该行时 ok=false。
//
// 多行是最自然的写法：只读首行会把 9 条多行证据判成"空"（实测误报）。
func evidenceOf(block string) (string, bool) {
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "- **证据**：") {
			continue
		}
		parts := []string{strings.TrimSpace(strings.TrimPrefix(t, "- **证据**："))}
		for _, next := range lines[i+1:] {
			t := strings.TrimSpace(next)
			if t == "" {
				break
			}
			if !(strings.HasPrefix(next, "  ") || strings.HasPrefix(next, "\t")) {
				break
			}
			// 围栏标记行本身不是证据内容
			if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				continue
			}
			parts = append(parts, t)
		}
		return strings.TrimSpace(strings.Join(parts, " ")), true
	}
	return "", false
}
