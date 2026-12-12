package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	kitauth "github.com/ruoxizhnya/tellurion-kit/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 「待审阅 N」上游读面是**内部服务读面**：core 的聚合层用自己的服务身份来取，
// 不是浏览器直连。全闸形态下只认 role=service；用户 token 403、无 token 401。
// 无身份却拿到 200 会让这条跨仓链路的鉴权口径两边各玩一套。
func TestExploreReviewPending_InternalServiceIdentity(t *testing.T) {
	svc := kitauth.NewTokenService(kitauth.Config{JWTSecret: []byte("test")})

	serviceToken, err := svc.IssueServiceToken("service:analysis", kitauth.ServiceRole, time.Hour)
	require.NoError(t, err)
	userToken, _, err := svc.IssueTokens(1, "trader", "trader")
	require.NoError(t, err)

	r := reviewPendingAuthRouter(svc)

	cases := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{name: "无身份仍 401", token: "", wantStatus: http.StatusUnauthorized},
		{name: "用户 token 不是内部身份", token: userToken, wantStatus: http.StatusForbidden},
		{name: "服务身份可取数", token: serviceToken, wantStatus: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/explore/review/pending", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, tc.wantStatus, w.Code, w.Body.String())
			if tc.wantStatus == http.StatusOK {
				assert.Contains(t, w.Body.String(), `"pending":3`)
			}
		})
	}
}

// 第 2 / 3 态（没有 secret）读面公开：身份门在鉴权未启用时必须是 no-op，
// 否则已放开的环境会整条 401 —— 与 api-schema §1.0 的三态表冲突。
func TestExploreReviewPending_GuardIsNoopWhenAuthDisabled(t *testing.T) {
	svc := kitauth.NewTokenService(kitauth.Config{})
	require.False(t, svc.Enabled())

	r := reviewPendingAuthRouter(svc)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/explore/review/pending", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), `"pending":3`)
}

// reviewPendingAuthRouter 按生产装配顺序搭路由：全局验签中间件 → 路由级
// 内部身份门 → handler。
func reviewPendingAuthRouter(svc *kitauth.TokenService) *gin.Engine {
	r := gin.New()
	r.Use(svc.Middleware())
	h := NewExploreHandler(nil, nil)
	h.pending = &fakeReviewPending{n: 3}
	h.pendingGuard = internalServiceOnly(svc)
	h.RegisterExploreRoutes(r.Group("/api"))
	return r
}
