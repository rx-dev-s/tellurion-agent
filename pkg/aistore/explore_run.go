package aistore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// 探索 run 的持久化状态（F6）。
const (
	ExploreRunStatusRunning     = "running"
	ExploreRunStatusCompleted   = "completed"
	ExploreRunStatusCancelled   = "cancelled"
	ExploreRunStatusFailed      = "failed"
	ExploreRunStatusInterrupted = "interrupted"
)

// ExploreRunInterruptedReason 是启动期收尸写进 error_message 的固定原因。
const ExploreRunInterruptedReason = "interrupted: process restarted before the run finished"

// ExploreRun 是 ai.explore_runs 的一行。
//
// 它只承载「这一轮是什么、跑到哪、最后怎样」；单次尝试的证据仍在
// ai.experiments（按 run_id 关联）。
type ExploreRun struct {
	RunID        string          `json:"run_id"`
	Description  string          `json:"description"`
	Status       string          `json:"status"`
	MaxTries     int             `json:"max_tries"`
	Attempts     int             `json:"attempts"`
	Admitted     bool            `json:"admitted"`
	ErrorMessage string          `json:"error_message,omitempty"`
	Result       json.RawMessage `json:"result,omitempty"`
	StartedAt    time.Time       `json:"started_at"`
	FinishedAt   *time.Time      `json:"finished_at,omitempty"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// StartExploreRun 落一行 running（同 run_id 重复启动按最新描述/预算覆盖）。
func (s *Store) StartExploreRun(ctx context.Context, run ExploreRun) error {
	if run.Status == "" {
		run.Status = ExploreRunStatusRunning
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO ai.explore_runs (run_id, description, status, max_tries, started_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (run_id) DO UPDATE SET
			description = EXCLUDED.description,
			status = EXCLUDED.status,
			max_tries = EXCLUDED.max_tries,
			updated_at = NOW()
	`, run.RunID, run.Description, run.Status, run.MaxTries)
	if err != nil {
		return fmt.Errorf("failed to start explore run %q: %w", run.RunID, err)
	}
	return nil
}

// FinishExploreRun 收尾一行 run。status 必须是终态；attempts/admitted/errMsg/result
// 一并落库，供重启后读回。重复收尾按最后一次写入（同一 run 只有一条收尾路径）。
func (s *Store) FinishExploreRun(ctx context.Context, runID, status string, attempts int, admitted bool, errMsg string, result json.RawMessage) error {
	switch status {
	case ExploreRunStatusCompleted, ExploreRunStatusCancelled, ExploreRunStatusFailed, ExploreRunStatusInterrupted:
	default:
		return fmt.Errorf("invalid terminal explore run status %q", status)
	}
	var payload []byte
	if len(result) > 0 {
		payload = []byte(result)
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE ai.explore_runs
		SET status = $2, attempts = $3, admitted = $4, error_message = $5,
		    result = $6, finished_at = NOW(), updated_at = NOW()
		WHERE run_id = $1
	`, runID, status, attempts, admitted, errMsg, payload)
	if err != nil {
		return fmt.Errorf("failed to finish explore run %q: %w", runID, err)
	}
	return nil
}

// ListExploreRuns 按开始时间倒序返回最近 limit 轮（不含 result 大字段）。
func (s *Store) ListExploreRuns(ctx context.Context, limit int) ([]ExploreRun, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT run_id, description, status, max_tries, attempts, admitted,
		       error_message, NULL::jsonb, started_at, finished_at, updated_at
		FROM ai.explore_runs
		ORDER BY started_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list explore runs: %w", err)
	}
	defer rows.Close()

	var out []ExploreRun
	for rows.Next() {
		var r ExploreRun
		if err := rows.Scan(&r.RunID, &r.Description, &r.Status, &r.MaxTries, &r.Attempts,
			&r.Admitted, &r.ErrorMessage, &r.Result, &r.StartedAt, &r.FinishedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan explore run: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate explore runs: %w", err)
	}
	return out, nil
}

// GetExploreRun 读一轮 run（含 result）；不存在 ⇒ ErrExploreRunNotFound。
var ErrExploreRunNotFound = errors.New("explore run not found")

func (s *Store) GetExploreRun(ctx context.Context, runID string) (ExploreRun, error) {
	var r ExploreRun
	err := s.pool.QueryRow(ctx, `
		SELECT run_id, description, status, max_tries, attempts, admitted,
		       error_message, result, started_at, finished_at, updated_at
		FROM ai.explore_runs
		WHERE run_id = $1
	`, runID).Scan(&r.RunID, &r.Description, &r.Status, &r.MaxTries, &r.Attempts,
		&r.Admitted, &r.ErrorMessage, &r.Result, &r.StartedAt, &r.FinishedAt, &r.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ExploreRun{}, fmt.Errorf("explore run %q: %w", runID, ErrExploreRunNotFound)
		}
		return ExploreRun{}, fmt.Errorf("failed to get explore run %q: %w", runID, err)
	}
	return r, nil
}

// MarkInterruptedExploreRuns 是启动期收尸：把 before 之前开始、仍停在 running
// 的 run 标成 interrupted（进程已经没了，不可能再有人写终态）。
//
// 与 ReapRunningExperimentsBefore 同源（AGENT-EXPLORE-STATE-REAP / D10=b），
// 但作用于 run 级台账：两者一起收，重启后「run 列表」与「尝试日志」口径一致。
func (s *Store) MarkInterruptedExploreRuns(ctx context.Context, before time.Time, reason string) (int64, error) {
	if reason == "" {
		reason = ExploreRunInterruptedReason
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE ai.explore_runs
		SET status = $2, error_message = $3, finished_at = NOW(), updated_at = NOW()
		WHERE status = $1 AND started_at < $4
	`, ExploreRunStatusRunning, ExploreRunStatusInterrupted, reason, before)
	if err != nil {
		return 0, fmt.Errorf("failed to mark interrupted explore runs: %w", err)
	}
	return tag.RowsAffected(), nil
}
