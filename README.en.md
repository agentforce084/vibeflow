# VibeFlow

[中文](README.md) · [Runnable example](examples/quickstart/README.md) · [Downloads](https://github.com/agentforce084/vibeflow/releases) · [Security](SECURITY.md)

VibeFlow is a local Go CLI for developers who work with coding agents. It records what a reviewer approved, compares the Git working tree with the agreed scope, and checks that each acceptance criterion has an outcome. No model account or network service is required to run the CLI.

The CLI, generated templates, and full reference are in Chinese. Preserve field names and section headings when editing generated files. You can write the content in your own language.

## Try a complete change

In the source tree, run these commands with Git, Bash (Git Bash on Windows), and Go 1.21 or newer.

```bash
mkdir -p dist
go build -o dist/vibeflow.exe ./cmd/vibeflow
TMPDIR="$PWD/dist" bash examples/quickstart/run.sh dist/vibeflow.exe
```

[The script](examples/quickstart/run.sh) creates a disposable Git repository, commits a baseline there and changes a status message. Two usage errors and an R7 finding are intentional. The demo first rejects ambiguous input, then shows how a missing outcome blocks closure. It records actual test output and ends with `PASS` and the path to the task file. Review the adjacent `contract.json` to see the approved digest.

## Install

Download a binary and `SHA256SUMS` from the [same release](https://github.com/agentforce084/vibeflow/releases). Match your OS (`darwin` for macOS) and CPU (`amd64` for x86-64 or `arm64` for ARM64). Compare the exact file's SHA-256 using `sha256sum`, `shasum -a 256`, or PowerShell's `Get-FileHash`. Rename the verified binary to `vibeflow` (`vibeflow.exe` on Windows), make it executable on Unix and add its directory to PATH. Git is required for scope checks.

With Go, use `go install ./cmd/vibeflow` from source or install the published module directly.

```sh
go install github.com/agentforce084/vibeflow/cmd/vibeflow@latest
vibeflow --version
```

## Use it in a repository

1. Run `vibeflow init` to preview changes. Exit code 2 here means files await confirmation. Run `vibeflow init --yes` to create missing files. If `AGENTS.md` already exists, merge the generated snippet manually. Review the changes and commit a baseline before starting a task.
2. Run `vibeflow new "Update status" --level light --as Alex`. Copy the exact path printed by the command. Use `light` for one task file, `medium` for a spec with separate acceptance criteria, or `heavy` for staged changes with a design and tasks.
3. Fill in `task.md`. Keep the JSON `scope` aligned with the paths in the body. Specify an observable result, a counterexample, and a verification command. Have a reviewer inspect the commitments before approving.
4. Implement the change. Run the checks, record evidence and an outcome for each criterion, and document any remaining gaps. Run the closing check before committing.

```bash
# Bash example. Replace this path with the actual output from new.
d='.vibeflow/changes/CHG-20261203-B7M2XP-Update-status'
vibeflow check-artifact "$d"
vibeflow approve "$d" --as Reviewer
# Implement, test, and fill in the records here.
vibeflow check-artifact --close "$d"
```

Pass exactly one path. In PowerShell, assign it with `$d='...'`. Exit codes are 0 for a passing check, 1 for a blocked check, and 2 for usage or input errors. R20 means the approved commitments changed. R25 identifies a path outside scope. A passing check cannot establish that evidence is truthful. Review it independently.

## Agent setup

After initialization, point Codex at `AGENTS.md` and the generated `.agents/skills/vibeflow/SKILL.md`. For Claude Code, import `@AGENTS.md` in the project's `CLAUDE.md` if needed. Any agent that can read files can start with `.vibeflow/commands/01-需求.md`. Ask it to stop for review before implementation. See [agent instructions](docs/05-agent-workflow.md).

[Usage](docs/06-usage.md) · [Rules](docs/00-artifacts-and-ids.md) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

[MIT](LICENSE) © 2026 force
