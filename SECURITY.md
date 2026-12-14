# 安全策略

vibeflow 会在**别人的仓库**上运行——审查 PR / 他人的分支是它的核心用法。
所以它把"输入不可信"当成前提：工件、`frontmatter`、路径都可能由别人写。

## 报告漏洞

**请不要在公开 Issue 里贴利用细节。**

优先使用 [GitHub 私密漏洞报告](https://github.com/agentforce084/vibeflow/security/advisories/new)。
如果入口尚未启用或无法访问，请仅提交标题为「请求安全联系渠道」的 Issue，正文不含技术细节，等待维护者提供私密联系渠道。

Report privately using the link above. If unavailable, request a private contact channel in an issue without disclosing details.

请尽量附上：受影响版本（`vibeflow --version`）、最小复现步骤、影响范围、你的判断。

## 支持的版本

| 版本 | 状态 |
|---|---|
| 最新发布 tag | 接受修复 |
| 更早的 tag | 只接受"请先升级"的建议 |

## 攻击面与现有加固

| 面 | 现有处理 |
|---|---|
| `base` 来自工件 `frontmatter`（不可信） | 只接受 7–40 位十六进制，并让 git 确认它确实是一个**提交**；原始值绝不直接当参数传给 git（防选项注入，如 `--output=<路径>`） |
| 符号链接 | 工件读取拒绝符号链接；`contract.json` 是链接时拒绝写入；`init` 把链接算作"已存在" |
| 超大文件 | 单个工件读取上限 8 MiB |
| git 不可用 / 不在仓库内 | `R15`/`R24`/`R25` 播报「跳过级」，收口返回非零退出码——**不伪装成通过** |
| 执行外部命令 | 只用 `exec.Command` 直接传参，不经过 shell，不做字符串拼接 |
| 第三方依赖 | 仅依赖 Go 标准库，发布依赖编译工具链和 GitHub Actions |
| 网络 | 不发起任何网络请求，无遥测 |

## 不在威胁模型内

- 本机已经失陷（攻击者能直接改二进制或 `PATH` 里的 `git`）；
- `git` 自身的漏洞；
- 工件内容的**语义**是否真实（工具只做形态检查，真实性靠独立评审——这是设计边界，不是缺陷）。

## 发现漏洞之后

会先修、再在 [CHANGELOG](CHANGELOG.md) 里记录影响范围与升级建议；
在修复可用之前不公开细节。