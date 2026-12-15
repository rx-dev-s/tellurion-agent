package main

// dry-run 自检腿：用**真的** loop.Controller / TPE / MCTS / 委员会 跑 N 轮，
// 只把「回测执行」换成进程内合成结果。
//
// 它证明的是驱动与证据管线能连续跑满 N 轮、能正确落每一轮的终态与失败分类，
// 不证明任何策略优劣，也不是 S1 出口证据 —— 证据文件里每一行都标 synthetic。

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"tellurion-agent/pkg/ai/debate"
	"tellurion-agent/pkg/ai/intent"
	"tellurion-agent/pkg/ai/loop"
	"tellurion-agent/pkg/ai/pipeline"
	"tellurion-agent/pkg/ai/search"
)

// runDryRun 连续跑 o.Rounds 轮并把每轮证据交给 writer。
func runDryRun(ctx context.Context, o options, ds datasetID, w *evidenceWriter) ([]roundRecord, error) {
	for i := 1; i <= o.Rounds; i++ {
		rec := dryRound(ctx, o, ds, i)
		if err := w.appendRound(rec); err != nil {
			return nil, err
		}
	}
	return w.rounds, nil
}

// dryRound 跑一轮并折成证据行。
//
// 失败注入（-dry-fail-every N）是**合成**的整轮失败：该轮所有尝试都返回错误，
// 于是本轮没有可评审产物、委员会按「证据不齐」拒绝。它用来验证失败表与失败
// 分类确实会亮，而不是永远空着。
func dryRound(ctx context.Context, o options, ds datasetID, round int) roundRecord {
	start := time.Now()
	seed := o.Seed + int64(round-1)
	runID := fmt.Sprintf("dryrun-%s-%04d", o.Strategy, round)

	space := &search.SearchSpace{Params: []search.ParamDef{
		{Name: "lookback_days", Type: "int", Min: 5, Max: 250},
	}}
	var proposer loop.Proposer
	if o.Strategy == "mcts" {
		proposer = loop.NewMCTSProposer(space, seed)
	} else {
		proposer = loop.NewTPEProposer(space, seed)
	}

	runner := &syntheticRunner{
		strategy: o.Strategy,
		round:    round,
		// 只注入「整轮失败」，不注入「部分尝试失败」：否则本轮仍有最优产物，
		// 失败表永远不会亮，自检就白做了。
		fail: o.DryFailEvery > 0 && round%o.DryFailEvery == 0,
	}
	ctrl := loop.NewController(runner, proposer, nil).WithCommittee(debate.Committee{})

	out, err := ctrl.Run(ctx, loop.Config{
		RunID:        runID,
		Description:  o.Description,
		MaxTries:     o.MaxTries,
		DatasetSplit: "train",
	})

	rec := roundRecord{
		Round:       round,
		RunID:       runID,
		Strategy:    o.Strategy,
		Seed:        seed,
		DatasetHash: ds.SHA256,
		StartedAt:   start.UTC().Format(time.RFC3339),
		Synthetic:   true,
	}
	if out != nil {
		rec.Attempts = len(out.Tries)
		if out.Admission != nil {
			rec.Admission = string(out.Admission.State)
		}
	}

	switch {
	case err == nil && out != nil && out.Admission != nil && out.Admission.Passed():
		rec.Terminal = termCompleted
		rec.FailureClass = failNone
	case errors.Is(err, loop.ErrDebateGateClosed):
		rec.Terminal = termRejected
		rec.FailureClass = failCommitteeRejected
		rec.Error = err.Error()
	case err != nil:
		rec.Terminal = termFailed
		rec.FailureClass = failDriverError
		rec.Error = err.Error()
	default:
		rec.Terminal = termUnknown
		rec.FailureClass = failUnclassified
		rec.Error = "loop.Run 返回了既无错误也无可放行准入的结果"
	}
	rec.DurationMS = time.Since(start).Milliseconds()
	return rec
}

// syntheticRunner 实现 loop.TryRunner：给出可复现的合成回测结果，不打网络、不写库。
type syntheticRunner struct {
	strategy string
	round    int
	seq      int
	fail     bool
}

func (r *syntheticRunner) Execute(ctx context.Context, _ string, _ pipeline.BacktestRunner) (*pipeline.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r.fail {
		return nil, fmt.Errorf("dry-run 注入的合成链路失败（第 %d 轮全部尝试）", r.round)
	}
	seq := r.seq
	r.seq++

	sharpe := 0.40 + 0.01*float64(seq) + 0.001*float64(r.round%17)
	values := make([]domain.PortfolioValue, 60)
	for i := range values {
		values[i] = domain.PortfolioValue{
			TotalValue: 1_000_000 * (1 + sharpe*float64(i)/100),
			Cash:       200_000,
			Positions:  800_000,
		}
	}
	universe := 100

	return &pipeline.Result{
		ID:     fmt.Sprintf("dryrun-backtest-%s-%04d-%03d", r.strategy, r.round, seq),
		Status: pipeline.StageComplete,
		Intent: &intent.Intent{
			RawText:      "dry-run synthetic",
			StrategyName: "dry-run",
			Indicators:   []string{"sma"},
		},
		ExperimentID: int64(r.round*1000 + seq + 1),
		BacktestResult: &domain.BacktestResult{
			TotalReturn:     0.05 + sharpe/20,
			AnnualReturn:    sharpe / 2,
			SharpeRatio:     sharpe,
			SortinoRatio:    sharpe * 1.2,
			MaxDrawdown:     0.08,
			WinRate:         0.55,
			TotalTrades:     42,
			WinTrades:       23,
			LoseTrades:      19,
			AvgHoldingDays:  5,
			CalmarRatio:     0.7,
			PortfolioValues: values,
			UniverseMaxSize: &universe,
		},
	}, nil
}
