package main

import "runtime/debug"

// version 由构建时注入：go build -ldflags "-X main.version=v0.0.1"。
var version = "dev"

// resolveVersion 决定 --version 输出什么。
//
// 三级回退：
//  1. ldflags 注入的值（make install 走这条）；
//  2. 构建信息里的模块版本（go install pkg@版本 走这条——它不接受 ldflags）；
//  3. dev（本地 go build）。
//
// 没有第 2 级时，用 go install 装的二进制永远显示 dev，用户无法核对版本。
func resolveVersion(ldflags string, buildVersion string) string {
	if ldflags != "" && ldflags != "dev" {
		return ldflags
	}
	if buildVersion != "" && buildVersion != "(devel)" {
		return buildVersion
	}
	return "dev"
}

// buildVersion 读当前二进制的模块版本；拿不到时返回空。
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return info.Main.Version
}
