package main

// F6（ODR-078 D6）：终局 holdout 评估的 HTTP 腿。
//
// 覆盖五条拒绝路径 + 成功路径：
//  1. holdout 实例未配置 → 503（不退化到主库回测）；
//  2. run 不存在 → 404；
//  3. run 未 completed / 未 admitted → 409；
//  4. 同一 run 已有终局评估 → 409（拒绝在 holdout 上多重比较）；
//  5. 成功：落一行 dataset_split=hold 的 experiment，N 前后都取自全历史账本；
//  6. holdout 回测失败 → 502，且该 experiment 行必须被收尾成 failed。

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion-agent/pkg/aistore"
)

type fakeTerminalStore struct {
	run        aistore.ExploreRun
	runErr     error
	terminal   int
	statsSeq   []int
	statsCalls int
}

func (f *fakeTerminalStore) GetExploreRun(context.Context, string) (aistore.ExploreRun, error) {
	if f.runErr != nil {
		return aistore.ExploreRun{}, f.runErr
	}
	return f.run, nil
}

func (f *fakeTerminalStore) ExperimentTrialStats(context.Context, string) (aistore.TrialStats, error) {
	idx := f.statsCalls
	f.statsCalls++
	if idx >= len(f.statsSeq) {
		idx = len(f.statsSeq) - 1
	}
	return aistore.TrialStats{Total: f.statsSeq[idx]}, nil
}

func (f *fakeTerminalStore) CountTerminalEvals(context.Context, string) (int, error) {
	return f.terminal, nil
}

type fakeExpSink struct {
	inserted     []*aistore.Experiment
	completed    map[int64]*aistore.ExperimentMetrics
	completeErrs map[int64]string
	nextID       int64
}

func (f *fakeExpSink) InsertExperiment(_ context.Context, e *aistore.Experiment) (int64, error) {
	f.nextID++
	f.inserted = append(f.inserted, e)
	return f.nextID, nil
}

func (f *fakeExpSink) UpdateExperiment(context.Context, int64, aistore.ExperimentUpdate) error {
	return nil
}

func (f *fakeExpSink) CompleteExperiment(_ context.Context, id int64, m *aistore.ExperimentMetrics, errMsg string) error {
	if f.completed == nil {
		f.completed = map[int64]*aistore.ExperimentMetrics{}
		f.completeErrs = map[int64]string{}
	}
	if m != nil {
		f.completed[id] = m
	}
	if errMsg != "" {
		f.completeErrs[id] = errMsg
	}
	return nil
}

type fakeHoldoutRunner struct {
	result *domain.BacktestResult
	err    error
	got    []string
}

func (f *fakeHoldoutRunner) RunBacktest(_ context.Context, strategy string, pool []string, start, end string) (*domain.BacktestResult, error) {
	f.got = []string{strategy, start, end}
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func terminalEvalRouter(h *TerminalEvalHandler) *gin.Engine {
	r := gin.New()
	h.RegisterRoutes(r.Group("/api"))
	return r
}

func postTerminalEval(t *testing.T, r *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/research/terminal-eval", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

const terminalEvalBody = `{
	"run_id": "run-1",
	"strategy": "momentum",
	"strategy_params": {"lookback": 20},
	"stock_pool": ["600000.SH"],
	"start_date": "2026-01-05",
	"end_date": "2026-06-30",
	"initial_capital": 1000000,
	"locked_params": {"fill_timing": "next_open", "slippage_rate": 0.0001, "commission_rate": 0.0003}
}`

func completedAdmittedRun() aistore.ExploreRun {
	now := time.Now()
	return aistore.ExploreRun{
		RunID: "run-1", Status: aistore.ExploreRunStatusCompleted,
		Attempts: 12, Admitted: true, StartedAt: now, UpdatedAt: now,
	}
}

func TestTerminalEval_503WhenHoldoutNotConfigured_F6(t *testing.T) {
	store := &fakeTerminalStore{run: completedAdmittedRun(), statsSeq: []int{5}}
	r := terminalEvalRouter(NewTerminalEvalHandler(store, &fakeExpSink{}, nil))

	w := postTerminalEval(t, r, terminalEvalBody)
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "TERMINAL_EVAL_HOLDOUT_BACKTEST_URL")
}

func TestTerminalEval_404UnknownRun_F6(t *testing.T) {
	store := &fakeTerminalStore{runErr: aistore.ErrExploreRunNotFound}
	r := terminalEvalRouter(NewTerminalEvalHandler(store, &fakeExpSink{}, &fakeHoldoutRunner{}))

	w := postTerminalEval(t, r, terminalEvalBody)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestTerminalEval_RejectsUnfinishedOrUnadmitted_F6(t *testing.T) {
	running := completedAdmittedRun()
	running.Status = aistore.ExploreRunStatusRunning
	r := terminalEvalRouter(NewTerminalEvalHandler(&fakeTerminalStore{run: running}, &fakeExpSink{}, &fakeHoldoutRunner{}))
	assert.Equal(t, http.StatusConflict, postTerminalEval(t, r, terminalEvalBody).Code)

	rejected := completedAdmittedRun()
	rejected.Admitted = false
	r = terminalEvalRouter(NewTerminalEvalHandler(&fakeTerminalStore{run: rejected}, &fakeExpSink{}, &fakeHoldoutRunner{}))
	assert.Equal(t, http.StatusConflict, postTerminalEval(t, r, terminalEvalBody).Code)
}

func TestTerminalEval_RejectsDuplicate_F6(t *testing.T) {
	store := &fakeTerminalStore{run: completedAdmittedRun(), terminal: 1}
	r := terminalEvalRouter(NewTerminalEvalHandler(store, &fakeExpSink{}, &fakeHoldoutRunner{}))

	w := postTerminalEval(t, r, terminalEvalBody)
	require.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "already recorded")
}

func TestTerminalEval_RecordsHoldoutExperiment_F6(t *testing.T) {
	store := &fakeTerminalStore{run: completedAdmittedRun(), statsSeq: []int{5, 6}}
	sink := &fakeExpSink{}
	runner := &fakeHoldoutRunner{result: &domain.BacktestResult{
		TotalReturn: 0.083, SharpeRatio: 1.42, TotalTrades: 33,
	}}
	r := terminalEvalRouter(NewTerminalEvalHandler(store, sink, runner))

	w := postTerminalEval(t, r, terminalEvalBody)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	require.Len(t, sink.inserted, 1)
	exp := sink.inserted[0]
	assert.Equal(t, "run-1", exp.RunID)
	assert.Equal(t, aistore.DatasetSplitHold, exp.DatasetSplit, "终局评估必须标 hold，不能被当成训练期尝试")
	assert.Equal(t, "momentum", exp.StrategyName)
	assert.Equal(t, "terminal", exp.Params["trial_kind"])
	assert.Equal(t, true, exp.Params["holdout"])

	require.NotNil(t, sink.completed[1], "必须收尾成 completed 并带上指标")
	assert.InDelta(t, 1.42, sink.completed[1].SharpeRatio, 1e-9)

	body := w.Body.String()
	assert.Contains(t, body, `"before":5`)
	assert.Contains(t, body, `"after":6`, "N 必须取自同一个全历史账本")
	assert.Equal(t, []string{"momentum", "2026-01-05", "2026-06-30"}, runner.got)
}

func TestTerminalEval_RunnerFailureMarksExperimentFailed_F6(t *testing.T) {
	store := &fakeTerminalStore{run: completedAdmittedRun(), statsSeq: []int{5}}
	sink := &fakeExpSink{}
	runner := &fakeHoldoutRunner{err: errors.New("holdout core 503")}
	r := terminalEvalRouter(NewTerminalEvalHandler(store, sink, runner))

	w := postTerminalEval(t, r, terminalEvalBody)
	require.Equal(t, http.StatusBadGateway, w.Code)
	assert.Contains(t, w.Body.String(), "holdout core 503")
	require.Contains(t, sink.completeErrs, int64(1),
		"失败也必须收尾 experiment 行，否则启动收尸会把它当成进程崩溃的孤儿")
}
