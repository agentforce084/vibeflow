#!/usr/bin/env bash
# 从仓库根目录运行。只生成本地文件，发布由受标签触发的工作流负责。
set -euo pipefail
version=${1:-dev}
if [[ $version != dev && ! $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo '用法: bash scripts/build-release.sh [dev|vX.Y.Z]' >&2
  exit 2
fi
out="dist/$version"
mkdir -p "$out"
files=()
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    name="vibeflow_${version}_${os}_${arch}"
    if [[ $os == windows ]]; then name+=.exe; fi
    echo "构建 $name"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -buildvcs=false \
      -ldflags "-s -w -X main.version=$version" -o "$out/$name" ./cmd/vibeflow
    files+=("$name")
  done
done
cd "$out"
if command -v sha256sum >/dev/null; then
  sha256sum -b "${files[@]}" > SHA256SUMS
  sha256sum -c SHA256SUMS
else
  shasum -b -a 256 "${files[@]}" > SHA256SUMS
  shasum -a 256 -c SHA256SUMS
fi
