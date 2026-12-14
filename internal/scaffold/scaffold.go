// Package scaffold 实现 `vibeflow init`：把流程骨架装进一个项目。
//
// 原则：只创建、不覆盖。任何已存在的文件都跳过并报告，
// 因为采用者的项目不是我们的实验场。
package scaffold

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// jsonString 把字符串编码成 JSON 字符串字面量（带引号）。
//
// 不能用 %q：它产出 Go 字面量，控制字符写成 \x01，JSON 不接受。
func jsonString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		// 字符串编码不会失败；兜底给空串，避免产出半截 JSON。
		return `""`
	}
	return string(b)
}

// toLF 把 CRLF 与孤立的 CR 统一成 LF。
//
// 为什么必须做：`go:embed` 嵌的是**检出后的字节**，不是仓库里的字节。
// 文档 §12.1 约定仓库内换行为 LF，但 Git for Windows 的默认配置
// core.autocrlf=true 会把工作树写成 CRLF——于是同一份源码，编出来的二进制
// 在 Windows 上产出 CRLF 工件，在 Linux 上产出 LF 工件。
// 工具不能把正确性寄托在使用者的 git 配置上，所以在读嵌入资源与落盘时各归一一次。
func toLF(b []byte) []byte {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(b, []byte("\r"), []byte("\n"))
}

//go:embed templates commands skills
var assetsFS embed.FS

// BaseTemplate 渲染新变更的主文件：用内嵌模板的正文，替换成实际的
// frontmatter 与标题。档位决定文件名：light → task.md；medium / heavy → spec.md。
//
// 让模板成为骨架的唯一来源：create.go 不再手写第二份结构，
// 否则模板改了、new 生成的变更还是旧结构。
func BaseTemplate(level, id, title, base, created, by string) (string, []byte, error) {
	var name, src string
	switch level {
	case "light":
		name, src = "task.md", "templates/light/task.md"
	case "medium", "heavy":
		name, src = "spec.md", "templates/medium/spec.md"
	default:
		return "", nil, fmt.Errorf("未知档位 %q（应为 light / medium / heavy）", level)
	}

	raw, err := assetsFS.ReadFile(src)
	if err != nil {
		return "", nil, fmt.Errorf("读取内置模板 %s 失败：%w", src, err)
	}
	// 模板是 go:embed 进来的**检出结果**，换行随使用者的 git 配置变化。
	// 下面两条正则都按 LF 书写（`\A---\n` 与 `(?m)^...$`），CRLF 会让它们失配：
	// frontmatter 整段替换不上，产物里留着 CHG-000 与 <创建时的 HEAD>，
	// 而 new 仍然报告"已创建"——实测在 Git for Windows 默认配置下发生。
	// 所以在替换之前归一换行，让产物与检出配置无关。
	raw = toLF(raw)

	// by 为空时不写该字段：老模板与老调用方不受影响。
	//
	// 这里用 JSON 编码器而不是 Go 的 %q：%q 产出的是 Go 字符串字面量，
	// 控制字符会写成 \x01 —— 那不是合法 JSON。结果是 new 生成了一个
	// 检查器自己都读不了的工件（实测：--as 带控制字符即触发）。
	fields := []string{
		`"id": ` + jsonString(id),
		`"level": ` + jsonString(level),
		`"base": ` + jsonString(base),
		`"scope": []`,
		`"created": ` + jsonString(created),
	}
	if by := strings.TrimSpace(by); by != "" {
		fields = append(fields, `"by": `+jsonString(by))
	}
	front := "---\n{" + strings.Join(fields, ", ") + "}\n---\n"
	out := templateFrontmatter.ReplaceAll(raw, []byte(front))
	// 标题只取一行：命令行里可以塞进换行，不能让它成为新的 Markdown 结构。
	title = strings.NewReplacer("\r", " ", "\n", " ").Replace(title)
	out = templateTitle.ReplaceAll(out, []byte("# "+id+" "+title))
	return name, out, nil
}

var (
	templateFrontmatter = regexp.MustCompile(`(?s)\A---\n.*?\n---\n`)
	templateTitle       = regexp.MustCompile(`(?m)^# CHG-000 .*$`)
)

// managedMarker 标记这个 AGENTS.md 由 vibeflow 生成，重复 init 时不再动它。
const managedMarker = "<!-- vibeflow:managed -->"

const (
	configFile      = "config.json"
	constraintsFile = "constraints.md"
	agentsFile      = "AGENTS.md"
)

// Plan 描述一次 init 会做什么。
type Plan struct {
	Root       string
	Create     []string // 将创建的文件（相对 Root）
	Skip       []string // 已存在、将跳过的文件
	AgentsNote string   // AGENTS.md 已存在时要人工追加的片段
}

// IsEmpty 报告计划里是否有东西要创建。
func (p Plan) IsEmpty() bool { return len(p.Create) == 0 }

// Build 计算计划，不写任何文件。
func Build(root string) (Plan, error) {
	p := Plan{Root: root}

	// Lstat 而不是 Stat：悬空符号链接在 Stat 下"不存在"，会被当成待创建的文件，
	// 随后 WriteFile 顺着链接写到仓库外。init 只创建、不覆盖——链接也算"已存在"。
	appendIfMissing := func(rel string) {
		if _, err := os.Lstat(filepath.Join(root, rel)); err == nil {
			p.Skip = append(p.Skip, rel)
			return
		}
		p.Create = append(p.Create, rel)
	}

	appendIfMissing(filepath.Join(".vibeflow", configFile))
	appendIfMissing(filepath.Join(".vibeflow", constraintsFile))

	// 内嵌资源到项目路径的映射：
	//   templates/light/task.md        → .vibeflow/templates/light/task.md
	//   commands/01-需求.md            → .vibeflow/commands/01-需求.md
	//   skills/vibeflow/SKILL.md       → .agents/skills/vibeflow/SKILL.md
	roots := []struct{ src, dest string }{
		{"templates", filepath.Join(".vibeflow", "templates")},
		{"commands", filepath.Join(".vibeflow", "commands")},
		{"skills", filepath.Join(".agents", "skills")},
	}
	for _, r := range roots {
		err := fs.WalkDir(assetsFS, r.src, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel := filepath.Join(r.dest, strings.TrimPrefix(path, r.src+"/"))
			if _, statErr := os.Lstat(filepath.Join(root, rel)); statErr == nil {
				p.Skip = append(p.Skip, rel)
				return nil
			}
			p.Create = append(p.Create, rel)
			return nil
		})
		if err != nil {
			return p, err
		}
	}

	agentsPath := filepath.Join(root, agentsFile)
	// 先 Lstat：AGENTS.md 若是符号链接，读它会读到仓库外，写它会写穿过去。
	// 这两种都不该由安装器替用户做，直接当成"已存在、不动"。
	if info, lerr := os.Lstat(agentsPath); lerr == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			p.Skip = append(p.Skip, agentsFile)
		} else if raw, err := os.ReadFile(agentsPath); err == nil {
			if strings.Contains(string(raw), managedMarker) {
				// 是我们自己写的，无需再动。
				p.Skip = append(p.Skip, agentsFile)
			} else {
				// 不擅自改用户的 AGENTS.md；把片段落到旁边，由人决定怎么合并。
				snippetRel := filepath.Join(".vibeflow", "AGENTS.snippet.md")
				p.AgentsNote = snippetRel
				if _, statErr := os.Lstat(filepath.Join(root, snippetRel)); statErr == nil {
					p.Skip = append(p.Skip, snippetRel)
				} else {
					p.Create = append(p.Create, snippetRel)
				}
			}
		} else {
			p.Create = append(p.Create, agentsFile)
		}
	} else {
		p.Create = append(p.Create, agentsFile)
	}

	sort.Strings(p.Create)
	sort.Strings(p.Skip)
	return p, nil
}

// sourcePath 把项目内的相对路径映射回 embed 里的资源路径。
func sourcePath(rel string) string {
	slash := filepath.ToSlash(rel)
	if strings.HasPrefix(slash, ".agents/skills/") {
		return "skills/" + strings.TrimPrefix(slash, ".agents/skills/")
	}
	return strings.TrimPrefix(slash, ".vibeflow/")
}

// Apply 执行计划。已存在的文件一律不覆盖。
// 中途失败时返回已经创建的文件名，便于使用者知道当前状态。
func Apply(p Plan) (done []string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("已创建 %d 个文件后失败：%w", len(done), err)
		}
	}()
	for _, rel := range p.Create {
		dst := filepath.Join(p.Root, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return done, err
		}
		var data []byte
		var err error
		switch rel {
		case filepath.Join(".vibeflow", configFile):
			data = []byte(configTemplate)
		case filepath.Join(".vibeflow", constraintsFile):
			data = []byte(constraintsTemplate)
		case agentsFile, p.AgentsNote:
			data = []byte(agentsSnippet())
		default:
			src := sourcePath(rel)
			data, err = assetsFS.ReadFile(src)
			if err != nil {
				return done, fmt.Errorf("读取内置模板 %s 失败：%w", src, err)
			}
		}
		if err := os.WriteFile(dst, toLF(data), 0o644); err != nil {
			return done, err
		}
		done = append(done, rel)
	}
	return done, nil
}

// configTemplate 只放真正被读取的字段。
//
// 曾经还有 test_commands 与 dirs，但没有任何代码读它们——
// 写进每个项目的配置却不起作用，比没有配置更误导人。
const configTemplate = `{
  "version": 1,
  "language": "zh-CN"
}
`

const constraintsTemplate = `# 项目约束

> 这里写长期有效、跨任务必须遵守的规则。每条给一个编号（C-001…）。
> 编号不复用；作废时留墓碑并指向继任者。
> **这份文件是给人读的，工具不会解析它**——但它决定了规格里写什么。

## 技术约束

- **C-001**：<例如：只用 X 语言的标库，不引入第三方依赖>

## 代码规范

- **C-002**：<例如：每个导出函数有注释；错误信息用中文>

## 交付约束

- **C-003**：任何改动先写规格并 ` + "`vibeflow approve`" + `，再实施。
- **C-004**：收口前 ` + "`vibeflow check-artifact --close`" + ` 必须通过。
`

func agentsSnippet() string {
	return managedMarker + `
# 本项目的开发约定（agent 必读）

## 使用 vibeflow 流程

本项目用 ` + "`vibeflow`" + ` 管理改动。**不要直接改代码**，按下面的流程走。

### 0. 先读指令

工作步骤在 ` + "`.vibeflow/commands/`" + `。按顺序读，不要跳步：

| 用户给你 | 先读 |
|---|---|
| 一条新需求 | ` + "`.vibeflow/commands/01-需求.md`" + ` |
| 需求已确认 | ` + "`.vibeflow/commands/02-契约.md`" + ` |
| 已批准 | ` + "`.vibeflow/commands/03-实施.md`" + ` |
| 实施完成 | ` + "`.vibeflow/commands/04-核验.md`" + ` |
| 首次接入 / 改约束 | ` + "`.vibeflow/commands/00-约束.md`" + ` |

指令负责"怎么做"，本节只给硬规则；两者冲突时以 ` + "`.vibeflow/constraints.md`" + ` 为准。
若宿主支持 skills，` + "`.agents/skills/vibeflow/SKILL.md`" + ` 是同一套流程的入口。

### 1. 读约束

先读 ` + "`.vibeflow/constraints.md`" + `，每一条都是硬约束。

### 2. 创建变更

` + "```bash\nvibeflow new \"<一句话标题>\" --level light|medium|heavy --as <你的名字>\n```" + `

生成的目录在 ` + "`.vibeflow/changes/CHG-YYYYMMDD-XXXXXX-<slug>/`" + `（编号由工具生成：创建日期 + 6 位随机，例如 ` + "`CHG-20261120-7F3A2C`" + `），里面已有带 ` + "`base`" + ` 的规格骨架。

| 改动规模 | 档位 | 产物 |
|---|---|---|
| 一行修复、配置、文案 | ` + "`light`" + ` | ` + "`task.md`" + ` 单文件 |
| 单模块功能、改既有行为 | ` + "`medium`" + ` | ` + "`spec.md`" + ` + ` + "`acceptance.md`" + ` |
| 跨模块、分期交付 | ` + "`heavy`" + ` | 五件套 |

**先写规格，此时不需要验收。** 写完可自查：

` + "```bash\nvibeflow check-artifact .vibeflow/changes/CHG-<编号>-xxx\n```" + `

会打印 ` + "`[写作检查]`" + `；若还没有 ` + "`acceptance.md`" + `，会说明「已跳过 R1/R8/R14」。

### 3. 写验收

按 ` + "`.vibeflow/templates/medium/acceptance.md`" + ` 写。**每条 AC 必须有「自检」**，
说明把期望改错时命令如何变红——写不出自检的判据等于没验。

两个容易漏的点（` + "`02-契约.md`" + ` 有详细说明）：

- **每条 ` + "`SC`" + ` 要有 AC 覆盖**（标题写「覆盖 SC-00x」或正文引用 ` + "`[SC-00x]`" + `），否则 R18 阻断；
- **验证命令要能失败**：` + "`echo done`" + ` 这类跑完永远绿的命令等于没验（R17 提示）。

### 4. 批准

` + "```bash\nvibeflow approve .vibeflow/changes/CHG-<编号>-xxx --as <你的名字>\n```" + `

批准会记录内容摘要。**此后改任何承诺（规格、判据、方案、乃至「没验什么」）都会让批准失效（R20），
必须重新批准。** 填证据、归宿、自检、沉淀不会失效。

没有人可以批准时（子 agent、无人值守），用 ` + "`--delegated`" + ` 代批，并在 ` + "`review.md`" + ` 里写明授权来源。

### 5. 实施

只改规格里 ` + "`scope`" + ` 声明的路径。超出就停下来说明。

### 6. 核验与收口

逐条跑 AC 的验证命令，把关键输出填进「证据」，把结论填进「归宿」
（` + "`verified`" + ` / ` + "`failed`" + ` / ` + "`waived`" + ` / ` + "`not-run`" + `）。然后：

` + "```bash\nvibeflow check-artifact --close .vibeflow/changes/CHG-<编号>-xxx\n```" + `

输出里有 ` + "`[收口检查]`" + ` 标记（在变更目录路径之后）。发现分三类：
**阻断级必须处理；提示级不阻断但能解释；跳过级表示规则没执行，收口不算通过。**

**不要重放历史变更的收口检查**：它比对 ` + "`base..工作区`" + `，只在收口当刻有意义。
后续变更的改动会被算进旧变更的基线，报出无关的越界。

## 硬规则

- 写不出自检的判据，等于没验；
- ` + "`not-run`" + ` 必须写原因，不允许留空；
- 「证据」填可追溯的输出，不要写占位符；
- 改了 ` + "`scope`" + ` 外的文件就停下来说明，不要"顺手"；
- 收口后按 ` + "`04-核验.md`" + ` 的「什么时候提交」提交；
- 需求讨论期每轮只推进当前卡住的问题，不重贴已确认的方案/FR/影响面；谈拢后一次性成文（见 ` + "`01-需求.md`" + ` 的「节奏」节）；
`
}
