package main

// 沙箱出网能力声明 —— agent 侧的装配断言（AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION，
// E-V39-3 / I-V39.P4 的消费方腿）。
//
// kit 的 sandbox/runner 自 v0.8.0 起用 SandboxCapabilities() 把威胁模型注释变成
// 机器可读数据；network / filesystem_chroot / syscall_filter 在所有平台都是
// unsupported。本仓是 runner 的消费方，能做的只有两件事，且不越界：
//
//  1. **读**声明，不另写一份能力表。另写一份等于替 kit 承诺能力（正是条目 ③
//     拒绝的做法）。
//  2. 声明读不懂（缺 network 项、值为空、或不是 kit 定义的四态）⇒ 拒绝执行
//     构建。没有声明就等于对外承诺了不存在的能力（条目 ①）；这里不猜。
//
// 声明 network=unsupported 时**不拒绝**构建 —— 那是今天的事实，生产构建走
// 远端沙箱容器（Compose 的 internal 网络无出网），进程内 runner 只在 CI /
// 开发机用。此处的职责是把「出网不可信」说出来，而不是假装这个 runner 能拦住。

import (
	"errors"
	"fmt"

	"github.com/rs/zerolog"
	"github.com/ruoxizhnya/tellurion-kit/sandbox/runner"
)

// errSandboxEgressUndeclared 是「能力声明里读不到可用的 network」的哨兵。
var errSandboxEgressUndeclared = errors.New("sandbox capability declaration has no usable network entry")

// sandboxEgressSupport 从 kit 的声明里取出 network 一项。
//
// 只认 kit 定义的四态；空串与未知值一律当「读不懂」拒绝 —— 若把一个未来的
// 状态词当成 supported，就是替 kit 承诺了它没说过的隔离。
func sandboxEgressSupport(decl runner.Declaration) (runner.Support, error) {
	cap, ok := decl.Get(runner.CapabilityNetwork)
	if !ok {
		return "", fmt.Errorf("%w (platform %q)", errSandboxEgressUndeclared, decl.Platform)
	}
	switch cap.Support {
	case runner.SupportUnsupported, runner.SupportSupported, runner.SupportPartial, runner.SupportConditional:
		return cap.Support, nil
	default:
		return "", fmt.Errorf("%w: network=%q is not a known state (platform %q)",
			errSandboxEgressUndeclared, cap.Support, decl.Platform)
	}
}

// egressUntrusted 报告「这个沙箱不能拦住出网」。
//
// 只有 supported 才算隔离成立。unsupported / conditional（条件写在 kit 的
// Detail 里，本仓不评估）与 partial（有限制但有 caveat）对「LLM 生成的代码
// 不许出网」这个用途都不成立。
func egressUntrusted(s runner.Support) bool {
	return s != runner.SupportSupported
}

// logSandboxEgress 把声明结论落到启动日志：读不懂 ⇒ ERROR（构建将 fail-closed），
// 不能隔离 ⇒ WARN（出网不可信，收敛在部署侧）。
func logSandboxEgress(logger zerolog.Logger, decl runner.Declaration) (runner.Support, error) {
	network, err := sandboxEgressSupport(decl)
	if err != nil {
		logger.Error().Err(err).
			Str("platform", decl.Platform).
			Msg("sandbox capability declaration is unusable: sandbox builds will be refused (fail-closed)")
		return "", err
	}
	if egressUntrusted(network) {
		logger.Warn().
			Str("platform", decl.Platform).
			Str("network", string(network)).
			Msg("sandbox egress is NOT isolated (kit declares network != supported): " +
				"LLM-generated build code must be treated as untrusted egress; " +
				"containment is the deployment's no-egress network, not this runner")
	}
	return network, nil
}
