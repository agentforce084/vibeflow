package artifact

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

// 变更编号是「日期 + 随机」：CHG-YYYYMMDD-XXXXXX。
func TestNewChangeIDFormat(t *testing.T) {
	format := regexp.MustCompile(`^CHG-[0-9]{8}-[2-9A-HJ-NP-Z]{6}$`)
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		id, err := newChangeID()
		if err != nil {
			t.Fatalf("生成编号失败：%v", err)
		}
		if !format.MatchString(id) {
			t.Fatalf("编号 %q 不符合 CHG-YYYYMMDD-XXXXXX", id)
		}
		if seen[id] {
			t.Fatalf("200 次生成出现重复：%s", id)
		}
		seen[id] = true
	}
}

// 编号必须被 ID 校验规则认可（canonical），否则 R11 会把自己生成的工件判成错。
func TestNewChangeIDIsCanonical(t *testing.T) {
	for i := 0; i < 50; i++ {
		id, err := newChangeID()
		if err != nil {
			t.Fatal(err)
		}
		if !canonical.MatchString(id) {
			t.Fatalf("%q 应被 canonical 认可", id)
		}
		if !idCandidate.MatchString(id) {
			t.Fatalf("%q 应被 idCandidate 认作编号候选", id)
		}
	}
}

// 旧格式必须被**拒绝**，而且要被认出来报 R11——静默忽略比报错更糟。
//
// ADR-0006：三位数字无法跨分支唯一（两条功能分支各建一条就撞号），
// 所以不留兼容分支。但"不兼容"不等于"不检查"：旧编号必须能被识别成候选，
// 才能给出可操作的错误，否则它会退化成普通文本、连 R11 都不响。
func TestOldThreeDigitFormRejected(t *testing.T) {
	for _, id := range []string{"CHG-001", "CHG-999"} {
		if canonical.MatchString(id) {
			t.Errorf("旧格式 %q 不应再通过 canonical", id)
		}
		if !idCandidate.MatchString(id) {
			t.Errorf("旧格式 %q 仍应被认作编号候选，否则报不出 R11", id)
		}
	}

	// 端到端：标题里的旧编号要报 R11，且消息要说清正确形态。
	body := "# CHG-001 旧编号\n\n### AC-001\n\n- **判据**：当 A 时，应 B。\n"
	findings := checkIDs(body)
	hit := false
	for _, f := range findings {
		if f.Rule == "R11" && strings.Contains(f.Message, "CHG-YYYYMMDD-XXXXXX") {
			hit = true
		}
	}
	if !hit {
		t.Fatalf("标题里的旧编号应报 R11 并指出新形态，实际 %v", findings)
	}
}

// 非规范写法仍要被抓出来（R11 靠 idCandidate + canonical 的差集）。
func TestMalformedCHGStillCaught(t *testing.T) {
	// 小写、下划线、日期位数不对——都应认出"这是编号"，只是写法不规范。
	for _, bad := range []string{
		"chg-20261120-7f3a2c",
		"CHG_20261120_7F3A2C",
		"CHG-2026112-7F3A2C", // 日期少一位
	} {
		if !idCandidate.MatchString(bad) {
			t.Errorf("%q 应被认作编号候选（才能报 R11）", bad)
		}
		if canonical.MatchString(bad) {
			t.Errorf("%q 不应通过 canonical", bad)
		}
	}
}

// 跨分支并发创建不能撞号：这是改掉递增数字的根本原因。
func TestConcurrentCreateDoesNotCollide(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	commitAll(t, root, "base")
	if err := os.MkdirAll(filepath.Join(root, ".vibeflow", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}

	const n = 12
	var wg sync.WaitGroup
	dirs := make([]string, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			dirs[i], errs[i] = CreateChange(root, "并发标题", "light", "tester")
		}(i)
	}
	wg.Wait()

	seen := map[string]bool{}
	for i, dir := range dirs {
		if errs[i] != nil {
			t.Fatalf("第 %d 个创建失败：%v", i, errs[i])
		}
		base := filepath.Base(dir)
		if seen[base] {
			t.Fatalf("目录名重复：%s", base)
		}
		seen[base] = true
	}
}

// 同标题重复创建必须产生两个独立目录，且不覆盖前一个的内容。
//
// 修复前：MkdirAll 对已存在目录返回 nil，WriteFile 直接覆盖——
// 用户填好的工件被重置回模板，命令还报"已创建"（静默数据丢失）。
func TestCreateDoesNotOverwriteSameTitle(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	commitAll(t, root, "base")

	first, err := CreateChange(root, "同一个标题", "light", "tester")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(first, "task.md")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// 模拟用户填写
	filled := string(original) + "\n## 我填的内容\n"
	if err := os.WriteFile(path, []byte(filled), 0o644); err != nil {
		t.Fatal(err)
	}

	second, err := CreateChange(root, "同一个标题", "light", "tester")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("同标题两次创建应得到两个不同目录")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != filled {
		t.Fatal("第一个变更的工件被覆盖了")
	}
}

// 目录名必须同时守住字符数与字节数：文件系统按字节判长度。
//
// 编号前缀 20 字节；60 个 CJK 扩展区汉字（UTF-8 每字 4 字节）= 240 字节，
// 加起来 260 字节，超过 Linux ext4 / macOS APFS 的单名 255 字节上限。
func TestDirNameRespectsByteLimit(t *testing.T) {
	// U+20000 是 4 字节 UTF-8 的字母，会通过 unicode.IsLetter。
	fourByte := string(rune(0x20000))
	if utf8.RuneLen(rune(0x20000)) != 4 {
		t.Skip("该字符不是 4 字节，本用例不适用")
	}
	long := strings.Repeat(fourByte, 80)
	got := dirName(long)
	if n := len(got); n > maxDirNameBytes {
		t.Fatalf("目录名 %d 字节，超过上限 %d", n, maxDirNameBytes)
	}

	// 加上编号前缀后仍要低于文件系统的 255 字节。
	const idLen = len("CHG-20261120-7F3A2C-")
	if n := idLen + len(got); n > 255 {
		t.Fatalf("完整目录名 %d 字节，超过 255", n)
	}
}

// 中文标题 60 字不受字节上限影响（180 字节 < 200），保持原有行为。
func TestDirNameKeepsSixtyChineseChars(t *testing.T) {
	got := dirName(strings.Repeat("一", 100))
	if n := utf8.RuneCountInString(got); n != maxDirNameRunes {
		t.Fatalf("中文标题应保留 %d 字，实际 %d", maxDirNameRunes, n)
	}
}

// 4 字节字符下，目录名末字节不会留下半个字符。
func TestDirNameTruncationIsValidUTF8(t *testing.T) {
	got := dirName(strings.Repeat(string(rune(0x20000)), 80))
	if !utf8.ValidString(got) {
		t.Fatal("截断产生了非法 UTF-8")
	}
}

// 正则分支顺序陷阱：`[0-9]{3}` 若排在 `[0-9]{8}-...` 之前，正则会在 "CHG-209" 处
// 提前匹配成功，把 CHG-20991231-XXXXXX 截成 CHG-209。
//
// Go 的 RE2 因为后面还有 `$` 或 `]` 之类的尾部约束，会回退到长分支，所以当前实现是对的
// ——但这个正确性**依赖尾部约束存在**。实测中一个采用者项目的同类检查脚本就踩过这个坑
// （它用 /^(...)/ 只锚开头，长分支排在后面，于是被提前匹配截断）。
// 这条测试把那层依赖固定下来。
func TestNewIDNotTruncatedByShortBranch(t *testing.T) {
	// 选 209 开头，让前三位恰好构成一个合法的旧格式编号，逼出错误的提前匹配。
	ids := []string{"CHG-20991231-TESTAA", "CHG-20261120-MZERGP"}

	for _, id := range ids {
		if !canonical.MatchString(id) {
			t.Errorf("canonical 应认可完整编号 %q", id)
		}
		if !idCandidate.MatchString(id) {
			t.Errorf("idCandidate 应认可完整编号 %q", id)
		}
		// 引用位置必须提取出完整编号，而不是被截断成 CHG-209 / CHG-202。
		if m := bracketAny.FindStringSubmatch("[" + id + "]"); m == nil || m[1] != id {
			t.Errorf("bracketAny 从 [%s] 提取到 %v，应为 %q", id, m, id)
		}
		if m := bracketRef.FindStringSubmatch("[" + id + "]"); m == nil || m[1] != id {
			t.Errorf("bracketRef 从 [%s] 提取到 %v，应为 %q", id, m, id)
		}
		// 墓碑行同理。
		line := id + "（已作废 → CHG-20261120-MZERGP）"
		if m := tombstoneLine.FindStringSubmatch(line); m == nil || m[1] != id {
			t.Errorf("tombstoneLine 从 %q 提取到 %v，应为 %q", line, m, id)
		}
	}
}
