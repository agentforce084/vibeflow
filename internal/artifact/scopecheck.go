package artifact

import (
	"fmt"
	"strings"
)

// checkScopeCoverage 实现 R25：实际改动必须落在 frontmatter 的 scope 内。
//
// 与 R3 的分工：R3 管"步骤声明要改什么"，R25 管"实际改了什么"。
// 与 R24 的分工：R24 管路径的性质（依赖/迁移/CI），R25 只看在不在范围内。
//
// 两种情形跳过，避免流程自锁：
//   - 取不到 base：无法比对（R15 会单独阻断）；
//   - 改动在 .vibeflow/ 下：变更记录与 living spec 必须永远可写。
//
// **空 scope 不算跳过**：`new` 生成的默认就是空 scope，若把它当"跳过"，
// 用户只要不填「允许改哪」，R25 就永远不会执行——越界检查静默失效。
// 收口时它输出为跳过级：既不说通过，也不假装拦过。
func checkScopeCoverage(changeDir, root string, scope []string) []Finding {
	if len(scope) == 0 {
		return []Finding{skipFinding(
			"没有声明授权范围（scope 为空）：R25 越界检查无法执行，收口不算通过。" +
				"在 frontmatter 与正文「允许改哪」里列出允许修改的路径。")}
	}
	base := readBase(changeDir)
	if base == "" {
		return nil
	}
	changed, err := changedSince(root, base)
	if err != nil {
		// 不能静默跳过：R25 是硬拦级，没查却不说等于假绿。
		return []Finding{skipFinding("无法比对改动（" + err.Error() + "）：R25 越界检查已跳过，收口不算通过。")}
	}

	var out []Finding
	for _, p := range changed {
		if strings.HasPrefix(p, ".vibeflow/") {
			continue
		}
		if matchAnyPath(scope, p) {
			continue
		}
		out = append(out, Finding{Rule: "R25", Level: "block",
			Message: fmt.Sprintf("%s 不在授权范围内。把它加入 spec 的 scope 并重新批准，或撤销这次改动。"+
				"若该路径属于另一条在途变更，先收口那条，或把它加入本条 scope。", p)})
	}
	return out
}
