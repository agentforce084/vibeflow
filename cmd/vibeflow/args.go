package main

import "strings"

// 参数解析与执行分离：解析是纯函数，可以单测；main 只做分发。
// 之前解析写在 main() 里，os.Exit 让整个包无法测试（覆盖率 0%）。

// newOpts 是 `vibeflow new` 的解析结果。
type newOpts struct {
	title string
	level string
	by    string
}

// parseNew 解析 new 的参数。title 缺失时返回空，由调用方报用法。
func parseNew(args []string) newOpts {
	var o newOpts
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--level":
			if i+1 < len(args) {
				o.level = args[i+1]
				i++
			}
		case "--as":
			if i+1 < len(args) {
				o.by = args[i+1]
				i++
			}
		default:
			o.title = args[i]
		}
	}
	if o.level == "" {
		o.level = "medium"
	}
	if o.by == "" {
		o.by = "unknown"
	}
	return o
}

// validLevel 报告档位是否合法。
//
// 提前在 main 里判：非法档位是**用法错误**，应退 2（与文档一致），
// 而不是走到创建流程后作为"创建失败"退 1——1 的语义是"有阻断"。
func validLevel(level string) bool {
	switch level {
	case "light", "medium", "heavy":
		return true
	}
	return false
}

// initOpts 是 `vibeflow init` 的解析结果。
type initOpts struct {
	root string
	yes  bool
}

// parseInit 解析 init 的参数。
func parseInit(args []string) initOpts {
	o := initOpts{root: "."}
	for _, a := range args {
		switch a {
		case "--yes", "-y":
			o.yes = true
		default:
			if len(a) > 0 && a[0] != '-' {
				o.root = a
			}
		}
	}
	return o
}

// 单个命令只能选择一个明确的路径。Bash 可能传入多个匹配项，
// PowerShell 则可能把未展开的通配符直接交给 CLI。
func validPathArg(current, arg string) bool {
	return current == "" && arg != "" && !strings.HasPrefix(arg, "-") && !strings.ContainsAny(arg, "*?")
}

// approveOpts 是 `vibeflow approve` 的解析结果。
type approveOpts struct {
	path string
	by   string
	// delegated 表示这次批准由执行者代跑（用户已授权），不是真人当面批准。
	// 它不是安全机制，只是让"谁批的、有没有独立把关"在工件里有痕迹。
	delegated bool
}

// parseApprove 解析 approve 的参数。
func parseApprove(args []string) approveOpts {
	var o approveOpts
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--as":
			if i+1 < len(args) {
				o.by = args[i+1]
				i++
			}
		case "--delegated":
			o.delegated = true
		default:
			if !validPathArg(o.path, args[i]) {
				return approveOpts{}
			}
			o.path = args[i]
		}
	}
	return o
}

// checkArtifactOpts 是 `vibeflow check-artifact` 的解析结果。
type checkArtifactOpts struct {
	path  string
	close bool
}

// parseCheckArtifact 解析 check-artifact 的参数。
func parseCheckArtifact(args []string) checkArtifactOpts {
	var o checkArtifactOpts
	for _, a := range args {
		switch a {
		case "--close":
			o.close = true
		default:
			if !validPathArg(o.path, a) {
				return checkArtifactOpts{}
			}
			o.path = a
		}
	}
	return o
}
