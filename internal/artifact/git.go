package artifact

import (
	"os/exec"
	"strings"
)

// headCommit 返回当前 HEAD 的完整 SHA。
func headCommit(root string) (string, error) {
	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
