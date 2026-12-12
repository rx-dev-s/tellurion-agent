package main

// AUD-02 (ODR-065 H5) regression guard —— tools 侧（随 ai-service 迁入）。
// 原 cmd/analysis/handlers_rbac_test.go 的 tools 段；execution 段留在
// analysis（那里才有 NewExecutionHandler）。语义逐字保留。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	kitauth "github.com/ruoxizhnya/tellurion-kit/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tellurion-agent/pkg/ai/tools"
)

// ── tools: per-tool RBAC ─────────────────────────────────────────────

// tokenFor 与 analysis 侧 handlers_rbac_test.go 同名 helper 语义一致
// （两包各自独立，允许同形重复 —— 测试 helper 不构成生产双真相）。
func tokenFor(t *testing.T, svc *kitauth.TokenService, role string) string {
	t.Helper()
	tok, _, err := svc.IssueTokens(1, role, role)
	require.NoError(t, err)
	return tok
}

func toolsRBACRouter(t *testing.T, svc *kitauth.TokenService) *gin.Engine {
	t.Helper()
	r := gin.New()
	r.Use(svc.Middleware())

	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(newStubTool("save_factor")))
	require.NoError(t, reg.Register(newStubTool("backtest.run")))

	NewToolsHandler(reg, zerolog.Nop(), WithToolsAuth(svc, authModeEnforced)).RegisterRoutes(r)
	return r
}

// stubTool is a minimal Tool whose registry name is set explicitly, so
// the test can place it in the side-effect table's read or write class
// via a name that is already classified.
//
// It deliberately uses REAL classified names (save_factor /
// backtest.run) so the test exercises the production classification
// table rather than a test-only map.
type stubTool struct {
	name       string
	executions atomic.Int32
}

func newStubTool(name string) *stubTool { return &stubTool{name: name} }

func (s *stubTool) Name() string        { return s.name }
func (s *stubTool) Description() string { return "stub for RBAC tests" }
func (s *stubTool) Parameters() []tools.Parameter {
	return []tools.Parameter{{Name: "x", Type: "string"}}
}
func (s *stubTool) OutputSchema() tools.OutputSchema {
	return tools.OutputSchema{Type: "object"}
}
func (s *stubTool) Execute(_ context.Context, _ map[string]interface{}) (interface{}, error) {
	s.executions.Add(1)
	return map[string]string{"stub": s.name}, nil
}

func callTool(t *testing.T, r *gin.Engine, name, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/tools/"+name,
		strings.NewReader(`{"args":{}}`))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestTools_WriteTool_ViewerForbidden(t *testing.T) {
	t.Parallel()
	svc := kitauth.NewTokenService(kitauth.Config{JWTSecret: []byte("test")})
	r := toolsRBACRouter(t, svc)

	w := callTool(t, r, "save_factor", tokenFor(t, svc, RoleViewer))
	assert.Equal(t, http.StatusForbidden, w.Code,
		"viewer must not be able to run a write-side-effect tool; body=%s", w.Body.String())

	// The error body should name the class so an operator can tell
	// "you lack the role" from "the tool failed".
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "INSUFFICIENT_ROLE", body["code"])
	assert.Equal(t, "write", body["effect"])
}

// TestTools_WriteTool_TraderAllowed：E1（2026-12-12）从「只要不是 403」
// 改成真断言 —— 200、结构化结果、且工具恰好执行一次。原断言把 400/500
// 也算成通过，「RBAC 放行但工具根本没跑」测不出来。
func TestTools_WriteTool_TraderAllowed(t *testing.T) {
	t.Parallel()
	svc := kitauth.NewTokenService(kitauth.Config{JWTSecret: []byte("test")})

	stub := newStubTool("save_factor")
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(stub))
	r := gin.New()
	r.Use(svc.Middleware())
	NewToolsHandler(reg, zerolog.Nop(), WithToolsAuth(svc, authModeEnforced)).RegisterRoutes(r)

	w := callTool(t, r, "save_factor", tokenFor(t, svc, RoleTrader))
	require.Equal(t, http.StatusOK, w.Code, "trader 执行 write 工具应 200：%s", w.Body.String())

	var body struct {
		Result map[string]string `json:"result"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "save_factor", body.Result["stub"], "结构化结果必须原样透出")
	assert.Equal(t, int32(1), stub.executions.Load(), "工具必须恰好执行一次")
}

func TestTools_ReadTool_ViewerAllowed(t *testing.T) {
	t.Parallel()
	svc := kitauth.NewTokenService(kitauth.Config{JWTSecret: []byte("test")})
	r := toolsRBACRouter(t, svc)

	w := callTool(t, r, "backtest.run", tokenFor(t, svc, RoleViewer))
	assert.NotEqual(t, http.StatusForbidden, w.Code,
		"viewer must be allowed past RBAC on a read tool")
}

// TestTools_UnclassifiedTool_FailsClosed is the fail-closed guard: a
// tool with no row in the classification table must require admin.
func TestTools_UnclassifiedTool_FailsClosed(t *testing.T) {
	t.Parallel()
	svc := kitauth.NewTokenService(kitauth.Config{JWTSecret: []byte("test")})

	r := gin.New()
	r.Use(svc.Middleware())
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(newStubTool("brand.new.unclassified")))
	NewToolsHandler(reg, zerolog.Nop(), WithToolsAuth(svc, authModeEnforced)).RegisterRoutes(r)

	// trader is NOT enough for an unclassified tool.
	w := callTool(t, r, "brand.new.unclassified", tokenFor(t, svc, RoleTrader))
	assert.Equal(t, http.StatusForbidden, w.Code,
		"unclassified tool must fail closed to admin-only")

	// admin gets through.
	w = callTool(t, r, "brand.new.unclassified", tokenFor(t, svc, RoleAdmin))
	assert.NotEqual(t, http.StatusForbidden, w.Code)
}

// TestTools_AuthUnavailable_ExecuteReturns503 钉住第 2 态：无 JWT_SECRET
// 且未显式声明放开时，工具执行不得 return true（放行），必须 503
// auth_unavailable。带副作用的工具（save_factor）同样如此。
func TestTools_AuthUnavailable_ExecuteReturns503(t *testing.T) {
	t.Parallel()
	svc := kitauth.NewTokenService(kitauth.Config{})
	require.False(t, svc.Enabled())

	r := gin.New()
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(newStubTool("save_factor")))
	NewToolsHandler(reg, zerolog.Nop(), WithToolsAuth(svc, authModeUnavailable)).RegisterRoutes(r)

	w := callTool(t, r, "save_factor", "")
	require.Equal(t, http.StatusServiceUnavailable, w.Code,
		"auth unavailable must fail closed on tool execution; body=%s", w.Body.String())

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, authUnavailableCode, body["code"])
}

// TestTools_ZeroMode_FailsClosed 钉住「没装配鉴权选项」也不得静默放行：
// authMode 的零值就是 unavailable。
func TestTools_ZeroMode_FailsClosed(t *testing.T) {
	t.Parallel()
	r := gin.New()
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(newStubTool("backtest.run")))
	NewToolsHandler(reg, zerolog.Nop()).RegisterRoutes(r)

	w := callTool(t, r, "backtest.run", "")
	assert.Equal(t, http.StatusServiceUnavailable, w.Code,
		"unwired auth must not open tool execution; body=%s", w.Body.String())
}

// TestTools_AuthOpen_AllowsExecution 钉住第 3 态：显式声明放开后，
// 工具执行不做 RBAC（与全局中间件同语义）。
func TestTools_AuthOpen_AllowsExecution(t *testing.T) {
	t.Parallel()

	r := gin.New()
	reg := tools.NewRegistry()
	require.NoError(t, reg.Register(newStubTool("save_factor")))
	NewToolsHandler(reg, zerolog.Nop(), WithToolsAuth(nil, authModeOpen)).RegisterRoutes(r)

	w := callTool(t, r, "save_factor", "")
	assert.Equal(t, http.StatusOK, w.Code,
		"explicit open-access mode must allow tool execution; body=%s", w.Body.String())
}

// TestTools_ListEndpoint_NotGated ensures the discovery endpoints
// (GET /api/tools) were not caught by the per-tool RBAC.
func TestTools_ListEndpoint_NotGated(t *testing.T) {
	t.Parallel()
	svc := kitauth.NewTokenService(kitauth.Config{JWTSecret: []byte("test")})
	r := toolsRBACRouter(t, svc)

	req := httptest.NewRequest(http.MethodGet, "/api/tools", nil)
	req.Header.Set("Authorization", "Bearer "+tokenFor(t, svc, RoleViewer))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code, "viewer must be able to list tools")
}
