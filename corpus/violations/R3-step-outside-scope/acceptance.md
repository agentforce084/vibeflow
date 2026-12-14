# 验收判据：CHG-20261101-SAMPLE

### AC-001 · 覆盖 FR-001

- **判据**：当同一 IP 第 11 次请求时，应返回 429。
- **验证**：`go test ./internal/auth/ -run TestLimit`
- **自检**：把期望状态码改成 200，测试应变红。
- **证据**：e
- **归宿**：`verified`
