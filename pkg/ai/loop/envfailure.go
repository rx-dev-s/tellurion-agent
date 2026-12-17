package loop

import (
	"fmt"
	"strings"
)

// CredentialFailureReason 判断一个降级步骤是否由凭证/鉴权环境问题造成。
//
// 两条来源：
//   - disabled：装配时就没配 key（intent「AI 客户端未配置」/ causal「叙述者未配置」）；
//   - failed：LLM 调用返回 401/403/402（key 无效、无权限、配额/余额不足）。
//
// 402 也算环境：S1 出口把「LLM 配额」列为前置条件，配额耗尽不是模型能力问题。
func CredentialFailureReason(state, reason string) (string, bool) {
	r := strings.ToLower(reason)
	switch state {
	case "disabled":
		if strings.Contains(reason, "未配置") || strings.Contains(reason, "未启用") ||
			strings.Contains(r, "not configured") || strings.Contains(r, "no key") {
			return reason, true
		}
	case "failed":
		for _, marker := range []string{"401", "402", "403", "unauthorized", "forbidden",
			"authentication", "invalid api key", "invalid_api_key", "not configured"} {
			if strings.Contains(r, marker) {
				return reason, true
			}
		}
	}
	return "", false
}

// EnvironmentFailureReason 判定一轮尝试是否因环境不成立而失败。
//
// 判定只看两类事实：
//  1. LLM 依赖环节（intent / causal）的降级状态是凭证缺失或鉴权失败；
//  2. 整轮没有一次成功尝试（Best == nil），且尝试错误是上游/传输层不可达。
//
// 模型返回了但内容不可用、yaml 拒绝、委员会拒绝等业务/模型失败不在此列。
func EnvironmentFailureReason(out *RunResult) string {
	if out == nil {
		return ""
	}
	check := func(a Attempt) string {
		if a.Result == nil {
			return ""
		}
		for _, key := range []string{"intent", "causal"} {
			step, ok := a.Result.Degraded[key]
			if !ok {
				continue
			}
			// causal 的 disabled 表示本轮没有装配叙述者（本地未启用该维），
			// 不单独当成凭证环境失败；LLM 凭证缺失会先由 intent 环节暴露。
			if key == "causal" && step.State == "disabled" {
				continue
			}
			if reason, ok := CredentialFailureReason(step.State, step.Reason); ok {
				return fmt.Sprintf("%s 环节 %s：%s", key, step.State, reason)
			}
		}
		return ""
	}
	for _, a := range out.Tries {
		if reason := check(a); reason != "" {
			return reason
		}
	}
	if out.Best != nil {
		if reason := check(*out.Best); reason != "" {
			return reason
		}
	}
	if out.Best == nil {
		for _, a := range out.Tries {
			if a.Err != nil && isUpstreamUnavailable(a.Err) {
				return fmt.Sprintf("上游不可达：%v", a.Err)
			}
		}
	}
	return ""
}

// isUpstreamUnavailable 识别传输层 / 上游服务不可达的错误文案。
//
// 不依赖具体错误类型：pipeline 与 client 会把底层错误按阶段包一层字符串，
// 但「连不上 / 超时 / 网关不可用」这些事实仍保留在文案里。
func isUpstreamUnavailable(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	for _, marker := range []string{
		"connection refused", "connection reset", "no such host",
		"i/o timeout", "deadline exceeded", "timeout", "dial tcp",
		"eof", "service unavailable", "bad gateway", "gateway timeout",
		"status 502", "status 503", "status 504", "upstream",
	} {
		if strings.Contains(s, marker) {
			return true
		}
	}
	return false
}
