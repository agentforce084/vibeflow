# agent 指令层

> 本文解释 `.vibeflow/commands/` 是什么、什么时候读、与 Spec Kit 的关系。
> 具体步骤在指令文件里，本文不复述。

## 它解决什么

vibeflow 的 CLI 只做三件事：建骨架、比摘要、跑检查。它不接模型、不跟你讨论。
「讨论 → 写 spec」这一半原来没有固定动作，每个 agent 只能临场发挥。

指令层把这一半固定下来：5 份 Markdown，按阶段读，只调用现有的 5 个 CLI 命令。

## 文件与时机

| 指令 | 什么时候读 | 产物 |
|---|---|---|
| `00-约束.md` | 首次接入、约束变化 | `.vibeflow/constraints.md` |
| `01-需求.md` | 用户给了新需求 | **谈拢后**一次性成文：FR / AC 草案 + 推荐方案（过六条设计标准与自我反问）与影响面；讨论期只推进当前问题（不写文件） |
| `02-契约.md` | 草案已确认 | `spec.md` + `acceptance.md`（重档加 `design.md` / `tasks.md`），然后请用户 `approve` |
| `03-实施.md` | 已批准 | 代码 + 每条 AC 的证据 |
| `04-核验.md` | 实施完成 | 归宿 + 沉淀 / `delta.md` + 干净的 `--close` |

用户只做两件事：**确认需求草案**、**执行批准/确认收口**。其余由 agent 按指令做。

## skill 入口

`init` 还会装 `.agents/skills/vibeflow/SKILL.md`：这是给支持 skills 的宿主的薄入口，
只做指路和三条硬规则，正文仍在 `.vibeflow/commands/`。不复制正文，避免两处漂移。

不支持 skills 的宿主仍可从 `AGENTS.md` 或直接读 `.vibeflow/commands/` 进入。

## 内容什么时候写

- `01` 阶段只在对话里起草，不建文件；
- `02` 阶段建目录、填 `spec.md` / `acceptance.md`——**内容必须在 `approve` 之前写完**；
- 批准后只填证据、归宿、沉淀；改判据/反例/scope 会让批准失效（R20）；
- `04` 阶段写沉淀，`specs/` 有变化就写 `delta.md` 并手工合并。

## 与 Spec Kit 的关系

借了：

- 命令的结构：User Input → Outline → Steps → Guidelines；
- 阶段划分：specify → clarify → plan → tasks → implement → analyze；
- 澄清先于写作：先问会改变 FR/AC 的空白，再动笔；
- 每条命令有完成判据，而不是"写个 spec 吧"。

没借：

- 每个 agent 一套斜杠命令（Claude / Cursor / Copilot 分别安装）；
- 脚本、扩展、hooks 机制；
- `User Story` 层级——vibeflow 追溯到 `AC`，不增加 story 层；
- 英文措辞与模板正文。

明细见 [借鉴台账](./template-sources.md) 与 [ADR-0003](./decisions/ADR-0003-agent-指令层.md)。

## 在编码工具中接入

先在目标项目运行 `vibeflow init` 预演，再运行 `vibeflow init --yes`。项目已存在 `AGENTS.md` 时，检查并手动合并 `.vibeflow/AGENTS.snippet.md`。在新会话开始时，让 agent 先说明读到了哪些项目约束，再交付任务。

### Codex

从目标仓库打开 Codex。检查初始化生成的 `.agents/skills/vibeflow/SKILL.md`。可按 [Codex 技能文档](https://learn.chatgpt.com/docs/build-skills) 显式调用技能，例如：

```text
$vibeflow 先阅读项目约束。我要调整状态文案，请先跟我确认验收方式，不要开始改代码。
```

### Claude Code

如需在项目的 `CLAUDE.md` 中显式引用项目约束，可按 [Claude Code 的导入说明](https://code.claude.com/docs/en/memory) 在现有内容中单独添加一行，保留原有规则。已经加载同一文件时无需重复导入。

```text
@AGENTS.md
```

启动项目会话后让它概述 `.vibeflow/constraints.md`，并说明何时需要你批准。`init` 不会修改 `CLAUDE.md`。

### 其他工具或未发现技能时

直接要求工具先读 `AGENTS.md` 和 `.vibeflow/commands/01-需求.md`。任何宿主都需要自己具备读文件和执行 CLI 的权限。核对规格和允许修改的路径后，由你运行 `vibeflow approve "实际变更目录" --as 你的名字`。

## 怎么用

接入后 `AGENTS.md` 已经指路。最省事的方式是直接把需求告诉 agent：

```text
给我加一个健康检查接口
```

agent 会按 01 → 02 走；写完规格后请你批准；批准后按 03 → 04 走。
想手动触发，就说：**读 `.vibeflow/commands/01-需求.md`，按它做**。

## 边界

- 指令是纯 Markdown，没有可执行逻辑，也不会被 `check-artifact` 校验质量；
- 不同宿主 agent 读取方式不同，指令层不绑定具体 agent；
- 不新增 CLI 命令，不接模型，不改变 vibeflow 的定位。
