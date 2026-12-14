package artifact

import "testing"

func sedimentBody(claim string) string {
	return "## 沉淀\n\n- **行为变化**：x\n- **规格更新**：" + claim + "\n- **教训**：无\n"
}

func TestSedimentClaimRequiresDelta(t *testing.T) {
	got := checkSedimentClaim(sedimentBody("`specs/cap/spec.md`"), false)
	if len(got) != 1 || got[0].Rule != "R23" {
		t.Fatalf("声称更新但无 delta，应报 R23，实际 %v", got)
	}
}

func TestSedimentClaimRejectsDeltaWhenNoneClaimed(t *testing.T) {
	got := checkSedimentClaim(sedimentBody("无（理由：内部重构）"), true)
	if len(got) != 1 || got[0].Rule != "R23" {
		t.Fatalf("声称无但有 delta，应报 R23，实际 %v", got)
	}
}

func TestSedimentClaimNoneNeedsReason(t *testing.T) {
	got := checkSedimentClaim(sedimentBody("无"), false)
	if len(got) != 1 || got[0].Rule != "R23" {
		t.Fatalf("『无』缺理由，应报 R23，实际 %v", got)
	}
}

func TestSedimentClaimPasses(t *testing.T) {
	if got := checkSedimentClaim(sedimentBody("无（理由：内部重构）"), false); len(got) != 0 {
		t.Fatalf("应通过，实际 %v", got)
	}
	if got := checkSedimentClaim(sedimentBody("`specs/cap/spec.md`"), true); len(got) != 0 {
		t.Fatalf("应通过，实际 %v", got)
	}
}

func TestSedimentClaimMissingField(t *testing.T) {
	body := "## 沉淀\n\n- **行为变化**：x\n- **教训**：无\n"
	got := checkSedimentClaim(body, false)
	if len(got) != 1 || got[0].Rule != "R23" {
		t.Fatalf("缺规格更新项，应报 R23，实际 %v", got)
	}
}

func TestSedimentClaimNeedsSpecsPath(t *testing.T) {
	got := checkSedimentClaim(sedimentBody("改了文档"), true)
	if len(got) != 1 {
		t.Fatalf("未指向 specs/，应报 R23，实际 %v", got)
	}
}
