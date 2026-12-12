package aistore

// F6 · 终局 holdout 的物理 / 权限隔离取数面（ODR-078 D6）。
//
// 为什么单独开一个池而不是复用 ai.* 的 Store：
//   - holdout 必须**独立数据库**（物理隔离），DSN 只来自
//     `HOLDOUT_DATABASE_DSN`，不跟随主库；
//   - 它只服务「终局评估」，搜索期进程不得访问；
//   - 连接建立即把会话钉成 `default_transaction_read_only=on`（权限隔离），
//     即使调用方误用 Exec，也只会在数据库侧被拒绝，而不是靠代码自律。
//
// 本文件只提供隔离原语与自证；终局评估的具体流程（何时开、评估什么、
// 预算与统计 N 如何与搜索期同源）仍属独立施工项，不得据此声称
// 「holdout 已闭环」。

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrHoldoutNotConfigured 表示没有配置终局 holdout 库。
var ErrHoldoutNotConfigured = errors.New(
	"aistore: holdout database is not configured (set HOLDOUT_DATABASE_DSN)")

// HoldoutStatus 是对外可核对的隔离状态（不含任何数据）。
type HoldoutStatus struct {
	// ReadOnly 表示会话实际生效的是只读事务（读 SHOW 的结果，不是配置回显）。
	ReadOnly bool `json:"read_only"`
	// Reachable 表示 ping 通过。
	Reachable bool `json:"reachable"`
	// Error 只在不可用时给出原因。
	Error string `json:"error,omitempty"`
}

// OpenHoldoutReadOnly 打开终局 holdout 库并强制只读。
//
// 失败一律返回错误（包括「只读没真正生效」）：一个能写的 holdout 不是隔离，
// 只是另一个可写库。调用方应在终局评估入口 fail-closed。
func OpenHoldoutReadOnly(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, ErrHoldoutNotConfigured
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("aistore: holdout dsn: %w", err)
	}
	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = map[string]string{}
	}
	// 会话级默认只读：holdout 库上的每条语句都在只读事务里执行。
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("aistore: holdout connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("aistore: holdout ping: %w", err)
	}

	status := CheckHoldoutReadOnly(ctx, pool)
	if !status.ReadOnly {
		pool.Close()
		return nil, fmt.Errorf("aistore: holdout session is not read-only (%s) — refusing to attach",
			status.Error)
	}
	return pool, nil
}

// CheckHoldoutReadOnly 读取会话真实的只读状态；失败时只报告原因，不 panic。
func CheckHoldoutReadOnly(ctx context.Context, pool *pgxpool.Pool) HoldoutStatus {
	if pool == nil {
		return HoldoutStatus{Error: "holdout pool not attached"}
	}
	var ro string
	if err := pool.QueryRow(ctx, "SHOW default_transaction_read_only").Scan(&ro); err != nil {
		return HoldoutStatus{Reachable: false, Error: fmt.Sprintf("show read-only: %v", err)}
	}
	return HoldoutStatus{
		Reachable: true,
		ReadOnly:  strings.EqualFold(strings.TrimSpace(ro), "on"),
	}
}
