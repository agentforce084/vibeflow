package artifact

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// Delta 是一次变更的增量：合并到哪个能力、增删改了哪些需求。
type Delta struct {
	Capability string
	Added      []string
	Modified   []string
	Removed    []string
}

var (
	// 兼容小节标题后带后缀的写法：仓库早期模板用的是 `## ADDED Requirements`，
	// 只认 `## ADDED` 会让照模板写的 delta 静默绕过 R22（实测三处复现）。
	deltaSection = regexp.MustCompile(`(?m)^##\s+(ADDED|MODIFIED|REMOVED)(?:\s+[A-Za-z]+)*\s*$`)
	deltaFR      = regexp.MustCompile(`(?m)^###\s+(FR-[0-9]{3})`)
	specFRDef    = regexp.MustCompile(`(?m)^###\s+(FR-[0-9]{3})`)
	// specFRAnyHeading 抓任意级别的 FR 标题，用于区分两种"没有"：
	// 真的没写（该报"合并没做完"）vs 写了但级别不对（该报"改成 ###"）。
	// 实测盲测中，写成 `## FR-002` 的人会被 R22 的"没有"误导去找内容，
	// 其实文件里就有，只是标题级别不符合要求。
	specFRAnyHeading = regexp.MustCompile(`(?m)^(#{1,6})\s+(FR-[0-9]{3})`)
)

// misplacedFR 报告某个编号是否以"非三级标题"的形式出现过。
// 返回实际用过的标题级别（`##`、`#` 等），没出现过返回空。
func misplacedFR(raw, id string) string {
	for _, m := range specFRAnyHeading.FindAllStringSubmatch(raw, -1) {
		if m[2] == id && len(m[1]) != 3 {
			return m[1]
		}
	}
	return ""
}

// ParseDelta 解析 delta.md。
func ParseDelta(content string) (Delta, error) {
	var d Delta
	fm, body, err := Split(content)
	if err == nil {
		d.Capability = fm.Capability
	} else {
		body = content
	}

	locs := deltaSection.FindAllStringSubmatchIndex(body, -1)
	for i, loc := range locs {
		name := body[loc[2]:loc[3]]
		start := loc[1]
		end := len(body)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		for _, m := range deltaFR.FindAllStringSubmatch(body[start:end], -1) {
			switch name {
			case "ADDED":
				d.Added = append(d.Added, m[1])
			case "MODIFIED":
				d.Modified = append(d.Modified, m[1])
			case "REMOVED":
				d.Removed = append(d.Removed, m[1])
			}
		}
	}
	if d.Capability == "" && (len(d.Added)+len(d.Modified)+len(d.Removed) > 0) {
		return d, fmt.Errorf("delta.md 缺少 capability 字段")
	}
	return d, nil
}

// checkSpecSync 实现 R22：delta 说的改动必须真的落到 specs/。
//
// 只核对编号是否到位，不核对内容——内容是判断，交给评审。
func checkSpecSync(changeDir string, delta Delta) []Finding {
	if delta.Capability == "" {
		return nil
	}
	specPath := filepath.Join(changeDir, "..", "..", "specs", delta.Capability, "spec.md")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return []Finding{{Rule: "R22", Level: "block",
			Message: fmt.Sprintf("delta 指向 capability %q，但 %s 不存在。先创建它，或改正 capability。", delta.Capability, specPath)}}
	}
	have := map[string]bool{}
	for _, m := range specFRDef.FindAllStringSubmatch(string(raw), -1) {
		have[m[1]] = true
	}

	var out []Finding
	// 报错要能区分两种"没有"：真的没写，与写了但标题级别不对。
	// 后者是实测踩到的：文件里有 `## FR-002`（内容也对），却被告知"没有"。
	missingMsg := func(id, action string) string {
		if lvl := misplacedFR(string(raw), id); lvl != "" {
			return fmt.Sprintf("delta 说%s了 %s，但 specs/%s/spec.md 里它是 `%s %s`（%d 级标题）。"+
				"能力文档要求三级标题 `### %s`，改成 ### 即可——内容不用动。",
				action, id, delta.Capability, lvl, id, len(lvl), id)
		}
		return fmt.Sprintf("delta 说%s了 %s，但 specs/%s/spec.md 里没有。合并没做完。", action, id, delta.Capability)
	}
	for _, id := range sorted(delta.Added) {
		if !have[id] {
			out = append(out, Finding{Rule: "R22", Level: "block", Message: missingMsg(id, "新增")})
		}
	}
	for _, id := range sorted(delta.Modified) {
		if !have[id] {
			out = append(out, Finding{Rule: "R22", Level: "block", Message: missingMsg(id, "修改")})
		}
	}
	for _, id := range sorted(delta.Removed) {
		if have[id] {
			out = append(out, Finding{Rule: "R22", Level: "block",
				Message: fmt.Sprintf("delta 说移除了 %s，但 specs/%s/spec.md 里还在。", id, delta.Capability)})
		}
	}
	return out
}

// LoadDelta 读取变更目录里的 delta.md；不存在时返回 false。
func LoadDelta(dir string) (Delta, bool, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "delta.md"))
	if os.IsNotExist(err) {
		return Delta{}, false, nil
	}
	if err != nil {
		return Delta{}, false, err
	}
	d, err := ParseDelta(string(raw))
	if err != nil {
		return d, true, err
	}
	return d, true, nil
}

func sorted(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
