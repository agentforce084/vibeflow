package artifact

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// stepFiles 抓 STEP 行里的 `files:[a, b]`。
var stepFiles = regexp.MustCompile(`files:\s*\[([^\]]*)\]`)

// checkStepScope 实现 R3：每个实施步骤声明的文件必须落在授权的 scope 内。
//
// 这一环之前是断的：步骤可以声称改 `internal/auth/`，而 scope 只写了 `cmd/`，
// 没有任何检查会拦。授权链在"步骤"这一级没有闭合。
func checkStepScope(body string, scope []string) []Finding {
	if len(scope) == 0 {
		return nil
	}
	var out []Finding
	for _, line := range strings.Split(body, "\n") {
		m := stepLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		step := m[1]
		f := stepFiles.FindStringSubmatch(m[2])
		if f == nil {
			continue // 没声明文件的步骤不判——不是所有步骤都需要改文件
		}
		var outside []string
		for _, raw := range strings.Split(f[1], ",") {
			p := strings.Trim(strings.TrimSpace(raw), "`")
			if p == "" || p == "..." {
				continue
			}
			if !coveredByScope(scope, p) {
				outside = append(outside, p)
			}
		}
		if len(outside) == 0 {
			continue
		}
		sort.Strings(outside)
		out = append(out, Finding{Rule: "R3", Level: "block",
			Message: fmt.Sprintf("%s 声明要改 %s，但不在授权范围 %v 内。要么把它加进 scope 并重新批准，要么改步骤。",
				step, strings.Join(outside, "、"), scope)})
	}
	return out
}

// coveredByScope 判断路径是否被 scope 里某一项覆盖。
//
// 规则：scope 项可以是文件、目录（以 / 结尾或纯目录名）、或 `*` 通配。
func coveredByScope(scope []string, path string) bool {
	path = strings.TrimPrefix(path, "./")
	for _, s := range scope {
		s = strings.TrimPrefix(strings.TrimSpace(s), "./")
		if s == "" {
			continue
		}
		if s == "*" || s == "**" {
			return true
		}
		// 通配：把 * 当作"任意字符"
		if strings.Contains(s, "*") {
			if globMatch(s, path) {
				return true
			}
			continue
		}
		s = strings.TrimSuffix(s, "/")
		if s == path {
			return true
		}
		if strings.HasPrefix(path, s+"/") {
			return true
		}
	}
	return false
}

// globMatch 极简 glob：只支持 * 匹配任意字符（含 /）。
func globMatch(pattern, name string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == name
	}
	if !strings.HasPrefix(name, parts[0]) {
		return false
	}
	rest := name[len(parts[0]):]
	for i := 1; i < len(parts)-1; i++ {
		idx := strings.Index(rest, parts[i])
		if idx < 0 {
			return false
		}
		rest = rest[idx+len(parts[i]):]
	}
	last := parts[len(parts)-1]
	return strings.HasSuffix(rest, last)
}
