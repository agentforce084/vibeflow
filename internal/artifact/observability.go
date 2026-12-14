package artifact

import (
	"regexp"
	"strings"
)

// observableSignal 是"判据里有可能被验的东西"的词面信号。
//
// 这份清单刻意**窄**。R8 只抓一种病：通篇只有形容词的判据
// （「系统运行稳定。」「体验流畅。」），读者拿不到任何可核对的东西。
//
// 它不判断判据写得好不好——那要理解语义，是评审的活。
// 窄的代价是漏报（「系统应及时响应」能混过去）；宽的代价是误报。
// 误报比漏报贵：一旦检查结果里出现"这条其实是好的"，
// 人就会开始整张忽略它，那时真正的硬拦也会被跳过一次。
var observableSignal = regexp.MustCompile(`[0-9]|` +
	`低于|高于|小于|大于|等于|不超过|至少|至多|不少于|` +
	`为空|不为空|包含|不含|返回|输出|报错|抛出|退出码|状态码|响应|` +
	`写入|生成|显示|记录|日志|出现|可见|` +
	`当|如果|若|一旦|WHEN|IF|SHALL|MUST|SHOULD`)

// checkObservability 实现 R8：`AC` 的判据不可观察。
//
// 两种情况算"不可观察"，都只提示、不阻断：
//   - 没有「判据」行（AC 只有标题和归宿）；
//   - 判据里既无条件、也无结果、也无任何可比较的量。
//
// 为什么只提示：写作阶段本来就允许判据粗糙。硬拦会把人逼向另一个方向——
// 往判据里塞一个数字了事，而不是想清楚"在什么情况下看到什么才算做到"。
func checkObservability(body string) []Finding {
	var out []Finding
	for _, ac := range splitACs(body) {
		raw := strings.TrimSpace(ac.criteriaText())
		if raw == "" {
			out = append(out, findingR8(ac.title, "没有「判据」行。写成「- **判据**：当 <条件> 时，应 <可观察的结果>。」"))
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(raw, "- **判据**："))
		// 还没填的模板行不是判据：`当 <条件> 时，系统应 <可观察的结果>。`
		// 在占位符上报警会把"新建变更"变成一片提示，等于训练用户忽略输出。
		if value == "" || isPlaceholder(value) || hasAnglePlaceholder(value) {
			continue
		}
		if !observableSignal.MatchString(value) {
			out = append(out, findingR8(ac.title,
				"判据里没有可观察的东西（无条件、无结果、无数值）："+trimEndPunct(value)+
					"。写成「当 <条件> 时，应 <可观察的结果>。」"))
		}
	}
	return out
}

// hasAnglePlaceholder 报告文本里是否还留着模板占位符（`<条件>` 这类）。
func hasAnglePlaceholder(s string) bool {
	return strings.Contains(s, "<") && strings.Contains(s, ">")
}

// trimEndPunct 去掉句末标点，避免拼进消息后出现「稳定。。」。
func trimEndPunct(s string) string {
	return strings.TrimRight(s, "。．.!！?？；;")
}

func findingR8(title, why string) Finding {
	return Finding{Rule: "R8", Level: "hint", Message: title + "：" + why}
}
