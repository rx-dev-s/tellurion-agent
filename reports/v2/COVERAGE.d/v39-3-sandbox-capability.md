# V2.0 · E-V39-3 沙箱能力声明（agent 消费腿）

- 会话/任务：`AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION` agent 腿（2026-12-15）
- 归属：`tellurion-kit`（声明本体，v0.8.0 已发版）+ `tellurion`（core `pkg/sandbox` 读写/进程限制，本轮未核）
  + 本仓（消费侧装配断言）。本文件**只登记 agent 腿**，不主张 kit/core 的判据。

## [T] 单测证据

- `E-V39-3` — 沙箱 `network=unsupported` 声明在装配处被读到并与运行时一致（agent 腿）：`cmd/ai` 的 `TestSandboxCapabilitiesDeclareNetworkUnsupported` / `TestSandboxEgressSupport` / `TestEgressUntrusted` / `TestSandboxRunnerAdapter_*`——本仓 pin 的 kit 声明里 `network` 必须可读且为 `unsupported`；声明读不懂（缺项/空值/未知状态）⇒ `Run` fail-closed、子进程零次；`network != supported` ⇒ 启动 WARN「出网不可信」。kit 腿判据在 pin 版本实跑见日志；破坏验证见 `reports/v2/E-V39-3/mutation.log`
