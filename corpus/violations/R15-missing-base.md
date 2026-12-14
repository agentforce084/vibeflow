---
{"id": "CHG-20261101-SAMPLE", "level": "light", "scope": ["src/a.go"], "created": "2026-11-09"}
---

# CHG-20261101-SAMPLE 缺少基线提交

## 做什么

frontmatter 里没有 base，核验无法确定比对起点。

## 怎么算做到

- **AC-001**：当核验这条变更时，应因为找不到 base 而拒绝。
- **反例**：没有 base 也能开始核验。
- **验证**：`go run ./cmd/vibeflow check-artifact corpus/violations/R15-missing-base.md`

## 允许改哪

```text
src/a.go
```
