// Package contract 实现"批准绑定内容摘要"。
//
// 批准绑的是承诺，不是记录：承诺文件全文计入摘要；
// acceptance.md 先剥离证据、归宿与复选框状态，再计入。
package contract

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// File 是契约文件。
const File = "contract.json"

// Contract 是 .vibeflow/changes/<id>/contract.json 的结构。
type Contract struct {
	Schema     string `json:"schema"`
	ID         string `json:"id"`
	Level      string `json:"level"`
	Base       string `json:"base"`
	SpecDigest string `json:"spec_digest"`
	// DigestRule 记录计算摘要用的规则版本。旧契约没有这个字段，
	// 校验时走回落链；新契约总是写当前版本，避免兼容层无限累积。
	DigestRule int      `json:"digest_rule,omitempty"`
	DigestOf   []string `json:"digest_of"`
	Scope      []string `json:"scope"`
	Approved   Approval `json:"approved"`
}

// Approval 记录谁在何时批准。
type Approval struct {
	By string `json:"by"`
	At string `json:"at"`
	// Delegated 为真表示这次批准由执行者代跑（用户已授权），而不是真人当面批准。
	//
	// 为什么留这个字段：agent 独立工作时没有人可以点批准，只能自己跑 approve。
	// 那一步的行为是"代批"，不是"独立把关"。把它写进工件，是为了让后面读契约的人
	// 一眼看出该条变更缺一次独立评审——而不用去猜。
	// 它不是安全机制：谁都能加这个标志，真实身份不在威胁模型内。
	Delegated bool `json:"delegated,omitempty"`
}

// 承诺文件：全文计入。
var promiseFiles = []string{"spec.md", "requirements.md", "design.md", "tasks.md", "task.md"}

// 过程记录：算摘要前剥离。剥离不彻底会让"填证据"误判为改承诺。
var (
	// 记录行：证据、归宿、自检都算"执行记录"，不是承诺。
	// 自检的三段式（改动/观察/恢复）只能在实施后写，把它算进承诺会让
	// "先批准后实施"退化——实测三个智能体都因此多批了 1–2 次。
	recordLine = regexp.MustCompile(`(?m)^- \*\*(证据|归宿|自检)\*\*：.*$`)
	// legacyRecordLine 是 v1.0 时期的记录行：只有证据与归宿。
	// normalizeLegacy 必须用它，否则历史契约的摘要会变、R20 误报。
	legacyRecordLine = regexp.MustCompile(`(?m)^- \*\*(证据|归宿)\*\*：.*$`)
	checkbox         = regexp.MustCompile(`(?m)^(\s*)- \[[ xX]\]`)
	matrixRow        = regexp.MustCompile(`(?m)^\|[^|\n]*\|[^|\n]*\|[^|\n]*\|[^|\n]*\|\s*$`)
	matrixHead       = regexp.MustCompile(`(?m)^\| 需求 \| 验收 \| 证据 \| 归宿 \|$`)
	matrixSep        = regexp.MustCompile(`(?m)^\|[\s\-:|]+\|$`)
)

// Normalize 剥离过程记录，返回参与摘要的文本。
//
// 两类记录对三种档位都剥离：
//   - 「沉淀」节：收口时写，任何档位都可能出现在契约文件里（轻档在 task.md）；
//   - 「证据」「归宿」行：轻档写在 task.md，中重档写在 acceptance.md。
//
// 归宿矩阵与复选框状态只在 acceptance.md 里剥离：它们的匹配规则很宽
// （任意四列表格行、任意任务列表），套到 spec / design 上会误伤承诺内容。
func Normalize(name, content string) string {
	out := stripSection(content, "## 沉淀")
	// 先按原始行识别记录行并丢掉它的续行，再剥记录行本身；
	// 顺序反了会让续行失去"上一条是记录行"的上下文，剥离不到。
	out = stripRecordContinuation(out)
	out = recordLine.ReplaceAllString(out, "")
	if name == "tasks.md" {
		// 勾选是执行记录：勾一步就 R20 会让重档收口反复重新批准（实测踩到）。
		return checkbox.ReplaceAllString(out, "$1- [ ]")
	}
	if name != "acceptance.md" {
		return out
	}
	out = stripMatrix(out)
	out = checkbox.ReplaceAllString(out, "$1- [ ]")
	return out
}

// stripRecordContinuation 去掉记录行后面缩进对齐的续行。
//
// Markdown 里多行列表项是常态；只剥首行会让续行留在摘布里，
// 于是"填证据"就变成"改承诺"（实测：9 条多行证据导致 R20 失效）。
func stripRecordContinuation(content string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	skipping := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if recordLine.MatchString(line) {
			// 记录行连同缩进续行整段丢弃：留空行会让"新增一行记录"改变摘要
			// （实测：回填一段自检就让批准失效）。
			skipping = true
			continue
		}
		if skipping {
			// 续行：非空且以缩进开头；遇到顶格内容就结束
			if trimmed == "" {
				// 空行结束续行，保留它
				skipping = false
				out = append(out, line)
				continue
			}
			if strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t") {
				// 续行整行丢弃：保留空行会让"填了内容"和"没填"的摘要不同
				continue
			}
			skipping = false
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// normalizeV3 是 CHG-058 期间的规范化：记录行含自检、剥离缩进续行、
// tasks.md 也归一化复选框。
func normalizeV3(name, content string) string {
	out := stripSection(content, "## 沉淀")
	out = stripRecordContinuation(out)
	out = recordLine.ReplaceAllString(out, "")
	if name == "tasks.md" {
		return checkbox.ReplaceAllString(out, "$1- [ ]")
	}
	if name != "acceptance.md" {
		return out
	}
	out = stripMatrix(out)
	out = checkbox.ReplaceAllString(out, "$1- [ ]")
	return out
}

// normalizerFor 返回给定版本的规范化函数。
func normalizerFor(rule int) func(string, string) string {
	switch rule {
	case 1:
		return normalizeLegacy
	case 2:
		return normalizeV2
	case 3:
		return normalizeV3
	default:
		return commitmentProjection
	}
}

// normalizeV2 是 CHG-031～CHG-057 期间的规范化：记录行剥成空行、只对
// acceptance.md 归一化复选框、不剥续行。
//
// 保留它是因为摘要算法在 CHG-058 又变了一次（记录行整行丢弃）。历史契约
// 分布在这两版之间，Verify 需要依次回落。这是第二层兼容——spec 里已写明：
// 若还要第三层，就必须引入版本字段，不再靠回落。
func normalizeV2(name, content string) string {
	out := stripSection(content, "## 沉淀")
	out = legacyRecordLine.ReplaceAllString(out, "")
	if name != "acceptance.md" {
		return out
	}
	out = stripMatrix(out)
	out = checkbox.ReplaceAllString(out, "$1- [ ]")
	return out
}

// normalizeLegacy 是 v1.0 冻结时的规范化：只有 acceptance.md 剥离过程记录。
//
// 保留它只用于验证升级前写入的摘要。轻档在 task.md 里填归宿会改变旧摘要，
// 若只认新规范化，历史契约会因为实现升级而失效——那等于用工具篡改历史。
func normalizeLegacy(name, content string) string {
	out := stripSection(content, "## 沉淀")
	if name != "acceptance.md" {
		return out
	}
	out = legacyRecordLine.ReplaceAllString(out, "")
	out = stripMatrix(out)
	out = checkbox.ReplaceAllString(out, "$1- [ ]")
	return out
}

// stripMatrix 删掉归宿矩阵的数据行，保留表头与分隔行。
func stripMatrix(out string) string {
	return matrixRow.ReplaceAllStringFunc(out, func(line string) string {
		if matrixHead.MatchString(line) || matrixSep.MatchString(line) {
			return line
		}
		return ""
	})
}

// stripSection 删掉从标题行到下一个同级（## ）或更高级（# ）标题之间的内容。
//
// 「沉淀」是收口时才写的记录，不能算进承诺——否则填它就会让批准失效，
// 而没人会在批准前写沉淀。
func stripSection(content, heading string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	skipping := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if skipping {
			// 遇到下一个二级或一级标题就停止跳过，并保留该标题。
			if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "# ") {
				skipping = false
			} else {
				continue
			}
		}
		if trimmed == heading {
			skipping = true
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// DigestRuleCurrent 是当前摘要规则版本。
//
// v1：只对 acceptance.md 剥记录；
// v2：全文件剥证据/归宿（CHG-031～057）；
// v3：记录行含自检、支持续行、tasks 归一化复选框（CHG-058）；
// v4：承诺投影（本版）。
const DigestRuleCurrent = 4

// Digest 计算一条变更的承诺摘要。返回摘要与参与计算的文件名。
func Digest(dir string) (string, []string, error) { return digestWith(dir, commitmentProjection) }

// digestWith 用指定的规范化函数计算摘要。旧摘要兼容需要按旧规则再算一次。
func digestWith(dir string, normalize func(string, string) string) (string, []string, error) {
	var names []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if e.Name() == "acceptance.md" {
			names = append(names, e.Name())
			continue
		}
		for _, p := range promiseFiles {
			if e.Name() == p {
				names = append(names, e.Name())
				break
			}
		}
	}
	if len(names) == 0 {
		return "", nil, fmt.Errorf("目录内没有承诺文件（spec.md / task.md 等）")
	}
	sort.Strings(names)

	h := sha256.New()
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", nil, err
		}
		fmt.Fprintf(h, "file:%s\n", name)
		fmt.Fprintf(h, "%s\n", normalize(name, string(raw)))
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), names, nil
}

// Load 读取契约；不存在时返回 nil, nil。
func Load(dir string) (*Contract, error) {
	raw, err := os.ReadFile(filepath.Join(dir, File))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c Contract
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	return &c, nil
}

// Save 写入契约。
func Save(dir string, c Contract) error {
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, File)
	// 拒绝穿过符号链接写入：git 会原样保留符号链接，别人的分支可以把
	// contract.json 做成指向任意文件的链接，approve 就会覆盖仓库外的文件。
	if info, lerr := os.Lstat(path); lerr == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s 是符号链接，拒绝写入（避免覆盖仓库外的文件）", File)
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// Verify 比对当前内容与契约摘要。返回 "" 表示一致。
func Verify(dir string, c *Contract) (string, error) {
	got, _, err := Digest(dir)
	if err != nil {
		return "", err
	}
	if got == c.SpecDigest {
		return "", nil
	}
	// 有版本字段：只按该版本重算（新契约总会写字段，兼容层不再累积）。
	if c.DigestRule > 0 && c.DigestRule < DigestRuleCurrent {
		alt, _, err := digestWith(dir, normalizerFor(c.DigestRule))
		if err != nil {
			return "", err
		}
		if alt == c.SpecDigest {
			return "", nil
		}
		return got, nil
	}

	// 旧契约没有版本字段：依次回落。
	v3, _, err := digestWith(dir, normalizeV3)
	if err != nil {
		return "", err
	}
	if v3 == c.SpecDigest {
		return "", nil
	}
	v2, _, err := digestWith(dir, normalizeV2)
	if err != nil {
		return "", err
	}
	if v2 == c.SpecDigest {
		return "", nil
	}
	legacy, _, err := digestWith(dir, normalizeLegacy)
	if err != nil {
		return "", err
	}
	if legacy == c.SpecDigest {
		return "", nil
	}
	return got, nil
}
