---
{"id": "CHG-20261101-SAMPLE", "level": "light", "base": "df1fb37", "scope": ["src/a.go"], "created": "2026-11-09"}
---

# CHG-20261101-SAMPLE 范围双写不一致

## 做什么

frontmatter 写 src/a.go，正文写 src/b.go。

## 怎么算做到

- **AC-001**：当比对两处范围时，应发现不一致。
- **反例**：两处不同却被放行。
- **验证**：`go run ./cmd/vibeflow check-artifact corpus/violations/R13-scope-mismatch.md`

## 允许改哪

```text
src/b.go
```
