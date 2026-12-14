// Package artifact 对单个工件做纯文本检查。
//
// 只覆盖不需要 ID 图与 git 的规则：R11 编号写法、R13 范围一致、
// R14 判据与反例、R15 基线提交。
package artifact

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Finding 是一条违规或提示。
type Finding struct {
	Rule    string // R11..
	Level   string // block / hint
	Message string
}

func (f Finding) String() string { return f.Rule + "：" + f.Message }

// Blocking 报告是否存在硬拦级发现。提示级与跳过级都不影响退出码。
func Blocking(findings []Finding) bool {
	for _, f := range findings {
		if f.Level != "hint" && f.Level != "skip" {
			return true
		}
	}
	return false
}

// HasSkip 报告是否存在"环境不满足、规则没执行"的跳过项。
//
// 收口时它必须影响退出码：跳过 ≠ 通过。把两者混为一谈，
// 就是 P2 说的"把未知伪装成完成"。
func HasSkip(findings []Finding) bool {
	for _, f := range findings {
		if f.Level == "skip" {
			return true
		}
	}
	return false
}

// skipFinding 表示一条规则因环境不满足而没有执行。
//
// 与 hint 的区别：hint 是"查过了，这条可以不改"；skip 是"根本没查"。
// 输出分层就是为了让这两种情况在屏幕上长得不一样。
func skipFinding(msg string) Finding {
	return Finding{Rule: "ENV", Level: "skip", Message: msg}
}

// maxArtifactBytes 是单个工件的读取上限。
//
// 检查器会在**别人的仓库**上跑（审 PR 是它的核心用法），
// 不能因为一个畸形的超大 .md 就把内存吃光。
const maxArtifactBytes = 8 << 20 // 8 MiB

// readArtifact 读取一个工件：拒绝符号链接，限制大小。
//
// 为什么拒符号链接：git 会原样保留符号链接，恶意仓库可以放
// `task.md -> ~/.ssh/id_rsa`，让检查器把仓库外的内容读进来，
// 再通过规则消息（R8/R10 会回显原文）泄露到 CI 日志里。
func readArtifact(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s 是符号链接，拒绝读取（避免读到仓库外的文件）", filepath.Base(path))
	}
	if info.Size() > maxArtifactBytes {
		return nil, fmt.Errorf("%s 过大（%d 字节，上限 %d），拒绝读取", filepath.Base(path), info.Size(), maxArtifactBytes)
	}
	return os.ReadFile(path)
}

// Frontmatter 是工件头部允许出现的机器字段。
type Frontmatter struct {
	ID         string   `json:"id"`
	Level      string   `json:"level"`
	Base       string   `json:"base"`
	Scope      []string `json:"scope"`
	Capability string   `json:"capability"` // 仅 delta.md 使用
}

// CHG 只有一种合法形态：`CHG-YYYYMMDD-XXXXXX`（日期 + 6 位 base32，ADR-0006）。
//
// 旧的三位数字（`CHG-001`）**已不再支持**——它无法跨分支唯一，两条功能分支各建一条
// 变更就必然撞号。这里不留兼容分支：迁移由使用者一次性完成，代码只认一套规则。
//
// 但"不兼容"不等于"静默忽略"：不合法的写法必须能被**认出来并报错**，
// 否则旧编号会退化成普通文本、连 R11 都不响，那比报错更糟。
// 所以另有一条宽松模式 chgLoosePattern，只用于"找候选"，不用于判定合法。
//
// 其余前缀（C/FR/AC/SC/STEP/REG）仍是「-三位数字」——它们在**单条变更内部**唯一，
// 两条分支各写 `AC-001` 是正确的，不需要全局唯一。
const (
	chgIDPattern = `CHG-[0-9]{8}-[2-9A-HJ-NP-Z]{6}`
	// chgLoosePattern 匹配"看起来像变更编号"的文本，用于把不规范写法交给 R11 报错。
	// 覆盖：旧格式 CHG-001、小写、下划线、日期位数不对、缺随机段。
	chgLoosePattern = `CHG[-_ ]?[0-9]{3,}[-_ ]?[0-9A-Za-z]{0,6}`
	idPattern       = `(?:C|FR|AC|SC|STEP|REG)-[0-9]{3}`
)

var (
	canonical = regexp.MustCompile(`^(?:` + idPattern + `|` + chgIDPattern + `)$`)
	// 单字母前缀 C 不参与宽松匹配：`head -c3`、`-c3` 这类命令行参数会被误判。
	// C-xxx 的正常写法由 canonical 覆盖，写错成 C1 时本规则不报。
	// 只认连写、短横线、下划线三种；空格分隔不认——`step 2>&1`、`head -c3`
	// 这类命令行片段会被误判成编号。
	occurrence = regexp.MustCompile(`(?i)\b(fr|ac|sc|step|chg|reg)(?:[-_][0-9]+|[0-9]+)\b`)
	baseSHA    = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	acRef      = regexp.MustCompile(`AC-[0-9]{3}`)
	// idCandidate 是"候选识别"，不是"合法性判定"：它要宽，才能把错写的编号抓出来报 R11。
	// 过滤掉占位符：`...`、`AC-xxx`、`<ID>` 都不是编号。
	idCandidate = regexp.MustCompile(`(?i)^(?:` +
		`(?:c|fr|ac|sc|step|reg)[-_]?[0-9]+` +
		`|` + chgLoosePattern +
		`)$`)
	bracketRef = regexp.MustCompile(`\[\s*((?:C|FR|AC|SC|STEP|REG)[-_ ]?[0-9]+` +
		`|` + chgLoosePattern + `)\s*\]`)
	headingRef = regexp.MustCompile(`(?m)^#{1,4}\s+((?:C|FR|AC|SC|STEP|REG)[-_ ]?[0-9]+` +
		`|` + chgLoosePattern + `)`)
	coversRef = regexp.MustCompile(`covers:\s*\[([^\]]*)\]`)
	counterEx = regexp.MustCompile(`\*\*反例\*\*`)
	heading   = regexp.MustCompile(`(?m)^##\s+.*(允许改哪|授权范围)`)
)

// Options 控制检查范围。
type Options struct {
	// Close 表示这是收口检查：R7 要求每条 AC 的归宿齐全。
	Close bool
}

// Check 读取一个工件或一个变更目录，返回全部发现。
//
// 目录形态用于中/重档：一条变更由多个文件组成，判据可能只写在其中一件里，
// 因此按"整条变更"合并后再检查。
func Check(path string) ([]Finding, error) { return CheckWith(path, Options{}) }

// CheckWith 与 Check 相同，但可控制收口语义。
func CheckWith(path string, opts Options) ([]Finding, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	var fm Frontmatter
	var body, reqBody string
	hasTasks := false
	hasDelta := false
	hasAcceptance := true // 单文件自身包含判据，视为已到写作后期
	if info.IsDir() {
		var l loaded
		l, err = loadDir(path)
		fm, body, reqBody = l.FM, l.Body, l.ReqBody
		hasTasks, hasAcceptance, hasDelta = l.HasTasks, l.HasAcceptance, l.HasDelta
	} else {
		var raw []byte
		raw, err = readArtifact(path)
		if err == nil {
			content := normalizeNewlines(string(raw))
			fm, body, err = Split(content)
			reqBody = body
			hasTasks = strings.Contains(content, "STEP-")
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	var findings []Finding
	// 编码是第一道门：带 BOM 的文件在别的工具里连 frontmatter 都读不出。
	// 检查器自己会容错剥掉 BOM（见 Split），所以这条规则是替下游把关。
	findings = append(findings, checkEncoding(path)...)
	// 只有目录形态才知道变更在哪个仓库里；单文件形态（语料、临时文件）不校验存在性。
	baseRoot := ""
	if info.IsDir() {
		baseRoot = repoRootOf(path)
	}
	findings = append(findings, checkBase(fm, baseRoot, opts.Close)...)
	// 结构解析一律基于剥离代码块后的正文；只有 R19 需要看代码块里的命令。
	structure := stripComments(stripFences(body))
	findings = append(findings, checkIDs(structure)...)
	findings = append(findings, checkScope(fm, body)...)
	// 阶段感知：还没写 acceptance 时，不要求判据；但收口必须要求。
	if hasAcceptance || opts.Close {
		findings = append(findings, checkCriteria(structure)...)
		// R8 与 R14 同一阶段：R14 问"有没有判据"，R8 问"这条判据看不看得懂"。
		findings = append(findings, checkObservability(structure)...)
	}
	findings = append(findings, checkCommandAssertions(body)...)
	// R10 看的是 spec 里的成功标准，与有没有 acceptance.md 无关：
	// 中档先写 spec 再写验收，等验收写完才提醒"SC 不可度量"就晚了。
	findings = append(findings, checkMeasure(structure)...)
	findings = append(findings, checkDangling(stripFences(reqBody), fm.ID)...)
	findings = append(findings, checkIDHygiene(stripFences(reqBody), fm.ID)...)
	findings = append(findings, checkStepScope(stripFences(reqBody), fm.Scope)...)
	g := Build(stripFences(reqBody), hasTasks)
	// R1 依赖判据存在：acceptance 缺失时，写作阶段不判断覆盖。
	if hasAcceptance || opts.Close {
		findings = append(findings, CheckGraph(g, opts.Close, Dispositions(structure))...)
	}
	if opts.Close {
		// 收口时才检查证据形态：写作阶段还没证据可看。
		// 传 body 而不是 structure：structure 已剥掉围栏内容，会让
		// "把输出贴进代码块"这个最自然的写法被判成空证据（实测误报）。
		findings = append(findings, checkEvidenceShape(body)...)
		// 判据齐不齐、豁免有没有理由：同样是记录类检查，只在收口时做。
		findings = append(findings, checkACCompleteness(body)...)
		findings = append(findings, checkSediment(structure, hasDelta)...)
		findings = append(findings, checkSedimentClaim(structure, hasDelta)...)
		if info.IsDir() {
			findings = append(findings, checkScopeCoverage(path, repoRootOf(path), fm.Scope)...)
			findings = append(findings, checkHighRisk(path, repoRootOf(path), highRiskPatterns(path))...)
			delta, ok, derr := LoadDelta(path)
			switch {
			case derr != nil:
				findings = append(findings, Finding{Rule: "R22", Level: "block", Message: "delta.md 无法解析：" + derr.Error()})
			case ok:
				findings = append(findings, checkSpecSync(path, delta)...)
			}
		}
	}
	if info.IsDir() {
		findings = append(findings, checkContract(path)...)
	}
	return findings, nil
}

// loadDir 合并目录内所有 Markdown，frontmatter 取第一个非空的。
// loaded 是一次目录读取的结果。
type loaded struct {
	FM            Frontmatter
	Body          string // 全部 Markdown 合并
	ReqBody       string // 去掉 delta.md 后的正文：增量描述的是系统终态，不是本次变更的需求
	HasTasks      bool
	HasAcceptance bool
	HasDelta      bool
}

func loadDir(dir string) (loaded, error) {
	var out loaded
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return out, fmt.Errorf("目录里没有 Markdown 工件")
	}
	hasTasks := false
	hasAcceptance := false
	hasDelta := false
	for _, n := range names {
		switch n {
		case "tasks.md":
			hasTasks = true
		case "acceptance.md":
			hasAcceptance = true
		case "delta.md":
			hasDelta = true
		case "task.md":
			// 轻档只有一个 task.md，判据就写在它里面（docs/00 §7 的三行契约）。
			// 只认 acceptance.md 会把整类轻档误判成"还没写判据"，于是 R14/R8
			// 永远不检查——而 `new` 提示用户传的正是一个目录。
			hasAcceptance = true
		}
	}
	// 让 spec.md / task.md 优先提供 frontmatter。
	sort.Slice(names, func(i, j int) bool { return rank(names[i]) < rank(names[j]) })

	var fm Frontmatter
	var body, reqBody strings.Builder
	for _, name := range names {
		raw, err := readArtifact(filepath.Join(dir, name))
		if err != nil {
			return out, err
		}
		content := normalizeNewlines(string(raw))
		got, rest, err := Split(content)
		if err != nil {
			// 附属文件（如 acceptance.md）可以没有 frontmatter。
			body.WriteString(content)
			if name != "delta.md" {
				reqBody.WriteString(content)
			}
			body.WriteString("\n")
			reqBody.WriteString("\n")
			continue
		}
		if fm.ID == "" {
			fm = got
		}
		body.WriteString(rest)
		body.WriteString("\n")
		if name != "delta.md" {
			reqBody.WriteString(rest)
			reqBody.WriteString("\n")
		}
	}
	if fm.ID == "" {
		return out, fmt.Errorf("目录内没有带 frontmatter 的工件")
	}
	out.FM = fm
	out.Body = body.String()
	out.ReqBody = reqBody.String()
	out.HasTasks = hasTasks
	out.HasAcceptance = hasAcceptance
	out.HasDelta = hasDelta
	return out, nil
}

func rank(name string) int {
	switch name {
	case "task.md", "spec.md":
		return 0
	}
	return 1
}

// normalizeNewlines 把 CRLF 与 CR 统一成 LF。
//
// 只作用于"检查器读到的文本"，不改写文件本身，也不参与摘要计算。
// Windows 上 core.autocrlf=true 克隆出来的工件全是 CRLF，不归一化会直接读不出 frontmatter。
func normalizeNewlines(s string) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// Split 切出 frontmatter 与正文。
func Split(content string) (Frontmatter, string, error) {
	var fm Frontmatter
	trimmed := strings.TrimPrefix(normalizeNewlines(content), "\ufeff")
	if !strings.HasPrefix(trimmed, "---\n") {
		return fm, "", fmt.Errorf("缺少 frontmatter（应以 --- 开头）")
	}
	rest := trimmed[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return fm, "", fmt.Errorf("frontmatter 未闭合")
	}
	if err := json.Unmarshal([]byte(rest[:end]), &fm); err != nil {
		return fm, "", fmt.Errorf("frontmatter 不是合法 JSON：%w", err)
	}
	return fm, rest[end+len("\n---\n"):], nil
}

func checkBase(fm Frontmatter, root string, close bool) []Finding {
	if fm.Base == "" {
		return []Finding{{Rule: "R15", Level: "block", Message: "缺少 base（基线提交）。它是创建变更时的 HEAD，核验要靠它比对范围。"}}
	}
	if !baseSHA.MatchString(fm.Base) {
		return []Finding{{Rule: "R15", Level: "block", Message: fmt.Sprintf("base=%q 不是提交 SHA。写 7–40 位十六进制，例如 df1fb37。", fm.Base)}}
	}
	// 格式对不代表存在：rebase / force-push 之后 base 可能已经不在仓库里，
	// 那时核验会拿一个不存在的基线比范围，等于没比。
	if root == "" {
		return nil
	}
	exists, verifiable := commitStatus(root, fm.Base)
	if !verifiable {
		// 答不上来（不是仓库 / git 不可用）时必须说出来。
		// 收口时这会影响退出码：跳过 ≠ 通过。
		if !close {
			return nil
		}
		return []Finding{skipFinding("无法确认 base " + fm.Base + " 是否存在（不是 git 仓库，或 git 不可用）：R15 已跳过，收口不算通过。")}
	}
	if !exists {
		return []Finding{{Rule: "R15", Level: "block",
			Message: fmt.Sprintf("base=%s 在本仓库不存在。rebase 或 force-push 之后基线会失效，改成当前仍存在的提交，或重新创建变更。", fm.Base)}}
	}
	return nil
}

// commitStatus 报告提交是否存在，以及这件事是否**可判定**。
//
// 三态很重要：exists=true 表示确实是提交；exists=false + verifiable=true
// 表示仓库可用、这个提交确实不存在；verifiable=false 表示问不出来
// （不是仓库、或 git 不可用）——后者不能被当成"存在"，也不能被当成"不存在"。
func commitStatus(root, sha string) (exists, verifiable bool) {
	// `^{commit}` 让"是个对象"收紧成"是个提交"：tree/blob 的 SHA 不能当基线。
	if err := exec.Command("git", "-C", root, "cat-file", "-e", sha+"^{commit}").Run(); err == nil {
		return true, true
	}
	// 区分"不是仓库 / git 不可用"与"提交不存在"。
	if exec.Command("git", "-C", root, "rev-parse", "--git-dir").Run() != nil {
		return false, false
	}
	return false, true
}

// bomUTF8 是 UTF-8 BOM 的字节序列。
var bomUTF8 = []byte{0xEF, 0xBB, 0xBF}

// checkEncoding 实现 R12：工件必须是 UTF-8 无 BOM。
//
// 逐文件报而不是只报"目录里有问题"：一条发现要能直接指出该改哪个文件，
// 否则在五件套里找哪个带了 BOM 只能靠猜。
//
// 为什么检查器自己剥 BOM（见 Split）却还要这条：剥 BOM 是本工具的容错，
// 编辑器预览、GitHub 渲染、下游解析器都没有这个容错。规范里的约定要有人守。
func checkEncoding(path string) []Finding {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	var files []string
	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				files = append(files, filepath.Join(path, e.Name()))
			}
		}
	} else {
		files = []string{path}
	}

	var out []Finding
	for _, f := range files {
		name := filepath.Base(f)
		info, statErr := os.Lstat(f)
		if statErr != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			out = append(out, skipFinding(name+" 是符号链接，已跳过 R12（不读取仓库外的文件）。"))
			continue
		}
		raw, err := readArtifact(f)
		if err != nil {
			out = append(out, skipFinding(name+" 无法读取（"+err.Error()+"）：R12 已跳过。"))
			continue
		}
		switch {
		case bytes.HasPrefix(raw, bomUTF8):
			out = append(out, Finding{Rule: "R12", Level: "block",
				Message: name + "：文件开头有 UTF-8 BOM。另存为「UTF-8 无 BOM」——BOM 会让首行 frontmatter 在别的工具里解析失败。"})
		case !utf8.Valid(raw):
			out = append(out, Finding{Rule: "R12", Level: "block",
				Message: name + "：不是合法的 UTF-8。最常见的原因是按 GBK/GB18030 存过；另存为 UTF-8。"})
		}
	}
	return out
}

// isPlaceholder 报告一段填写值是不是模板占位符：整段被尖括号包住，或就是 `...`。
//
// 占位符是"这里待填写"的提示，不是声明。把它当声明会让 `vibeflow new`
// 刚创建的工件落地就报阻断（R13/R18），用户第一分钟看到的是"工具坏了"，
// 而不是"请填这一节"。
func isPlaceholder(s string) bool {
	s = strings.TrimSpace(s)
	if s == "..." {
		return true
	}
	return len(s) > 1 && strings.HasPrefix(s, "<") && strings.HasSuffix(s, ">")
}

// checkIDs 只检查结构化引用位置。
//
// 早期版本全文扫描，结果把 `/tmp/chg001.err`、`head -c3` 这类自由文本
// 当成编号误报。编号只可能出现在这几类位置，其余位置不认。
func checkIDs(body string) []Finding {
	seen := map[string]bool{}
	var out []Finding
	for _, tok := range structuredIDTokens(body) {
		if seen[tok] {
			continue
		}
		seen[tok] = true
		if !canonical.MatchString(tok) {
			out = append(out, Finding{Rule: "R11", Level: "block", Message: idFormatMessage(tok)})
		}
	}
	return out
}

// idFormatMessage 给出针对该前缀的改法。
//
// CHG 单独一条：旧的三位数字（CHG-001）已不再支持（ADR-0006），
// 光说"写法不规范"会让人以为补个零就行，必须指出正确形态与迁移方向。
func idFormatMessage(tok string) string {
	if strings.HasPrefix(strings.ToUpper(tok), "CHG") {
		return fmt.Sprintf("%q 不是有效的变更编号：应为 CHG-YYYYMMDD-XXXXXX（创建日期 + 6 位随机），"+
			"例如 CHG-20261120-7F3A2C。三位数字的旧编号已不再支持（ADR-0006），需要用新格式重建编号。", tok)
	}
	return fmt.Sprintf("%q 编号写法不规范（在引用位置），应写成大写前缀 + 短横线 + 三位数字。", tok)
}

// structuredIDTokens 提取"引用位置"上的编号候选。
func structuredIDTokens(body string) []string {
	var out []string
	// 方括号引用：[FR001] / [AC-1]
	for _, m := range bracketRef.FindAllStringSubmatch(body, -1) {
		if idCandidate.MatchString(m[1]) {
			out = append(out, m[1])
		}
	}
	// 标题：### FR001 / ### AC-1
	for _, m := range headingRef.FindAllStringSubmatch(body, -1) {
		if idCandidate.MatchString(m[1]) {
			out = append(out, m[1])
		}
	}
	// covers:[...] 里的编号。占位符（`covers:[...]`、`[AC-xxx]`）不是 ID 候选，要过滤掉。
	for _, m := range coversRef.FindAllStringSubmatch(body, -1) {
		for _, tok := range strings.FieldsFunc(m[1], func(r rune) bool {
			return r == ',' || r == ' '
		}) {
			if idCandidate.MatchString(tok) {
				out = append(out, tok)
			}
		}
	}
	return out
}

func checkScope(fm Frontmatter, body string) []Finding {
	declared := Normalize(fm.Scope)
	listed := bodyScope(body)
	if len(declared) == 0 && len(listed) == 0 {
		return nil
	}
	if strings.Join(declared, "\n") != strings.Join(listed, "\n") {
		return []Finding{{Rule: "R13", Level: "block", Message: fmt.Sprintf("frontmatter 的 scope %v 与正文清单 %v 不一致。两处必须相同。", declared, listed)}}
	}
	return nil
}

// bodyScope 取「允许改哪 / 授权范围」小节下第一个代码块的内容。
//
// 占位符不算声明：模板里那行 `<一行一个路径>` 是给填写者的提示。
// 若把它当声明，`new` 刚创建的工件立刻报 R13——那正是"第一分钟就红"。
func bodyScope(body string) []string {
	loc := heading.FindStringIndex(body)
	if loc == nil {
		return nil
	}
	rest := body[loc[1]:]
	open := strings.Index(rest, "```")
	if open < 0 {
		return nil
	}
	rest = rest[open:]
	nl := strings.Index(rest, "\n")
	if nl < 0 {
		return nil
	}
	rest = rest[nl+1:]
	closeIdx := strings.Index(rest, "```")
	if closeIdx < 0 {
		return nil
	}
	return dropPlaceholders(Normalize(strings.Split(rest[:closeIdx], "\n")))
}

// dropPlaceholders 去掉占位符行，其余顺序不变。
func dropPlaceholders(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if isPlaceholder(it) {
			continue
		}
		out = append(out, it)
	}
	return out
}

// Normalize 去掉空白与空行，保留顺序。
func Normalize(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if s := strings.TrimSpace(it); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func checkCriteria(body string) []Finding {
	var out []Finding
	// 只认结构化写法「**反例**：」，避免标题或散文里出现"反例"就算数。
	if !counterEx.MatchString(body) {
		out = append(out, Finding{Rule: "R14", Level: "block", Message: "没有反例（需要写成「**反例**：」）。补一条「什么情况算没做到」。"})
	}
	if !acRef.MatchString(body) {
		out = append(out, Finding{Rule: "R14", Level: "block", Message: "没有可观察的验收判据（AC-xxx）。至少写一条。"})
	}
	return out
}

// ReadFrontmatter 读取一个变更目录或工件文件的 frontmatter。
func ReadFrontmatter(path string) (Frontmatter, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Frontmatter{}, err
	}
	if info.IsDir() {
		l, err := loadDir(path)
		return l.FM, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Frontmatter{}, err
	}
	fm, _, err := Split(string(raw))
	return fm, err
}

// HasAcceptance 报告目录（或单文件）是否已有验收判据内容。
//
// 目录形态下两种文件都算：中·重档是 acceptance.md，轻档是 task.md
// （判据写在它里面）。只认 acceptance.md 会把轻档判成"还没写判据"。
func HasAcceptance(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	if !info.IsDir() {
		raw, err := os.ReadFile(path)
		return err == nil && strings.Contains(string(raw), "AC-")
	}
	for _, name := range []string{"acceptance.md", "task.md"} {
		if _, err := os.Stat(filepath.Join(path, name)); err == nil {
			return true
		}
	}
	return false
}

// HasContract 报告变项目录里是否已有批准记录。
//
// 单文件形态也查同一目录：契约就在这个文件旁边，报"尚未批准"会让人以为
// 批准丢了（实测：传目录通过、传 task.md 却报尚未批准）。
func HasContract(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	dir := path
	if !info.IsDir() {
		dir = filepath.Dir(path)
	}
	_, err = os.Stat(filepath.Join(dir, "contract.json"))
	return err == nil
}
