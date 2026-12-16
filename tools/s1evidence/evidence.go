package main

// 本文件是 S1 1a 证据管线的**证据形状**：schema 版本、终态词表、失败分类词表、
// 三类结果（成功 / 失败 / 未执行）的判定口径，以及落盘与报告渲染。
//
// 诚实性约束（写死在代码里，不靠人记得）：
//   - 只有 `mode=live` 且 `phase=evidence` 且**全部轮次成功**时，
//     `not_s1_exit_evidence` 才为 false；其余一律为 true，并在每张表头写明状态。
//   - dry-run 全部行带 `synthetic=true`，报告第一句就说明「合成自检，不是证据」。
//   - 「未执行」的轮次不会被折成成功，也不会被悄悄省略：它们单独一张表。

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// schemaID 是证据文件格式的身份。形状变了必须升版本，不能悄悄改字段语义。
	schemaID = "agent.s1.explore_evidence/v1"

	modeDryRun = "dry-run"
	modeLive   = "live"

	phasePreRun   = "pre-run"
	phaseEvidence = "evidence"
	phaseDryRun   = "dry-run"

	statusDryRun   = "dry_run"
	statusPreRun   = "pre_run"
	statusEvidence = "evidence"
	statusBlocked  = "blocked"
)

// 终态词表。只有 completed 表示「这一轮跑完且委员会放行」。
const (
	termCompleted   = "completed"
	termRejected    = "rejected"
	termCancelled   = "cancelled"
	termFailed      = "failed"
	termInterrupted = "interrupted"
	termTimeout     = "timeout"
	termNotExecuted = "not_executed"
	termUnknown     = "unknown"
)

// 失败分类词表。稳定的字符串（写进证据文件，消费方按它分流，不解析自然语言）。
const (
	failNone                 = "none"
	failNotExecuted          = "not_executed"
	failStartRejected        = "start_rejected"
	failAuthRejected         = "auth_rejected"
	failAuthUnavailable      = "auth_unavailable"
	failServiceUnavailable   = "service_unavailable"
	failRateLimited          = "rate_limited"
	failUpstreamError        = "upstream_error"
	failTransport            = "transport_error"
	failTimeout              = "timeout"
	failCommitteeRejected    = "committee_rejected"
	failRunFailed            = "run_failed"
	failCancelled            = "cancelled"
	failInterrupted          = "interrupted"
	failAdmissionNotConvened = "admission_not_convened"
	failDriverError          = "driver_error"
	failUnclassified         = "unclassified"
	// failEnvironment 是「环境失败」：LLM 凭证缺失 / 鉴权失败（无 key、401/403/402）。
	// 它与 run_failed / committee_rejected 这类模型或业务失败分开记 —— agent 侧
	// 「模型挂了按规则继续」是设计行为，但断凭证的一轮不能因此被算成成功。
	failEnvironment = "environment_failed"
)

var terminalStates = map[string]bool{
	termCompleted:   true,
	termRejected:    true,
	termCancelled:   true,
	termFailed:      true,
	termInterrupted: true,
	termTimeout:     true,
	termNotExecuted: true,
	termUnknown:     true,
}

var failureClasses = map[string]bool{
	failNone:                 true,
	failNotExecuted:          true,
	failStartRejected:        true,
	failAuthRejected:         true,
	failAuthUnavailable:      true,
	failServiceUnavailable:   true,
	failRateLimited:          true,
	failUpstreamError:        true,
	failTransport:            true,
	failTimeout:              true,
	failCommitteeRejected:    true,
	failRunFailed:            true,
	failCancelled:            true,
	failInterrupted:          true,
	failAdmissionNotConvened: true,
	failDriverError:          true,
	failUnclassified:         true,
	failEnvironment:          true,
}

// datasetID 是一份数据集的身份：引用名 + 内容哈希。
type datasetID struct {
	Ref    string `json:"dataset_ref"`
	SHA256 string `json:"dataset_sha256"`
	Bytes  int64  `json:"dataset_bytes"`
}

// params 是本轮驱动实际使用的参数（证据可复现的前提）。
type params struct {
	Rounds      int       `json:"rounds"`
	Strategy    string    `json:"strategy"`
	Mode        string    `json:"mode"`
	Phase       string    `json:"phase"`
	Seed        int64     `json:"seed"`
	MaxTries    int       `json:"max_tries"`
	Description string    `json:"description"`
	BaseURL     string    `json:"base_url,omitempty"`
	StartDate   string    `json:"start_date,omitempty"`
	EndDate     string    `json:"end_date,omitempty"`
	StockPool   []string  `json:"stock_pool,omitempty"`
	Dataset     datasetID `json:"dataset"`
	FailEveryN  int       `json:"dry_fail_every,omitempty"`
}

// roundRecord 是一轮探索的证据行。一行一轮，缺字段一律留空而不是补默认值。
type roundRecord struct {
	Round        int    `json:"round"`
	RunID        string `json:"run_id"`
	Strategy     string `json:"strategy"`
	Seed         int64  `json:"seed"`
	DatasetHash  string `json:"dataset_sha256"`
	Terminal     string `json:"terminal_state"`
	Admission    string `json:"admission,omitempty"`
	DurationMS   int64  `json:"duration_ms"`
	Attempts     int    `json:"attempts"`
	FailureClass string `json:"failure_class"`
	Error        string `json:"error,omitempty"`
	StartedAt    string `json:"started_at"`
	Synthetic    bool   `json:"synthetic"`
}

// counts 是三张表的行数（成功 / 失败 / 未执行）。
type counts struct {
	Total       int `json:"total"`
	Success     int `json:"success"`
	Failure     int `json:"failure"`
	NotExecuted int `json:"not_executed"`
}

// evidenceFile 是 evidence.json 的形状（也是 manifest 的超集）。
type evidenceFile struct {
	Schema      string    `json:"schema"`
	GeneratedAt time.Time `json:"generated_at"`
	Status      string    `json:"status"`
	// NotS1ExitEvidence 为 true 时，任何读者/工具都不该把它当成 S1 出口证据。
	NotS1ExitEvidence bool          `json:"not_s1_exit_evidence"`
	EvidenceStatement string        `json:"evidence_statement"`
	Params            params        `json:"params"`
	Missing           []string      `json:"missing,omitempty"`
	Counts            counts        `json:"counts"`
	Rounds            []roundRecord `json:"rounds"`
}

// manifest 是给 CI / 看板读的小文件：不含逐轮明细。
type manifest struct {
	Schema            string    `json:"schema"`
	GeneratedAt       time.Time `json:"generated_at"`
	Status            string    `json:"status"`
	NotS1ExitEvidence bool      `json:"not_s1_exit_evidence"`
	EvidenceStatement string    `json:"evidence_statement"`
	Params            params    `json:"params"`
	Missing           []string  `json:"missing,omitempty"`
	Counts            counts    `json:"counts"`
}

// classifyRound 把一轮结果归到三张表之一。
//
// 成功只认「终态 completed 且无失败分类」；未执行只认显式 not_executed；
// 其余全部算失败 —— 不回退成成功，也不为了表格好看把它们藏起来。
func classifyRound(r roundRecord) string {
	switch {
	case r.FailureClass == failNotExecuted || r.Terminal == termNotExecuted:
		return "not_executed"
	case r.Terminal == termCompleted && r.FailureClass == failNone:
		return "success"
	default:
		return "failure"
	}
}

func countRounds(rounds []roundRecord) counts {
	c := counts{Total: len(rounds)}
	for _, r := range rounds {
		switch classifyRound(r) {
		case "success":
			c.Success++
		case "failure":
			c.Failure++
		default:
			c.NotExecuted++
		}
	}
	return c
}

// isS1ExitEvidence 是唯一允许声称「这是 S1 出口证据」的判定。
//
// 四条同时成立才行：live、evidence 阶段、100 轮以上、全部成功。任何一条不成立，
// 证据文件都会显式标 not_s1_exit_evidence=true，并在报告里说明差在哪。
func isS1ExitEvidence(status string, rounds []roundRecord) bool {
	if status != statusEvidence {
		return false
	}
	if len(rounds) < 100 {
		return false
	}
	return countRounds(rounds).Success == len(rounds)
}

func evidenceStatement(status string, c counts) string {
	switch status {
	case statusDryRun:
		return "dry-run 合成自检：全部轮次为进程内模拟，不产生真实回测，不是 S1 出口证据"
	case statusPreRun:
		return fmt.Sprintf("预跑：%d 轮真实链路预跑，不是 S1 出口证据（S1 出口要求连续 100 轮成功）", c.Total)
	case statusBlocked:
		return "blocked：未执行任何真实轮次（前置条件不满足，缺什么见 missing）"
	case statusEvidence:
		if c.Success == c.Total {
			return fmt.Sprintf("S1 证据轮：%d 轮全部成功（仍需人工签收，不由脚本自证）", c.Total)
		}
		return fmt.Sprintf("S1 证据轮未跑满：%d 轮中成功 %d、失败 %d、未执行 %d —— 不构成连续 100 轮证据",
			c.Total, c.Success, c.Failure, c.NotExecuted)
	default:
		return "状态未知"
	}
}

// fileDataset 读一份数据集清单文件并算内容哈希。只认文件本身，不解释其语义。
func fileDataset(path string) (datasetID, error) {
	f, err := os.Open(path)
	if err != nil {
		return datasetID{}, fmt.Errorf("打开数据集文件失败: %w", err)
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return datasetID{}, fmt.Errorf("读取数据集文件失败: %w", err)
	}
	return datasetID{
		Ref:    filepath.Base(path),
		SHA256: "sha256:" + hex.EncodeToString(h.Sum(nil)),
		Bytes:  n,
	}, nil
}

// syntheticDataset 给 dry-run 一个可区分的合成数据集身份（不会冒充真实文件）。
func syntheticDataset(strategy string) datasetID {
	sum := sha256.Sum256([]byte("synthetic:s1-1a:dry-run:" + strategy))
	return datasetID{
		Ref:    "<synthetic:dry-run>",
		SHA256: "sha256:" + hex.EncodeToString(sum[:]),
		Bytes:  0,
	}
}

// evidenceWriter 负责落盘：jsonl 逐轮追加（长跑中途崩了也有前 N 轮），
// 收尾时写 evidence.json / manifest.json / report.md。
type evidenceWriter struct {
	dir    string
	jsonl  *os.File
	buf    *bufio.Writer
	rounds []roundRecord
}

func newEvidenceWriter(dir string) (*evidenceWriter, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %w", err)
	}
	f, err := os.Create(filepath.Join(dir, "evidence.jsonl"))
	if err != nil {
		return nil, fmt.Errorf("创建 evidence.jsonl 失败: %w", err)
	}
	return &evidenceWriter{dir: dir, jsonl: f, buf: bufio.NewWriter(f)}, nil
}

func (w *evidenceWriter) appendRound(r roundRecord) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("序列化第 %d 轮证据失败: %w", r.Round, err)
	}
	if _, err := w.buf.Write(append(raw, '\n')); err != nil {
		return fmt.Errorf("写第 %d 轮证据失败: %w", r.Round, err)
	}
	if err := w.buf.Flush(); err != nil {
		return fmt.Errorf("刷新第 %d 轮证据失败: %w", r.Round, err)
	}
	w.rounds = append(w.rounds, r)
	return nil
}

func (w *evidenceWriter) finish(ev evidenceFile) error {
	defer w.jsonl.Close()
	raw, err := json.MarshalIndent(ev, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 evidence.json 失败: %w", err)
	}
	if err := os.WriteFile(filepath.Join(w.dir, "evidence.json"), append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("写 evidence.json 失败: %w", err)
	}
	m := manifest{
		Schema: ev.Schema, GeneratedAt: ev.GeneratedAt, Status: ev.Status,
		NotS1ExitEvidence: ev.NotS1ExitEvidence, EvidenceStatement: ev.EvidenceStatement,
		Params: ev.Params, Missing: ev.Missing, Counts: ev.Counts,
	}
	mraw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 manifest.json 失败: %w", err)
	}
	if err := os.WriteFile(filepath.Join(w.dir, "manifest.json"), append(mraw, '\n'), 0o644); err != nil {
		return fmt.Errorf("写 manifest.json 失败: %w", err)
	}
	if err := os.WriteFile(filepath.Join(w.dir, "report.md"), []byte(renderReport(ev)), 0o644); err != nil {
		return fmt.Errorf("写 report.md 失败: %w", err)
	}
	return nil
}

// tableStatusLabel 是每张表头必须出现的状态词（「预跑 / 未执行」不能藏进正文）。
func tableStatusLabel(status string) string {
	switch status {
	case statusDryRun:
		return "dry-run 合成自检（不是证据）"
	case statusPreRun:
		return "预跑（非 S1 出口证据）"
	case statusBlocked:
		return "未执行（blocked）"
	case statusEvidence:
		return "S1 证据轮"
	default:
		return "状态未知"
	}
}

// renderReport 生成三张结果表。表头固定带状态，避免读者误以为已经通过。
func renderReport(ev evidenceFile) string {
	var b strings.Builder
	label := tableStatusLabel(ev.Status)
	fmt.Fprintf(&b, "# S1 1a 探索证据 — %s\n\n", label)
	fmt.Fprintf(&b, "- 证据 schema：`%s`\n", ev.Schema)
	fmt.Fprintf(&b, "- 生成时间：%s\n", ev.GeneratedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- 模式 / 阶段：`%s` / `%s`\n", ev.Params.Mode, ev.Params.Phase)
	fmt.Fprintf(&b, "- 参数：轮数 %d、策略 `%s`、seed 基准 %d、max_tries %d\n",
		ev.Params.Rounds, ev.Params.Strategy, ev.Params.Seed, ev.Params.MaxTries)
	if ev.Params.Dataset.SHA256 == "" {
		fmt.Fprintf(&b, "- 数据集：`%s`（未提供内容哈希：本份证据不能归因到具体数据）\n", ev.Params.Dataset.Ref)
	} else {
		fmt.Fprintf(&b, "- 数据集：`%s` / `%s`（%d 字节）\n",
			ev.Params.Dataset.Ref, ev.Params.Dataset.SHA256, ev.Params.Dataset.Bytes)
	}
	if ev.Params.BaseURL != "" {
		fmt.Fprintf(&b, "- Agent 地址：`%s`\n", ev.Params.BaseURL)
	}
	fmt.Fprintf(&b, "- 计数：总计 %d / 成功 %d / 失败 %d / 未执行 %d\n",
		ev.Counts.Total, ev.Counts.Success, ev.Counts.Failure, ev.Counts.NotExecuted)
	fmt.Fprintf(&b, "- 是否 S1 出口证据：**%s**\n", yesNo(!ev.NotS1ExitEvidence))
	fmt.Fprintf(&b, "\n> %s\n", ev.EvidenceStatement)
	if len(ev.Missing) > 0 {
		b.WriteString("\n**缺失项（blocked 原因）：**\n\n")
		for _, m := range ev.Missing {
			fmt.Fprintf(&b, "- %s\n", m)
		}
	}
	b.WriteString("\n")

	tableRows := splitRounds(ev.Rounds)
	b.WriteString("## 表 A · 成功 —— 状态：" + label + "\n\n")
	b.WriteString("> 本表只收「终态 completed 且无失败分类」的轮次；" + label + "。\n\n")
	b.WriteString(renderTable(tableRows["success"], "无"))
	b.WriteString("\n## 表 B · 失败 —— 状态：" + label + "\n\n")
	b.WriteString("> 本表收启动被拒 / 鉴权失败 / 超时 / 委员会拒绝 / 链路失败 / 环境失败（LLM 凭证或配额）等一切非成功轮次；失败分类见列。\n\n")
	b.WriteString(renderTable(tableRows["failure"], "无（本模式下没有失败轮次）"))
	b.WriteString("\n## 表 C · 未执行 —— 状态：" + label + "\n\n")
	b.WriteString("> 未执行 = 没有真实回测、没有 run_id，不折成成功，也不省略。\n\n")
	b.WriteString(renderTable(tableRows["not_executed"], "无（所有轮次都已执行）"))
	b.WriteString("\n")
	return b.String()
}

func splitRounds(rounds []roundRecord) map[string][]roundRecord {
	out := map[string][]roundRecord{"success": {}, "failure": {}, "not_executed": {}}
	for _, r := range rounds {
		k := classifyRound(r)
		out[k] = append(out[k], r)
	}
	return out
}

func renderTable(rows []roundRecord, empty string) string {
	if len(rows) == 0 {
		return "_" + empty + "_\n"
	}
	var b strings.Builder
	b.WriteString("| 轮次 | run_id | 策略 | dataset hash | 终态 | 准入 | 耗时(ms) | 尝试数 | 失败分类 | 备注 |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range rows {
		runID := r.RunID
		if runID == "" {
			runID = "—"
		}
		admission := r.Admission
		if admission == "" {
			admission = "—"
		}
		duration := fmt.Sprintf("%d", r.DurationMS)
		attempts := fmt.Sprintf("%d", r.Attempts)
		if r.Terminal == termNotExecuted {
			duration = "—"
			attempts = "—"
		}
		note := r.Error
		if r.Synthetic {
			if note != "" {
				note = "合成：" + note
			} else {
				note = "合成（dry-run）"
			}
		}
		fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			r.Round, cell(runID), cell(r.Strategy), cell(shortHash(r.DatasetHash)),
			cell(r.Terminal), cell(admission), duration, attempts,
			cell(r.FailureClass), cell(truncate(note, 240)))
	}
	return b.String()
}

func shortHash(h string) string {
	if len(h) <= 19 {
		return h
	}
	return h[:19] + "…"
}

// cell 让单元格内容不会把 Markdown 表格撑坏。
func cell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	if s == "" {
		return "—"
	}
	return s
}

func yesNo(v bool) string {
	if v {
		return "是"
	}
	return "否"
}

// truncate 限制单元格长度：完整错误仍在 evidence.json 里，表格只放能读的前半段。
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
