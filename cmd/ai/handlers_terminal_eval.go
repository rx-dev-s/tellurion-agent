package main

// F6（ODR-078 D6）：终局 holdout 评估。
//
// 协议（本轮落地的部分；产品协议本体见 ODR-078 D6 / agent docs/dataflow.md §4.2）：
//
//  1. **触发**：搜索 run 已 `completed` 且 `admitted=true`（交易委员会通过）后，
//     由人显式调用本端点。终局评估绝不自动发生 —— 自动评估等于把「看过 holdout」
//     变成搜索循环的一部分，那正是 holdout 要防止的事。
//  2. **评估什么**：调用方给出冻结的候选（strategy + strategy_params + 票池 +
//     区间 + 初始本金 + locked_params）。参数不由本服务猜，也不从 run 记录里
//     反推 —— 冻结值必须是可审阅的显式输入。
//  3. **数据隔离**：本服务不直接打开 holdout 库；它只向
//     `TERMINAL_EVAL_HOLDOUT_BACKTEST_URL` 指向的**独立 core 实例**提交回测。
//     该实例的数据源就是 holdout 库（只读凭据在部署侧保证）。未配置该 URL 时
//     端点显式 503，不退化到主库回测 —— 那会把留出集当训练集用。
//  4. **N 同源**：多重检验分母与搜索期同一个来源（`ExperimentTrialStats(ctx,"")`
//     全历史账本）。终局评估自身也落一行 `dataset_split=hold` 的 experiment，
//     所以它既读同一账本、也进同一账本；不另立计数器。
//  5. **判定**：本端点只记录 holdout 指标，不做自动准入 —— 「通过/拒绝」由人
//     按采纳台账登记（F7 的 resolve 回填 outcome_hit）。一次 run 只允许一次
//     终局评估（409），否则重复评估就是在 holdout 上做多重比较。

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ruoxizhnya/tellurion-kit/httpserver"

	"tellurion-agent/pkg/ai/client"
	"tellurion-agent/pkg/ai/pipeline"
	"tellurion-agent/pkg/aistore"
)

// terminalEvalStore 是终局评估需要的只读台账面。*aistore.Store 满足它。
type terminalEvalStore interface {
	GetExploreRun(ctx context.Context, runID string) (aistore.ExploreRun, error)
	ExperimentTrialStats(ctx context.Context, runID string) (aistore.TrialStats, error)
	CountTerminalEvals(ctx context.Context, runID string) (int, error)
}

// TerminalEvalHandler 处理 POST /api/research/terminal-eval。
type TerminalEvalHandler struct {
	store   terminalEvalStore
	sink    pipeline.ExperimentSink
	holdout pipeline.BacktestRunner
	// timeout 是单次 holdout 回测的上限；0 取默认 15 分钟。
	timeout time.Duration
}

// NewTerminalEvalHandler 装配终局评估。holdout 为 nil = 未配置 holdout 实例，
// 端点显式 503（不退化到主库）。
func NewTerminalEvalHandler(store terminalEvalStore, sink pipeline.ExperimentSink, holdout pipeline.BacktestRunner) *TerminalEvalHandler {
	return &TerminalEvalHandler{store: store, sink: sink, holdout: holdout}
}

// RegisterRoutes 注册终局评估路由。
func (h *TerminalEvalHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/research/terminal-eval", h.Run)
}

// registerTerminalEvalRoutes 是装配根入口：store / sink 任一缺失时端点 503。
//
// 用显式判空转换接口值：具体指针的 nil 塞进接口会变成非 nil 接口值（P0-5 坑）。
func registerTerminalEvalRoutes(router *gin.Engine, store *aistore.Store, sink pipeline.ExperimentSink, holdout pipeline.BacktestRunner) {
	var s terminalEvalStore
	if store != nil {
		s = store
	}
	h := NewTerminalEvalHandler(s, sink, holdout)
	h.RegisterRoutes(router.Group("/api"))
}

// terminalEvalRequest 是一次终局评估的显式输入。
type terminalEvalRequest struct {
	RunID          string               `json:"run_id" binding:"required"`
	Strategy       string               `json:"strategy" binding:"required"`
	StrategyParams map[string]any       `json:"strategy_params"`
	StockPool      []string             `json:"stock_pool" binding:"required"`
	StartDate      string               `json:"start_date" binding:"required"`
	EndDate        string               `json:"end_date" binding:"required"`
	InitialCapital float64              `json:"initial_capital" binding:"required"`
	LockedParams   *client.LockedParams `json:"locked_params" binding:"required"`
	Hypothesis     string               `json:"hypothesis"`
	ProtocolRef    string               `json:"protocol_ref"`
}

// terminalEvalResponse 是终局评估的回执。
type terminalEvalResponse struct {
	RunID        string                     `json:"run_id"`
	ExperimentID int64                      `json:"experiment_id"`
	Status       string                     `json:"status"`
	DatasetSplit string                     `json:"dataset_split"`
	Metrics      *aistore.ExperimentMetrics `json:"metrics,omitempty"`
	Error        string                     `json:"error,omitempty"`
	SearchTrials terminalTrialSnapshot      `json:"search_trials"`
	Note         string                     `json:"note"`
}

// terminalTrialSnapshot 记录评估前后全历史试验分母，证明「N 同源」。
type terminalTrialSnapshot struct {
	Before int `json:"before"`
	After  int `json:"after"`
}

const terminalEvalNote = "终局评估只记录 holdout 指标，不自动准入；通过/拒绝请在采纳台账登记（resolve outcome_hit）"

// Run 执行一次终局 holdout 评估。
func (h *TerminalEvalHandler) Run(c *gin.Context) {
	if h.store == nil || h.sink == nil {
		httpserver.Fail(c, http.StatusServiceUnavailable, "terminal eval ledger not configured")
		return
	}
	if h.holdout == nil {
		httpserver.Fail(c, http.StatusServiceUnavailable,
			"holdout backtest endpoint not configured: set TERMINAL_EVAL_HOLDOUT_BACKTEST_URL to an isolated core instance backed by the holdout database")
		return
	}
	var req terminalEvalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.Error(c, http.StatusBadRequest, err)
		return
	}
	if req.InitialCapital <= 0 {
		httpserver.Fail(c, http.StatusBadRequest, "initial_capital must be positive (protocol-frozen value)")
		return
	}

	ctx := c.Request.Context()
	run, err := h.store.GetExploreRun(ctx, req.RunID)
	if err != nil {
		if errors.Is(err, aistore.ErrExploreRunNotFound) {
			httpserver.Fail(c, http.StatusNotFound, "explore run not found")
			return
		}
		httpserver.Error(c, http.StatusInternalServerError, err)
		return
	}
	if run.Status != aistore.ExploreRunStatusCompleted {
		httpserver.Fail(c, http.StatusConflict,
			"explore run is not completed; terminal evaluation is only allowed after the search phase finished")
		return
	}
	if !run.Admitted {
		httpserver.Fail(c, http.StatusConflict,
			"explore run was not admitted by the committee; terminal evaluation is only for admitted candidates")
		return
	}
	already, err := h.store.CountTerminalEvals(ctx, req.RunID)
	if err != nil {
		httpserver.Error(c, http.StatusInternalServerError, err)
		return
	}
	if already > 0 {
		httpserver.Fail(c, http.StatusConflict,
			"terminal evaluation already recorded for this run; repeated holdout evaluation would be multiple comparisons")
		return
	}

	before, err := h.store.ExperimentTrialStats(ctx, "")
	if err != nil {
		httpserver.Error(c, http.StatusInternalServerError, err)
		return
	}

	params := map[string]any{
		"trial_kind":      "terminal",
		"holdout":         true,
		"protocol_ref":    req.ProtocolRef,
		"strategy_params": req.StrategyParams,
		"locked_params": map[string]any{
			"fill_timing":     req.LockedParams.FillTiming,
			"slippage_rate":   req.LockedParams.SlippageRate,
			"commission_rate": req.LockedParams.CommissionRate,
		},
		"initial_capital": req.InitialCapital,
	}
	hypothesis := req.Hypothesis
	if hypothesis == "" {
		hypothesis = "terminal evaluation on holdout"
	}
	expID, err := h.sink.InsertExperiment(ctx, &aistore.Experiment{
		RunID:        req.RunID,
		Seq:          run.Attempts + 1,
		Hypothesis:   hypothesis,
		Params:       params,
		DatasetSplit: aistore.DatasetSplitHold,
		StrategyName: req.Strategy,
	})
	if err != nil {
		httpserver.Error(c, http.StatusInternalServerError, err)
		return
	}

	timeout := h.timeout
	if timeout <= 0 {
		timeout = 15 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	runCtx = client.WithInitialCapitalInContext(runCtx, req.InitialCapital)
	runCtx = client.WithLockedParamsInContext(runCtx, *req.LockedParams)

	bt, btErr := h.holdout.RunBacktest(runCtx, req.Strategy, req.StockPool, req.StartDate, req.EndDate)
	if btErr != nil {
		// 失败也要收尾这一行：留在 running 的行会被启动收尸误判成「进程崩了」。
		if cerr := h.sink.CompleteExperiment(context.Background(), expID, nil, btErr.Error()); cerr != nil {
			c.Header("X-Terminal-Eval-Complete-Error", cerr.Error())
		}
		c.JSON(http.StatusBadGateway, terminalEvalResponse{
			RunID:        req.RunID,
			ExperimentID: expID,
			Status:       "failed",
			DatasetSplit: aistore.DatasetSplitHold,
			Error:        btErr.Error(),
			SearchTrials: terminalTrialSnapshot{Before: before.Total, After: before.Total},
			Note:         terminalEvalNote,
		})
		return
	}

	metrics := &aistore.ExperimentMetrics{}
	if bt != nil {
		metrics.SharpeRatio = bt.SharpeRatio
		metrics.TotalReturn = bt.TotalReturn
		metrics.TotalTrades = bt.TotalTrades
	}
	if err := h.sink.CompleteExperiment(context.Background(), expID, metrics, ""); err != nil {
		httpserver.Error(c, http.StatusInternalServerError, err)
		return
	}
	after, _ := h.store.ExperimentTrialStats(ctx, "")
	c.JSON(http.StatusOK, terminalEvalResponse{
		RunID:        req.RunID,
		ExperimentID: expID,
		Status:       "completed",
		DatasetSplit: aistore.DatasetSplitHold,
		Metrics:      metrics,
		SearchTrials: terminalTrialSnapshot{Before: before.Total, After: after.Total},
		Note:         terminalEvalNote,
	})
}
