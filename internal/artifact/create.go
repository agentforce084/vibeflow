package artifact

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/agentforce084/vibeflow/internal/scaffold"
)

// chgAlphabet 是变更编号随机段的字符集：去掉了容易看错的 0/O/1/I/L。
const chgAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// maxIDAttempts 是撞号重试次数。6 位 base32 的空间是 32^6 ≈ 10.7 亿，
// 正常项目撞一次都罕见；重试只是为了"万一撞了也不静默复用"。
const maxIDAttempts = 5

// newChangeID 生成变更编号：`CHG-YYYYMMDD-XXXXXX`，例如 `CHG-20261120-7F3A2C`。
//
// 为什么不用递增数字：编号必须**跨分支**唯一。两条功能分支上的 agent 互相看不到
// 对方尚未合并的变更目录，任何"扫描现有目录取最大 +1"都必然撞号——
// 加锁、本地计数器都救不了，因为它们不是各方共享的状态。
//
// 日期前缀保留可排序性（目录名按字典序即按天排序），随机后缀提供唯一性，
// 两者都不依赖历史，因此删除变更或归档到 `.vibeflow/archive/` 都不会导致复用。
func newChangeID() (string, error) {
	var raw [6]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("生成变更编号失败：%w", err)
	}
	for i := range raw {
		// 32 整除 256，取模不会引入偏置。
		raw[i] = chgAlphabet[int(raw[i])%len(chgAlphabet)]
	}
	return "CHG-" + time.Now().Format("20060102") + "-" + string(raw[:]), nil
}

// CreateChange 在 <root>/.vibeflow/changes/ 下新建变更目录，写入带 base 的模板骨架。
func CreateChange(root, title, level, by string) (string, error) {
	changesDir := filepath.Join(root, ".vibeflow", "changes")
	if err := os.MkdirAll(changesDir, 0o755); err != nil {
		return "", err
	}
	base, err := headCommit(root)
	if err != nil {
		return "", fmt.Errorf("无法读取当前提交：%w。如果仓库还没有任何提交，先提交一次再创建变更", err)
	}

	var lastErr error
	for attempt := 0; attempt < maxIDAttempts; attempt++ {
		id, err := newChangeID()
		if err != nil {
			return "", err
		}
		// 先渲染再建目录：未知档位不该留下一个空目录。
		name, content, err := scaffold.BaseTemplate(level, id, title, base, time.Now().Format("2006-01-02"), by)
		if err != nil {
			return "", err
		}
		dir := filepath.Join(changesDir, id+"-"+dirName(title))
		// Mkdir 而不是 MkdirAll：目录已存在必须失败。
		// MkdirAll 对已存在的目录返回 nil，接着 WriteFile 会覆盖掉已有工件——
		// 那是静默的数据丢失（实测：用户已填好的 task.md 被重置回模板，命令还报"已创建"）。
		if err := os.Mkdir(dir, 0o755); err != nil {
			if os.IsExist(err) {
				lastErr = err
				continue
			}
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
			return "", err
		}
		return dir, nil
	}
	return "", fmt.Errorf("连续 %d 次生成的编号都已存在，请重试：%w", maxIDAttempts, lastErr)
}

// 文件系统与路径安全的替换：这些字符不能出现在目录名里。
// 注意 `/` 与 `\` 必须替换，否则标题可以造出嵌套路径或逃出 changes/。
var unsafeChars = strings.NewReplacer(
	"/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", "\"", "-",
	"<", "-", ">", "-", "|", "-", "=", "-",
)

// 目录名的长度上限。
//
// 两个上限都要，因为它们约束的是不同东西：
//   - Runes：人可读长度，防止标题一句话撑爆目录名；
//   - Bytes：文件系统限制的是**字节数**（Linux ext4 / macOS APFS 单名 255 字节），
//     而 rune 数不反映字节数——CJK 扩展区汉字的 UTF-8 是 4 字节。
//
// 为什么必须同时有：`new` 的编号前缀有 20 字节（`CHG-YYYYMMDD-XXXXXX-`），
// 只按 60 个 rune 限的话，60 个 4 字节字符 = 240 字节，加前缀 260 字节，
// 在 Linux 上直接 ENAMETOOLONG（实测：80 个 𠀀 做标题，目录名 260 字节）。
// 200 字节让「前缀 20 + 200 = 220」稳定低于 255，同时 60 个中文（180 字节）不受影响。
const (
	maxDirNameRunes = 60
	maxDirNameBytes = 200
)

// dirName 从标题生成目录名后缀。
//
// 保留中文等 Unicode 字符——中文项目的目录名应当看得懂。
// 但只保留"模块安全"的字符：Unicode 字母/数字与 ASCII `-._~`。
//
// 为什么这么严：目录名会进 Go 模块 zip，而 zip 的路径白名单比文件系统窄。
// 全角标点（，：、）在磁盘上合法，却会让 `go install` 直接失败
// （malformed file path ... invalid char '，'）——本地跑一辈子也发现不了。
func dirName(title string) string {
	s := unsafeChars.Replace(title)

	// 非模块安全字符折叠成短横线；空白同样处理。
	// 两侧已有短横线时跳过，否则 "支持 --var" 会变成 "支持---var"。
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		safe := unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.'
		switch {
		case unicode.IsControl(r):
			continue
		case safe:
			b.WriteRune(r)
		default:
			prevDash := i > 0 && runes[i-1] == '-'
			nextDash := i+1 < len(runes) && runes[i+1] == '-'
			if !prevDash && !nextDash {
				b.WriteRune('-')
			}
		}
	}
	s = strings.Trim(b.String(), "-. ")
	if s == "" {
		return "change"
	}
	if s = truncateDirName(s); s == "" {
		return "change"
	}
	return s
}

// truncateDirName 按字符数与字节数双重截断，两个上限取更严的那个。
func truncateDirName(s string) string {
	runes := []rune(s)
	if len(runes) > maxDirNameRunes {
		runes = runes[:maxDirNameRunes]
	}
	total := 0
	for i, r := range runes {
		total += utf8.RuneLen(r)
		if total > maxDirNameBytes {
			runes = runes[:i]
			break
		}
	}
	// 截断可能把结尾留在短横线或点上，去掉再返回。
	return strings.Trim(string(runes), "-. ")
}
