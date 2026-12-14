# 使用指南（第一次用先读这个）

> 给**第一次使用**的人：它是什么、为什么值得用、具体怎么用。
> 其他文档的分工：`README` 讲定位与路线图，`docs/00` 讲规范细节，`docs/05` 讲 agent 怎么作业，`docs/07` 讲接手维护。
> 本文只回答三个问题：**是什么 / 为什么 / 怎么办**。

## 1 是什么

一句话：**把「想法」变成「可核验交付」的流程工具。**
它不写代码、不是 IDE、不接模型、不替你判断需求。它做三件事：

1. **锁**：把讨论结果写进 `spec.md` / `acceptance.md`，批准后绑定内容摘要——此后改一个字的判据，批准自动失效；
2. **拦**：拦住越界改动（改了 `scope` 外的文件）、没验就说验完（归宿为空）、声称更新规格却没更新；
3. **沉淀**：把"系统现在是什么样"合并进 `.vibeflow/specs/`，下一次改动从这里起步。

### 它会往你的项目里放什么

```text
.vibeflow/
├── constraints.md      # 项目长期约束（你填）
├── config.json         # 极少配置
├── commands/           # 给 agent 的作业指令（5 份）
├── templates/          # 轻/中/重三档模板（参考用）
├── changes/            # 每个变更一个目录：CHG-20261120-7F3A2C-xxx/
└── specs/              # living spec：系统现在是什么样
.agents/skills/vibeflow/SKILL.md   # 支持 skills 的宿主会自动发现
AGENTS.md                          # 给 agent 的入口说明
```

`changes/` 和 `specs/` 要提交进 git——它们是跨会话的外置记忆。

### 新人只需要懂三个词

| 词 | 意思 |
|---|---|
| **变更**（`CHG-20261203-B7M2XP`） | 一次改动，一个目录，含规格 + 验收 |
| **承诺** | 规格与验收里"要做什么、怎么算做到"的部分；改了它，批准失效 |
| **归宿** | 每条验收判据的结论：`verified` / `failed` / `waived` / `not-run` |

其余概念（FR/AC/SC/STEP/delta/base）用到了再查 [`docs/00`](00-artifacts-and-ids.md)；第一次用先不用管。

## 2 为什么这样做

它针对的是四种具体失败，不是抽象的"规范化"：

| 常见的翻车方式 | 这里的对策 |
|---|---|
| 需求只在对话里，改一次没人知道 | 写进文件，批准绑定摘要（改承诺 → 批准失效） |
| agent 顺手重构了三个模块 | `scope` + 越界检查（R25）+ 高危路径必须声明（R24） |
| "我做完了"——由做的人自己宣布 | 每条判据必须有归宿；收口检查不放行未验项 |
| 换个会话就失忆 | `specs/` + 变更目录 = 外置记忆 |

### 它明确不做什么

- 不判断需求好不好、方案优不优雅——**那是你的判断**；
- 不验证证据是真是假、代码跑没跑过——工具只能说"证据看起来像输出"，**真实性靠评审**；
- 不做多人协作、审批流、Web UI；
- 不写代码、不调用模型。

每次检查输出都会明说边界：

```text
检查范围：结构 / 授权范围 / 摘要 / 沉淀链（机械可判定）
未验证：证据是否真实、每条 AC 是否真的执行过——这需要独立评审
```

### 什么时候**不该**用它

- 你在探索、原型阶段，还没想清楚要什么——先写代码；
- 一个人改一行配置——除非这行配置会被人反复问"为什么"；
- 团队已有成熟流程且不想换——它替换不了评审和 CI。

## 3 怎么办

### 3.1 安装

需要 Git。下面三种方式任选其一，编译或 Go 安装需要 Go 1.21+。

**下载二进制**。在同一个 [Release](https://github.com/agentforce084/vibeflow/releases) 下载对应文件和 `SHA256SUMS`。文件名形如 `vibeflow_vX.Y.Z_windows_amd64.exe`，其中版本号以实际发布为准。

| 系统 | 文件名后缀 |
|---|---|
| Windows | `windows_amd64.exe` 或 `windows_arm64.exe` |
| macOS | `darwin_amd64`（Intel）或 `darwin_arm64`（Apple 芯片） |
| Linux | `linux_amd64` 或 `linux_arm64` |

Windows 下在下载目录用 PowerShell 校验，替换示例文件名。

```powershell
$file = 'vibeflow_vX.Y.Z_windows_amd64.exe'
$hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $file).Hash
if ((Get-Content ./SHA256SUMS) -notcontains "$hash *$file") { throw '校验失败' }
```

Linux 用 `sha256sum 文件名`，macOS 用 `shasum -a 256 文件名`。对照清单中同名文件的值，完全一致后再改名为 `vibeflow`（Windows 为 `vibeflow.exe`）。Unix 系统执行 `chmod +x vibeflow`，把程序所在目录加入 PATH。

**安装已发布的 Go 模块**。

```sh
go install github.com/agentforce084/vibeflow/cmd/vibeflow@latest
```

**从源码安装**。已有源码时直接在仓库根目录执行最后一行。

```sh
git clone https://github.com/agentforce084/vibeflow.git
cd vibeflow
go install ./cmd/vibeflow
```

运行 `vibeflow --version`。如果找不到程序，检查 `go env GOBIN`，为空时查看 `go env GOPATH` 下的 `bin` 目录。源码构建可能显示 `dev`。想先看完整流程可直接跑[隔离示例](../examples/quickstart/README.md)。

### 3.2 在一个项目里接入（约 2 分钟）

```bash
cd /path/to/your-project
vibeflow init                # 预演：空项目预览 17 个文件（退出码 2）
vibeflow init --yes          # 确认创建

# 填项目约束：只写长期有效、跨任务必须遵守的，例如"只用标准库""错误信息用中文"
$EDITOR .vibeflow/constraints.md

# 提交一次：new 要把当前 HEAD 记成核验基线 base
git add -- .vibeflow .agents/skills/vibeflow AGENTS.md
git diff --cached --stat
# 核对暂存区后提交
git commit -m "chore: 接入 vibeflow"
```

> `init` 只创建缺失文件。已有 `AGENTS.md` 时按提示合并 `.vibeflow/AGENTS.snippet.md`。升级时可在新目录运行 `init --yes`，对比模板、指令和技能后选择性合并，保留项目定制。

### 3.3 第一个变更：轻档（10 分钟）

```bash
vibeflow new "修正登录失败提示" --level light --as 你的名字
```

复制 `new` 输出的实际目录，每次只传入一条路径。Bash 下设置 `d='.vibeflow/changes/CHG-20261120-7F3A2C-修正登录失败提示'`，PowerShell 用 `$d='实际目录'`。不要用通配符选择变更。打开其中的 `task.md`，保留生成的编号和基线，将 JSON 中的 `scope` 改为 `["internal/auth/"]`。以下内容仅作格式示例，自检、证据与归宿都要按实际执行结果填写。

````markdown
## 做什么
密码错误时提示"账号或密码不正确"，不再出现 500。

## 怎么算做到
### AC-001
- **判据**：当提交错误密码时，应返回 401 与上述文案。
- **反例**：仍返回 500，或文案泄露字段名。
- **验证**：`go test ./internal/auth -run TestLoginFail`
- **自检**：改动 auth.go:42 把 401 改成 500；观察测试报「期望 401 实际 500」；恢复后通过。
- **证据**：（实施后填真实输出）
- **归宿**：（实施后填 verified）

## 允许改哪
```text
internal/auth/
```

## 没验什么
- 未验证其他登录方式。

## 沉淀
- **行为变化**：错误密码返回 401
- **规格更新**：无（理由：不改变对外契约）
- **教训**：无
````

然后执行以下步骤。

```bash
vibeflow check-artifact "$d"
vibeflow approve "$d" --as 你的名字
# 实施、验证，填入真实证据、归宿和沉淀
vibeflow check-artifact --close "$d"
# 核对改动后再提交
```

**三条最容易踩的**：

- 判据必须写成 `### AC-001` 小节（写成 `- **AC-001**：` 列表项会在收口被拦）；
- 归宿四选一，`failed` 就是失败，不要写成 `not-run`；
- **这次改动如果会动 `go.mod` / `go.sum` / CI / 迁移 / 容器**，要把它们写进 `scope`，并在中档规格里写「高危变更」声明——否则收口会报 R25（越界）和 R24（高危没声明）。新项目第一次变更最容易踩这条。

### 3.4 中档（改既有行为、单模块）

```bash
vibeflow new "加健康检查接口" --level medium --as 你的名字
read -r -p '粘贴本次 new 输出的确切目录: ' d
cp .vibeflow/templates/medium/acceptance.md "${d:?请先指定变更目录}/"
```

要填两份：

- `spec.md`（11 节：目标/原话/术语/场景/FR/方案/授权范围/高危/约束与自由度/成功标准/影响与风险/未决）；
- `acceptance.md`（每条 AC 的判据、反例、验证、自检；再加「没验什么」）。

改了 `go.mod`、锁文件、CI、迁移、容器时，必须在 `spec.md` 写 `## 6.1 高危变更` 逐条声明，否则收口报 R24。

### 3.5 重档（多阶段交付 / 跨模块依赖 / 有第二个人接手）

```bash
vibeflow new "库存预占与确认" --level heavy --as 你的名字
read -r -p '粘贴本次 new 输出的确切目录: ' d
cp .vibeflow/templates/medium/acceptance.md .vibeflow/templates/heavy/design.md .vibeflow/templates/heavy/tasks.md "${d:?请先指定变更目录}/"
```

**先想清楚要不要用重档**：文档量约为实现的 2 倍。只有同时满足"每阶段能独立上线""模块间有先后依赖""真有人按 STEP 分工"才值；4 个接口的内存服务用中档就够。

重档收口时还要写 `delta.md` 并合并进 `.vibeflow/specs/<capability>/`，**改两个文件**：
`spec.md` 把 FR 正文更新为现状、并在该 FR 下留一行只含编号的索引；`history.md` 追加一条
「改前 / 改后 / 不变量 / 详情」，记下这条 FR 从什么变成了什么。

### 3.6 让 agent 按流程做（推荐）

接入后项目里有三层入口，按宿主能力选一个：

| 你的宿主 | 入口 |
|---|---|
| 支持 skills | `.agents/skills/vibeflow/SKILL.md`（自动发现） |
| 支持 AGENTS.md | `AGENTS.md` |
| 都没有 | 直接让 agent 读 `.vibeflow/commands/01-需求.md` |

[Codex、Claude Code 和其他工具的具体配置](05-agent-workflow.md)见接入说明。之后你只需要说需求，agent 按 `01-需求 → 02-契约 → 03-实施 → 04-核验` 走；你在两个点介入：**确认需求草案**、**执行批准与确认收口**。

### 3.7 日常节奏

```text
new → 写规格 → check-artifact（写作）→ approve → 实施 → 填证据/归宿 → check-artifact --close → 提交
```

改承诺（判据、反例、验证、scope）要重新 `approve`；填证据、自检、归宿、沉淀、勾选 STEP 不会让批准失效。

## 4 常见问题

**Q：刚 `new` 完跑检查，报 R13 / R7 / R23，是不是坏了？**
不是。那是"还没填"的信号：R13 说 frontmatter 的 scope 与正文清单不一致，R7 说归宿为空，R23 说沉淀没填。填完就消失。

**Q：批准后我改了判据，报 `R20 批准已失效`？**
这是设计。改承诺就必须重新批准：`vibeflow approve <目录> --as <人>`。只填证据/归宿/自检不会失效。

**Q：证据怎么写成多行？**
冒号后换行、缩进写即可（围栏也行）：

```markdown
- **证据**：
  ```text
  ok  your/module  0.31s
  PASS
  ```
```

**Q：某条判据这次没验，怎么写？**
归宿写 `not-run`，并写原因——推荐直接写在归宿行：`` `not-run`（理由：本机没有 PHP 环境） ``。`waived` 同理。

**Q：检查在我自己的项目里报"这不是 vibeflow 仓库"？**
`check-docs` 只检查 vibeflow 自身。项目里用 `check-artifact`。

**Q：我在 `.vibeflow/changes/` 里随便挑一条旧变更跑 `--close`，报了一堆 R15/R25，是不是坏了？**
不是。变更记录是**历史快照**，收口检查只对**在途变更**有意义：`base` 之后的每一次提交都会被算进改动范围，所以旧变更会看到后续所有改动（R25），早期记录还可能是没有 `base` 的旧格式（R15）。**不要重跑历史变更的收口**；要看当时怎么验的，直接读它的「证据」与「归宿」。

**Q：规则太多，记不住。**
不用记。日常只会撞到五条：R7（归宿没填）、R13（scope 两处不一致）、R20（改承诺要重批）、R24（高危没声明）、R25（改了 scope 外）。完整清单只在一处维护：[工件与 ID 规范 §8](./00-artifacts-and-ids.md)。

**Q：想删掉一个变更？**
还没批准：直接删目录。已批准/已收口：不要删，留作历史——它是证据链的一部分。

**Q：能改模板或指令吗？**
能。它们是项目资产，改了会随项目走。但 `new` 生成骨架用的是二进制内嵌模板，改 `.vibeflow/templates/` 只影响你手工复制的那份。

## 5 速查表

```bash
# 接入
vibeflow init --yes
git add -- .vibeflow .agents/skills/vibeflow AGENTS.md
git diff --cached --stat
# 核对暂存区后提交
git commit -m "chore: 接入 vibeflow"

# 新变更（三档选一）
vibeflow new "标题" --level light  --as 我
vibeflow new "标题" --level medium --as 我
vibeflow new "标题" --level heavy  --as 我

# Bash 中粘贴本次 new 输出的确切目录
read -r -p '变更目录: ' d
# 中档和重档补 acceptance.md，重档再补 design.md 和 tasks.md
cp .vibeflow/templates/medium/acceptance.md  "${d:?请先指定变更目录}/"
cp .vibeflow/templates/heavy/design.md       "${d:?请先指定变更目录}/"
cp .vibeflow/templates/heavy/tasks.md        "${d:?请先指定变更目录}/"

# 写作检查（填规格时反复跑）
vibeflow check-artifact "$d"

# 批准
vibeflow approve "$d" --as 我

# 收口检查（提交前必须零阻断）
vibeflow check-artifact --close "$d"

# 工具自身一致性（只在 vibeflow 仓库里用）
vibeflow check-docs
```

**退出码**：`0` 通过（提示级不阻断）· `1` 有阻断 · `2` 用法/环境错误，或 `init` 有待确认的创建项。

## 6 术语速查

| 术语 | 一句话 |
|---|---|
| 变更 `CHG-YYYYMMDD-XXXXXX` | 一次改动，一个目录 |
| `FR-xxx` | 一条需求，"当…时，应…" |
| `AC-xxx` | 一条验收判据，必须可观察、可自检 |
| 归宿 | `verified` / `failed` / `waived` / `not-run` |
| `scope` | 授权范围，frontmatter 与正文两处必须一致 |
| `base` | 变更创建时的 HEAD，核验比范围的基线 |
| `contract.json` | 批准时写入的摘要，改承诺即失效 |
| `delta.md` | 落文档的增量：ADDED / MODIFIED / REMOVED |
| living spec | `specs/<capability>/spec.md`：系统现在的行为契约 |

完整定义见 [`docs/glossary.md`](glossary.md) 与 [`docs/00`](00-artifacts-and-ids.md)。