# vibeflow 构建入口。目标很少，不引入构建系统。
#
# build 不产出文件（只验证能编译），避免仓库里出现二进制；
# 需要文件就用 install，装到 GOBIN。

BIN := vibeflow

.PHONY: build install test vet fmt check ci

## build: 只验证能编译，不产出文件
build:
	go build ./...

## install: 装进 $GOBIN（默认 $(go env GOPATH)/bin），版本号取自 git describe
install:
	@v=$$(git describe --tags --always --dirty 2>/dev/null || echo dev); \
	go install -ldflags "-X main.version=$$v" ./cmd/vibeflow
	@dir=$$(go env GOBIN); [ -n "$$dir" ] || dir=$$(go env GOPATH)/bin; \
	echo "已安装到 $$dir/$(BIN)"; \
	command -v $(BIN) >/dev/null 2>&1 || echo "注意：$$dir 不在 PATH 里，请加入后重开终端"

## test: 跑全部测试
test:
	go test ./...

## vet: 静态检查
vet:
	go vet ./...

## fmt: 格式化
fmt:
	gofmt -w ./cmd ./internal

## check: 规则表与 rules.json 是否一致
check:
	go run ./cmd/vibeflow check-docs

## ci: 提交/合并前跑这一个（test + vet + check）
ci: test vet check
	@echo "全部通过：测试 / vet / 文档一致性"
