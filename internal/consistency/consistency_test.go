package consistency

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testDoc = `# 规范

## 8. 校验规则

| # | 规则 | 级别 | 档位 | 时机 | 实现 |
|---|---|---|---|---|---|
| 1 | 每条 FR 有 AC | 硬拦 | 中·重 | 写作 | ✅ |
| 2 | 无悬空引用 | 提示 | 全部 | 写作 + 核验 | 未实现 |

## 9. 下一节
`

// R1 是硬拦且已实现；R2 是提示且未实现——两种合法组合都在里面。
const testJSON = `{"rules":[
 {"id":"R1","level":"block","applies":["medium","heavy"],"when":["authoring"],"implemented":"done","message":"x"},
 {"id":"R2","level":"hint","applies":["light","medium","heavy"],"when":["authoring","verify"],"implemented":"todo","message":"y"}
]}`

func writeFixture(t *testing.T, doc, schema string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "schema"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, docPath), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, jsonPath), []byte(schema), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestCheckPasses(t *testing.T) {
	root := writeFixture(t, testDoc, testJSON)
	got, _, err := Check(root)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no mismatch, got %v", got)
	}
}

func TestCheckRejectsLevelDrift(t *testing.T) {
	// 反例：JSON 把 R1 的级别从 block 改成 hint，检查必须拒绝。
	root := writeFixture(t, testDoc, strings.Replace(testJSON, `"level":"block"`, `"level":"hint"`, 1))
	got, _, err := Check(root)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Field != "级别" || got[0].Rule != "R1" {
		t.Fatalf("expected one level mismatch on R1, got %v", got)
	}
}

func TestCheckRejectsWhenDrift(t *testing.T) {
	// 反例：丢掉核验时机。
	root := writeFixture(t, testDoc, strings.Replace(testJSON, `"when":["authoring","verify"]`, `"when":["authoring"]`, 1))
	got, _, _ := Check(root)
	if len(got) != 1 || got[0].Field != "时机" {
		t.Fatalf("expected one when mismatch, got %v", got)
	}
}

func TestCheckRejectsMissingRule(t *testing.T) {
	short := `{"rules":[{"id":"R1","level":"block","applies":["medium","heavy"],"when":["authoring"],"message":"x"}]}`
	root := writeFixture(t, testDoc, short)
	got, _, _ := Check(root)
	if len(got) == 0 {
		t.Fatal("expected a mismatch for missing R2")
	}
}

func TestParseDocFailsOnUnknownLevel(t *testing.T) {
	// 表格写错时不跳过，直接报错——避免假通过。
	bad := strings.Replace(testDoc, "| 1 | 每条 FR 有 AC | 硬拦 |", "| 1 | 每条 FR 有 AC | 必须 |", 1)
	root := writeFixture(t, bad, testJSON)
	if _, _, err := Check(root); err == nil {
		t.Fatal("expected an error for unrecognised level")
	}
}

func TestCheckRejectsImplementedDrift(t *testing.T) {
	// 反例：表格标 ✅，JSON 说还没实现。
	root := writeFixture(t, testDoc, strings.Replace(testJSON, `"implemented":"done"`, `"implemented":"todo"`, 1))
	got, _, _ := Check(root)
	if len(got) != 1 || got[0].Field != "实现状态" {
		t.Fatalf("expected one implemented mismatch, got %v", got)
	}
}

func TestCheckRejectsBlockRuleNotImplemented(t *testing.T) {
	// 硬拦级标「未实现」是自相矛盾：表格告诉读者"这条在拦"，实际没有代码。
	doc := strings.Replace(testDoc,
		"| 1 | 每条 FR 有 AC | 硬拦 | 中·重 | 写作 | ✅ |",
		"| 1 | 每条 FR 有 AC | 硬拦 | 中·重 | 写作 | 未实现 |", 1)
	root := writeFixture(t, doc, strings.Replace(testJSON, `"implemented":"done"`, `"implemented":"todo"`, 1))
	got, _, _ := Check(root)
	for _, m := range got {
		if m.Field == "硬拦未实现" && strings.Contains(m.String(), "R1") {
			return
		}
	}
	t.Fatalf("硬拦规则未实现必须报错，实际 %v", got)
}

func TestCheckAllowsHintRuleNotImplemented(t *testing.T) {
	// 提示级可以长期不实现：它最多少给一条提示，不会制造"检查过了"的假象。
	root := writeFixture(t, testDoc, testJSON)
	got, _, _ := Check(root)
	for _, m := range got {
		if m.Field == "硬拦未实现" && strings.Contains(m.String(), "R2") {
			t.Fatalf("提示级未实现不应报错：%v", m)
		}
	}
	if len(got) != 0 {
		t.Fatalf("这份夹具应当完全一致，实际 %v", got)
	}
}

func TestParseSchemaRejectsUnknownImplemented(t *testing.T) {
	// 取值写错时直接报错，不要静默当成"已实现"——那样门禁又变成假的。
	root := writeFixture(t, testDoc, strings.Replace(testJSON, `"implemented":"done"`, `"implemented":"yes"`, 1))
	if _, _, err := Check(root); err == nil {
		t.Fatal("未知的 implemented 取值应报错")
	}
}
