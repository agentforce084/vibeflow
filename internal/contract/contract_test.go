package contract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeChange(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const specA = "# CHG-001\n\n## 目标\n\n做一件事。\n"
const accA = `# 验收

### AC-001 · 覆盖 FR-001

- **判据**：当 A 时，应 B。
- **验证**：` + "`go test`" + `
- **证据**：
- **归宿**：

## 归宿矩阵

| 需求 | 验收 | 证据 | 归宿 |
|---|---|---|---|
| FR-001 | AC-001 | | |
`

func TestDigestStable(t *testing.T) {
	dir := writeChange(t, map[string]string{"spec.md": specA, "acceptance.md": accA})
	d1, _, err := Digest(dir)
	if err != nil {
		t.Fatal(err)
	}
	d2, _, _ := Digest(dir)
	if d1 != d2 {
		t.Fatalf("同一内容两次摘要不同：%s vs %s", d1, d2)
	}
}

func TestDigestIgnoresRecords(t *testing.T) {
	// 只填证据与归宿，批准必须保持有效。
	dir := writeChange(t, map[string]string{"spec.md": specA, "acceptance.md": accA})
	before, _, _ := Digest(dir)

	filled := strings.Replace(accA, "- **证据**：", "- **证据**：ev:3f2a91", 1)
	filled = strings.Replace(filled, "- **归宿**：", "- **归宿**：`verified`", 1)
	filled = strings.Replace(filled, "| FR-001 | AC-001 | | |", "| FR-001 | AC-001 | ev:3f2a91 | `verified` |", 1)
	if err := os.WriteFile(filepath.Join(dir, "acceptance.md"), []byte(filled), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before != after {
		t.Fatalf("只填过程记录却导致摘要变化：%s -> %s", before, after)
	}
}

func TestDigestDetectsPromiseChange(t *testing.T) {
	dir := writeChange(t, map[string]string{"spec.md": specA, "acceptance.md": accA})
	before, _, _ := Digest(dir)

	if err := os.WriteFile(filepath.Join(dir, "spec.md"), []byte(strings.Replace(specA, "做一件事", "做另一件事", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before == after {
		t.Fatal("改了承诺内容，摘要却不变")
	}
}

func TestDigestDetectsCriteriaChange(t *testing.T) {
	// 判据也算承诺：改判据必须让批准失效。
	dir := writeChange(t, map[string]string{"spec.md": specA, "acceptance.md": accA})
	before, _, _ := Digest(dir)

	changed := strings.Replace(accA, "当 A 时，应 B。", "当 A 时，应 C。", 1)
	if err := os.WriteFile(filepath.Join(dir, "acceptance.md"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before == after {
		t.Fatal("改了判据，摘要却不变")
	}
}

func TestLoadMissingIsNil(t *testing.T) {
	dir := writeChange(t, map[string]string{"spec.md": specA})
	c, err := Load(dir)
	if err != nil || c != nil {
		t.Fatalf("无契约时应返回 nil,nil，实际 %v,%v", c, err)
	}
}

func TestDigestIgnoresSediment(t *testing.T) {
	// 「沉淀」是收口时才写的记录，填它不能让批准失效。
	withSediment := accA + "\n## 沉淀\n\n- **行为变化**：无\n- **规格更新**：无（理由：示例）\n- **教训**：无\n"
	empty := "\n## 沉淀\n\n- **行为变化**：\n"
	base := strings.Replace(withSediment, "无（理由：示例）", "无（理由：TODO）", 1)

	d1 := Normalize("acceptance.md", base)
	d2 := Normalize("acceptance.md", withSediment)
	if d1 == "" || d2 == "" {
		t.Fatal("归一化结果不应为空")
	}
	if strings.Contains(d1, "## 沉淀") || strings.Contains(d2, "## 沉淀") {
		t.Fatal("沉淀整节应被剥离")
	}
	if empty == "" {
		t.Fatal("占位")
	}
}

func TestDigestKeepsContentAfterSediment(t *testing.T) {
	// 沉淀之后如果还有别的节，不能被一起剥掉。
	content := "## 判据\n\nA\n\n## 沉淀\n\n记录\n\n## 附录\n\n重要内容\n"
	got := Normalize("acceptance.md", content)
	if !strings.Contains(got, "重要内容") {
		t.Fatalf("沉淀之后的章节被误删：%q", got)
	}
	if strings.Contains(got, "记录") {
		t.Fatalf("沉淀内容未被剥离：%q", got)
	}
}

const lightTask = `---
{"id":"CHG-001","level":"light","base":"abc","scope":["README.md"],"created":"2026-11-14"}
---

# CHG-001 轻档

## 怎么算做到

### AC-001

- **判据**：当 A 时，应 B。
- **反例**：不是 B。
- **验证**：` + "`true`" + `
- **证据**：
- **归宿**：

## 沉淀

- **行为变化**：
`

func filledLightTask() string {
	s := strings.Replace(lightTask, "- **证据**：", "- **证据**：ev:abc", 1)
	return strings.Replace(s, "- **归宿**：", "- **归宿**：`verified`", 1)
}

func TestDigestIgnoresLightDisposition(t *testing.T) {
	// 轻档的归宿写在 task.md：填它不能让批准失效。
	dir := writeChange(t, map[string]string{"task.md": lightTask})
	before, _, _ := Digest(dir)
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(filledLightTask()), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before != after {
		t.Fatalf("只填轻档证据与归宿却导致摘要变化：%s -> %s", before, after)
	}
}

func TestDigestDetectsLightCriteriaChange(t *testing.T) {
	dir := writeChange(t, map[string]string{"task.md": filledLightTask()})
	before, _, _ := Digest(dir)
	changed := strings.Replace(filledLightTask(), "应 B。", "应 C。", 1)
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before == after {
		t.Fatal("改了轻档判据，摘要却不变")
	}
}

func TestVerifyAcceptsLegacyDigest(t *testing.T) {
	// 旧规范化（只剥离 acceptance.md）算出的摘要，升级后仍要能验证通过。
	dir := writeChange(t, map[string]string{"task.md": filledLightTask()})
	newDigest, _, err := Digest(dir)
	if err != nil {
		t.Fatal(err)
	}
	legacy, _, err := digestWith(dir, normalizeLegacy)
	if err != nil {
		t.Fatal(err)
	}
	if newDigest == legacy {
		t.Fatal("夹具应能区分新旧规范化，否则本测试是空转")
	}
	c := &Contract{SpecDigest: legacy}
	got, err := Verify(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("旧摘要应被接受，实际报失配：%s", got)
	}
}

func TestVerifyRejectsChangedLightCriteria(t *testing.T) {
	dir := writeChange(t, map[string]string{"task.md": filledLightTask()})
	digest, _, _ := Digest(dir)
	c := &Contract{SpecDigest: digest}
	changed := strings.Replace(filledLightTask(), "应 B。", "应 C。", 1)
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Verify(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("改了轻档判据，Verify 仍通过")
	}
}

func TestSelfCheckIsRecord(t *testing.T) {
	// 自检的三段式只能在实施后写，若算进承诺，approve 会立刻失效。
	base := lightTask
	dir := writeChange(t, map[string]string{"task.md": base})
	before, _, _ := Digest(dir)

	filled := strings.Replace(base, "- **验证**：`true`", "- **验证**：`true`\n- **自检**：改动 a.go:1；观察 FAIL；恢复 PASS", 1)
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(filled), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before != after {
		t.Fatalf("回填自检导致摘要变化：%s -> %s", before, after)
	}
}

func TestEvidenceMultilineNotInDigest(t *testing.T) {
	base := lightTask
	dir := writeChange(t, map[string]string{"task.md": base})
	before, _, _ := Digest(dir)

	multi := strings.Replace(base, "- **证据**：", "- **证据**：`ok  pkg  0.3s`\n  `ok  pkg2  0.1s`\n  exit=0", 1)
	if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(multi), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before != after {
		t.Fatalf("多行证据导致摘要变化：%s -> %s", before, after)
	}
}

func TestTasksCheckboxNotInDigest(t *testing.T) {
	task := "---\n{\"id\":\"CHG-001\",\"level\":\"heavy\",\"base\":\"abc\",\"scope\":[],\"created\":\"2026-11-14\"}\n---\n\n# CHG-001\n\n- [ ] STEP-001 covers:[AC-001] files:[a.go] 做事\n"
	dir := writeChange(t, map[string]string{"tasks.md": task})
	before, _, _ := Digest(dir)

	checked := strings.Replace(task, "- [ ] STEP-001", "- [x] STEP-001", 1)
	if err := os.WriteFile(filepath.Join(dir, "tasks.md"), []byte(checked), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _, _ := Digest(dir)
	if before != after {
		t.Fatalf("勾选 STEP 导致摘要变化：%s -> %s", before, after)
	}
}

func TestProjectionCommitmentOnly(t *testing.T) {
	base := writeChange(t, map[string]string{"spec.md": specA, "acceptance.md": accA})
	start, _, _ := Digest(base)

	// 记录类改动：摘要必须不变
	records := []string{
		strings.Replace(accA, "- **证据**：", "- **证据**：`ok  pkg  0.3s`", 1),
		strings.Replace(accA, "- **归宿**：", "- **归宿**：`verified`", 1),
		strings.Replace(accA, "- **验证**：`go test`", "- **验证**：`go test`\n- **自检**：改动 a.go:1；观察 FAIL；恢复 PASS", 1),
	}
	for i, content := range records {
		if err := os.WriteFile(filepath.Join(base, "acceptance.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		got, _, _ := Digest(base)
		if got != start {
			t.Fatalf("第 %d 种记录改动不应改变摘要", i+1)
		}
	}

	// 承诺类改动：摘要必须变
	commitments := []string{
		strings.Replace(accA, "当 A 时，应 B。", "当 A 时，应 C。", 1),
		accA + "- **反例**：新增一条反例\n",
		strings.Replace(accA, "- **验证**：`go test`", "- **验证**：`go vet`", 1),
	}
	for i, content := range commitments {
		if err := os.WriteFile(filepath.Join(base, "acceptance.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		got, _, _ := Digest(base)
		if got == start {
			t.Fatalf("第 %d 种承诺改动必须让摘要变化", i+1)
		}
	}
}

func TestDigestRuleVersion(t *testing.T) {
	// 夹具要让三版规则产生不同结果：tasks.md 同时含勾选状态与记录行，
	// v1 原样保留、v2 只剥记录行、v3 还归一化勾选。
	tasks := "- [x] STEP-001 covers:[AC-001] files:[a.go] 做事\n- **证据**：done\n"
	dir := writeChange(t, map[string]string{"spec.md": specA, "acceptance.md": accA, "tasks.md": tasks})

	// 三版规则的摘要必须互不相同——否则"按版本重算"是自指的，
	// 测试会恒真（这里被自检抓过一次）。
	digests := map[int]string{}
	for _, rule := range []int{1, 2, 3} {
		d, _, err := digestWith(dir, normalizerFor(rule))
		if err != nil {
			t.Fatal(err)
		}
		digests[rule] = d
	}
	for _, a := range []int{1, 2, 3} {
		for _, b := range []int{1, 2, 3} {
			if a < b && digests[a] == digests[b] {
				t.Fatalf("规则 %d 与 %d 的摘要相同，说明版本没有真正区分", a, b)
			}
		}
	}

	// 每个版本的摘要，配上对应版本号，都应通过校验
	for _, rule := range []int{1, 2, 3} {
		d, _, err := digestWith(dir, normalizerFor(rule))
		if err != nil {
			t.Fatal(err)
		}
		c := &Contract{SpecDigest: d, DigestRule: rule}
		if got, _ := Verify(dir, c); got != "" {
			t.Fatalf("版本 %d 的摘要应通过，实际失配", rule)
		}
	}

	// 旧契约没有版本字段：回落链能兜住
	v1, _, _ := digestWith(dir, normalizeLegacy)
	if got, _ := Verify(dir, &Contract{SpecDigest: v1}); got != "" {
		t.Fatal("无版本字段的旧契约应通过回落链")
	}
}
