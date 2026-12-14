---
{"id": "CHG-20261101-SAMPLE", "level": "light", "base": "df1fb37", "scope": ["src/a.go"], "created": "2026-11-10"}
---

# CHG-20261101-SAMPLE 带 BOM 的工件

## 做什么

演示 R12：文件以 UTF-8 BOM 开头。

## 怎么算做到

### AC-001

- **判据**：当 A 时，应 B。
- **反例**：不是 B。
- **验证**：`true`

## 允许改哪

```text
src/a.go
```