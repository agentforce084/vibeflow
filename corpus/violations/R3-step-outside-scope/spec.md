---
{"id": "CHG-20261101-SAMPLE", "level": "heavy", "base": "df1fb37", "scope": ["internal/auth/"], "created": "2026-11-13"}
---

# CHG-20261101-SAMPLE 步骤声称改授权范围外的文件

## 2 需求

### FR-001 限流（P1）

当同一 IP 第 11 次请求时，应返回 429。

- **反例**：第 11 次仍进入密码校验。
- **为什么是 P1**：主路径。

## 4 授权范围

```text
internal/auth/
```
