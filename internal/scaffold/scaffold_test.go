package scaffold

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildOnEmptyDir(t *testing.T) {
	root := t.TempDir()
	p, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Create) == 0 {
		t.Fatal("空目录应当有东西要创建")
	}
	if len(p.Skip) != 0 {
		t.Fatalf("空目录不应有跳过项：%v", p.Skip)
	}
	// 至少要有 config、constraints、AGENTS.md 与三档模板。
	for _, want := range []string{
		".vibeflow/config.json",
		".vibeflow/constraints.md",
		"AGENTS.md",
		".vibeflow/templates/light/task.md",
		".vibeflow/templates/medium/spec.md",
		".vibeflow/templates/heavy/design.md",
		".vibeflow/commands/00-约束.md",
		".vibeflow/commands/01-需求.md",
		".vibeflow/commands/02-契约.md",
		".vibeflow/commands/03-实施.md",
		".vibeflow/commands/04-核验.md",
		".agents/skills/vibeflow/SKILL.md",
	} {
		if !contains(p.Create, want) {
			t.Errorf("计划里缺少 %s", want)
		}
	}
}

func TestApplyCreatesFiles(t *testing.T) {
	root := t.TempDir()
	p, _ := Build(root)
	done, err := Apply(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(done) != len(p.Create) {
		t.Fatalf("应创建 %d 个，实际 %d", len(p.Create), len(done))
	}
	raw, err := os.ReadFile(filepath.Join(root, ".vibeflow", "templates", "light", "task.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "自检") && !strings.Contains(string(raw), "沉淀") {
		t.Fatal("模板内容不对")
	}
}

func TestApplyNeverOverwrites(t *testing.T) {
	root := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(root, ".vibeflow"), 0o755))
	must(t, os.WriteFile(filepath.Join(root, ".vibeflow", "constraints.md"), []byte("我自己的约束"), 0o644))

	p, _ := Build(root)
	if !contains(p.Skip, filepath.Join(".vibeflow", "constraints.md")) {
		t.Fatal("已存在文件应被跳过")
	}
	if _, err := Apply(p); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, ".vibeflow", "constraints.md"))
	if string(raw) != "我自己的约束" {
		t.Fatalf("已有文件被覆盖了：%q", string(raw))
	}
}

func TestExistingAgentsGoesToSnippet(t *testing.T) {
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# 我的说明\n"), 0o644))

	p, _ := Build(root)
	if !contains(p.Create, filepath.Join(".vibeflow", "AGENTS.snippet.md")) {
		t.Fatal("已有 AGENTS.md 时应生成片段文件")
	}
	if contains(p.Create, "AGENTS.md") {
		t.Fatal("不应计划创建 AGENTS.md")
	}
	if _, err := Apply(p); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if string(raw) != "# 我的说明\n" {
		t.Fatal("AGENTS.md 被改动了")
	}
}

func TestSecondRunIsIdempotent(t *testing.T) {
	root := t.TempDir()
	p1, _ := Build(root)
	if _, err := Apply(p1); err != nil {
		t.Fatal(err)
	}
	p2, _ := Build(root)
	if len(p2.Create) != 0 {
		t.Fatalf("第二次运行不应再创建，实际：%v", p2.Create)
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if filepath.ToSlash(v) == filepath.ToSlash(want) {
			return true
		}
	}
	return false
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBaseTemplateLight(t *testing.T) {
	name, got, err := BaseTemplate("light", "CHG-20261102-SMPLG7", "加健康检查", "abc123", "2026-11-13", "")
	if err != nil {
		t.Fatal(err)
	}
	if name != "task.md" {
		t.Fatalf("轻档文件名应为 task.md，实际 %q", name)
	}
	text := string(got)
	for _, want := range []string{
		`"id": "CHG-20261102-SMPLG7"`, `"level": "light"`, `"base": "abc123"`, `"scope": []`,
		"# CHG-20261102-SMPLG7 加健康检查",
		"## 做什么", "### AC-001", "## 允许改哪", "## 沉淀",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("骨架缺少 %q", want)
		}
	}
	if strings.Contains(text, "CHG-000") {
		t.Error("占位符 CHG-000 没有被替换")
	}
}

func TestBaseTemplateMedium(t *testing.T) {
	name, got, err := BaseTemplate("medium", "CHG-20261103-SMPLG8", "拆接口", "def456", "2026-11-13", "")
	if err != nil {
		t.Fatal(err)
	}
	if name != "spec.md" {
		t.Fatalf("中档文件名应为 spec.md，实际 %q", name)
	}
	text := string(got)
	for _, want := range []string{
		"# CHG-20261103-SMPLG8 拆接口", "## 1 目标", "## 2 术语", "## 3 场景", "## 4 需求", "### FR-001", "## 5 方案", "## 6 授权范围",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("骨架缺少 %q", want)
		}
	}
}

func TestBaseTemplateRejectsUnknownLevel(t *testing.T) {
	if _, _, err := BaseTemplate("tiny", "CHG-20261104-SMPLG9", "x", "abc", "2026-11-13", ""); err == nil {
		t.Fatal("未知档位应报错")
	}
}

func TestCommandTemplatesInstalled(t *testing.T) {
	root := t.TempDir()
	p, _ := Build(root)
	if _, err := Apply(p); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"00-约束.md", "01-需求.md", "02-契约.md", "03-实施.md", "04-核验.md"} {
		raw, err := os.ReadFile(filepath.Join(root, ".vibeflow", "commands", name))
		if err != nil {
			t.Fatalf("缺少指令 %s：%v", name, err)
		}
		if len(raw) == 0 {
			t.Fatalf("指令 %s 为空", name)
		}
	}
	raw, _ := os.ReadFile(filepath.Join(root, ".vibeflow", "commands", "02-契约.md"))
	for _, want := range []string{"vibeflow new", "check-artifact", "approve"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("02-契约.md 缺少 %q", want)
		}
	}
	agents, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if !strings.Contains(string(agents), ".vibeflow/commands/01-需求.md") {
		t.Error("AGENTS.md 没有指向指令层入口")
	}
	skill, err := os.ReadFile(filepath.Join(root, ".agents", "skills", "vibeflow", "SKILL.md"))
	if err != nil {
		t.Fatalf("缺少 skill 入口：%v", err)
	}
	for _, want := range []string{"name: vibeflow", ".vibeflow/commands/01-需求.md"} {
		if !strings.Contains(string(skill), want) {
			t.Errorf("SKILL.md 缺少 %q", want)
		}
	}
	if strings.Contains(string(skill), "### 步骤") {
		t.Error("skill 入口不应复制指令正文")
	}
}

func TestMediumTemplateDropsBoundaryACs(t *testing.T) {
	raw, err := assetsFS.ReadFile("templates/medium/acceptance.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, gone := range []string{"覆盖授权范围", "覆盖高危变更"} {
		if strings.Contains(text, gone) {
			t.Errorf("模板不应再有手写的 %s AC（已由 R25/R24 自动检查）", gone)
		}
	}
	for _, want := range []string{"R25", "R24"} {
		if !strings.Contains(text, want) {
			t.Errorf("模板应说明由 %s 自动检查", want)
		}
	}
}

func TestConfigHasOnlyUsedFields(t *testing.T) {
	root := t.TempDir()
	p, _ := Build(root)
	if _, err := Apply(p); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, ".vibeflow", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("config.json 不是合法 JSON：%v", err)
	}
	for _, gone := range []string{"test_commands", "dirs"} {
		if _, ok := cfg[gone]; ok {
			t.Errorf("config.json 不应再有从未被读取的 %q 字段", gone)
		}
	}
}

func TestSpecTemplateAddsUnderstanding(t *testing.T) {
	raw, err := assetsFS.ReadFile("templates/medium/spec.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{"**原始诉求**", "**我的理解**"} {
		if !strings.Contains(text, want) {
			t.Errorf("spec 模板缺少 %s（原话与理解是防偏离的 baseline）", want)
		}
	}
}

func TestSpecTemplateHasScenarios(t *testing.T) {
	raw, _ := assetsFS.ReadFile("templates/medium/spec.md")
	text := string(raw)
	for _, want := range []string{"## 2 术语", "## 3 场景", "### 场景 1", "来自场景"} {
		if !strings.Contains(text, want) {
			t.Errorf("spec 模板缺少 %q", want)
		}
	}
}

func TestSpecTemplateHasImpactTable(t *testing.T) {
	raw, _ := assetsFS.ReadFile("templates/medium/spec.md")
	text := string(raw)
	for _, row := range []string{"| 兼容性 |", "| 数据 |", "| 性能与并发 |", "| 安全与权限 |", "| 运维 |", "| 回滚 |", "| 验证成本 |"} {
		if !strings.Contains(text, row) {
			t.Errorf("影响面表格缺少 %q", row)
		}
	}
}

func TestSpecTemplateHasFreedomSection(t *testing.T) {
	raw, err := assetsFS.ReadFile("templates/medium/spec.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		"## 6.2 约束与自由度",
		"**不可协商（人定）**",
		"**agent 自行决定**",
		"**必须停下问人**",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("spec 模板缺少 %q（自由度不划清，agent 只能猜）", want)
		}
	}
}

func TestSelfCheckIsThreeSteps(t *testing.T) {
	// 自检必须是三段记录：改动 → 观察 → 恢复。
	// 断言的是**标记本身**而不是"文件里出现过这三个词"——否则说明文字里的
	// "改动/观察/恢复"会让断言永远为真（这条测试自己就踩过）。
	medium, err := assetsFS.ReadFile("templates/medium/acceptance.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"- **改动**：", "- **观察**：", "- **恢复**："} {
		if !strings.Contains(string(medium), want) {
			t.Errorf("中档模板缺少自检标记 %q", want)
		}
	}
	if !strings.Contains(string(medium), "编译失败不算") {
		t.Error("中档模板应注明编译失败不算自检通过")
	}

	light, err := assetsFS.ReadFile("templates/light/task.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"改动 ", "观察 ", "恢复 "} {
		if !strings.Contains(string(light), want) {
			t.Errorf("轻档模板缺少自检标记 %q", want)
		}
	}
	if !strings.Contains(string(light), "编译失败不算") {
		t.Error("轻档模板应注明编译失败不算自检通过")
	}
}

// 讨论期不整篇输出：这条约束靠「节奏」节成立，不是靠末尾一条禁令。
//
// 只断言"禁止"里那句话不够——原文件就有一条禁令，但它压不住前面九步的流水线叙事，
// 因为第 4 行「产物」直接声明产物是完整方案。所以这里同时守四件事：
// 节奏节在场、产物行已改口、重产出步骤有指向、AGENTS.md 硬规则同步。
func TestDiscussionPhaseDoesNotDumpFullPlan(t *testing.T) {
	raw, err := assetsFS.ReadFile("commands/01-需求.md")
	if err != nil {
		t.Fatalf("读取 01-需求.md 失败：%v", err)
	}
	text := string(raw)

	cases := []struct{ want, why string }{
		{"## 节奏：九步不是一轮", "节奏要成为独立小节，写在步骤之前"},
		{"不是一轮对话的输出模板", "要点明九步不属于一轮"},
		{"谈拢之后", "头部「产物」必须说明是谈拢后的产物"},
		{"怎么算谈拢", "要给可判定的谈拢信号，否则「谈拢后成篇」无法执行"},
		{"每轮结束前自问", "要有一条针对「重复罗列」的自检"},
		{"不要在讨论期整篇输出", "禁止条目保留作兜底"},
	}
	for _, c := range cases {
		if !strings.Contains(text, c.want) {
			t.Errorf("01-需求.md 缺少 %q（%s）", c.want, c.why)
		}
	}

	// 三个重产出步骤各自要指向「节奏」，否则 agent 读到哪一步都可能直接开写。
	for _, sec := range []string{"### 4. 给方案", "### 7. 起草 FR", "### 8. 起草 AC"} {
		i := strings.Index(text, sec)
		if i < 0 {
			t.Errorf("找不到小节 %q", sec)
			continue
		}
		next := text[i:]
		if j := strings.Index(next[1:], "\n### "); j > 0 {
			next = next[:j+1]
		}
		if !strings.Contains(next, "「节奏」") {
			t.Errorf("%s 应指向「节奏」节，避免读到这一步就直接成篇输出", sec)
		}
	}

	// 硬规则：采用者项目的 AGENTS.md 里也要有，否则 agent 只读总入口时看不到。
	snippet := agentsSnippet()
	for _, want := range []string{"需求讨论期", "谈拢后一次性成文", "「节奏」"} {
		if !strings.Contains(snippet, want) {
			t.Errorf("AGENTS.md 硬规则缺少 %q", want)
		}
	}
}

func TestBaseTemplateRecordsCreator(t *testing.T) {
	_, got, err := BaseTemplate("light", "CHG-20261101-SAMPLE", "x", "abc", "2026-11-14", "tester")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `"by": "tester"`) {
		t.Fatalf("frontmatter 应记录创建人，实际：\n%s", string(got))
	}
	// 不传时不写该字段，避免改动老调用方的产物
	_, got2, _ := BaseTemplate("light", "CHG-20261101-SAMPLE", "x", "abc", "2026-11-14", "")
	if strings.Contains(string(got2), `"by"`) {
		t.Fatal("by 为空时不应写入字段")
	}
}

func TestBaseTemplateHasNoLevelLabel(t *testing.T) {
	// 重档复用中档模板，正文里不能出现"中档"字样，否则重档项目被标成中档。
	for _, lv := range []string{"light", "medium", "heavy"} {
		_, got, err := BaseTemplate(lv, "CHG-20261101-SAMPLE", "x", "abc", "2026-11-14", "t")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(got), "中档") {
			t.Errorf("%s 档模板正文不应出现「中档」", lv)
		}
	}
}

// TestRenderedArtifactsAreLF 守住"产物与检出配置无关"。
//
// 模板与指令层是 go:embed 进来的**检出结果**。没有 .gitattributes 时，
// Windows（core.autocrlf=true，Git for Windows 的默认值）检出的模板是 CRLF：
// frontmatter 正则 `\A---\n` 整条失配，`vibeflow new` 生成的工件残留
// CHG-000 / <创建时的 HEAD> 占位符，命令却报"已创建"。
//
// 这条用例读的是真实嵌入字节：检出为 CRLF 时它就会红，所以是回归用例，
// 不是"在 LF 环境下必然通过"的空转。
func TestRenderedArtifactsAreLF(t *testing.T) {
	for _, lv := range []string{"light", "medium", "heavy"} {
		name, got, err := BaseTemplate(lv, "CHG-777", "换行", "abc123", "2026-11-17", "tester")
		if err != nil {
			t.Fatalf("%s: %v", lv, err)
		}
		text := string(got)
		if strings.Contains(text, "\r") {
			t.Errorf("%s 档 %s 含 CR：模板以 CRLF 检出时产物会带 CR", lv, name)
		}
		for _, placeholder := range []string{"CHG-000", "<创建时的 HEAD>", "YYYY-MM-DD"} {
			if strings.Contains(text, placeholder) {
				t.Errorf("%s 档 %s 残留占位符 %q：frontmatter 没被替换", lv, name, placeholder)
			}
		}
	}

	// init 落盘的模板与指令层同样必须是 LF。
	root := t.TempDir()
	p, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(p); err != nil {
		t.Fatal(err)
	}
	for _, rel := range p.Create {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "\r") {
			t.Errorf("%s 落盘时含 CR，应统一为 LF", rel)
		}
	}
}

// TestToLF 直接覆盖归一本身：上一条用例在 LF 检出下不会走到 CRLF 分支。
func TestToLF(t *testing.T) {
	cases := map[string]string{
		"---\nid: 1\n---\n":       "---\nid: 1\n---\n",
		"---\r\nid: 1\r\n---\r\n": "---\nid: 1\n---\n",
		"a\rb\rc":                 "a\nb\nc",
		"\r\n\r\n":                "\n\n",
	}
	for in, want := range cases {
		if got := string(toLF([]byte(in))); got != want {
			t.Errorf("toLF(%q) = %q，期望 %q", in, got, want)
		}
	}
}

func TestDocsConsistent(t *testing.T) {
	// 第二轮测试撞到的六处文档矛盾，逐条断言。
	checks := []struct {
		src  string
		file string
		want string
		bad  string
	}{
		{"commands", "02-契约.md", "自检不是形式，但它发生在实施之后", "现在就把命令跑一遍"},
		{"commands", "03-实施.md", "证据写在对应 AC 的「证据」行", "勾选时在行尾写证据"},
		{"commands", "04-核验.md", "实施者不给自己发合格证", ""},
		{"templates", "light/task.md", "只有改「判据」", "新增一行会让批准摘要变化"},
	}
	if !strings.Contains(agentsSnippet(), "在变更目录路径之后") {
		t.Error("AGENTS.md 片段应说明 [收口检查] 标记在目录路径之后，而不是首行")
	}
	for _, c := range checks {
		raw, err := assetsFS.ReadFile(c.src + "/" + c.file)
		if err != nil {
			t.Fatalf("读 %s 失败：%v", c.file, err)
		}
		text := string(raw)
		if !strings.Contains(text, c.want) {
			t.Errorf("%s 应含 %q", c.file, c.want)
		}
		if c.bad != "" && strings.Contains(text, c.bad) {
			t.Errorf("%s 不应再含 %q", c.file, c.bad)
		}
	}
}
