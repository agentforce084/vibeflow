---
{"id": "CHG-20261101-SAMPLE", "level": "light", "base": "df1fb37", "scope": ["src/a.go"], "created": "2026-11-10"}
---

# CHG-20261101-SAMPLE 自由文本里的编号样式不应报错

## 做什么

正文提到 `chg001`、`/tmp/chg001.err`、`head -c3`、`step 2>&1`——都不是编号引用，
不应触发 R11。这条语料是**正例**：它必须零发现。

## 怎么算做到

- **AC-001**：当运行检查时，应零发现，退出码为 0。
- **反例**：把临时文件名当编号报阻断。
- **验证**：`go run ./cmd/vibeflow check-artifact corpus/violations/R11-free-text-is-fine.md`

## 允许改哪

```text
src/a.go
```
