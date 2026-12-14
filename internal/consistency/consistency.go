// Package consistency 比对规范第 8 节的规则表与 schema/rules.json。
//
// 文档是权威，JSON 是派生。两者在条数、编号、级别、档位、时机上必须一致。
package consistency

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Rule 是一条规则的规范化形式。文档与 JSON 都解析成它再比对。
type Rule struct {
	ID      string   // R1..
	Level   string   // block / hint
	Applies []string // light / medium / heavy
	When    []string // authoring / verify
	// ImplementedState 是把文档「实现」列（✅ / 部分 / 未实现）与
	// rules.json 的 implemented 归一后的状态：两者只有归一成同一套取值才可比。
	ImplementedState string
}

// 实现状态的规范取值。
const (
	ImplDone    = "done"
	ImplPartial = "partial"
	ImplTodo    = "todo"
)

// implementationState 把文档「实现」列的原文归一成状态。
func implementationState(cell string) string {
	switch {
	case strings.Contains(cell, "✅"):
		return ImplDone
	case strings.Contains(cell, "部分"):
		return ImplPartial
	default:
		return ImplTodo
	}
}

// normalizeSchemaState 校验并归一 rules.json 的 implemented 取值。
//
// 缺字段按 todo 处理：宁可把它当成"没实现"，也不要默默算成"已实现"。
func normalizeSchemaState(v string) (string, error) {
	switch v {
	case ImplDone, ImplPartial, ImplTodo:
		return v, nil
	case "":
		return ImplTodo, nil
	}
	return "", fmt.Errorf("未知的 implemented 取值 %q（应为 done / partial / todo）", v)
}

// Mismatch 描述一处不一致。
type Mismatch struct {
	Rule  string
	Field string
	Doc   string
	JSON  string
	// Detail 非空时直接作为说明：有些问题不是"两边不一致"，
	// 而是"两边都这么写，但这么写本身不允许"。
	Detail string
}

func (m Mismatch) String() string {
	if m.Detail != "" {
		return m.Detail
	}
	return fmt.Sprintf("%s 的 %s 不一致：文档=%s，rules.json=%s", m.Rule, m.Field, m.Doc, m.JSON)
}

const (
	docPath  = "docs/00-artifacts-and-ids.md"
	jsonPath = "schema/rules.json"
	section  = "## 8. 校验规则"
)

// Check 读取 root 下的两份文件并比对。返回空切片表示一致，total 为文档里的规则条数。
func Check(root string) (mismatches []Mismatch, total int, err error) {
	doc, err := ParseDoc(filepath.Join(root, docPath))
	if err != nil {
		return nil, 0, err
	}
	schema, err := ParseSchema(filepath.Join(root, jsonPath))
	if err != nil {
		return nil, 0, err
	}
	return Compare(doc, schema), len(doc), nil
}

// ParseDoc 从 Markdown 的规则表格提取规则。
func ParseDoc(path string) ([]Rule, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(raw), "\n")

	inSection := false
	var rules []Rule
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			inSection = trimmed == section
			continue
		}
		if !inSection || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells := splitRow(line)
		if len(cells) < 5 {
			continue
		}
		// 只认首列是数字的行；表头与分隔行都会被过滤掉。
		n, convErr := strconv.Atoi(cells[0])
		if convErr != nil {
			continue
		}
		rule, convErr := toRule(n, cells)
		if convErr != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, convErr)
		}
		rules = append(rules, rule)
	}
	if len(rules) == 0 {
		return nil, fmt.Errorf("%s: 未找到规则表格（期望 %q 的小节内）", path, section)
	}
	return rules, nil
}

func splitRow(line string) []string {
	parts := strings.Split(line, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	// 首尾是空串，去掉。
	if len(parts) > 1 {
		parts = parts[1 : len(parts)-1]
	}
	return parts
}

func toRule(n int, cells []string) (Rule, error) {
	level, ok := map[string]string{"硬拦": "block", "提示": "hint"}[cells[2]]
	if !ok {
		return Rule{}, fmt.Errorf("规则 %d 的级别无法识别：%q", n, cells[2])
	}
	applies, ok := map[string][]string{
		"全部":  {"light", "medium", "heavy"},
		"中·重": {"medium", "heavy"},
		"轻":   {"light"},
	}[cells[3]]
	if !ok {
		return Rule{}, fmt.Errorf("规则 %d 的档位无法识别：%q", n, cells[3])
	}
	var when []string
	for _, part := range strings.Split(cells[4], "+") {
		switch strings.TrimSpace(part) {
		case "写作":
			when = append(when, "authoring")
		case "核验":
			when = append(when, "verify")
		default:
			return Rule{}, fmt.Errorf("规则 %d 的时机无法识别：%q", n, cells[4])
		}
	}
	implemented := ""
	if len(cells) > 5 {
		implemented = cells[5]
	}
	return Rule{ID: "R" + strconv.Itoa(n), Level: level, Applies: applies, When: when,
		ImplementedState: implementationState(implemented)}, nil
}

type schemaFile struct {
	Rules []struct {
		ID          string   `json:"id"`
		Level       string   `json:"level"`
		Applies     []string `json:"applies"`
		When        []string `json:"when"`
		Implemented string   `json:"implemented"`
	} `json:"rules"`
}

// ParseSchema 读取 rules.json。
func ParseSchema(path string) ([]Rule, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f schemaFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	rules := make([]Rule, 0, len(f.Rules))
	for _, r := range f.Rules {
		state, err := normalizeSchemaState(r.Implemented)
		if err != nil {
			return nil, fmt.Errorf("%s: 规则 %s: %w", path, r.ID, err)
		}
		rules = append(rules, Rule{ID: r.ID, Level: r.Level, Applies: r.Applies, When: r.When,
			ImplementedState: state})
	}
	return rules, nil
}

// Compare 比对两份规则集。
func Compare(doc, schema []Rule) []Mismatch {
	byID := make(map[string]Rule, len(schema))
	for _, r := range schema {
		byID[r.ID] = r
	}
	var out []Mismatch
	if len(doc) != len(schema) {
		out = append(out, Mismatch{
			Rule:  "全部",
			Field: "条数",
			Doc:   strconv.Itoa(len(doc)),
			JSON:  strconv.Itoa(len(schema)),
		})
	}
	for _, d := range doc {
		// 硬拦级不允许"没实现"。
		//
		// 这不是洁癖：一条标着「硬拦」却没有代码的规则，读表的人会以为这件事有人管，
		// 于是放心地不检查它——被绕过的门禁比没有门禁更坏（P2 的推论）。
		// 提示级可以长期不实现：它最多少给一条提示，不会制造"检查过了"的假象。
		if d.Level == "block" && d.ImplementedState != ImplDone {
			out = append(out, Mismatch{Rule: d.ID, Field: "硬拦未实现",
				Detail: fmt.Sprintf("%s 标着「硬拦」但实现状态是 %s。硬拦级要么有代码，要么降级为「提示」——"+
					"不要留一条读起来像在拦、实际不存在的规则。", d.ID, d.ImplementedState)})
		}

		j, ok := byID[d.ID]
		if !ok {
			out = append(out, Mismatch{Rule: d.ID, Field: "存在", Doc: "有", JSON: "缺"})
			continue
		}
		if d.Level != j.Level {
			out = append(out, Mismatch{d.ID, "级别", d.Level, j.Level, ""})
		}
		if key(d.Applies) != key(j.Applies) {
			out = append(out, Mismatch{d.ID, "档位", strings.Join(d.Applies, ","), strings.Join(j.Applies, ","), ""})
		}
		if key(d.When) != key(j.When) {
			out = append(out, Mismatch{d.ID, "时机", strings.Join(d.When, ","), strings.Join(j.When, ","), ""})
		}
		if d.ImplementedState != j.ImplementedState {
			out = append(out, Mismatch{d.ID, "实现状态", d.ImplementedState, j.ImplementedState, ""})
		}
	}
	return out
}

func key(v []string) string {
	c := append([]string(nil), v...)
	sort.Strings(c)
	return strings.Join(c, ",")
}
