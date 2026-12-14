package artifact

import (
	"regexp"
	"strings"
)

// 判据文本里出现的维度词，与其在验证命令中应出现的最小结构。
// 只做"提没提"与"有没有对应结构"的粗对齐，不判断断言写得对不对。
var dimensions = []struct {
	name   string   // 人读的维度名
	cue    []string // 判据里的关键词
	need   []string // 命令里足够的结构（任一即可）
	advice string
}{
	{
		name: "退出码",
		cue:  []string{"退出码", "exit code", "返回码"},
		need: []string{"$?", "exit ", "-eq ", "-ne ", "test $"},
		advice: "判据提到退出码，但命令里没有取 `$?` 或比较退出码。" +
			"注意 `cmd | diff ...` 的退出码是 diff 的，不是 cmd 的。",
	},
	{
		name:   "标准错误",
		cue:    []string{"stderr", "标准错误", "标准出错"},
		need:   []string{"2>", "2>&1", "2>>"},
		advice: "判据提到 stderr，但命令里没有重定向 `2>` 或 `2>&1`，无法断言它为空或含某文案。",
	},
	{
		name:   "不得出现",
		cue:    []string{"不得出现", "不应出现", "不包含", "不得包含", "不含"},
		need:   []string{"! grep", "grep -v", "[ -z", "-z \"", "-z $", "-eq 0", "-ne 0"},
		advice: "判据是反向断言（不得出现/不包含），但命令里没有反向检查（`! grep` / `grep -v` / `[ -z ]`）。",
	},
}

// acBlock 是一条 AC 的完整文本。
type acBlock struct {
	title string
	body  string
}

var acHeading = regexp.MustCompile(`(?m)^###\s+(AC-[0-9]{3}[^\n]*)$`)

// splitACs 按 `### AC-xxx` 切块。没有 AC 标题时返回空。
func splitACs(body string) []acBlock {
	idx := acHeading.FindAllStringSubmatchIndex(body, -1)
	if len(idx) == 0 {
		return nil
	}
	out := make([]acBlock, 0, len(idx))
	for i, loc := range idx {
		start := loc[0]
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		title := body[loc[2]:loc[3]]
		out = append(out, acBlock{title: title, body: body[start:end]})
	}
	return out
}

// criteriaText 取「判据」行的内容；没有该行时返回空。
//
// 早期版本退回整块，结果"没有判据"的 AC 会因为自检里出现"退出码"三字
// 被误报成 R19（实测：删掉判据行后反而报维度不符）。
func (b acBlock) criteriaText() string {
	for _, line := range strings.Split(b.body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "- **判据**：") {
			return line
		}
	}
	return ""
}

// assertionSignals 是"这条命令会失败"的结构特征。
//
// 三类都算：
//   - shell 断言结构：`[ ]`、`grep -q`、`diff`、`cmp`、`exit N`、`-eq`、`$?`；
//   - 自带退出码语义的测试/检查命令：`go test`、`pytest`、`eslint`……
//   - 输出对比与过滤：`grep`、`diff`、`cmp`（匹配不到就非零）。
//
// 为什么把测试命令也算成"断言"：`go test` 失败时退出码非零，它本身就是断言。
// 只认 shell 结构会把最常见的写法判成"没验"，那是纯粹的误报。
var assertionSignals = []string{
	// shell 结构
	"$?", "exit ", "-eq ", "-ne ", "-lt ", "-gt ", "-le ", "-ge ", "-z ", "-n ",
	"[ ", "[[ ", "test ", "grep ", "diff ", "cmp ", "2>&1", "2>",
	// 自带失败语义的命令
	"go test", "go build", "go vet", "go run",
	"npm test", "npm run test", "pnpm test", "yarn test", "jest", "vitest", "mocha",
	"pytest", "cargo test", "cargo check", "make test", "make ci",
	"gradle test", "mvn test", "dotnet test", "rspec", "phpunit",
	"jq -e", "shellcheck", "golangci-lint", "eslint", "ruff", "tsc ",
}

// commandZone 取「验证」与「自检」两行的内容（含缩进续行）。
//
// 只在这两行里找命令：证据是输出、归宿是结论，都不是命令。
// 把证据也算进来会让"命令没断言、但证据里贴了 exit=0"蒙混过关。
func commandZone(block string) string {
	var b strings.Builder
	collecting := false
	for _, line := range strings.Split(block, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "- **验证**："):
			collecting = true
			b.WriteString(strings.TrimPrefix(t, "- **验证**："))
			b.WriteString("\n")
		case strings.HasPrefix(t, "- **自检**："):
			collecting = true
			b.WriteString(strings.TrimPrefix(t, "- **自检**："))
			b.WriteString("\n")
		case strings.HasPrefix(t, "- **"):
			// 证据 / 归宿 / 判据：命令区结束
			collecting = false
		case t == "":
			collecting = false
		case collecting && (strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t")):
			b.WriteString(t)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// checkCommandAssertions 实现 R17 与 R19：同一个问题的两个粒度。
//
//	R17：这条 AC 的命令区有没有**任何**断言结构（有 vs 没有）；
//	R19：判据提到的那个维度，命令里有没有**对应**的结构（提到 vs 没验）。
//
// 共用一次 AC 切块与命令区提取——两条规则读的是同一段文本，
// 分开写迟早会漂成两套"什么算命令"的口径。规则号分开保留，错误信息才能指对问题。
func checkCommandAssertions(body string) []Finding {
	var out []Finding
	for _, ac := range splitACs(body) {
		zone := strings.TrimSpace(commandZone(ac.body))

		switch {
		case zone == "":
			out = append(out, Finding{Rule: "R17", Level: "hint",
				Message: ac.title + "：没有写「验证」行。判据再清楚，也要有人跑一遍才算数。"})
		case isPlaceholder(zone) || hasAnglePlaceholder(zone):
			// 模板占位符不是命令：还没填的 AC 不该在这里被点名。
		case !containsAny(zone, assertionSignals):
			out = append(out, Finding{Rule: "R17", Level: "hint",
				Message: ac.title + "：验证命令里没有任何断言（`[ ]` / `grep -q` / `diff` / `exit N` / 测试命令都没有），" +
					"失败也不会变红，等于没验。"})
		}

		criteria := ac.criteriaText()
		for _, d := range dimensions {
			if !containsAny(criteria, d.cue) {
				continue
			}
			// 自检行也说明"怎么验"，一并算作命令区的一部分：
			// 自检里若是"把 -eq 2 改成 -eq 0"，说明确实在验退出码。
			// 这里维持扫整块（含证据）的原有口径，不随 R17 收窄。
			if containsAny(ac.body, d.need) {
				continue
			}
			out = append(out, Finding{Rule: "R19", Level: "hint", Message: ac.title + "：" + d.advice})
		}
	}
	return out
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
