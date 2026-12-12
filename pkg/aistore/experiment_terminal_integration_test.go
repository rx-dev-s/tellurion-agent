package aistore

// F6（ODR-078 D6）真库腿：终局评估的「只允许一次」判据来自 experiments 行本身。

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_CountTerminalEvals_F6(t *testing.T) {
	store, closePool := connectTestStore(t)
	defer closePool()
	ctx := context.Background()

	const runID = "itest_terminal_run"
	defer func() {
		_, _ = store.pool.Exec(ctx, "DELETE FROM ai.experiments WHERE run_id LIKE $1", runID+"%")
	}()
	_, _ = store.pool.Exec(ctx, "DELETE FROM ai.experiments WHERE run_id LIKE $1", runID+"%")

	n, err := store.CountTerminalEvals(ctx, runID)
	require.NoError(t, err)
	assert.Zero(t, n, "没有行时必须返回 0，不能靠「查不到就放过」")

	// 普通训练期尝试（无 trial_kind / 非 hold）不计入。
	_, err = store.InsertExperiment(ctx, &Experiment{RunID: runID, Seq: 1, Hypothesis: "search"})
	require.NoError(t, err)

	// 终局评估：dataset_split=hold + params.trial_kind=terminal。
	_, err = store.InsertExperiment(ctx, &Experiment{
		RunID:        runID,
		Seq:          2,
		Hypothesis:   "terminal evaluation on holdout",
		DatasetSplit: DatasetSplitHold,
		Params:       map[string]any{"trial_kind": "terminal", "holdout": true},
	})
	require.NoError(t, err)

	n, err = store.CountTerminalEvals(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, 1, n, "只数 hold + terminal 的行")

	// 别的 run 不受影响。
	other, err := store.CountTerminalEvals(ctx, runID+"_other")
	require.NoError(t, err)
	assert.Zero(t, other)
}
