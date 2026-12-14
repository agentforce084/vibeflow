package artifact

import "strings"

// stripFences 去掉围栏代码块（``` 或 ~~~）内的内容，保留行数占位。
//
// 为什么需要：验收里经常内嵌一个"最小工件样例"（heredoc 写一个 spec.md），
// 那些示例里的 `- **归宿**：`、`## 沉淀`、`### FR-001` 会被结构解析当成真结构，
// 导致 R7/R16/R1/R23 误判。代码块是示例，不是结构。
//
// 注意：R19（命令维度对齐）要看代码块，所以它拿的是未剥离的正文。
func stripFences(body string) string {
	lines := strings.Split(body, "\n")
	out := make([]string, 0, len(lines))
	fence := ""
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case fence == "" && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")):
			fence = trimmed[:3]
			out = append(out, "")
		case fence != "" && strings.HasPrefix(trimmed, fence):
			fence = ""
			out = append(out, "")
		case fence != "":
			out = append(out, "")
		default:
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// stripComments 去掉 HTML 注释。
//
// 模板里的说明写在 <!-- --> 里，若不剥离，`- **归宿**：<!-- 填 … -->`
// 会被读成归宿值 "<!-- 填 … -->"，新生成的变更一落地就报 R16。
func stripComments(body string) string {
	for {
		start := strings.Index(body, "<!--")
		if start < 0 {
			return body
		}
		end := strings.Index(body[start:], "-->")
		if end < 0 {
			return body[:start]
		}
		body = body[:start] + body[start+end+3:]
	}
}
