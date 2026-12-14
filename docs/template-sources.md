# 借鉴台账：三家模板的节级对照

> 本文件回答一个问题：**我们模板里的每一节，为什么长这样。**
> 半年后想删某一节时，先看这里——它可能不是冗余，而是从别人的失败里学来的。
>
> 方法见规范第 9 节：**抽取 → 归一化 → 丢掉来源**。不 vendor 上游文件，只保留判断。

## 1. 来源与版本

| 来源 | 获取方式 | 文件 | 摘要（sha256 前 12 位） |
|---|---|---|---|
| Spec Kit | `spec-kit-main.zip` | `templates/spec-template.md` | `3945437fc35c` |
| | | `templates/plan-template.md` | `dfba43da2b2a` |
| | | `templates/tasks-template.md` | `1e448e915346` |
| OpenSpec | `OpenSpec-main.zip` | `schemas/spec-driven/templates/spec.md` | `1cccfb573f03` |
| | | `schemas/spec-driven/templates/tasks.md` | `fa67d99fb4a9` |
| Kiro | 官方文档页另存（闭源，无仓库） | `Requirements-First … html` | `4e49eb8dbc75` |
| Spec Kit（命令层） | 仓库 `templates/commands/*.md` | 只借结构，不复制正文 | — |

**局限**：zip 下载无法确定 commit，只能保证"看过的是这几份字节"。若日后要精确复现，用上面的摘要比对。

## 2. 全部决定一览

| # | 上游节 | 服务于 | 借否 | 我们的处理 |
|---|---|---|---|---|
| S1 | User Scenarios（P1/P2/P3 + 独立测试） | ① | ✅ | 优先级挂到 `FR` 上，不引入 story 层 |
| S2 | Given/When/Then 验收场景 | ①④ | ✅ | 换成 EARS 句式（见 K1） |
| S3 | Edge Cases | ① | ✅ | 并入 `AC` 的「反例」 |
| S4 | Functional Requirements `FR-001` | ① | ✅ | 原样 |
| S5 | `[NEEDS CLARIFICATION]` | ① | ✅ | 变成规则 9：未决 ≤ 3 |
| S6 | Key Entities | ② | ⚠️ | 仅重档，且并入 design |
| S7 | Success Criteria `SC-001` | ①④ | ✅ | 原样，要求可度量 |
| S8 | Assumptions | ① | ✅ | 仅中/重档 |
| S9 | plan 的 Constitution Check | ② | ❌ | 我们的约束走 policy 投影，不走自查清单 |
| S10 | tasks 的 Phase 分组 | ③ | ✅ | 变成 `STEP` 的分组标题 |
| S11 | tasks 的 `[P]` 并行标记 | ③ | ✅ | 原样 |
| S12 | tasks 的 `[US1]` 标签 | ③ | ❌ | 改用 `covers: [AC-00x]`，更细 |
| S13 | tasks 的精确文件路径 | ③④ | ✅ | 原样，是范围检查的前提 |
| S14 | tasks 的 Checkpoint | ③④ | ✅ | 升级为阶段闸门 `PH`（暂不实现，先留行） |
| S15 | tasks 的复选框 `- [ ]` | ④ | ⚠️ | 保留形式，但勾选必须附证据 ID |
| S16 | tasks 的 MVP First / 增量交付 | ③ | ⚠️ | 只借"停在这里验证"的纪律 |
| O1 | `ADDED / MODIFIED / REMOVED / RENAMED` | ⑤ | ✅ | 原样，语法归一化 |
| O2 | `### Requirement` + `#### Scenario` | ①⑤ | ✅ | 借结构，**加 ID** |
| O3 | `WHEN / THEN / AND` | ①④ | ✅ | 与 K1 合并成一套句式 |
| O4 | `## Purpose`（每个 capability 一句） | ⑤ | ✅ | 原样 |
| O5 | `specs/<capability>/spec.md` 目录 | ⑤ | ✅ | 已采用 |
| O6 | `changes/` + `archive/` | ③⑤ | ✅ | 已采用 |
| O7 | 变更目录四件套（proposal/design/tasks/delta） | ②③⑤ | ⚠️ | 去掉 proposal，并入规格的目标节 |
| K1 | EARS `WHEN … THE SYSTEM SHALL …` | ①④ | ✅ | 中文化："当…时，系统应…" |
| K2 | requirements / design / tasks 三段 | ②③ | ⚠️ | 只重档分三段，中档两件 |
| K3 | 每段结束人工确认 | ②④ | ✅ | 正是我们的批准与闸门 |
| K4 | design 含时序图 / 数据模型 | ② | ⚠️ | 仅重档 |
| K5 | "标记可选任务" | ③ | ❌ | 可选 = 范围模糊，不借 |

## 3. 几个关键判断的理由

### S1 借优先级，不借 story 层

Spec Kit 的结构是 `User Story → Acceptance Scenarios`，优先级挂在 story 上。我们要追溯，追溯的颗粒度是 `AC`，而上游用 story 分组。

如果照搬，结构会变成三层：`Story → FR → AC`。多一层就多一处要同步，而 story 本身不产生证据。

**所以：优先级作为 `FR` 的一个属性（P1/P2/P3），不新增层级。** 需要"这个变更最小可交付到哪"时，看最高的 P 级是否全部 `verified` 即可。

### S12 不借 `[US1]` 标签

`[US1]` 只说明"这个步骤属于哪个故事"，说不清"它兑现了哪条承诺"。

`covers: [AC-001]` 直接连到验收判据，比 story 细一级，且能被规则 2 机械检查（每条 AC 至少被一个 STEP 覆盖）。**能机械检查的关联，优先于只能给人看的关联。**

### S14 Checkpoint 是我们唯一缺的东西

上游每个 Phase 后面都有 `**Checkpoint**: …`，一句话说明"到这里应该能独立验证什么"。

这正是你提的"阶段性校验"。它在我们这里升级为 `PH` 阶段闸门（三选一结论），但**意义相同：在跑远之前先停下来确认方向**。

暂时不实现机制，但模板里要留这一行——否则以后加会漏掉已有的变更。

### S15 复选框：保留形式，改掉语义

上游的 `- [ ] T012 …` 勾上就算完成。这是自证。

我们保留复选框（人读起来最直观），但语法强制要求勾选时附证据：

```markdown
- [x] STEP-003 实现限流中间件 (ev:7c1b02)
- [ ] STEP-004 补并发测试
```

规则：**打了 `[x]` 却没有证据 ID 的，视为 `not-run`**，不是 `verified`。形式不变，语义反过来了。

### O2 借结构，但必须加 ID

OpenSpec 的 `### Requirement: <名称>` 靠标题文本匹配（去空格比对），没有编号。

这个设计对"人写"很友好，对"机器追溯"是灾难——改一个字，历史证据就断了。

**所以：`### FR-001 <标题>`，标题可改，编号不许改。** 这是我们对上游最重要的一处修改。

### K1 EARS 要中文化，不能直译

上游句式：`WHEN <条件> THE SYSTEM SHALL <义务>`。

直译是"当<条件>时，系统应当<义务>"——语法没错，但读起来是翻译腔。中文习惯是**条件在前、结果在后，且省略主语**：

```text
当同一 IP 第 11 次请求登录时，返回 429，并带 retry_after。
```

比"当…时，系统应当返回…"短三分之一。模板里给的是这个句式，不是英文结构的影子。

### S9 不借 Constitution Check

Spec Kit 在 plan 阶段有一节"对照宪法自查"。这是 prompt 里的自我声明，**没有任何机械保证**。

我们的约束走 policy 投影：每条 `C-` 绑定一个可执行检查或一个显式豁免。自查清单看着专业，但它正是本项目要消灭的那种"检查过了"的假象。

## 4. 三家共同的四个缺口（我们的增量）

| 缺口 | 三家都没做 | 我们的处理 |
|---|---|---|
| ID 没有消费方 | `FR-001` 只是给人看的编号 | 规则 1/2/14 消费它；evidence 挂在 AC 上 |
| 批准没有绑定 | 改完 spec 没人知道批准失效 | 摘要失效机制 |
| 范围没有声明 | 没有 `modify_paths` 概念 | `scope` + 规则 3/13 |
| 漂移没有检测 | 只在文档层面查一致性 | 归属制 + 契约漂移 |

这四条是产品存在的理由。其余 90% 都从上面借来。

## 5. 落地结果

| 模板 | 来自 | 落地时做了什么 | 状态 |
|---|---|---|---|
| 轻档 `task.md` | — | 三家都没有对应形态，是本项目独有的压缩 | ✅ |
| 中档 `spec.md` | S1–S8 + K1 | 需求按 FR 编号、EARS 中文句式、反例必填；未引入 story 层 | ✅ |
| 中档 `acceptance.md` | O2/O3 | AC 编号 + 可执行验证方式 + 归宿四值 | ✅ |
| 重档 `design.md` | 结构取 O（Context/Goals/Decisions/Risks），技术清单取 S（Technical Context），阶段取 K | **S9 换掉了**：Constitution Check 从"我确认符合"改成"用哪条检查证明"，写不出检查的只能标"仅评审" | ✅ |
| 重档 `tasks.md` | S10–S16 | 保留 Phase/`[P]`/精确路径/Checkpoint；`[US1]` 换成 `covers:[AC-xxx]`；勾选必须附证据 | ✅ |
| 重档 `delta.md` | O1–O4 | ADDED/MODIFIED/REMOVED + Scenario；标题用 `FR-101` 而非纯文本名 | ✅ |
| 重档 `contract.example.json` | — | 只是形状示例，真实契约由引擎在 M4 生成 | 示例 |

### 抄的时候守住的三条

1. **能删的就不改**：`rules.json` 的 `title`、中档的 `plan.md` 都是直接删掉，而不是把两处改一致。
2. **能加的才加**：我们只加了三样东西——`base`、`covers`、`PH`。其余全是上游已有结构。
3. **语义变了要写清**：`Checkpoint` 从"提示"升级成"闸门"，`Constitution Check` 从自证改成举证，都在模板注释里写明了为什么。

## 6. 没做的事

- 没有把上游文件放进仓库（按 §9 约定）；
- 没有采用 Kiro 的 `.specs/` 目录（我们统一用 `.vibeflow/`）；
- 没有实现 `PH` 阶段闸门与 `G` 目标层（ADR-0001 决定先手工跑）；
- 没有评估上游的提示词质量——那是 M2 之后用回归语料验证的事。

## 7. Spec Kit 命令层（CHG-033）

模板层此前借的是"写什么"，命令层借的是"怎么让 agent 写"。来源是仓库里的
`templates/commands/*.md`，这次借了结构、没搬正文。

| 借了什么 | 用在哪 |
|---|---|
| 命令文件的结构：`User Input → Outline → Steps → Guidelines` | `.vibeflow/commands/*.md` |
| 阶段划分：specify → clarify → plan → tasks → implement → analyze | 压成 01 需求 → 02 契约 → 03 实施 → 04 核验 |
| 先澄清再写作：只问会改变 FR/AC 的空白 | `01-需求.md` |
| 讨论期不整篇输出：每轮只推进当前问题，谈拢后一次性成文 | `01-需求.md` 的「节奏」节与「禁止」节、`AGENTS.md` 硬规则 |
| 每条命令有完成判据 | 五份指令的「完成判据」节 |

> 「讨论期不整篇输出」这一行不是从 Spec Kit 借来的，是**真实使用反馈**：原模板让 agent
> 在 01 阶段每轮重列完整方案（FR/AC/影响面/待确认清单），用户明确要求改成"没谈拢前只推进当前问题"。
> 落地方式不是加一条禁令了事，而是给 `01-需求.md` 补了「节奏」节：**九步是一次完整梳理、不是一轮的输出模板**，
> 并给出"谈拢"的可判定信号与每轮自问。登记在这张表里，是因为它与上面几行同属"怎么让 agent 写"。
> 删它之前先看 CHANGELOG 里那条需求是怎么来的。

| 没借什么 | 为什么 |
|---|---|
| 每个 agent 一套斜杠命令（`.claude/commands`、`.cursor/…`） | 项目不做插件与多客户端适配 |
| 脚本、hooks、扩展机制 | `adapters/` 只能是文件，不能含逻辑 |
| `User Story` 层级 | 追溯颗粒度是 `AC`，多一层就多一处同步 |
| 原文照搬 | 中文优先；只借结构，正文按本项目的阶段与命令重写 |

**局限**：指令是纯 Markdown，没有机械校验；写得对不对靠评审。

## 8. 2026-11 复核：Spec Kit v1.4.0 / OpenSpec v2.0.0（CHG-034）

| 上游 | 版本 | 复核日期 | 来源 |
|---|---|---|---|
| Spec Kit | v1.4.0 | 2026-11-14 | https://github.com/github/spec-kit/releases/tag/v1.4.0 |
| OpenSpec | v2.0.0 | 2026-11-14 | https://github.com/Fission-AI/OpenSpec/releases/tag/v2.0.0 |

上游在这两个版本里变化很大：Spec Kit 从单一路径扩成 SDD / bug / idea assessment 三种流程，
新增 Converge、Analyze、Checklist、skills 调用、extensions/presets/bundles；OpenSpec 2.0
把技能统一装到 `.agents/skills/`，移除了 `/opsx:*` 斜杠命令，保留 validate/archive/schemas/stores。

### 这次补抄的

| 上游经验 | 落在哪 |
|---|---|
| skills 作为 agent 入口（OpenSpec `.agents/skills/`；Spec Kit skills 调用） | `init` 安装 `.agents/skills/vibeflow/SKILL.md` 薄入口，正文仍在 `.vibeflow/commands/` |
| Converge：实现与意图对账、循环到收敛 | `04-核验.md` 的 Converge 段 |
| Analyze / Checklist：跨工件一致性与需求质量清单 | `02-契约.md` 的「契约自查清单」 |
| Bug 流程：assess → fix → test | `01-需求.md` 的「如果这是 bug」分支 |

### 仍然不抄的

| 上游能力 | 不抄的理由 |
|---|---|
| Profiles / schemas / stores / workspaces | 单人单仓库，配置面越大越难保持事实唯一 |
| Extensions / presets / bundles / catalogs / MCP | 平台化能力，会冲破「不超过 6 个命令、adapters 只是文件」 |
| 逐 agent 斜杠命令 / 30+ 工具适配 | 一个 `.agents/skills/` 入口 + `AGENTS.md` 足够 |
| OpenSpec 的 fluid / 无阶段闸门 | 与 vibeflow 的批准绑定、收口门直接冲突 |
| 严格 delta / task 校验 | 先记录为差距，等真实使用撞到再补 |

### 已知差距（未补）

- `ParseDelta` 只抓 `### FR-xxx` 编号，不校验需求块、场景、`（原：…）`；OpenSpec 的 validate 更严；
- 勾选 STEP 是否附证据没有规则检查；
- `new` 仍用内嵌模板，不读项目里的 `.vibeflow/templates/`（CHG-029 已记为边界）；
- 没有归档目录约定。
