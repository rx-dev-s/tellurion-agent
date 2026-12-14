package main

// 沙箱出网能力声明 —— agent 侧的装配断言用例
// （AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION / E-V39-3 消费方腿）。
//
// 三类判据：
//  1. 真声明（本仓 pin 的 kit 版本）里 network 必须可读且为 unsupported ——
//     声明一变，这条先红，逼着人回来改注释与 WARN，而不是让「出网不可信」
//     这句话在代码里悄悄过时。
//  2. 声明形状：缺项 / 空值 / 未知状态一律拒绝；四态映射到「是否可信」。
//  3. 装配行为：读不懂 ⇒ Run 一次子进程都不起；读得懂 ⇒ 照常执行并留 WARN。

import (
	"bytes"
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/ruoxizhnya/tellurion-kit/sandbox/runner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSandboxCapabilitiesDeclareNetworkUnsupported 钉住本仓消费的那条事实：
// 本仓 pin 的 kit 在所有平台都声明 network=unsupported。
func TestSandboxCapabilitiesDeclareNetworkUnsupported(t *testing.T) {
	decl := runner.SandboxCapabilities()
	require.NotEmpty(t, decl.Platform, "声明必须说清是哪个构建平台")

	network, err := sandboxEgressSupport(decl)
	require.NoError(t, err)
	assert.Equal(t, runner.SupportUnsupported, network,
		"kit 的 runner 不做网络出网隔离；声明若变成 %q，本仓的「出网不可信」标注与 WARN 必须同步改", network)
	assert.True(t, egressUntrusted(network))

	cap, ok := decl.Get(runner.CapabilityNetwork)
	require.True(t, ok)
	assert.NotEmpty(t, cap.Detail, "声明不支持时必须说明缺什么设施")
}

// TestSandboxEgressSupport 覆盖声明形状的四态与三种「读不懂」。
func TestSandboxEgressSupport(t *testing.T) {
	tests := []struct {
		name    string
		entry   *runner.Capability
		want    runner.Support
		wantErr bool
	}{
		{name: "unsupported", entry: &runner.Capability{Name: runner.CapabilityNetwork, Support: runner.SupportUnsupported}, want: runner.SupportUnsupported},
		{name: "supported", entry: &runner.Capability{Name: runner.CapabilityNetwork, Support: runner.SupportSupported}, want: runner.SupportSupported},
		{name: "partial", entry: &runner.Capability{Name: runner.CapabilityNetwork, Support: runner.SupportPartial}, want: runner.SupportPartial},
		{name: "conditional", entry: &runner.Capability{Name: runner.CapabilityNetwork, Support: runner.SupportConditional}, want: runner.SupportConditional},
		{name: "缺 network 项", entry: nil, wantErr: true},
		{name: "空状态", entry: &runner.Capability{Name: runner.CapabilityNetwork, Support: ""}, wantErr: true},
		{name: "未知状态", entry: &runner.Capability{Name: runner.CapabilityNetwork, Support: "maybe"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			decl := runner.Declaration{Platform: runtime.GOOS}
			if tc.entry != nil {
				decl.Capabilities = []runner.Capability{*tc.entry}
			}
			got, err := sandboxEgressSupport(decl)
			if tc.wantErr {
				require.ErrorIs(t, err, errSandboxEgressUndeclared)
				assert.Empty(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// TestEgressUntrusted 只有 supported 才算隔离成立。
func TestEgressUntrusted(t *testing.T) {
	assert.False(t, egressUntrusted(runner.SupportSupported))
	for _, s := range []runner.Support{
		runner.SupportUnsupported, runner.SupportPartial, runner.SupportConditional,
	} {
		assert.True(t, egressUntrusted(s), "%s 不能满足「LLM 生成的代码不许出网」", s)
	}
}

// TestSandboxRunnerAdapter_RefusesBuildWhenDeclarationUnusable 声明读不懂时
// Run 必须 fail-closed：命令存在与否都不该被执行到。
func TestSandboxRunnerAdapter_RefusesBuildWhenDeclarationUnusable(t *testing.T) {
	var logs bytes.Buffer
	logger := zerolog.New(&logs)

	adapter := newSandboxRunnerAdapter(logger, runner.Declaration{Platform: runtime.GOOS})
	require.ErrorIs(t, adapter.declarationErr, errSandboxEgressUndeclared)

	stdout, stderr, err := adapter.Run(context.Background(), "sandbox-assert-should-not-run", nil, t.TempDir(), nil)
	require.Error(t, err)
	assert.ErrorIs(t, err, errSandboxEgressUndeclared,
		"失败原因必须是「声明读不懂」，不是子进程起不来")
	assert.Contains(t, err.Error(), "sandbox build refused")
	assert.Nil(t, stdout)
	assert.Nil(t, stderr)

	assert.Contains(t, logs.String(), "unusable",
		"装配期必须报 ERROR，否则运维只看到一个没头没尾的构建失败")
}

// TestSandboxRunnerAdapter_LogsUntrustedEgress 声明不可信时 WARN 要说出平台与状态；
// 声明 supported 时不得再报不可信。
func TestSandboxRunnerAdapter_LogsUntrustedEgress(t *testing.T) {
	t.Run("unsupported 报出网不可信", func(t *testing.T) {
		var logs bytes.Buffer
		adapter := newSandboxRunnerAdapter(zerolog.New(&logs), runner.Declaration{
			Platform: runtime.GOOS,
			Capabilities: []runner.Capability{{
				Name:    runner.CapabilityNetwork,
				Support: runner.SupportUnsupported,
				Detail:  "no network namespace and no egress rule is applied",
			}},
		})
		require.NoError(t, adapter.declarationErr)
		assert.Equal(t, runner.SupportUnsupported, adapter.network)

		out := logs.String()
		assert.Contains(t, out, "NOT isolated")
		assert.Contains(t, out, `"network":"unsupported"`)
		assert.Contains(t, out, `"level":"warn"`)
	})

	t.Run("supported 不报", func(t *testing.T) {
		var logs bytes.Buffer
		adapter := newSandboxRunnerAdapter(zerolog.New(&logs), runner.Declaration{
			Platform: runtime.GOOS,
			Capabilities: []runner.Capability{{
				Name:    runner.CapabilityNetwork,
				Support: runner.SupportSupported,
			}},
		})
		require.NoError(t, adapter.declarationErr)
		assert.False(t, egressUntrusted(adapter.network))
		assert.NotContains(t, logs.String(), "NOT isolated")
	})
}

// TestSandboxRunnerAdapter_RunsWhenDeclarationReadable 是回归护栏：加了断言
// 之后，声明读得懂的正常路径仍然真的能执行命令。
func TestSandboxRunnerAdapter_RunsWhenDeclarationReadable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX 命令；Windows 上用 Job Object，未在本用例覆盖")
	}
	var logs bytes.Buffer
	adapter := newSandboxRunnerAdapter(zerolog.New(&logs), runner.SandboxCapabilities())
	require.NoError(t, adapter.declarationErr)

	stdout, _, err := adapter.Run(context.Background(), "echo", []string{"sandbox-ok"}, t.TempDir(), nil)
	require.NoError(t, err)
	require.NotNil(t, stdout)
	assert.True(t, strings.Contains(stdout.String(), "sandbox-ok"), "stdout=%q", stdout.String())
}
