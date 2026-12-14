package adoption

// F7 真库腿：resolve 之后 `/api/pipeline/calibration` 的 sample_size 必须增长。
//
// handler 只是把台账交给 adoption.Compute；这条用例把「写回填 → 读校准」
// 串起来，证明两端口径同源（不是各自维护一份计数）。
// TEST_DATABASE_DSN 未设置时 skip。

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kitdb "github.com/ruoxizhnya/tellurion-kit/db"
	"tellurion-agent/pkg/aistore"
)

func TestCalibration_GrowsAfterResolve_F7(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN 未设置：跳过校准真库腿")
	}
	ctx := context.Background()
	pool, err := kitdb.Connect(ctx, dsn, kitdb.DefaultPoolOptions())
	require.NoError(t, err)
	defer pool.Close()
	require.NoError(t, aistore.Migrate(ctx, pool))
	store := aistore.NewStoreWithPool(pool)

	const proposal = "itest_f7_calibration_1"
	// 台账是全表口径（/api/pipeline/calibration 不替调用方筛行），本用例写进去
	// 的行必须自己删掉：否则同一 DB 上的下一轮套件（CI 的 -race 腿）会把这条
	// 已回填行算进别人的校准集/快照。
	cleanup := func() {
		_, _ = pool.Exec(ctx, "DELETE FROM ai.adoption_ledger WHERE proposal_id = $1", proposal)
	}
	defer cleanup()
	cleanup()

	_, err = store.InsertAdoptionDecision(ctx, aistore.AdoptionDecision{
		ProposalID:        proposal,
		Actor:             "itest",
		Adopted:           true,
		ClaimedConfidence: 0.6,
		// outcome 未回填：应计入 pending，不计入 sample_size
	})
	require.NoError(t, err)

	entries, err := store.ListAdoptionLedger(ctx)
	require.NoError(t, err)
	before := Compute(filterByProposal(entries, proposal))
	assert.Equal(t, 0, before.SampleSize, "未回填不得进校准样本")
	assert.Equal(t, 1, before.Pending)

	_, err = store.ResolveAdoptionDecision(ctx, proposal, true, "exp:itest")
	require.NoError(t, err)

	entries, err = store.ListAdoptionLedger(ctx)
	require.NoError(t, err)
	after := Compute(filterByProposal(entries, proposal))
	assert.Equal(t, 1, after.SampleSize, "回填后 sample_size 必须增长")
	assert.Equal(t, 0, after.Pending, "回填后不再计入待回填")
	assert.InDelta(t, 1.0, after.HitRate, 1e-9)
}

func filterByProposal(entries []aistore.AdoptionDecision, proposal string) []aistore.AdoptionDecision {
	out := make([]aistore.AdoptionDecision, 0, 1)
	for _, e := range entries {
		if e.ProposalID == proposal {
			out = append(out, e)
		}
	}
	return out
}
