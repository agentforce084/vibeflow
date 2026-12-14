package artifact

import (
	"os"
	"path/filepath"
	"testing"
)

// R8 只抓"通篇只有形容词"的判据。这里锁住三条边界：
// 该报的报、占位符不报、正常判据不报。
func TestUnobservableCriteriaIsR8(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "task.md")
	content := "---\n{\"id\":\"CHG-950\",\"level\":\"light\",\"base\":\"df1fb37\",\"scope\":[\"a/\"]}\n---\n\n" +
		"# CHG-20261101-SAMPLE x\n\n### AC-001\n\n" +
		"- **判据**：系统运行稳定。\n- **反例**：偶尔崩溃也算稳定。\n- **验证**：`true`\n\n" +
		"## 允许改哪\n\n```text\na/\n```\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if !rulesOf(got)["R8"] {
		t.Fatalf("只有形容词的判据应报 R8：%v", got)
	}
	if Blocking(got) {
		t.Fatalf("R8 是提示级，不应产生硬拦发现：%v", got)
	}
}

func TestACWithoutCriteriaLineIsR8(t *testing.T) {
	body := "### AC-001\n\n- **反例**：x\n- **验证**：`true`\n"
	got := checkObservability(body)
	if len(got) != 1 || got[0].Rule != "R8" {
		t.Fatalf("没有「判据」行应报一条 R8，实际 %v", got)
	}
}

// 模板占位符不是判据。新建的中档变更把 acceptance.md 抄下来时，
// 判据行还带着 `<条件>`，这时报 R8 只会制造噪音。
func TestPlaceholderCriteriaIsSkipped(t *testing.T) {
	for _, body := range []string{
		"### AC-001\n\n- **判据**：当 <条件> 时，系统应 <可观察的结果>。\n",
		"### AC-001\n\n- **判据**：<条件>\n",
		"### AC-001\n\n- **判据**：\n",
	} {
		if got := checkObservability(body); len(got) != 0 {
			t.Fatalf("占位符/空判据不应报 R8：%v", got)
		}
	}
}

// 正常判据不该被误伤——凡是能变成一条命令或一次手工核对的，都放行。
func TestObservableCriteriaPasses(t *testing.T) {
	for _, criteria := range []string{
		"当密码错误时，应返回 401。",
		"同一 IP 第 11 次请求返回 429。",
		"响应时间低于 200ms。",
		"当触发限流时，应产生一条含 IP 的日志。",
		"输出为空时不补空行。",
		"页面上应出现「保存成功」提示。",
	} {
		body := "### AC-001\n\n- **判据**：" + criteria + "\n"
		if got := checkObservability(body); len(got) != 0 {
			t.Errorf("判据 %q 是可观察的，不应报 R8：%v", criteria, got)
		}
	}
}
