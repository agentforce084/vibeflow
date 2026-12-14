package artifact

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 环境不满足时，硬拦规则必须播报"跳过"，否则就是假绿。
// 这是最容易被忽略的一类漏洞：工具在无 git 环境里打印"无发现、exit=0"。
func TestCloseOutsideRepoReportsSkippedRules(t *testing.T) {
	root := t.TempDir()
	if repoRootOf(root) != "" {
		t.Skip("临时目录恰好在某个 git 仓库里，本用例不适用")
	}
	dir := writeChange(t, root, "df1fb37")

	got, err := CheckWith(dir, Options{Close: true})
	if err != nil {
		t.Fatal(err)
	}
	if !HasSkip(got) {
		t.Fatalf("收口时不在仓库内必须播报跳过，实际 %v", got)
	}
	var msg string
	for _, f := range got {
		if f.Level == "skip" {
			msg += f.Message
		}
	}
	for _, want := range []string{"R15", "R24", "R25"} {
		if !strings.Contains(msg, want) {
			t.Errorf("跳过说明应点名 %s，实际：%s", want, msg)
		}
	}
	// 跳过不是阻断：它靠 CLI 的收口退出码生效，不该混进 Blocking。
	if Blocking(got) && !hasBlockRule(got) {
		t.Fatalf("跳过项本身不应算阻断：%v", got)
	}
}

func hasBlockRule(fs []Finding) bool {
	for _, f := range fs {
		if f.Level != "hint" && f.Level != "skip" {
			return true
		}
	}
	return false
}

// 写作阶段不播报：那时还没到核验，报出来只是噪音。
func TestAuthoringOutsideRepoIsQuiet(t *testing.T) {
	root := t.TempDir()
	if repoRootOf(root) != "" {
		t.Skip("临时目录恰好在某个 git 仓库里，本用例不适用")
	}
	dir := writeChange(t, root, "df1fb37")
	got, err := CheckWith(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if HasSkip(got) {
		t.Fatalf("写作阶段不应播报环境跳过：%v", got)
	}
}

// base 来自不可信的 frontmatter：绝不能变成 git 的选项。
// 修复前 base="--output=<任意路径>" 会让 git diff 创建/截断任意文件。
func TestBaseCannotBecomeGitOption(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	commitAll(t, root, "base")

	victim := filepath.Join(root, "pwned.txt")
	changeDir := filepath.Join(root, ".vibeflow", "changes", "CHG-001-x")
	if err := os.MkdirAll(changeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	spec := "---\n" +
		`{"id": "CHG-001", "level": "light", "base": "--output=` + filepath.ToSlash(victim) + `", "scope": ["src/"]}` +
		"\n---\n\n### AC-001\n\n- **判据**：当 A 时，应 B。\n- **反例**：不是 B。\n- **验证**：`go test ./...`\n"
	if err := os.WriteFile(filepath.Join(changeDir, "task.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := changedSince(root, "--output="+victim); err == nil {
		t.Fatal("changedSince 应拒绝把 base 当 git 选项")
	}
	if _, err := os.Stat(victim); err == nil {
		t.Fatal("不应创建任何文件：base 里的 --output 被当成 git 选项了")
	}

	// 端到端：R24/R25 不能因此静默通过。
	got, err := CheckWith(changeDir, Options{Close: true})
	if err != nil {
		t.Fatal(err)
	}
	if !HasSkip(got) {
		t.Fatalf("base 不可信时 R24/R25 必须播报跳过，实际 %v", got)
	}
}

func TestResolveBaseRejectsNonSHA(t *testing.T) {
	dir := t.TempDir()
	for _, base := range []string{"", "-p", "--no-index", "--output=/tmp/x", "deadbeefzz", "DEADBEEF"} {
		if _, err := resolveBase(dir, base); err == nil {
			t.Errorf("base %q 应被拒绝", base)
		}
	}
}

// 基线必须是提交：tree/blob 的 SHA 不能当 base。
func TestCommitExistsRejectsTreeObject(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	commitAll(t, root, "base")

	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD^{tree}").Output()
	if err != nil {
		t.Fatal(err)
	}
	tree := strings.TrimSpace(string(out))
	exists, verifiable := commitStatus(root, tree)
	if !verifiable {
		t.Fatal("仓库可用时应当能判定")
	}
	if exists {
		t.Fatal("tree 对象不是提交，不应被当作合法 base")
	}
	if exists, verifiable := commitStatus(root, headOf(t, root)); !exists || !verifiable {
		t.Fatal("真实提交应被认作合法 base")
	}
}

// 超大工件拒绝读取：检查器要在别人的仓库上跑，不能因为一个畸形文件吃光内存。
func TestOversizedArtifactRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "huge.md")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	// 稀疏文件：不真的写 8MB，只把大小撑过上限。
	if err := f.Truncate(maxArtifactBytes + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()

	if _, err := readArtifact(path); err == nil {
		t.Fatal("超过上限的工件应被拒绝读取")
	}
}

// 符号链接必须拒绝：否则恶意仓库能把仓库外的文件内容读进来，
// 再由 R8/R10 的消息回显到 CI 日志里。
func TestReadArtifactRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(target, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "task.md")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("当前环境无法创建符号链接（Windows 需要权限）：%v", err)
	}
	if _, err := readArtifact(link); err == nil {
		t.Fatal("符号链接应被拒绝读取")
	}

	// 编码检查同样不跟随，并给出跳过说明。
	if got := checkEncoding(link); len(got) == 0 || got[0].Level != "skip" {
		t.Fatalf("符号链接应播报跳过，实际 %v", got)
	}
}
