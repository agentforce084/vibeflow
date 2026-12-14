package artifact

import (
	"fmt"

	"github.com/agentforce084/vibeflow/internal/contract"
)

// checkContract 实现 R20：变更目录若含 contract.json，则内容必须与批准时的摘要一致。
func checkContract(dir string) []Finding {
	c, err := contract.Load(dir)
	if err != nil {
		return []Finding{{Rule: "R20", Level: "block", Message: "contract.json 无法解析：" + err.Error()}}
	}
	if c == nil {
		return nil
	}
	got, err := contract.Verify(dir, c)
	if err != nil {
		return []Finding{{Rule: "R20", Level: "block", Message: "无法重算摘要：" + err.Error()}}
	}
	if got != "" {
		return []Finding{{
			Rule:    "R20",
			Level:   "block",
			Message: fmt.Sprintf("批准已失效：内容摘要从 %s 变成了 %s。改动了承诺就重新批准（vibeflow approve %s）。", short(c.SpecDigest), short(got), dir),
		}}
	}
	return nil
}

func short(s string) string {
	if len(s) > 18 {
		return s[:18] + "…"
	}
	return s
}
