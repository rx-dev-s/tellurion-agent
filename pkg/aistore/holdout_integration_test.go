package aistore

// F6 · 终局 holdout 隔离原语的判据（ODR-078 D6）。

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 没有配置 holdout 库时必须返回哨兵错误，而不是"打开一个空池然后装作可用"。
func TestOpenHoldoutReadOnly_NotConfigured(t *testing.T) {
	_, err := OpenHoldoutReadOnly(context.Background(), "  ")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrHoldoutNotConfigured), "必须是可判定的哨兵错误")
}

// 真库腿：holdout 池必须是**只读会话**，写入在数据库侧被拒绝。
//
// 判据（去掉 RuntimeParams 或删掉校验，本用例必红）：
//   - SHOW default_transaction_read_only 的真实结果是 on；
//   - SELECT 1 可用（能读）；
//   - CREATE TABLE 返回 SQLSTATE 25006（read_only_sql_transaction）。
func TestOpenHoldoutReadOnly_EnforcesReadOnly(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN 未设置：跳过 holdout 真库腿")
	}
	ctx := context.Background()
	pool, err := OpenHoldoutReadOnly(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	status := CheckHoldoutReadOnly(ctx, pool)
	assert.True(t, status.Reachable)
	assert.True(t, status.ReadOnly, "holdout 会话必须真的只读：%s", status.Error)

	var one int
	require.NoError(t, pool.QueryRow(ctx, "SELECT 1").Scan(&one))
	assert.Equal(t, 1, one)

	_, err = pool.Exec(ctx, "CREATE TABLE holdout_write_probe_should_fail (id INT)")
	require.Error(t, err, "只读会话上的 DDL 必须被数据库拒绝")
	var pgErr *pgconn.PgError
	require.True(t, errors.As(err, &pgErr), "必须是数据库侧错误，不是客户端拦截：%v", err)
	assert.Equal(t, "25006", pgErr.Code, "SQLSTATE 25006 = read_only_sql_transaction")
}
