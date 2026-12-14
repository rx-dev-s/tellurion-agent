package main

// ADR-054 D5 的 agent 接线判据：追踪不是「装了包」，而是
//   - buildRouter 真的把中间件挂在链上（被 401/403 拒的请求也要有 span）；
//   - 入站 traceparent 优先（跨服务链路不断）；
//   - 出站 client 带 traceparent（否则下游看不到上游）。
//
// 断言「响应头 X-Trace-ID == 入站 traceparent 的 trace_id」同时证明三件事：
// 中间件在链上、提取生效、回写生效。只断言「有个 32 位十六进制」会放过
// 「自己新起一条 trace」这种断链形态。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	kitauth "github.com/ruoxizhnya/tellurion-kit/auth"
	"github.com/stretchr/testify/require"
)

const tracingParent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

func TestBuildRouter_WiresTracingMiddleware(t *testing.T) {
	shutdown, err := initTracing("ai-service")
	require.NoError(t, err, "无 OTEL endpoint 时 initTracing 必须返回 no-op 而不是错误")
	require.NotNil(t, shutdown)
	defer func() { _ = shutdown(context.Background()) }()

	svc := kitauth.NewTokenService(kitauth.Config{})
	r := buildRouter(svc, authModeUnavailable, authModeViper("127.0.0.1"), zerolog.Nop())
	r.GET("/probe", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	req.Header.Set("traceparent", tracingParent)
	req.Header.Set("X-Request-ID", "rid-agent-trace-1")
	req.RemoteAddr = "127.0.0.1:54321"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	traceID := w.Header().Get("X-Trace-ID")
	require.Regexp(t, regexp.MustCompile(`^[0-9a-f]{32}$`), traceID)
	require.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", traceID,
		"入站 traceparent 必须成为本请求的 trace_id（否则链路在这一跳断掉）")
}

// TestOutboundHTTPClientInjectsTraceparent：出站 client 必须把 traceparent
// 注入到下游请求头（core / data 才接得上这条链路）。
func TestOutboundHTTPClientInjectsTraceparent(t *testing.T) {
	shutdown, err := initTracing("ai-service")
	require.NoError(t, err)
	defer func() { _ = shutdown(context.Background()) }()

	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("traceparent")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	resp, err := outboundHTTPClient.Get(srv.URL)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Regexp(t, regexp.MustCompile(`^00-[0-9a-f]{32}-[0-9a-f]{16}-0[01]$`), got,
		"出站必须注入合法 traceparent（Base transport 不能被丢掉）")
}
