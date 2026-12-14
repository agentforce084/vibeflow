// Command vibeflow 是 vibeflow 的命令行入口。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/agentforce084/vibeflow/internal/artifact"
	"github.com/agentforce084/vibeflow/internal/consistency"
	"github.com/agentforce084/vibeflow/internal/contract"
	"github.com/agentforce084/vibeflow/internal/scaffold"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "-v", "--version", "version":
		fmt.Printf("vibeflow %s\n", resolveVersion(version, buildVersion()))
	case "init":
		opts := parseInit(os.Args[2:])
		os.Exit(runInit(opts.root, opts.yes))
	case "new":
		opts := parseNew(os.Args[2:])
		if opts.title == "" || !validLevel(opts.level) {
			if opts.title != "" {
				fmt.Fprintf(os.Stderr, "未知档位 %q（应为 light / medium / heavy）\n\n", opts.level)
			}
			fmt.Fprintln(os.Stderr, "用法：vibeflow new <标题> [--level light|medium|heavy] [--as <人>]")
			os.Exit(2)
		}
		os.Exit(newChange(".", opts.title, opts.level, opts.by))
	case "approve":
		opts := parseApprove(os.Args[2:])
		if opts.path == "" || opts.by == "" {
			fmt.Fprintln(os.Stderr, "用法：vibeflow approve <变更目录> --as <批准人> [--delegated]\n请指定一个确切的变更目录，不要使用通配符。")
			os.Exit(2)
		}
		os.Exit(approve(opts.path, opts.by, opts.delegated))
	case "check-docs":
		root := "."
		if len(os.Args) > 2 {
			root = os.Args[2]
		}
		os.Exit(checkDocs(root))
	case "check-artifact":
		opts := parseCheckArtifact(os.Args[2:])
		if opts.path == "" {
			fmt.Fprintln(os.Stderr, "用法：vibeflow check-artifact [--close] <文件或目录>\n请指定一个确切的文件或目录，不要使用通配符。")
			os.Exit(2)
		}
		os.Exit(checkArtifact(opts.path, artifact.Options{Close: opts.close}))
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令：%s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `vibeflow — 把讨论结果锁进文件、拦住越界与未验、把现状沉淀进 specs/

用法：
  vibeflow init [目录] [--yes]                       在当前/指定目录写入指令层与目录骨架
  vibeflow new <标题> [--level light|medium|heavy] [--as <人>]
                                                     新建一个变更，自动编号并记录 base
  vibeflow approve <变更目录> --as <批准人> [--delegated]
                                                     批准规格，绑定内容摘要；--delegated 标记"代批"
  vibeflow check-artifact [--close] <文件或目录>     检查工件；--close 为收口检查
  vibeflow check-docs [仓库根目录]                   检查规则表与 schema/rules.json 是否一致
  vibeflow --version                                 打印版本

退出码：0 通过 · 1 有阻断 · 2 用法或环境错误

第一次用：先读项目根目录的 AGENTS.md，它指向 .vibeflow/commands/ 下的五份指令。
接入前的完整说明见仓库的 docs/06-usage.md（那是 vibeflow 自己的文档，不在你的项目里）。
`)
}

func checkArtifact(path string, opts artifact.Options) int {
	findings, err := artifact.CheckWith(path, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取失败：%v\n", err)
		return 2
	}
	phase := artifact.Phase{Close: opts.Close, HasAccpt: artifact.HasAcceptance(path), HasContract: artifact.HasContract(path)}
	if !phase.HasAccpt && !opts.Close {
		phase.Skipped = []string{"已跳过 R1/R8/R14（还没有验收判据可查）"}
	}
	stream := os.Stdout
	// 收口时"跳过"也必须失败：跳过 ≠ 通过。
	// 少了这一条，在没有 git 的环境里收口会打印"无发现、exit=0"。
	failed := artifact.Blocking(findings) || (opts.Close && artifact.HasSkip(findings))
	if failed {
		stream = os.Stderr
	}
	fmt.Fprintf(stream, "%s\n", path)
	for _, line := range artifact.Describe(findings, phase) {
		fmt.Fprintln(stream, line)
	}
	if failed {
		return 1
	}
	return 0
}

func runInit(root string, yes bool) int {
	plan, err := scaffold.Build(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "扫描失败：%v\n", err)
		return 1
	}
	if plan.IsEmpty() {
		fmt.Println("没有需要创建的内容（骨架已存在）。")
		if len(plan.Skip) > 0 {
			printStaleHint()
		}
		if plan.AgentsNote != "" {
			fmt.Printf("AGENTS.md 已存在，未修改。片段在 %s，请自行合并。\n", plan.AgentsNote)
		}
		return 0
	}

	fmt.Printf("将在 %s 创建 %d 个文件：\n", root, len(plan.Create))
	for _, f := range plan.Create {
		fmt.Println("  +", f)
	}
	if len(plan.Skip) > 0 {
		fmt.Printf("已存在、将跳过 %d 个：\n", len(plan.Skip))
		for _, f := range plan.Skip {
			fmt.Println("  =", f)
		}
		printStaleHint()
	}
	if !yes {
		fmt.Println()
		fmt.Println("这些文件会被创建，已存在的文件不会被改动。确认请加 --yes。")
		return 2
	}
	if _, err := scaffold.Apply(plan); err != nil {
		fmt.Fprintf(os.Stderr, "创建失败：%v\n", err)
		return 1
	}
	fmt.Println()
	fmt.Println("完成。下一步：")
	fmt.Println("  1. 编辑 .vibeflow/constraints.md，写下项目约束")
	fmt.Println("  2. 让 agent 读 AGENTS.md")
	fmt.Println("  3. vibeflow new \"第一个变更\" --level medium --as <你的名字>")
	if plan.AgentsNote != "" {
		fmt.Println()
		fmt.Printf("AGENTS.md 已存在，未修改。片段写到 %s，请自行合并。\n", plan.AgentsNote)
	}
	return 0
}

// printStaleHint 提醒：init 只创建不覆盖，升级后项目里的模板会落后。
//
// 不加 --refresh 之类的开关：一条提示 + 手工删除，足够且不扩大命令面。
func printStaleHint() {
	fmt.Println()
	fmt.Println("提示：已存在的文件不会被更新。若刚升级过 vibeflow，模板与指令仍是旧版；")
	fmt.Println("      删除 .vibeflow/templates 与 .vibeflow/commands 后重跑 init 即可同步（会丢掉你的本地修改）。")
}

func newChange(root, title, level, by string) int {
	dir, err := artifact.CreateChange(root, title, level, by)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建失败：%v\n", err)
		return 1
	}
	fmt.Printf("已创建 %s\n", dir)
	fmt.Println("下一步：填写规格，然后运行 vibeflow check-artifact " + dir)
	return 0
}

func approve(dir, by string, delegated bool) int {
	c, err := contract.Load(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取契约失败：%v\n", err)
		return 2
	}
	fm, err := artifact.ReadFrontmatter(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取工件失败：%v\n", err)
		return 2
	}
	digest, files, err := contract.Digest(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "计算摘要失败：%v\n", err)
		return 2
	}
	if c == nil {
		c = &contract.Contract{Schema: "vibeflow-contract-1", DigestRule: contract.DigestRuleCurrent}
	}
	prev := c.SpecDigest
	c.ID = fm.ID
	c.Level = fm.Level
	c.Base = fm.Base
	c.Scope = fm.Scope
	c.SpecDigest = digest
	c.DigestRule = contract.DigestRuleCurrent
	c.DigestOf = files
	c.Approved = contract.Approval{By: by, At: time.Now().Format(time.RFC3339), Delegated: delegated}

	if err := contract.Save(dir, *c); err != nil {
		fmt.Fprintf(os.Stderr, "写入契约失败：%v\n", err)
		return 2
	}
	if prev == "" {
		fmt.Printf("已批准 %s，摘要 %s\n", fm.ID, digest[:22]+"…")
	} else if prev != digest {
		fmt.Printf("已重新批准 %s：摘要由 %s 变为 %s\n", fm.ID, prev[:18]+"…", digest[:18]+"…")
	} else {
		fmt.Printf("已确认 %s，内容未变\n", fm.ID)
	}
	if delegated {
		fmt.Println("（--delegated：本次由执行者代批。请在 review.md 里写明谁授权代批，独立评审仍然不可省。）")
	}
	return 0
}

// looksLikeVibeflowRepo 只认这个工具自己的仓库：规则表与 machine 副本都在。
//
// check-docs 检查的是"规范文档与规则表是否一致"，用户项目里没有这两份东西，
// 误跑时应该直接说清楚，而不是抛一个 open ...: no such file or directory。
func looksLikeVibeflowRepo(root string) bool {
	for _, rel := range []string{"docs/00-artifacts-and-ids.md", "schema/rules.json"} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			return false
		}
	}
	return true
}

func checkDocs(root string) int {
	if !looksLikeVibeflowRepo(root) {
		fmt.Fprintf(os.Stderr, "这不是 vibeflow 仓库：%s 下找不到 docs/00-artifacts-and-ids.md 或 schema/rules.json。\n", root)
		fmt.Fprintln(os.Stderr, "check-docs 只检查 vibeflow 自身；在你的项目里请用 check-artifact <变更目录>。")
		return 2
	}
	mismatches, total, err := consistency.Check(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取失败：%v\n", err)
		return 2
	}
	if len(mismatches) > 0 {
		fmt.Fprintf(os.Stderr, "发现 %d 处不一致：\n", len(mismatches))
		for _, m := range mismatches {
			fmt.Fprintf(os.Stderr, "  - %s\n", m)
		}
		fmt.Fprintln(os.Stderr, "\n规范文档是权威。先改文档，再改 schema/rules.json。")
		return 1
	}
	fmt.Printf("%d 条规则一致\n", total)

	// 规则表之外再查文档漂移：失效链接、过期计数、不存在的路径引用。
	// 只做机械可判定的事；描述是否准确仍然靠人评审。
	problems, err := consistency.CheckDocs(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "文档检查失败：%v\n", err)
		return 2
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "发现 %d 处文档漂移：\n", len(problems))
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "  - %s\n", p)
		}
		fmt.Fprintln(os.Stderr, "\n文档要跟着代码变：改代码时顺手改文档，或修掉上面这些引用。")
		return 1
	}
	fmt.Println("文档检查通过")
	return 0
}
