package artifact

import (
	"strings"
	"testing"
)

func TestOutputStatesScope(t *testing.T) {
	lines := Describe(nil, Phase{Close: true, HasAccpt: true, HasContract: true})
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"检查范围", "未验证", "独立评审"} {
		if !strings.Contains(joined, want) {
			t.Errorf("输出应说明边界，缺 %q：\n%s", want, joined)
		}
	}
}
