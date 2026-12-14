package artifact

import (
	"fmt"
	"strings"
)

// Phase 描述本次检查所处的阶段，用于输出可辨识的说明。
type Phase struct {
	Close       bool
	Skipped     []string // 被跳过的规则及原因
	HasAccpt    bool
	HasContract bool
}

// Summary 生成一行人类可读的阶段说明。
func (p Phase) Summary() string {
	name := "写作检查"
	if p.Close {
		name = "收口检查"
	}
	var parts []string
	parts = append(parts, name)
	if !p.HasAccpt {
		parts = append(parts, "未发现 acceptance.md")
	}
	if !p.HasContract {
		parts = append(parts, "尚未批准")
	}
	for _, s := range p.Skipped {
		parts = append(parts, s)
	}
	return "[" + strings.Join(parts, " · ") + "]"
}

// Describe 把发现分为阻断 / 提示 / 跳过三类，返回可直接打印的行。
func Describe(findings []Finding, p Phase) []string {
	lines := []string{p.Summary()}
	var blocks, hints, skips []Finding
	for _, f := range findings {
		switch f.Level {
		case "hint":
			hints = append(hints, f)
		case "skip":
			skips = append(skips, f)
		default:
			blocks = append(blocks, f)
		}
	}
	// 始终说明边界：机械检查通过 ≠ 验收被证明。
	lines = append(lines, "  检查范围：结构 / 授权范围 / 摘要 / 沉淀链（机械可判定）")
	lines = append(lines, "  未验证：证据是否真实、每条 AC 是否真的执行过——这需要独立评审")
	if len(blocks) > 0 {
		lines = append(lines, fmt.Sprintf("  阻断级 %d 条：", len(blocks)))
		for _, f := range blocks {
			lines = append(lines, "    - "+f.String())
		}
	}
	if len(hints) > 0 {
		lines = append(lines, fmt.Sprintf("  提示级 %d 条（不阻断，可以不改）：", len(hints)))
		for _, f := range hints {
			lines = append(lines, "    - "+f.String())
		}
	}
	if len(skips) > 0 {
		// 单独成一类：这些规则根本没跑。与"提示"混排会让人以为已经看过了。
		lines = append(lines, fmt.Sprintf("  跳过级 %d 条（规则未执行，不算通过）：", len(skips)))
		for _, f := range skips {
			lines = append(lines, "    - "+f.String())
		}
	}
	if len(findings) == 0 {
		lines = append(lines, "  无发现。")
		if !p.HasContract {
			lines = append(lines, "  注意：还没有 contract.json，说明尚未批准。实施前先运行 `vibeflow approve <目录> --as <人>`。")
		}
	}
	return lines
}
