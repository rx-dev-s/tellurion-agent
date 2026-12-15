// Command s1evidence 是 S1 1a 的探索证据驱动：把「确定性 TPE/MCTS 连续跑 N 轮」
// 这件事变成一条可复现、可审计、不会自我美化的命令。
//
// 背景：S1 出口要求「连续 100 轮」的探索证据，仓内此前没有任何驱动脚本 ——
// 只有 HTTP 端点与 pkg/ai/loop。本命令补的就是这一段，并且把「哪一轮真跑了、
// 哪一轮没跑」写成结构化证据，而不是一句「已通过」。
//
// 两种模式（诚实性是硬约束）：
//
//	-mode dry-run   进程内合成自检：真 loop.Controller + 真 TPE/MCTS 提议器 +
//	                真委员会，但回测结果由合成 runner 给出（不打网络、不写库）。
//	                输出全部标 synthetic，报告首句写明「不是证据」。
//	-mode live      打真实 agent 的 POST /api/explore/runs 并轮询
//	                GET /api/explore/runs/{id}，逐轮记录真实终态。
//	                没有隔离全栈时不会伪造：探测失败即写 blocked + 缺什么，
//	                全部轮次进「未执行」表。
//
// 用法：
//
//	go run ./tools/s1evidence -mode dry-run -rounds 100 -strategy tpe \
//	    -out reports/s1/1a/dry-run
//
//	go run ./tools/s1evidence -mode live -phase pre-run -rounds 10 -strategy mcts \
//	    -base-url http://127.0.0.1:8085 -token "$AGENT_TOKEN" \
//	    -dataset <数据集清单.json> -out reports/s1/1a/pre-run
//
// 证据 schema、失败分类与 CI artifact 路径口径见 docs/s1-evidence-pipeline.md。
//
// 严格不做的事：不把 dry-run 说成证据；不把未执行折成成功；不连共享
// tellurion-next 环境凑「真实 100 轮」。
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// options 是一次驱动运行的参数。字段与 flag 一一对应，便于测试直接构造。
type options struct {
	Mode                   string
	Phase                  string
	Rounds                 int
	Strategy               string
	MaxTries               int
	Seed                   int64
	Description            string
	DatasetPath            string
	OutDir                 string
	BaseURL                string
	Token                  string
	StartDate              string
	EndDate                string
	StockPool              []string
	PollInterval           time.Duration
	RoundTimeout           time.Duration
	MaxConsecutiveFailures int
	DryFailEvery           int
}

// 退出码：调用方（CI / 值班）靠它分流，而不是解析日志。
const (
	exitOK      = 0
	exitError   = 1
	exitBlocked = 2
	exitPartial = 3
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("s1evidence", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var o options
	var stockPool string
	fs.StringVar(&o.Mode, "mode", modeDryRun, "dry-run | live（dry-run 为合成自检，不是证据）")
	fs.StringVar(&o.Phase, "phase", phasePreRun, "live 的阶段：pre-run（预跑）| evidence（证据轮，要求 rounds>=100）")
	fs.IntVar(&o.Rounds, "rounds", 100, "连续跑多少轮")
	fs.StringVar(&o.Strategy, "strategy", "tpe", "提议器：tpe | mcts")
	fs.IntVar(&o.MaxTries, "max-tries", 20, "每轮最多尝试次数（交给 loop.Config.MaxTries）")
	fs.Int64Var(&o.Seed, "seed", 20261215, "seed 基准；第 n 轮实际 seed = 基准 + n - 1")
	fs.StringVar(&o.Description, "description", "S1 1a 确定性探索证据：低波动动量方向", "交给探索的意图描述")
	fs.StringVar(&o.DatasetPath, "dataset", "", "数据集清单文件（按内容算 sha256；live 必填）")
	fs.StringVar(&o.OutDir, "out", "", "输出目录（默认 reports/s1/1a/<UTC 时间戳>-<mode>）")
	fs.StringVar(&o.BaseURL, "base-url", os.Getenv("AGENT_BASE_URL"), "agent 地址（live 必填；也可用 AGENT_BASE_URL）")
	fs.StringVar(&o.Token, "token", os.Getenv("AGENT_TOKEN"), "bearer token（live 可选；也可用 AGENT_TOKEN；不会写进证据/日志）")
	fs.StringVar(&o.StartDate, "start-date", "", "回测区间起（YYYY-MM-DD，与 -end-date 同时给或同时留空）")
	fs.StringVar(&o.EndDate, "end-date", "", "回测区间止")
	fs.StringVar(&stockPool, "stock-pool", "", "显式票池（逗号分隔）")
	fs.DurationVar(&o.PollInterval, "poll-interval", 5*time.Second, "live 轮询间隔")
	fs.DurationVar(&o.RoundTimeout, "round-timeout", 30*time.Minute, "live 单轮超时")
	fs.IntVar(&o.MaxConsecutiveFailures, "max-consecutive-failures", 3, "live 连续失败多少轮即停（0=不停）；剩余轮次记未执行")
	fs.IntVar(&o.DryFailEvery, "dry-fail-every", 0, "dry-run 自检：每 N 轮注入一次整轮失败（0=不注入）")

	if err := fs.Parse(args); err != nil {
		return exitError
	}
	o.StockPool = splitList(stockPool)

	if err := validateOptions(&o); err != nil {
		fmt.Fprintln(stderr, "s1evidence:", err)
		return exitError
	}

	ds, err := resolveDataset(o)
	if err != nil {
		fmt.Fprintln(stderr, "s1evidence:", err)
		return exitError
	}

	outDir := o.OutDir
	if outDir == "" {
		outDir = filepath.Join("reports", "s1", "1a",
			time.Now().UTC().Format("20060102T150405Z")+"-"+o.Mode)
	}
	w, err := newEvidenceWriter(outDir)
	if err != nil {
		fmt.Fprintln(stderr, "s1evidence:", err)
		return exitError
	}

	ctx := context.Background()
	var (
		rounds  []roundRecord
		missing []string
	)
	if o.Mode == modeDryRun {
		rounds, err = runDryRun(ctx, o, ds, w)
	} else {
		missing, err = runLive(ctx, o, ds, w)
		rounds = w.rounds
	}
	if err != nil {
		fmt.Fprintln(stderr, "s1evidence:", err)
		return exitError
	}

	status := statusFor(o, missing)
	c := countRounds(rounds)
	ev := evidenceFile{
		Schema:            schemaID,
		GeneratedAt:       time.Now().UTC(),
		Status:            status,
		NotS1ExitEvidence: !isS1ExitEvidence(status, rounds),
		EvidenceStatement: evidenceStatement(status, c),
		Params:            paramsFor(o, ds),
		Missing:           missing,
		Counts:            c,
		Rounds:            rounds,
	}
	if err := w.finish(ev); err != nil {
		fmt.Fprintln(stderr, "s1evidence:", err)
		return exitError
	}

	fmt.Fprintf(stdout, "status=%s rounds=%d success=%d failure=%d not_executed=%d not_s1_exit_evidence=%t out=%s\n",
		status, c.Total, c.Success, c.Failure, c.NotExecuted, ev.NotS1ExitEvidence, outDir)
	fmt.Fprintf(stdout, "report=%s\n", filepath.Join(outDir, "report.md"))
	for _, m := range missing {
		fmt.Fprintf(stdout, "missing: %s\n", m)
	}

	switch {
	case status == statusBlocked:
		return exitBlocked
	case o.Mode == modeDryRun:
		return exitOK
	case c.Success != c.Total:
		return exitPartial
	default:
		return exitOK
	}
}

func validateOptions(o *options) error {
	o.Strategy = strings.ToLower(strings.TrimSpace(o.Strategy))
	o.Mode = strings.ToLower(strings.TrimSpace(o.Mode))
	o.Phase = strings.ToLower(strings.TrimSpace(o.Phase))

	switch o.Mode {
	case modeDryRun, modeLive:
	default:
		return fmt.Errorf("-mode 只认 %s | %s，收到 %q", modeDryRun, modeLive, o.Mode)
	}
	switch o.Strategy {
	case "tpe", "mcts":
	default:
		return fmt.Errorf("-strategy 只认 tpe | mcts，收到 %q", o.Strategy)
	}
	switch o.Phase {
	case phasePreRun, phaseEvidence:
	default:
		return fmt.Errorf("-phase 只认 %s | %s，收到 %q", phasePreRun, phaseEvidence, o.Phase)
	}
	if o.Rounds <= 0 {
		return fmt.Errorf("-rounds 必须为正，收到 %d", o.Rounds)
	}
	if o.MaxTries <= 0 {
		return fmt.Errorf("-max-tries 必须为正，收到 %d", o.MaxTries)
	}
	if o.PollInterval <= 0 || o.RoundTimeout <= 0 {
		return fmt.Errorf("-poll-interval 与 -round-timeout 必须为正")
	}
	if o.MaxConsecutiveFailures < 0 || o.DryFailEvery < 0 {
		return fmt.Errorf("-max-consecutive-failures 与 -dry-fail-every 不能为负")
	}
	if (o.StartDate == "") != (o.EndDate == "") {
		return fmt.Errorf("-start-date 与 -end-date 必须同时给或同时留空")
	}
	// 证据轮的门槛写死在代码里：10 轮预跑再怎么成功也不能叫 S1 证据。
	if o.Mode == modeLive && o.Phase == phaseEvidence && o.Rounds < 100 {
		return fmt.Errorf("证据轮要求 -rounds >= 100（S1 出口是连续 100 轮），收到 %d", o.Rounds)
	}
	if o.Mode == modeLive {
		if strings.TrimSpace(o.BaseURL) == "" {
			return fmt.Errorf("live 模式必须给 -base-url（或 AGENT_BASE_URL）")
		}
	}
	return nil
}

func resolveDataset(o options) (datasetID, error) {
	if strings.TrimSpace(o.DatasetPath) == "" {
		if o.Mode == modeLive {
			// live 缺数据集不在参数期硬失败：连不上栈时也要能写出一份
			// blocked 证据，把「缺数据集」如实列进 missing，而不是拿合成身份凑。
			return datasetID{Ref: "<unavailable>", SHA256: ""}, nil
		}
		return syntheticDataset(o.Strategy), nil
	}
	return fileDataset(o.DatasetPath)
}

func statusFor(o options, missing []string) string {
	if o.Mode == modeDryRun {
		return statusDryRun
	}
	if len(missing) > 0 {
		return statusBlocked
	}
	if o.Phase == phaseEvidence {
		return statusEvidence
	}
	return statusPreRun
}

func paramsFor(o options, ds datasetID) params {
	phase := o.Phase
	if o.Mode == modeDryRun {
		// dry-run 不是任何真实阶段：写成 dry-run，避免报告被读成「预跑」。
		phase = phaseDryRun
	}
	return params{
		Rounds:      o.Rounds,
		Strategy:    o.Strategy,
		Mode:        o.Mode,
		Phase:       phase,
		Seed:        o.Seed,
		MaxTries:    o.MaxTries,
		Description: o.Description,
		BaseURL:     o.BaseURL,
		StartDate:   o.StartDate,
		EndDate:     o.EndDate,
		StockPool:   o.StockPool,
		Dataset:     ds,
		FailEveryN:  o.DryFailEvery,
	}
}

func splitList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
