# 维护者发布指南

## 发布前

1. 检查 GitHub 仓库的 Actions 权限，确认允许工作流创建 Release。在仓库设置中启用 [Private vulnerability reporting](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/configure-vulnerability-reporting/configure-for-a-repository)，确认 [私密报告入口](https://github.com/agentforce084/vibeflow/security/advisories/new) 可用。
2. 按 [贡献指南](../CONTRIBUTING.md) 跑完构建、测试、文档和[示例](../examples/quickstart/README.md)。核对 MIT 署名，确认没有内部数据、个人路径、密钥、临时项目或本地二进制进入待发布文件。
3. 确定未使用的正式版本号 `vX.Y.Z`。更新 [CHANGELOG](../CHANGELOG.md)，核对破坏性变更和升级说明。确认目标提交已通过评审与 CI。

## 在本地试打包

从仓库根目录使用 Bash，Windows 可用 Git Bash。需要 Go、Git 和 `sha256sum` 或 `shasum`。

```bash
bash scripts/build-release.sh dev
```

输出在 `dist/dev/`，包括 6 个独立二进制和 `SHA256SUMS`。用正式版本号替代 `dev` 可测试版本注入，脚本不会创建标签或访问 GitHub。交叉编译只能验证构建，运行验证请在对应平台进行。

## 正式发布

维护者确认发布后，为已审核的提交创建并推送一个版本标签。[发布工作流](../.github/workflows/release.yml) 只接受 `vX.Y.Z` 正式版本，复用 [CI](../.github/workflows/ci.yml)，全绿后重新构建并执行 Linux amd64 示例，再调用 [GitHub CLI](https://cli.github.com/manual/gh_release_create) 创建公开 Release。**推送正式标签即触发发布**，推分支和本地构建都不会发布。

发布后检查：

- 到 [Releases](https://github.com/agentforce084/vibeflow/releases) 核对六个二进制、校验清单和版本说明。按[安装指南](06-usage.md)下载一个文件，校验后执行 `vibeflow --version`。
- 用全新环境运行 `go install github.com/agentforce084/vibeflow/cmd/vibeflow@vX.Y.Z`，替换为实际版本，再跑示例。
- 失败时先查看对应工作流和已有 Release 状态，避免重复发布或移动公开标签。
