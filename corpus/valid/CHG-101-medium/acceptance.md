# 验收判据：CHG-20261101-SAMPLE 登录限流

## 功能验收

### AC-001 · 覆盖 FR-001

- **判据**：当同一 IP 第 11 次请求时，应返回 429。
- **验证**：`go test ./internal/auth/...`
- **证据**：ev:demo01
- **归宿**：`verified`

## 成功验收

### AC-002 · 覆盖 SC-001

- **判据**：当以 10 倍峰值流量压测同一 IP 场景时，正常用户登录成功率应 ≥ 99%。
- **验证**：`go test ./internal/auth/... -run TestPeakLoad`
- **证据**：ev:demo02
- **归宿**：`verified`