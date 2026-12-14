package scaffold

import (
	"encoding/json"
	"strings"
	"testing"
)

// frontmatter 必须是合法 JSON。
//
// 修复前用 %q 拼接：控制字符被写成 Go 的 \x01，JSON 不接受，
// 于是 new 生成了一个检查器自己都读不了的工件。
func TestFrontmatterIsValidJSON(t *testing.T) {
	for _, by := range []string{
		"tester",
		"a\x01b",
		"含\"引号\"",
		"反斜杠\\和制表符\t",
		"换行\n注入",
		"中文名字",
	} {
		_, got, err := BaseTemplate("light", "CHG-20261101-SAMPLE", "x", "abc123", "2026-11-14", by)
		if err != nil {
			t.Fatalf("by=%q: %v", by, err)
		}
		text := string(got)
		start := strings.Index(text, "---\n")
		end := strings.Index(text[start+4:], "\n---\n")
		if start < 0 || end < 0 {
			t.Fatalf("by=%q: 找不到 frontmatter", by)
		}
		fm := text[start+4 : start+4+end]
		var parsed struct {
			ID      string   `json:"id"`
			Level   string   `json:"level"`
			Base    string   `json:"base"`
			Scope   []string `json:"scope"`
			Created string   `json:"created"`
			By      string   `json:"by"`
		}
		if err := json.Unmarshal([]byte(fm), &parsed); err != nil {
			t.Fatalf("by=%q 产出的 frontmatter 不是合法 JSON：%v\n%s", by, err, fm)
		}
		if parsed.ID != "CHG-20261101-SAMPLE" || parsed.By != strings.TrimSpace(by) {
			t.Fatalf("by=%q 往返不一致：%+v", by, parsed)
		}
		if parsed.Scope == nil || len(parsed.Scope) != 0 {
			t.Fatalf("scope 应序列化成空数组，实际 %#v", parsed.Scope)
		}
	}
}

// by 为空时不写字段（保持老调用方的产物形态）。
func TestFrontmatterOmitsEmptyBy(t *testing.T) {
	_, got, err := BaseTemplate("light", "CHG-20261101-SAMPLE", "x", "abc123", "2026-11-14", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), `"by"`) {
		t.Fatal("by 为空时不应写入字段")
	}
}
