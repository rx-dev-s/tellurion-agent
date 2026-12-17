package main

// 服务层终态口径（S1 出口服务层修复）：
// completed 只给真正跑完且被委员会准入的成功轮；断 LLM 凭证 / 上游不可达
// 必须落 failed + failure_class，不得写 completed，也不得 admitted。

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tellurion-agent/pkg/ai/debate"
	"tellurion-agent/pkg/ai/loop"
	"tellurion-agent/pkg/ai/pipeline"
	"tellurion-agent/pkg/aistore"
)

type terminalRunner struct {
	degraded aistore.Degradation
	err      error
}

func (r *terminalRunner) Execute(ctx context.Context, _ string, _ pipeline.BacktestRunner) (*pipeline.Result, error) {
	ec := pipeline.ExperimentContextFrom(ctx)
	res := &pipeline.Result{
		ID:             "job",
		Status:         pipeline.StageComplete,
		ExperimentID:   int64(ec.Seq + 1),
		Degraded:       r.degraded,
		BacktestResult: &domain.BacktestResult{SharpeRatio: 1.2, TotalTrades: 5},
	}
	if r.err != nil {
		return res, r.err
	}
	return res, nil
}

type nilCommittee struct{}

func (nilCommittee) Convene(debate.Docket) *debate.Conclusion { return nil }

func newTerminalTestHandler(runner loop.TryRunner) (*ExploreHandler, *fakeExploreRunStore) {
	store := newFakeExploreRunStore()
	h := NewExploreHandler(runner, nil)
	h.runStore = store
	return h, store
}

func waitFinishedRun(t *testing.T, store *fakeExploreRunStore, runID string) aistore.ExploreRun {
	t.Helper()
	var rec aistore.ExploreRun
	require.Eventually(t, func() bool {
		got, ok := store.finishedRecord(runID)
		if ok {
			rec = got
		}
		return ok
	}, 2*time.Second, 10*time.Millisecond, "run 收尾必须落台账")
	return rec
}

func TestExploreRunTerminal_SuccessStaysCompleted(t *testing.T) {
	h, store := newTerminalTestHandler(&terminalRunner{})
	r := newExploreRouter(h)

	runID := startRun(t, r, `{"description":"做一个动量策略","max_tries":2}`)
	st := waitDone(t, r, runID)
	rec := waitFinishedRun(t, store, runID)

	assert.Equal(t, aistore.ExploreRunStatusCompleted, rec.Status)
	assert.Equal(t, aistore.ExploreRunFailureNone, rec.FailureClass)
	assert.True(t, rec.Admitted, "委员会通过的成功轮 admitted 必须为 true")
	assert.Empty(t, rec.ErrorMessage)
	require.NotNil(t, st.Admission)
	assert.Equal(t, loop.AdmissionPassed, st.Admission.State)
	assert.Equal(t, aistore.ExploreRunFailureNone, st.FailureClass)
}

func TestExploreRunTerminal_LLMCredentialFailureIsEnvironmentFailure(t *testing.T) {
	cases := []struct {
		name   string
		state  string
		reason string
	}{
		{"无 key", aistore.DegradedDisabled, "AI 客户端未配置（无 key 或未指定模型）"},
		{"key 无效 401", aistore.DegradedFailed, "AI API returned status 401"},
		{"key 无权限 403", aistore.DegradedFailed, "AI API returned status 403"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &terminalRunner{degraded: aistore.Degradation{
				"intent": {State: tc.state, Reason: tc.reason},
			}}
			h, store := newTerminalTestHandler(runner)
			r := newExploreRouter(h)

			runID := startRun(t, r, `{"description":"做一个动量策略","max_tries":1}`)
			st := waitDone(t, r, runID)
			rec := waitFinishedRun(t, store, runID)

			assert.NotEqual(t, aistore.ExploreRunStatusCompleted, rec.Status,
				"断 LLM 凭证不得写 completed")
			assert.Equal(t, aistore.ExploreRunStatusFailed, rec.Status)
			assert.Equal(t, aistore.ExploreRunFailureEnvironment, rec.FailureClass)
			assert.False(t, rec.Admitted, "环境失败不得 admitted")
			assert.Contains(t, rec.ErrorMessage, "环境失败")
			require.NotNil(t, st.Admission)
			assert.False(t, st.Admission.Passed(), "环境失败时准入不得为 passed")
			assert.Equal(t, aistore.ExploreRunFailureEnvironment, st.FailureClass)
		})
	}
}

func TestExploreRunTerminal_UpstreamUnreachableIsEnvironmentFailure(t *testing.T) {
	runner := &terminalRunner{
		err: errors.New(`Backtest failed: Post "http://core:8085/api/backtest": dial tcp: connection refused`),
	}
	h, store := newTerminalTestHandler(runner)
	r := newExploreRouter(h)

	runID := startRun(t, r, `{"description":"做一个动量策略","max_tries":1}`)
	st := waitDone(t, r, runID)
	rec := waitFinishedRun(t, store, runID)

	assert.Equal(t, aistore.ExploreRunStatusFailed, rec.Status)
	assert.Equal(t, aistore.ExploreRunFailureEnvironment, rec.FailureClass)
	assert.False(t, rec.Admitted, "上游不可达不得 admitted")
	assert.Contains(t, rec.ErrorMessage, "环境失败")
	assert.Contains(t, rec.ErrorMessage, "上游不可达")
	require.NotNil(t, st.Admission)
	assert.False(t, st.Admission.Passed())
}

func TestExploreRunTerminal_CommitteeNotConvenedIsNotCompleted(t *testing.T) {
	h, store := newTerminalTestHandler(&terminalRunner{})
	h.WithCommittee(nilCommittee{})
	r := newExploreRouter(h)

	runID := startRun(t, r, `{"description":"做一个动量策略","max_tries":1}`)
	st := waitDone(t, r, runID)
	rec := waitFinishedRun(t, store, runID)

	assert.Equal(t, aistore.ExploreRunStatusFailed, rec.Status)
	assert.Equal(t, aistore.ExploreRunFailureAdmissionNotConvened, rec.FailureClass)
	assert.False(t, rec.Admitted, "admitted 只由委员会结论决定：未开会不得为 true")
	require.NotNil(t, st.Admission)
	assert.False(t, st.Admission.Passed())
}
