---
name: vibeflow
description: 用 vibeflow 的规范驱动流程处理新需求、bug、规格、实施与核验。当用户在本项目提出改动、修复或新需求时使用。
---

# vibeflow

本项目的流程正文在 `.vibeflow/commands/`，按阶段读：

| 用户给你 | 先读 |
|---|---|
| 一条新需求 | `.vibeflow/commands/01-需求.md` |
| 需求已确认 | `.vibeflow/commands/02-契约.md` |
| 已批准 | `.vibeflow/commands/03-实施.md` |
| 实施完成 | `.vibeflow/commands/04-核验.md` |
| 首次接入 / 改约束 | `.vibeflow/commands/00-约束.md` |

硬规则：

- 不要跳过 `vibeflow approve`，也不要自己批准；
- 只改 `scope` 内的路径，越界停下；
- 每条 AC 必须有自检；归宿四选一，`failed` 不能写成 `not-run`。
