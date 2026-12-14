package contract

import (
	"regexp"
	"strings"
)

// commitmentProjection 从承诺文件里机械提取"真正构成约定"的那部分。
//
// 旧做法是"全文哈希减记录行"——每出现一种新写法（续行、新字段、勾选）就要
// 加一次补丁，CHG-031/038/057/058 四次修改都栽在这上面。这里改成正向定义：
// 只取结构化字段，记录根本不进入投影。
//
// 非验收类承诺文件（spec.md / task.md / tasks.md 等）：原文去掉沉淀节，
// 并把 tasks.md 的复选框归一化（勾选是执行记录）。
// acceptance.md：只取每条 AC 的判据/反例/验证行、「没验什么」节与 AC 标题。
func commitmentProjection(name, content string) string {
	out := stripSection(content, "## 沉淀")

	if name != "acceptance.md" {
		// 轻档/中档的记录（证据、归宿、自检）可能直接写在 task.md / spec.md 里，
		// 这里按行剥离；验收文件则走下面的白名单，不依赖减法。
		out = stripRecordContinuation(out)
		out = recordLine.ReplaceAllString(out, "")
		if name == "tasks.md" {
			return checkbox.ReplaceAllString(out, "$1- [ ]")
		}
		return out
	}

	var kept []string
	inNoVerify := false
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "## "):
			inNoVerify = t == "## 没验什么" || strings.HasPrefix(t, "## 没验什么")
			if inNoVerify {
				kept = append(kept, t)
			}
			continue
		case inNoVerify:
			kept = append(kept, line)
			continue
		case acHeading.MatchString(line):
			kept = append(kept, t)
			continue
		case isCommitmentLine(t):
			kept = append(kept, t)
		}
	}
	return strings.Join(kept, "\n")
}

var acHeading = regexp.MustCompile(`^###\s+AC-[0-9]{3}`)

// isCommitmentLine 判断这一行是否属于"约定"。
//
// 判据、反例、验证、人工核对是承诺；证据、归宿、自检是记录，不进投影。
func isCommitmentLine(t string) bool {
	for _, prefix := range []string{
		"- **判据**：", "- **反例**：", "- **验证**：", "人工核对：",
	} {
		if strings.HasPrefix(t, prefix) {
			return true
		}
	}
	return false
}
