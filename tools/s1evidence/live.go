package main

// live 腿：打真实 agent 的探索端点，逐轮记录 run_id / 终态 / 准入 / 耗时。
//
// 它不猜测、不补默认值：拿不到终态就记 unknown，连不上就整份证据标 blocked
// 并列出缺什么。真实 100 轮只在隔离全栈上跑；共享环境不参与本驱动的证据。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"tellurion-agent/pkg/ai/loop"
)

type liveDriver struct {
	baseURL string
	token   string
	client  *http.Client
	o       options
	ds      datasetID
}

type liveAdmission struct {
	State string `json:"state"`
}

type liveRunRecord struct {
	RunID        string          `json:"run_id"`
	Status       string          `json:"status"`
	MaxTries     int             `json:"max_tries"`
	Attempts     int             `json:"attempts"`
	Admitted     bool            `json:"admitted"`
	FailureClass string          `json:"failure_class,omitempty"`
	ErrorMessage string          `json:"error_message,omitempty"`
	Result       json.RawMessage `json:"result,omitempty"`
}

// liveStatus 同时兼容两种读面形状：
//   - 实时：{run_id, running, stopped, attempts[], admission, seed, proposer}
//   - 重启后回读：{run: {status, attempts, admitted, error_message, result}, recovered: true}
type liveStatus struct {
	RunID        string            `json:"run_id"`
	Running      *bool             `json:"running"`
	Stopped      string            `json:"stopped"`
	Attempts     []json.RawMessage `json:"attempts"`
	Admission    *liveAdmission    `json:"admission"`
	FailureClass string            `json:"failure_class"`
	Recovered    bool              `json:"recovered"`
	Run          *liveRunRecord    `json:"run"`
}

type startResponse struct {
	RunID    string `json:"run_id"`
	MaxTries int    `json:"max_tries"`
	Seed     int64  `json:"seed"`
	Proposer string `json:"proposer"`
}

// liveDegradation 是 agent 侧 params.degraded 的子集：只关心 LLM 依赖环节
// （intent / causal）的状态与原因。形状见 pkg/aistore.Degradation。
type liveDegradation map[string]struct {
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}

// liveAttemptView 是实时读面 attempts[] 里本驱动关心的字段。
type liveAttemptView struct {
	Degraded liveDegradation `json:"degraded"`
}

// liveRecoveredResult 对应重启后回读的 run.result（loop.RunResult 的 JSON）。
// RunResult.Tries[].Result 是 *pipeline.Result，降级状态在其 degraded 字段。
type liveRecoveredResult struct {
	Tries []struct {
		Result *struct {
			Degraded liveDegradation `json:"degraded"`
		} `json:"result"`
	} `json:"tries"`
}

// runLive 先探测可达性，再逐轮开跑；返回 blocked 缺失项（非空即整份 blocked）。
func runLive(ctx context.Context, o options, ds datasetID, w *evidenceWriter) ([]string, error) {
	d := &liveDriver{
		baseURL: strings.TrimRight(o.BaseURL, "/"),
		token:   o.Token,
		client:  &http.Client{},
		o:       o,
		ds:      ds,
	}
	missing := d.probe(ctx)
	// 栈可达但没有数据集身份：跑出来的行归因不到一份数据，等于没有证据。
	if d.ds.SHA256 == "" {
		missing = append(missing, "数据集清单未提供（-dataset）：没有内容哈希就无法把轮次归因到一份数据，拒绝开跑")
	}
	if len(missing) > 0 {
		if err := markNotExecuted(w, o, ds, 1, o.Rounds, "blocked：前置条件不满足，本轮未执行（见 missing）"); err != nil {
			return missing, err
		}
		return missing, nil
	}

	consecutiveFailures := 0
	for i := 1; i <= o.Rounds; i++ {
		rec := d.runRound(ctx, i)
		if err := w.appendRound(rec); err != nil {
			return nil, err
		}
		if classifyRound(rec) == "failure" {
			consecutiveFailures++
		} else {
			consecutiveFailures = 0
		}
		if o.MaxConsecutiveFailures > 0 && consecutiveFailures >= o.MaxConsecutiveFailures {
			// 连续失败通常是环境级问题（鉴权 / 栈没起）。继续烧轮次只会制造
			// 更多无意义失败行，剩下的如实记未执行。
			reason := fmt.Sprintf("连续 %d 轮失败，驱动提前停止（-max-consecutive-failures=%d），本轮未执行",
				consecutiveFailures, o.MaxConsecutiveFailures)
			if err := markNotExecuted(w, o, ds, i+1, o.Rounds, reason); err != nil {
				return nil, err
			}
			break
		}
	}
	return nil, nil
}

// markNotExecuted 把 [from,to] 的轮次如实写成「未执行」。连不上、缺数据集、
// 提前停止都走这里，保证三张表里的「未执行」不是被省略出来的。
func markNotExecuted(w *evidenceWriter, o options, ds datasetID, from, to int, reason string) error {
	for i := from; i <= to; i++ {
		if err := w.appendRound(roundRecord{
			Round:        i,
			Strategy:     o.Strategy,
			Seed:         o.Seed + int64(i-1),
			DatasetHash:  ds.SHA256,
			Terminal:     termNotExecuted,
			FailureClass: failNotExecuted,
			Error:        reason,
			StartedAt:    time.Now().UTC().Format(time.RFC3339),
		}); err != nil {
			return err
		}
	}
	return nil
}

// probe 判断 agent 是否可达。只做读面探测：写面是否被鉴权挡住，由真实轮次如实记录。
func (d *liveDriver) probe(ctx context.Context) []string {
	var lastErr error
	for _, path := range []string{"/healthz", "/health"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.baseURL+path, nil)
		if err != nil {
			lastErr = err
			continue
		}
		resp, err := d.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		lastErr = fmt.Errorf("GET %s 返回 %d", path, resp.StatusCode)
	}
	if lastErr == nil {
		lastErr = errors.New("没有可用的健康读面")
	}
	return []string{
		fmt.Sprintf("agent 不可达：GET %s/healthz 与 /health 均失败（%v）", d.baseURL, lastErr),
		"隔离全栈未运行：真实轮次需要 agent + core + data + PG16 的隔离环境；本驱动不连共享 tellurion-next，也不拿它凑证据",
		"真实轮次需要数据 / 回测资源与授权消耗（S1 本身不需要 LLM，本驱动不调用模型）",
	}
}

func (d *liveDriver) runRound(ctx context.Context, round int) roundRecord {
	start := time.Now()
	seed := d.o.Seed + int64(round-1)
	rec := roundRecord{
		Round:       round,
		Strategy:    d.o.Strategy,
		Seed:        seed,
		DatasetHash: d.ds.SHA256,
		StartedAt:   start.UTC().Format(time.RFC3339),
	}

	rctx, cancel := context.WithTimeout(ctx, d.o.RoundTimeout)
	defer cancel()

	body := map[string]any{
		"description": d.o.Description,
		"max_tries":   d.o.MaxTries,
		"proposer":    d.o.Strategy,
		"seed":        seed,
	}
	if d.o.StartDate != "" {
		body["start_date"] = d.o.StartDate
		body["end_date"] = d.o.EndDate
	}
	if len(d.o.StockPool) > 0 {
		body["stock_pool"] = d.o.StockPool
	}

	var startResp startResponse
	status, raw, err := d.doJSON(rctx, http.MethodPost, "/api/explore/runs", body, &startResp)
	if err != nil {
		rec.Terminal, rec.FailureClass, rec.Error = terminalForTransport(err)
		rec.DurationMS = time.Since(start).Milliseconds()
		return rec
	}
	if status != http.StatusOK {
		rec.Terminal = termFailed
		rec.FailureClass = classifyHTTPStatus(status, raw)
		rec.Error = fmt.Sprintf("启动探索失败：HTTP %d：%s", status, snippet(raw))
		rec.DurationMS = time.Since(start).Milliseconds()
		return rec
	}
	rec.RunID = startResp.RunID
	if rec.RunID == "" {
		rec.Terminal = termFailed
		rec.FailureClass = failDriverError
		rec.Error = "启动响应里没有 run_id（无法轮询，也不把这一轮算成成功）"
		rec.DurationMS = time.Since(start).Milliseconds()
		return rec
	}

	for {
		st, raw, err := d.getStatus(rctx, rec.RunID)
		if err != nil {
			terminal, class, msg := terminalForTransport(err)
			// 轮询请求自己超时（ctx 已到期）也要收尾：不请求 stop 的话，
			// agent 侧那一轮会继续跑，证据里却已记超时 —— 两边口径不一致。
			if terminal == termTimeout {
				d.requestStop(ctx, rec.RunID)
				msg = fmt.Sprintf("单轮超过 %s 未结束，已请求 stop；本轮不计成功（%v）", d.o.RoundTimeout, err)
			}
			rec.Terminal, rec.FailureClass, rec.Error = terminal, class, msg
			rec.DurationMS = time.Since(start).Milliseconds()
			return rec
		}
		if st != http.StatusOK {
			rec.Terminal = termFailed
			rec.FailureClass = classifyHTTPStatus(st, raw)
			rec.Error = fmt.Sprintf("轮询状态失败：HTTP %d：%s", st, snippet(raw))
			rec.DurationMS = time.Since(start).Milliseconds()
			return rec
		}
		var parsed liveStatus
		if err := json.Unmarshal(raw, &parsed); err != nil {
			rec.Terminal = termFailed
			rec.FailureClass = failDriverError
			rec.Error = fmt.Sprintf("状态响应不是合法 JSON：%v", err)
			rec.DurationMS = time.Since(start).Milliseconds()
			return rec
		}
		running, terminal, admission, failureClass, attempts, errMsg := resolveStatus(&parsed)
		rec.Admission = admission
		rec.Attempts = attempts
		if !running {
			rec.Terminal, rec.FailureClass = failureForTerminal(terminal, admission, errMsg, failureClass)
			rec.Error = errMsg
			// 环境失败优先于「completed」：agent 的降级设计（模型挂了按规则继续）
			// 会让断凭证的一轮仍以 completed/admitted 收尾。环境不成立的一轮不能
			// 计入 S1 证据，必须显式记成 environment_failed。
			//
			// 只在原本会被判成功的轮次上改判：已经是模型/业务失败的轮次保留原
			// 分类，不拿环境失败去盖住委员会拒绝 / 链路失败。
			if rec.Terminal == termCompleted && rec.FailureClass == failNone {
				if reason := llmCredentialFailure(&parsed); reason != "" {
					rec.Terminal = termFailed
					rec.FailureClass = failEnvironment
					rec.Error = "环境失败：" + reason
				}
			}
			rec.DurationMS = time.Since(start).Milliseconds()
			return rec
		}
		if rctx.Err() != nil {
			d.requestStop(ctx, rec.RunID)
			rec.Terminal = termTimeout
			rec.FailureClass = failTimeout
			rec.Error = fmt.Sprintf("单轮超过 %s 未结束，已请求 stop；本轮不计成功", d.o.RoundTimeout)
			rec.DurationMS = time.Since(start).Milliseconds()
			return rec
		}
		select {
		case <-rctx.Done():
		case <-time.After(d.o.PollInterval):
		}
	}
}

func (d *liveDriver) getStatus(ctx context.Context, runID string) (int, []byte, error) {
	var out json.RawMessage
	return d.doJSON(ctx, http.MethodGet, "/api/explore/runs/"+runID, nil, &out)
}

// doJSON 发请求并返回状态码与原始响应体。out 为 *json.RawMessage 时原样返回。
func (d *liveDriver) doJSON(ctx context.Context, method, path string, body any, out any) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, d.baseURL+path, reader)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if d.token != "" {
		req.Header.Set("Authorization", "Bearer "+d.token)
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if out != nil {
		if rm, ok := out.(*json.RawMessage); ok {
			*rm = append((*rm)[:0], raw...)
		} else if resp.StatusCode == http.StatusOK && len(raw) > 0 {
			if err := json.Unmarshal(raw, out); err != nil {
				return resp.StatusCode, raw, fmt.Errorf("解析 %s 响应失败: %w", path, err)
			}
		}
	}
	return resp.StatusCode, raw, nil
}

func (d *liveDriver) requestStop(parent context.Context, runID string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 5*time.Second)
	defer cancel()
	_, _, _ = d.doJSON(ctx, http.MethodPost, "/api/explore/runs/"+runID+"/stop", nil, nil)
}

// resolveStatus 把两种读面形状折成同一组语义。terminal 为 "" 且 running=false
// 时表示「状态里没有可判的终态」，由 failureForTerminal 记 unknown。
func resolveStatus(st *liveStatus) (running bool, terminal, admission, failureClass string, attempts int, errMsg string) {
	if st.Run != nil {
		attempts = st.Run.Attempts
		errMsg = st.Run.ErrorMessage
		failureClass = st.Run.FailureClass
		admission = admissionFromResult(st.Run.Result)
		switch st.Run.Status {
		case "running":
			return true, "", admission, failureClass, attempts, errMsg
		case "completed":
			return false, termCompleted, admission, failureClass, attempts, errMsg
		case "cancelled":
			return false, termCancelled, admission, failureClass, attempts, errMsg
		case "interrupted":
			return false, termInterrupted, admission, failureClass, attempts, errMsg
		case "failed":
			return false, termFailed, admission, failureClass, attempts, errMsg
		default:
			return false, termUnknown, admission, failureClass, attempts, errMsg
		}
	}

	running = st.Running != nil && *st.Running
	attempts = len(st.Attempts)
	failureClass = st.FailureClass
	if st.Admission != nil {
		admission = st.Admission.State
	}
	if running {
		return true, "", admission, failureClass, attempts, ""
	}
	if st.Stopped == string(loop.StopCancelled) {
		return false, termCancelled, admission, failureClass, attempts, ""
	}
	return false, "", admission, failureClass, attempts, ""
}

func admissionFromResult(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var payload struct {
		Admission *liveAdmission `json:"admission"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload.Admission == nil {
		return ""
	}
	return payload.Admission.State
}

// failureForTerminal 把终态 + 准入 + 服务层 failure_class 折成（终态, 失败分类）。
// 不回退成成功。
func failureForTerminal(terminal, admission, errMsg, failureClass string) (string, string) {
	// 服务层已如实落环境失败 / 委员会拒绝时直接采信，避免把环境失败再折成
	// run_failed 或 committee_rejected（与证据层口径对齐）。
	switch failureClass {
	case failEnvironment:
		return termFailed, failEnvironment
	case failCommitteeRejected:
		return termRejected, failCommitteeRejected
	}
	switch terminal {
	case termCompleted:
		// completed 但准入不是 passed 是自相矛盾的记录，按拒绝处理（不冒充通过）。
		if admission == string(loop.AdmissionRejected) || admission == string(loop.AdmissionNotConvened) {
			return termRejected, failCommitteeRejected
		}
		return termCompleted, failNone
	case termCancelled:
		return termCancelled, failCancelled
	case termInterrupted:
		return termInterrupted, failInterrupted
	case termFailed:
		if isCommitteeMessage(errMsg) {
			return termRejected, failCommitteeRejected
		}
		return termFailed, failRunFailed
	case termUnknown:
		return termUnknown, failUnclassified
	}
	// 实时读面不给终态：只按准入判。
	switch admission {
	case string(loop.AdmissionPassed):
		return termCompleted, failNone
	case string(loop.AdmissionRejected):
		return termRejected, failCommitteeRejected
	default:
		return termUnknown, failAdmissionNotConvened
	}
}

// llmCredentialFailure 从状态快照的降级记录里识别「LLM 凭证缺失 / 鉴权失败」。
//
// 只看 LLM 依赖环节（intent / causal）：code_artifact 默认关闭是设计行为，
// 不能当成环境失败；模型返回了但内容不可用（解析失败等）属于模型失败，
// 维持既有 completed 口径（见 TestLiveModelDegradationStaysCompleted）。
func llmCredentialFailure(st *liveStatus) string {
	for _, d := range statusDegradations(st) {
		for _, key := range []string{"intent", "causal"} {
			step, ok := d[key]
			if !ok {
				continue
			}
			if reason, ok := credentialFailureReason(step.State, step.Reason); ok {
				return fmt.Sprintf("%s 环节 %s：%s", key, step.State, reason)
			}
		}
	}
	return ""
}

// statusDegradations 收集两种读面的降级记录：
//   - 实时：attempts[] 每项的 degraded；
//   - 重启回读：run.result.tries[].result.degraded。
func statusDegradations(st *liveStatus) []liveDegradation {
	var out []liveDegradation
	for _, raw := range st.Attempts {
		var a liveAttemptView
		if json.Unmarshal(raw, &a) == nil && len(a.Degraded) > 0 {
			out = append(out, a.Degraded)
		}
	}
	if st.Run != nil && len(st.Run.Result) > 0 {
		var rr liveRecoveredResult
		if json.Unmarshal(st.Run.Result, &rr) == nil {
			for _, t := range rr.Tries {
				if t.Result != nil && len(t.Result.Degraded) > 0 {
					out = append(out, t.Result.Degraded)
				}
			}
		}
	}
	return out
}

// credentialFailureReason 判断一个降级步骤是否由凭证/鉴权环境问题造成。
//
// 两条来源：
//   - disabled：装配时就没配 key（intent「AI 客户端未配置」/ causal「叙述者未配置」）；
//   - failed：LLM 调用返回 401/403/402（key 无效、无权限、配额/余额不足）。
//
// 402 也算环境：S1 出口把「LLM 配额」列为前置条件，配额耗尽不是模型能力问题。
func credentialFailureReason(state, reason string) (string, bool) {
	return loop.CredentialFailureReason(state, reason)
}

func isCommitteeMessage(msg string) bool {
	return strings.Contains(msg, "辩论未过证据门槛") || strings.Contains(msg, "DebateGate")
}

func terminalForTransport(err error) (terminal, class, msg string) {
	if errors.Is(err, context.DeadlineExceeded) {
		return termTimeout, failTimeout, err.Error()
	}
	return termFailed, failTransport, err.Error()
}

// classifyHTTPStatus 把 HTTP 状态码归到失败分类。503 的两种语义必须分开：
// 「写面无鉴权可用」与「服务没起/依赖没装配」的处置完全不同。
func classifyHTTPStatus(status int, body []byte) string {
	text := string(body)
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return failAuthRejected
	case status == http.StatusTooManyRequests:
		return failRateLimited
	case status == http.StatusServiceUnavailable && strings.Contains(text, "auth_unavailable"):
		return failAuthUnavailable
	case status == http.StatusServiceUnavailable:
		return failServiceUnavailable
	case status >= 500:
		return failUpstreamError
	case status >= 400:
		return failStartRejected
	default:
		return failUnclassified
	}
}

// snippet 把响应体压成一行并截断：证据里要看得懂，又不能把整页 HTML 装进去。
func snippet(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	if s == "" {
		return "（空响应体）"
	}
	return s
}
