# ADR-0003 agent 指令层

- **状态**：已采纳（CHG-033，2026-11-14）
- **背景**：vibeflow 的 CLI 只有检查与批准，没有"agent 怎么一步步做"的固定动作。
  每次换会话都要重新解释流程，产物结构随 agent 漂移。
- **范围**：只涉及 agent 的作业步骤，不改变检查规则、不新增命令。

## 决定

在项目里安装 `.vibeflow/commands/` 指令层，共 5 份中文 Markdown：

| 指令 | 对应阶段 |
|---|---|
| `00-约束.md` | 项目约束（constitution） |
| `01-需求.md` | ① discover + clarify |
| `02-契约.md` | ② contract（含 plan / tasks） |
| `03-实施.md` | ③ execute |
| `04-核验.md` | ④ verify + ⑤ fold back |

指令只调用现有的 `new / check-artifact / approve`，不新增 CLI 命令，不接模型。

## 候选与理由

- **A：为每个 agent 生成斜杠命令**（Claude / Cursor / Copilot 各一套）。
  否决：每多一个 agent 就多一套安装逻辑，`adapters` 开始含逻辑；单人使用不需要。
- **B：一份与 agent 无关的 Markdown，装在项目里**（已选）。
  `init` 从内嵌模板复制到 `.vibeflow/commands/`，`AGENTS.md` 指路。
- **C：写进 README**。
  否决：README 是给人看的，不是给 agent 按步骤执行的；而且会越来越长。

## 与 Spec Kit 的关系

借鉴其 `templates/commands/*.md` 的结构（User Input / Outline / Steps / Guidelines）
与阶段划分（specify → clarify → plan → tasks → implement → analyze），改写为中文、
按 vibeflow 的五阶段与三档位组织。不搬脚本、扩展、逐 agent 集成。

## 后果

- 好：换 agent 只换读文件的人，不换文件；产物结构可复现。
- 代价：指令文件可能随 CLI 演进而过期；指令质量无法机械校验，靠评审。
- 回退：删除 `commands/` 与 `AGENTS.md` 对应段落，恢复纯人工流程。

## 未决

- `new` 是否直接生成全档位骨架（减少 02 里的手工复制）——留给后续变更。
