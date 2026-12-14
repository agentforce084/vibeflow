# 接手说明

> **给谁看**：第一次接手这个项目的人，或被派来改它的新 agent。
> **读完能做什么**：知道它是干什么的、为什么长这样、改一个东西要动哪几处、哪些地方碰不得。
>
> 其他文档的分工：`README` 讲定位与用法，`docs/00` 讲工件与规则，`docs/05` 讲 agent 怎么作业。
> 本文是**入口**，不重复它们的内容，只做索引和判断。

## 1 这是什么

一句话：**把「想法」变成「可核验交付」的作业系统**。它不写代码、不是 IDE、不接模型。

它做三件事：

1. 把讨论结果锁进文件（`spec.md` / `acceptance.md`），批准后绑定内容摘要；
2. 拦住越界（R25）与未验（R7），以及"声称更新了规格却没更新"（R22/R23）；
3. 把系统现状沉淀进 `specs/`：`spec.md` 记「现在是什么样」，`history.md` 记「从什么变成了什么」。

规模：单二进制、零第三方依赖、5 个命令。规则条数与实现状态以 [工件与 ID 规范 §8](./00-artifacts-and-ids.md) 的实现列为准，本文不复述。

**理念**见 [路线图 §2](08-roadmap.md)：agent 是快马，人是驾驶者，vibeflow 是缰绳。任何优化先回答"它服务于哪个阶段"。

## 2 为什么长这样

五个关键取舍，每个都有 ADR 或规范支撑。改代码前先理解它们，否则很容易"顺手改坏"：

| 取舍 | 理由 | 在哪 |
|---|---|---|
| **文档是权威，`schema/rules.json` 是派生** | 规则要被人读懂；JSON 只给机器读。不一致时以文档为准 | `docs/00` §8、`internal/consistency` |
| **没有 status 字段** | 是否入约/实施/沉淀都能从内容与 git 推导，多存一份就多一处要同步 | `docs/00` §5 |
| **自证无效** | 实施者不能给自己发合格证：归宿四值 + 收口检查 + 可选独立评审 | README P5、ADR-0002 |
| **三档显式降级，不是双模式** | 小任务不跳过步骤，而是写成 `N/A + 理由`；同一套校验跑在 30 行和 3000 行上 | `docs/00` §7 |
| **只做机械可判定的拦截** | 语义判断只提示，不硬拦；被绕过的门禁比没有门禁更坏 | README P2 |

## 3 核心概念

| 概念 | 一句话 | 权威定义 |
|---|---|---|
| `CHG-YYYYMMDD-XXXXXX` | 一次变更，一个目录 | `docs/00` §2 |
| `FR-xxx` | 一条需求"当…时，应…"，**按变更编号，跨变更不复用** | `docs/00` §3 |
| `AC-xxx` | 一条验收判据，必须可观察、可自检 | `docs/00` §3 |
| 归宿 | `verified` / `failed` / `waived` / `not-run`，写在每条 AC 上 | `docs/00` §6 |
| `base` | 变更创建时的 HEAD，核验比范围的基线 | `docs/00` §5 |
| `scope` | 授权范围，两处书写（frontmatter 与正文），必须一致 | `docs/00` §7 |
| `contract.json` | 批准时写入的内容摘要，改承诺即失效（R20） | `internal/contract` |
| `delta.md` | ⑤ 落文档的增量：ADDED / MODIFIED / REMOVED | `docs/03-delta.md` |
| living spec | `specs/<capability>/spec.md`：系统现在的行为契约 | `docs/00` §8 |
| 变更索引 | `spec.md` 每条 FR 下一行只含编号的索引；改前/改后在同目录 `history.md` | `docs/03-delta.md` §4.1 |

术语的完整定义（含禁用词、状态词）在 `docs/glossary.md`。

## 4 代码地图：想改什么，去动哪里

| 想改 | 动这些 | 注意 |
|---|---|---|
| **加/改一条规则** | `docs/00` §8 表格 → `schema/rules.json` → `internal/artifact/<规则>.go` → `corpus/violations/` → `.vibeflow/commands/`（指令层，源在 `internal/scaffold/commands/`）→ 测试 | **先改文档，再改 JSON**。四处同步的完整说明只在 [`CONTRIBUTING.md`](../CONTRIBUTING.md) 维护，这里不复述以防漂移。**最容易漏的是最后一处**：v0.0.3 的脱节就是漏了指令层，agent 只能靠撞报错学规则 |
| 改检查的输出格式 | `internal/artifact/report.go`、`cmd/vibeflow/main.go` | 输出首行是阶段标记，别改格式 |
| 改摘要/批准逻辑 | `internal/contract/contract.go` | **不要删 `normalizeLegacy`**：删了历史契约全部失效 |
| 改模板（轻/中/重） | `internal/scaffold/templates/` | `new` 用内嵌模板渲染，改完要同步 `scaffold_test.go` 的分节断言 |
| 改 agent 指令 | `internal/scaffold/commands/` | 这是给人读的作业步骤，加步骤要连带改 `docs/05` |
| 改 `init` 行为 | `internal/scaffold/scaffold.go` | 只创建不覆盖；跳过已有文件 |
| 改 CLI 参数 | `cmd/vibeflow/main.go` | 命令数保持 5 个，不加新命令 |

包的边界：`artifact`（检查）依赖 `contract` 与 `scaffold`；`scaffold` 只管模板与安装；`consistency` 只比对文档与 JSON。
不要在 `artifact` 里做 IO 之外的事，也不要把解析逻辑分散到多个包。

## 5 怎么改它

**这个项目 dogfood 自己**：改它也要走 `new → 批准 → 实施 → --close`，不要直接改代码。

```bash
make test && make check          # 改前先确认基线是绿的
vibeflow new "<改什么>" --level medium --as <你>
# 写 spec / acceptance，approve，实施，check-artifact --close
```

三条硬规矩：

1. **先改文档再改代码**：规则表、`schema/rules.json`、实现三处同源，顺序错了 `check-docs` 会拦；
2. **改模板必须同步断言**：`new` 的骨架由模板渲染，`TestBaseTemplate*` 会断言分节——改章节编号别忘改测试（我在这上面翻过车）；
3. **提交前跑全量**：`go test ./...` + `go run ./cmd/vibeflow check-docs`。`--close` 只管变更本身，管不到模板断言。

## 6 别碰的地方

| 别碰 | 为什么 |
|---|---|
| `.vibeflow/changes/` 下的历史变更 | 已收口的记录带批准摘要，改一个字节就让 R20 失效，等于篡改历史 |
| `contract.json` 的 schema 字段名 | 已写入几十份契约，改名等于全部失效 |
| R7 / R20 / R25 的语义 | 这三条是防假通过的核心；放宽要单独写 ADR |
| living spec 里的既有 FR 编号 | 编号是追溯锚点，改号等于删除重建 |
| 已批准的 `base` | rebase 之后要重新建变更，不要手改 base |
| `docs/00` 的 §0–§7 | 冻结范围，改动需要 ADR |

## 7 已知差距

以下是**有意不修**或**还没修**的，别当成新 bug 重新发现一遍：

- 列表式判据（`- **AC-001**`）收口会被 R7 拦，但**不支持**这种写法，必须改小节；
- delta 的 `ADDED` 撞上已存在编号不报冲突；`MODIFIED` 缺「（原：…）」不报；
- 数据错误（空目录、路径不存在）返回退出码 2，与"用法错误"共用；
- 提示级规则只判形态（R8/R10/R17/R19/R26/R27），"写得像样但没真跑"抓不到，靠独立评审；
- 26 条规则现已全部有代码；实现状态若再变化，以 [工件与 ID 规范 §8](./00-artifacts-and-ids.md) 的实现列为准；
- 并行多条在途变更时 R25 会互相判越界，处理方式见 living spec 的「R25 的边界」。

完整清单在 [路线图](./08-roadmap.md) 的「P2 可选」一节。

## 8 快速上手（15 分钟）

```bash
# 1. 确认基线
make test && make check

# 2. 用本地二进制跑独立示例（Bash）
mkdir -p dist
go build -o dist/vibeflow.exe ./cmd/vibeflow
TMPDIR="$PWD/dist" bash examples/quickstart/run.sh dist/vibeflow.exe
```

```bash
# 3. 读代码的顺序
cmd/vibeflow/main.go          # 五个命令怎么分发
internal/artifact/artifact.go # Check 主流程，规则从这里串起来
internal/artifact/scopecheck.go # 最小的一条规则，可当模板
internal/contract/contract.go # 摘要与批准
```

```bash
# 4. 想看真实用例长什么样
ls corpus/valid corpus/violations
cat docs/09-tool-spec.md   # 工具的行为契约
```

## 9 文档地图

| 想知道 | 读 |
|---|---|
| 项目定位、理念、用法 | `README.md` |
| 工件、ID、归宿、规则表 | `docs/00-artifacts-and-ids.md` |
| 增量语法（delta 怎么写、怎么合并） | `docs/03-delta.md` |
| 已知坑、交付五问、自检写法 | `docs/04-pitfalls.md` |
| agent 该按什么步骤作业 | `docs/05-agent-workflow.md` |
| 为什么这么设计（决策记录） | `docs/decisions/` |
| 模板借了谁、没借谁 | `docs/template-sources.md` |
| 早期验证实验 | `docs/01-m1-report.md`、`docs/02-m2-validation.md` |