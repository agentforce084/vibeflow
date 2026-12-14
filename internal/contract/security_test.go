package contract

import (
	"os"
	"path/filepath"
	"testing"
)

// approve 不能穿过符号链接写：git 会原样保留符号链接，
// 别人的分支可以把 contract.json 做成指向任意文件的链接。
func TestSaveRefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim.txt")
	if err := os.WriteFile(victim, []byte("原始内容"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, File)
	if err := os.Symlink(victim, link); err != nil {
		t.Skipf("当前环境无法创建符号链接（Windows 需要权限）：%v", err)
	}

	c := Contract{Schema: "vibeflow-contract-1", ID: "CHG-001", Level: "light"}
	if err := Save(dir, c); err == nil {
		t.Fatal("contract.json 是符号链接时应拒绝写入")
	}
	raw, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "原始内容" {
		t.Fatalf("仓库外的文件被改写了：%q", string(raw))
	}
}

// 正常路径不受影响。
func TestSaveWritesNormalFile(t *testing.T) {
	dir := t.TempDir()
	c := Contract{Schema: "vibeflow-contract-1", ID: "CHG-001", Level: "light", SpecDigest: "sha256:x"}
	if err := Save(dir, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != "CHG-001" || got.SpecDigest != "sha256:x" {
		t.Fatalf("契约没有正确写入/读回：%+v", got)
	}
}
