package artifact

import "testing"

// R17 与 R19 共用一次 AC 切块与命令区提取，但问的是两个粒度的问题。
// 这里锁住 R17 的三条边界：该报的报、测试命令不算漏、占位符不算命令。
func TestCommandWithoutAssertionIsR17(t *testing.T) {
	body := "### AC-001\n\n- **判据**：当执行检查时，应输出一段报告。\n- **验证**：`echo done`\n"
	got := checkCommandAssertions(body)
	if !rulesOf(got)["R17"] {
		t.Fatalf("没有断言结构的命令应报 R17：%v", got)
	}
	if Blocking(got) {
		t.Fatalf("R17 是提示级，不应产生硬拦发现：%v", got)
	}
}

func TestMissingVerificationIsR17(t *testing.T) {
	body := "### AC-001\n\n- **判据**：当 A 时，应 B。\n"
	got := checkCommandAssertions(body)
	if !rulesOf(got)["R17"] {
		t.Fatalf("没有「验证」行应报 R17：%v", got)
	}
}

// 自带退出码语义的测试/检查命令就是断言。
// 只认 shell 结构会把最常见的写法判成"没验"——那是纯误报。
func TestTestCommandsCountAsAssertion(t *testing.T) {
	for _, cmd := range []string{
		"go test ./...",
		"go test ./... -run TestX",
		"go build ./...",
		"go run ./cmd/x",
		"pytest -q",
		"cargo test",
		"npm test",
		"test -f a.txt",
		"diff a b",
		"cmd | grep -q ok",
		"cmd | grep \"错误\"",
		"cmd; echo $?",
		"exit 2",
	} {
		body := "### AC-001\n\n- **判据**：当 A 时，应 B。\n- **验证**：`" + cmd + "`\n"
		if rulesOf(checkCommandAssertions(body))["R17"] {
			t.Errorf("命令 %q 有断言结构，不应报 R17", cmd)
		}
	}
}

// 模板占位符不是命令：新建变更不该在这里被点名。
func TestPlaceholderCommandIsSkipped(t *testing.T) {
	for _, line := range []string{
		"- **验证**：`<命令>` 或 <手工步骤>\n",
		"- **验证**：<命令>\n",
	} {
		body := "### AC-001\n\n- **判据**：当 A 时，应 B。\n" + line
		if got := checkCommandAssertions(body); len(got) != 0 {
			t.Fatalf("占位符不应报 R17：%v", got)
		}
	}
}

// 证据不是命令。只在「证据」行里出现 exit=0，不能让它把"命令没断言"蒙混过去；
// 否则把输出贴进证据就等于给自己发了合格证。
func TestEvidenceIsNotPartOfCommandZone(t *testing.T) {
	body := "### AC-001\n\n- **判据**：当 A 时，应 B。\n- **验证**：`echo done`\n- **证据**：`exit=0`\n"
	if !rulesOf(checkCommandAssertions(body))["R17"] {
		t.Fatalf("证据里的 exit=0 不该救回一条没断言的命令：%v", checkCommandAssertions(body))
	}
}

// 自检属于命令区：自检里写清了怎么改错、怎么看红，就算有断言。
func TestSelfCheckCountsAsCommandZone(t *testing.T) {
	body := "### AC-001\n\n- **判据**：当 A 时，应 B。\n- **验证**：`echo done`\n" +
		"- **自检**：把 200 改成 500；观察 `$?` 为 1；恢复后为 0\n"
	if rulesOf(checkCommandAssertions(body))["R17"] {
		t.Fatalf("自检里的断言结构应算数：%v", checkCommandAssertions(body))
	}
}
