# 在隔离仓库中跑一次变更

从源码目录执行以下命令，需要 Git、Bash 和 Go 1.21+。Windows 请用 **Git Bash**。已安装 CLI 时，可以省去构建步骤，直接运行 `bash examples/quickstart/run.sh`。

```bash
mkdir -p dist
go build -o dist/vibeflow.exe ./cmd/vibeflow
TMPDIR="$PWD/dist" bash examples/quickstart/run.sh dist/vibeflow.exe
```

在 Linux 和 macOS 上也可以使用上面的文件名。脚本接受一个可执行文件路径，也可直接传入下载的二进制。默认临时目录若禁止创建 `.agents`，请像上面一样把 `TMPDIR` 指向可写目录。

脚本会在新目录执行 `git init`，创建一条本地基线提交，并模拟作者和审批人。它不会提交你所在仓库的文件，也不会推送。最后会打印保留的 `task.md` 路径，便于检查同目录的 `contract.json`。

| 观察点 | 预期 |
|---|---|
| 多路径批准、通配符检查 | 两次用法错误，退出码 2，未写入批准文件 |
| 以明确路径批准，再用 Git 检查文案 | 旧值未匹配，修改后得到 `status.txt:ready` |
| 暂时不填归宿 | R7 阻断，退出码 1 |
| 填入实际输出和 `verified` | 原批准仍然有效，收口返回 0，最后显示 `PASS` |

## 自己试一次

切到输出中「示例仓库」对应的目录。把 `task.md` 中的判据从 `ready` 改为 `done`，保留批准文件。把下面的示例路径替换成实际目录。

```bash
d='.vibeflow/changes/CHG-20261203-B7M2XP-更新状态文案'
vibeflow check-artifact --close "$d"
```

预期出现 R20。恢复判据后，在示例仓库根目录新建 `extra.txt` 再检查，预期出现 R25。真实项目由审核者确认承诺后批准，示例的自动批准仅适用于模拟仓库。

[脚本源码](run.sh) · [使用指南](../../docs/06-usage.md) · [English](../../README.en.md)
