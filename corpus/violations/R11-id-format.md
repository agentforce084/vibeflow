---
{"id": "CHG-20261101-SAMPLE", "level": "light", "base": "df1fb37", "scope": ["src/a.go"], "created": "2026-11-10"}
---

# CHG-20261101-SAMPLE 引用位置的编号写法违规

## 做什么

故意在**引用位置**使用错误写法：方括号里写 `[FR001]`、标题里写 `### AC-1`。
正文里提到 `chg001` 这类临时文件名不应触发（那是另一个语料的职责）。

## 怎么算做到

- **AC-001**：当查看 `[FR001]` 时，应发现编号缺短横线。
- **反例**：`[FR001]` 这种写法被当成合法引用。
- **验证**：`go run ./cmd/vibeflow check-artifact corpus/violations/R11-id-format.md`

## 允许改哪

```text
src/a.go
```
