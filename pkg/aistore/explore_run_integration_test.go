package aistore

// F6：探索 run 台账的真库腿。

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_ExploreRunLifecycle_F6(t *testing.T) {
	store, closePool := connectTestStore(t)
	defer closePool()
	ctx := context.Background()

	const runID = "itest_explore_run_f6"
	cleanup := func() {
		_, _ = store.pool.Exec(ctx, "DELETE FROM ai.explore_runs WHERE run_id = $1", runID)
	}
	cleanup()
	defer cleanup()

	require.NoError(t, store.StartExploreRun(ctx, ExploreRun{
		RunID: runID, Description: "overnight explore", MaxTries: 8,
	}))

	rec, err := store.GetExploreRun(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, ExploreRunStatusRunning, rec.Status)
	assert.Equal(t, 8, rec.MaxTries)
	assert.Nil(t, rec.FinishedAt)

	payload, err := json.Marshal(map[string]any{"admitted": true, "attempts": 3})
	require.NoError(t, err)
	require.NoError(t, store.FinishExploreRun(ctx, runID, ExploreRunStatusCompleted, 3, true, ExploreRunFailureNone, "", payload))

	rec, err = store.GetExploreRun(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, ExploreRunStatusCompleted, rec.Status)
	assert.Equal(t, 3, rec.Attempts)
	assert.True(t, rec.Admitted)
	assert.Equal(t, ExploreRunFailureNone, rec.FailureClass)
	require.NotNil(t, rec.FinishedAt)
	assert.JSONEq(t, string(payload), string(rec.Result))

	runs, err := store.ListExploreRuns(ctx, 10)
	require.NoError(t, err)
	found := false
	for _, r := range runs {
		if r.RunID == runID {
			found = true
			assert.Nil(t, r.Result, "列表接口不搬运 result 大字段")
		}
	}
	assert.True(t, found, "列表必须包含刚落库的 run")

	// 收尸：只收 before 之前开始的 running 行。
	const staleID = "itest_explore_run_f6_stale"
	_, _ = store.pool.Exec(ctx, "DELETE FROM ai.explore_runs WHERE run_id = $1", staleID)
	t.Cleanup(func() { _, _ = store.pool.Exec(ctx, "DELETE FROM ai.explore_runs WHERE run_id = $1", staleID) })
	require.NoError(t, store.StartExploreRun(ctx, ExploreRun{RunID: staleID, Description: "stale"}))
	n, err := store.MarkInterruptedExploreRuns(ctx, time.Now().Add(time.Second), "itest restart")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, n, int64(1))
	stale, err := store.GetExploreRun(ctx, staleID)
	require.NoError(t, err)
	assert.Equal(t, ExploreRunStatusInterrupted, stale.Status)
	assert.Equal(t, ExploreRunFailureInterrupted, stale.FailureClass)
	assert.Equal(t, "itest restart", stale.ErrorMessage)

	// 不存在的 run 必须给哨兵错误（handler 靠它区分 404 与 500）。
	_, err = store.GetExploreRun(ctx, "does-not-exist")
	require.ErrorIs(t, err, ErrExploreRunNotFound)
}
