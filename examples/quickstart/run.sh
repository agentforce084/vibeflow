#!/usr/bin/env bash
# 此脚本只在新建的临时仓库里模拟作者和审批人。保留目录方便查看。
set -euo pipefail
cli=$(command -v "${1:-vibeflow}") || { echo '请先安装 vibeflow 或传入二进制路径' >&2; exit 2; }
case "$cli" in /*|?:/*) ;; *) cli="$PWD/$cli" ;; esac
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
demo=$(mktemp -d "${TMPDIR:-/tmp}/vibeflow.XXXXXXXX")
cd "$demo"
echo "示例仓库: $PWD"
git init -q
git config core.autocrlf false
"$cli" init --yes
printf 'waiting\n' > status.txt
git add -A
git -c user.name=Example -c user.email=demo@example.invalid commit -qm baseline
"$cli" new "更新状态文案" --level light --as Author
dirs=(.vibeflow/changes/CHG-*)
[[ ${#dirs[@]} == 1 && -d "${dirs[0]}" ]]
d=${dirs[0]}
task="$d/task.md"

# 保留 new 生成的 ID、base 和标题。scope 与正文逐行对应。
sed -n '1,/^# /p' "$task" | sed 's/"scope": *\[\]/"scope": ["status.txt"]/' > "$task.tmp"
mv "$task.tmp" "$task"
cat >> "$task" <<'SPEC'

## 做什么
将状态文案从 waiting 改为 ready。

## 怎么算做到
### AC-001
- **判据**：当读取 status.txt 时，应有一行内容为 ready。
- **反例**：只有 waiting。
- **验证**：`git grep -e '^ready$' -- status.txt`
- **自检**：
- **证据**：
- **归宿**：

## 允许改哪
```text
status.txt
```

## 没验什么
- 未验证其他应用的展示效果。

## 沉淀
- **行为变化**：状态文案显示 ready。
- **规格更新**：无（理由：仅调整示例文案）
- **教训**：无
SPEC

expect_exit() {
  local want=$1 actual=0
  shift
  "$@" || actual=$?
  if [[ $actual != "$want" ]]; then
    echo "期望退出码 ${want}，实际 $actual" >&2
    exit 1
  fi
}
# 不允许多目录误批，也不能在报错前写入契约。
expect_exit 2 "$cli" approve "$d" "$d" --as Reviewer
expect_exit 2 "$cli" check-artifact --close '.vibeflow/changes/CHG-*'
[[ ! -e "$d/contract.json" ]]
"$cli" approve "$d" --as Reviewer
expect_exit 1 git grep -e '^ready$' -- status.txt
printf 'ready\n' > status.txt
result=$(git grep -e '^ready$' -- status.txt)
[[ "$result" == 'status.txt:ready' ]]

# 缺归宿时必须阻断。补全真实结果不需要重新批准。
expect_exit 1 "$cli" check-artifact --close "$d"
sed -e 's/自检\*\*：$/自检**：status.txt:1 为 waiting 时 git grep 退出码 1，改为 ready 后退出码 0。/' \
    -e "s/证据\*\*：$/证据**：git grep 输出 ${result}，exit=0/" \
    -e 's/归宿\*\*：$/归宿**：verified/' "$task" > "$task.tmp"
mv "$task.tmp" "$task"
"$cli" check-artifact --close "$d"
echo "PASS: $PWD/$task"
