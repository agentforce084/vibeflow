package scaffold

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 指令层与规则表必须对得上。
//
// 这次 bug 的根因：新规则加进了规则表（docs/00 §8）、README、CHANGELOG，
// 唯独漏了 `.vibeflow/commands/` 那五份——而 agent 真正读的是它们。
// 后果是 agent 只能靠"撞报错"学习规则，每次都要返工一次。
//
// 这条用例把"两面同步"变成机械检查：规则表里每条**已实现**的规则，
// 指令层里必须至少出现一次它的编号。
//
// 为什么只查编号不查解释：解释怎么写无法机械判定，
// 但"提都没提"是确定的漏。宁可只抓这一种，也不做成会误报的假检查。
func TestCommandLayerMentionsImplementedRules(t *testing.T) {
	rules := implementedRuleIDs(t)
	if len(rules) == 0 {
		t.Fatal("没有读到规则表，无法校验指令层")
	}

	// 把五份指令拼起来找编号。00-约束是项目约束，不承载规则说明，排除。
	var text strings.Builder
	dir := "commands"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读取指令层失败：%v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == "00-约束.md" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		text.Write(raw)
		text.WriteString("\n")
	}
	body := text.String()

	mentioned := map[string]bool{}
	for _, m := range regexp.MustCompile(`\bR(\d{1,2})\b`).FindAllStringSubmatch(body, -1) {
		mentioned["R"+m[1]] = true
	}

	var missing []string
	for _, id := range rules {
		if !mentioned[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("这些规则已实现但指令层从没提到，agent 只能靠撞报错学习：%v\n"+
			"请在 .vibeflow/commands/ 相应文件里写明它的触发条件与改法（同时更新 internal/scaffold/commands/ 下的源）。",
			missing)
	}
}

// implementedRuleIDs 读 schema/rules.json 里 implemented=done 的编号。
func implementedRuleIDs(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "schema", "rules.json"))
	if err != nil {
		t.Fatalf("读取规则表失败：%v", err)
	}
	// 只做最小解析：按对象块找 id 与 implemented，避免为测试引入结构耦合。
	var out []string
	for _, block := range strings.Split(string(raw), "}") {
		id := regexp.MustCompile(`"id":\s*"(R\d+)"`).FindStringSubmatch(block)
		if id == nil {
			continue
		}
		if !regexp.MustCompile(`"implemented":\s*"done"`).MatchString(block) {
			continue
		}
		out = append(out, id[1])
	}
	return out
}

// 指令层的必备承诺必须在场。每一条都对应一次真实踩坑。
func TestCommandLayerStatesKeyContracts(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("commands", name))
		if err != nil {
			t.Fatalf("读取 %s 失败：%v", name, err)
		}
		return string(raw)
	}

	cases := []struct {
		file string
		want string
		why  string
	}{
		{"02-契约.md", "覆盖 SC-", "R18：SC 必须被 AC 覆盖，agent 需要知道标题怎么写"},
		{"02-契约.md", "没验什么", "摘要覆盖「没验什么」，批准后改它会触发 R20"},
		{"02-契约.md", "delegated", "无人可批准时的代批留痕，否则只能自批且无从追溯"},
		{"02-契约.md", "R19", "判据写「退出码/stderr/不得出现」会被 R19 提示，写判据时就该知道"},
		{"04-核验.md", "不要重放历史变更", "base..工作区 让旧变更重跑必红，agent 曾据此想篡改 scope"},
		{"04-核验.md", "什么时候提交", "多变更串行时提交时机决定了 base 是否干净"},
		{"04-核验.md", "仍然能编译", "自检的「改坏」若编译失败就不算，Go/TS 里最容易翻车"},
		{"04-核验.md", "永远放行", "R25 对 .vibeflow/ 永久豁免，不写清会被误判成漏检"},
	}
	for _, c := range cases {
		if !strings.Contains(read(c.file), c.want) {
			t.Errorf("%s 应写到 %q（%s）", c.file, c.want, c.why)
		}
	}
	_ = strconv.Itoa // 保留 strconv 以便后续扩展时不必改 import 块
}

// internal/scaffold/ 会随 `vibeflow init` 原样分发给每一个使用者，里面不得夹带
// 任何采用者项目的内容——项目名、业务术语、真实编号、真实路径、真实业务规则。
//
// 这条测试守的是最容易犯错的一种：从真实项目复制示例时，把真实编号一起带进来。
// 做法是"白名单"而不是"黑名单"：示例编号必须逐个登记，于是"我又拷了个真实编号进来"
// 会变成一次显式决定，而不是悄悄发生。
//
// 它抓不住"只拷了业务术语、没拷编号"的情况——那类只能靠人审，
// 以及 CONTRIBUTING 里那条「改完拿空项目跑一次 init，在产物里搜你刚写的内容」。
func TestScaffoldExamplesAreFictional(t *testing.T) {
	// 允许出现的虚构示例编号。新增示例时在这里登记。
	allowed := map[string]bool{
		"CHG-20261119-A3K9QD": true,
		"CHG-20261203-B7M2XP": true,
	}

	re := regexp.MustCompile(`CHG-[0-9]{8}-[0-9A-Z]{6}`)
	var offending []string
	err := fs.WalkDir(assetsFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		raw, err := assetsFS.ReadFile(path)
		if err != nil {
			return err
		}
		for _, id := range re.FindAllString(string(raw), -1) {
			if !allowed[id] {
				offending = append(offending, path+" 里的 "+id)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(offending) > 0 {
		t.Fatalf("这些示例编号不在虚构白名单里：\n  %s\n\n"+
			"internal/scaffold/ 会分发给每个使用者，不能带任何真实项目的编号。\n"+
			"请换成虚构编号，或在白名单里登记（登记即表示「这是我编的示例」）。",
			strings.Join(offending, "\n  "))
	}
}

// 轻档 task.md 必须带「没验什么」：02/04 都要求必填，而模板少了这一节，
// 轻档交付就会天然缺一栏（盲测里 agent 手工补了一节才发现模板没有）。
func TestLightTemplateHasWhatWasNotVerified(t *testing.T) {
	raw, err := assetsFS.ReadFile("templates/light/task.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "## 没验什么") {
		t.Error("轻档 task.md 缺少「## 没验什么」小节")
	}
	// 中档的对应小节在 acceptance.md 里，两边都要有，否则档位之间不一致。
	mid, err := assetsFS.ReadFile("templates/medium/acceptance.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mid), "没验什么") {
		t.Error("中档 acceptance.md 应同样有「没验什么」")
	}
}
