# VibeFlow

[English](README.en.md) · [可运行示例](examples/quickstart/README.md) · [接入 Codex / Claude Code](docs/05-agent-workflow.md) · [下载](https://github.com/agentforce084/vibeflow/releases)

> **把「想法」变成「可核验交付」的作业系统。**
> 它不写代码，只负责三件事：把讨论结果**锁**进文件、**拦**住越界与未验、把系统现状**沉淀**下来。

[![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-green)](./LICENSE)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)
[![Rules](https://img.shields.io/badge/规则-机械检查-blue)](docs/00-artifacts-and-ids.md)
[![CI](https://github.com/agentforce084/vibeflow/actions/workflows/ci.yml/badge.svg)](https://github.com/agentforce084/vibeflow/actions/workflows/ci.yml)

*A local CLI for AI-assisted development. Review the agreed scope, track changes in Git, and check acceptance records before closing a task.*

---

## 它解决什么问题

用 AI 写代码时，翻车的方式高度集中在这四种：

| 常见翻车 | vibeflow 的对策 |
|---|---|
| 需求只在对话里，改一次没人知道 | 写进 `spec.md` / `acceptance.md`，批准后绑定内容摘要——改一个字的判据，批准自动失效 |
| agent"顺手"重构了三个模块 | 规格里写死 `scope`，收口时逐路径比对；`go.mod`、CI、迁移这类高危改动必须显式声明 |
| "我做完了"——由做的人自己宣布 | 每条验收判据必须有归宿（`verified`/`failed`/`waived`/`not-run`），收口不放行未验项 |
| 换个会话就失忆，同样的坑再踩 | `specs/` 记录"系统现在是什么样"，变更目录记录"当时为什么这么改" |

一句话：**它不提高 agent 的上限，它减少 agent 的下限事故。**

## 快速上手

已下载源码？在仓库根目录用 Bash 执行下面三行即可体验，Windows 用 Git Bash。需要 Git 和 Go 1.21+。

```bash
mkdir -p dist
go build -o dist/vibeflow.exe ./cmd/vibeflow
TMPDIR="$PWD/dist" bash examples/quickstart/run.sh dist/vibeflow.exe
```

脚本只在隔离的 Git 仓库里操作。先观察多路径被拒和缺少验收结果时的 R7，再看补齐证据后的 `PASS`。查看[示例说明](examples/quickstart/README.md)可继续实验修改判据和越界。

### 在自己的项目里使用

从 [GitHub Releases](https://github.com/agentforce084/vibeflow/releases) 下载对应平台的程序并[校验 SHA-256](docs/06-usage.md)，或者用 Go 安装。手头已有源码也可直接执行 `go install ./cmd/vibeflow`。

```sh
go install github.com/agentforce084/vibeflow/cmd/vibeflow@latest
vibeflow --version
```

进入目标 Git 仓库。`vibeflow init` 会预览待创建的文件，有新增项时返回 2。确认后运行 `vibeflow init --yes`，审阅并提交接入文件。已有 `AGENTS.md` 时按提示合并片段。

```sh
vibeflow new "修正登录失败提示" --level light --as Alex
```

复制命令输出的**实际目录**，下方路径仅作示例。在 Bash 中设置 `d='.vibeflow/changes/CHG-20261120-7F3A2C-修正登录失败提示'`，在 PowerShell 中使用 `$d='.vibeflow/changes/CHG-20261120-7F3A2C-修正登录失败提示'`。打开该目录的 `task.md`，填入验收判据、反例、验证方法和两处一致的授权路径。

```sh
vibeflow check-artifact "$d"
# 人工核对后，由审核者批准
vibeflow approve "$d" --as Alex
# 实施并运行验证，记录自检、真实输出、归宿及沉淀后再收口
vibeflow check-artifact --close "$d"
```

每次只指定一个确切路径。详细步骤见[使用指南](docs/06-usage.md)。

## 它怎么工作

```text
① 需求 ──► ② 契约 ──► ③ 实施 ──► ④ 核验 ──► ⑤ 沉淀
  FR/AC     规格+范围     改动        证据+归宿     specs/ 变更索引
    └──────────┴───────────┴───────────┴──────────┘
              同一条 ID 链，全程可追溯
```

五个命令，别的一个没有：

| 命令 | 作用 |
|---|---|
| `vibeflow init` | 往项目里装指令层、模板与目录骨架 |
| `vibeflow new` | 新建变更：自动编号、记录 `base`、按档位生成骨架 |
| `vibeflow approve` | 批准规格并绑定内容摘要（改承诺 → 失效） |
| `vibeflow check-artifact` | 检查工件；`--close` 是收口检查 |
| `vibeflow check-docs` | 检查规则表与文档是否漂移（只用于 vibeflow 自身） |

三档按改动规模选，不看心情：

| 档位 | 适用 | 产物 |
|---|---|---|
| `light` | 一行修复、配置、文案 | `task.md` 单文件 |
| `medium` | 单模块功能、改既有行为 | `spec.md` + `acceptance.md` |
| `heavy` | 多阶段交付、跨模块依赖、有第二个人接手 | 五件套 + `delta.md` |

选档判据与模板见 [`docs/00`](docs/00-artifacts-and-ids.md)；日常只用前两档。

## 三个机制，各看一眼真实输出

**锁：改了承诺就得重新批准**

```console
$ vibeflow check-artifact --close .vibeflow/changes/CHG-20261120-7F3A2C-修正登录提示
阻断级 1 条：
  - R20：批准已失效：内容摘要从 sha256:27c1… 变成了 sha256:9f04…。改动了承诺就重新批准。
```

**拦：改了 scope 外的文件**

```console
$ vibeflow check-artifact --close .vibeflow/changes/CHG-20261121-B3K9QD-加健康检查
阻断级 1 条：
  - R25：README.md 不在授权范围内。把它加入 spec 的 scope 并重新批准，或撤销这次改动。
```

**沉淀：把"现在是什么样"写成可读的规格**

```text
.vibeflow/specs/<capability>/spec.md        ← 现在是什么样
  ### FR-002 自定义别名
  当创建时提供别名，使用该别名；同一租户内已被占用返回 409 且不覆盖。
  **变更**：CHG-20261120-7F3A2C · CHG-20261121-B3K9QD

.vibeflow/specs/<capability>/history.md     ← 从什么变成了什么（倒序）
  ### CHG-20261121-B3K9QD · 2026-11-21 · 改为租户内唯一
  - **改前**：别名全局唯一，不同租户也不能重名。
  - **改后**：同一租户内唯一，跨租户可重名。
  - **不变量**：值冲突仍返回 409 且不覆盖。
  - **详情**：`.vibeflow/changes/CHG-20261121-B3K9QD-…/delta.md`
```

`spec.md` 的变更行只留编号，改前/改后写进 `history.md`——这样正文不被历史撑长，
而"从什么变成什么"仍有唯一落点。

顺带一条边界：每次检查都会自报范围，避免"通过"被误解成"验过"。

```text
检查范围：结构 / 授权范围 / 摘要 / 沉淀链（机械可判定）
未验证：证据是否真实、每条 AC 是否真的执行过——这需要独立评审
```

## 它明确不做什么

- **不写代码、不接模型**：内容是 agent 写的，判断是你做的；
- **不做 IDE、CI、测试框架**；
- **不判断需求好坏、方案优不优雅**——那是人的判断；
- **不验证证据真伪**：工具只能说"这看起来像执行输出"，真实性靠评审；
- **不做多人协作、审批流、Web UI**。

什么时候**不该**用它：你在探索原型、需求还没想清楚，或者只是改一行没人会问的配置。

## 项目状态

- **[v0.1.1](https://github.com/agentforce084/vibeflow/releases/tag/v0.1.1)** 首个 GitHub 发行版。`approve` 和 `check-artifact` 现在拒绝多个路径，避免误选变更。已提供 Windows、macOS 和 Linux 的 amd64、arm64 二进制与 SHA-256 校验清单。
- **v0.1.0**：变更编号改为「日期 + 随机」（`CHG-20261120-7F3A2C`），功能分支并行开发不再撞号；变更历史独立成 `history.md`，living spec 只留编号。**破坏性**：三位数字的旧编号不再被接受，`check-artifact` 会报 R11 并指出正确形态。功能面仍会调整，工件格式在试用期也可能变；逐次改动见 [CHANGELOG](CHANGELOG.md)。
- 26 条校验规则，**全部有代码在跑**——哪些能跑、实现到什么程度，一律以规则表的「实现」列为准；`check-docs` 会拒绝"标着硬拦却没实现"的规则。
- 语料 7 正例 + 24 违约，测试遍历目录；各包语句覆盖率见 `go test ./... -cover` 的输出，`cmd/` 有参数解析单测。
- 设计取舍见 [决策记录](docs/decisions/)，历史版本见 [CHANGELOG](CHANGELOG.md)。
- 零第三方依赖，单静态二进制；支持 Windows/macOS/Linux。
- 安全边界与漏洞报告方式见 [SECURITY.md](SECURITY.md)。

路线图、待办与已知边界：[`docs/08-roadmap.md`](docs/08-roadmap.md) · 变更日志：[`CHANGELOG.md`](CHANGELOG.md)。

## 文档

| 文档 | 内容 |
|---|---|
| [使用指南](docs/06-usage.md) | **第一次用先读**：是什么 / 为什么 / 怎么办 / 常见问题 / 速查表 |
| [工件与 ID 规范](docs/00-artifacts-and-ids.md) | 事实层：五阶段、四类工件、ID、归宿、校验规则表 |
| [agent 指令层](docs/05-agent-workflow.md) | 5 份指令的时机与内容；支持 skills 的宿主如何自动发现 |
| [增量语法](docs/03-delta.md) | `delta.md` 的三种操作、编号对齐、冲突处理 |
| [已知坑与交付自检](docs/04-pitfalls.md) | 实测踩过的坑、交付五问、自检怎么写才有用 |
| [目标与路线图](docs/08-roadmap.md) | 为什么这么设计：目标、九条理念（含「听不知情者的抱怨」）、里程碑、TODO |
| [接手说明](docs/07-project-guide.md) | 换人 / 换 agent 先读：改哪里、别碰哪、已知差距 |
| [工具能力清单](docs/09-tool-spec.md) | 当前实现了哪些行为：能力的现状与边界 |
| [术语表](docs/glossary.md) | 一个概念一个词 |

## 参与

提交前请读[贡献指南](CONTRIBUTING.md)。维护者可参考[发布指南](docs/release.md)。

问题反馈请带上：完整命令、实际输出、期望输出；如果是规则误报，附一个能触发它的最小工件。

## 许可

[MIT](./LICENSE) © 2026 force