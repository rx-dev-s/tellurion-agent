---
status: active
last-verified: 2026-12-16
verified-by: 2026-12-16 `AGENT-S1-EXIT-LLM-ENV-FAILURE` 破坏验证腿收口（断 LLM key / key 无效时该轮判 `environment_failed`，产物不再把降级后的 `completed` 计成功；httptest 覆盖无 key / 401 / 403 / 重启回读，模型内容失败维持既有 completed）。此前：2026-12-16 `AGENT-S1-1A-EVIDENCE-PIPELINE` 收口（QA 隔离全栈 `-mode live`：预跑 10 轮 10/10、证据轮 100 轮 100/100、`not_s1_exit_evidence=false`，产物 `reports/s1/1a/live-2026-12-16/`；此前 2026-12-15 驱动与 schema 落地，dry-run 自检通过）
---

# S1 1a · 探索证据管线（驱动 / schema / CI artifact 口径）

> 本文件定的是**证据的形状与诚实性口径**，不是 S1 出口结论。
> S1 出口仍要「隔离全栈上连续 100 轮成功」的人工签收；本管线只负责把跑过什么
> 如实写下来，并且**不会**把 dry-run / 预跑 / 未执行写成通过。

## 1. 驱动

`tools/s1evidence`（Go 命令，随 `go build ./...` / `go vet` / `go test` 一起受 CI 约束）。

```bash
# dry-run 自检：真 loop + 真 TPE/MCTS + 真委员会，回测结果合成；不打网络、不写库
go run ./tools/s1evidence -mode dry-run -rounds 100 -strategy tpe \
    -out reports/s1/1a/dry-run

# live 预跑：打真实 agent，10 轮，不是 S1 出口证据
go run ./tools/s1evidence -mode live -phase pre-run -rounds 10 -strategy mcts \
    -base-url http://127.0.0.1:8085 -token "$AGENT_TOKEN" \
    -dataset <数据集清单.json> -out reports/s1/1a/pre-run

# live 证据轮：只有 -rounds >= 100 才允许 -phase evidence（代码里硬拦）
```

| 参数 | 默认 | 说明 |
|---|---|---|
| `-mode` | `dry-run` | `dry-run` 合成自检 / `live` 真实链路 |
| `-phase` | `pre-run` | `pre-run` 预跑 / `evidence` 证据轮（`rounds>=100`，仅 live） |
| `-rounds` | 100 | 连续轮数；第 n 轮 seed = `-seed` + n - 1 |
| `-strategy` | `tpe` | `tpe` / `mcts`，与 `POST /api/explore/runs` 的 `proposer` 同词表 |
| `-dataset` | 空 | 数据集清单文件，按**内容**算 sha256；live 缺它 ⇒ blocked（不编造哈希、不开跑） |
| `-out` | `reports/s1/1a/<UTC>-<mode>` | 输出目录，一次运行一个目录，不覆盖 |
| `-max-tries` | 20 | 每轮 `loop.Config.MaxTries` |
| `-poll-interval` / `-round-timeout` | 5s / 30m | live 轮询间隔 / 单轮超时（超时会请求 stop） |
| `-max-consecutive-failures` | 3 | live 连续失败即停，剩余轮次记未执行（0=不停） |
| `-dry-fail-every` | 0 | dry-run 每 N 轮注入一次**合成**整轮失败，用来点亮失败表 |

退出码：`0` 正常（dry-run 一律 0）；`1` 参数/IO 错误；`2` blocked（未执行任何真实轮次）；`3` live 有失败或未执行轮次。

## 2. 证据 schema（`agent.s1.explore_evidence/v1`）

落盘四个文件：

| 文件 | 内容 |
|---|---|
| `evidence.json` | 全部字段 + 逐轮明细 |
| `evidence.jsonl` | 一行一轮，逐轮 flush；长跑中途崩了也留下前 N 轮 |
| `manifest.json` | 参数 / 状态 / 计数 / `missing`，不含逐轮明细（CI 看板读它） |
| `report.md` | 人读的三张结果表 |

顶层字段：

| 字段 | 含义 |
|---|---|
| `schema` | 恒为 `agent.s1.explore_evidence/v1`；形状变了必须升版本 |
| `status` | `dry_run` / `pre_run` / `evidence` / `blocked` |
| `not_s1_exit_evidence` | **唯一的机器可读诚实标记**：只有 live + evidence + ≥100 轮 + 全部成功才为 `false` |
| `evidence_statement` | 一句话说清这份文件是什么、不是什么 |
| `params` | 轮数 / 策略 / seed / max_tries / 数据集身份（`dataset_ref` + `dataset_sha256` + 字节数） |
| `missing` | blocked 时缺什么（可达性 / 隔离栈 / 授权消耗），逐条可执行 |
| `counts` | `total` / `success` / `failure` / `not_executed` |
| `rounds` | 逐轮记录，字段见下表 |

逐轮字段：`round` / `run_id` / `strategy` / `seed` / `dataset_sha256` / `terminal_state` / `admission` / `duration_ms` / `attempts` / `failure_class` / `error` / `started_at` / `synthetic`。

终态词表：`completed` / `rejected` / `cancelled` / `failed` / `interrupted` / `timeout` / `not_executed` / `unknown`。

失败分类词表（稳定字符串，消费方按它分流，不解析自然语言）：

| 分类 | 含义 |
|---|---|
| `none` | 无失败（只有 `terminal_state=completed` 才会出现） |
| `not_executed` | 本轮没跑（blocked / 提前停止 / dry-run 不产生真实轮次） |
| `start_rejected` | 启动前被 4xx 拒绝（参数 / 协议 / 找不到 run） |
| `auth_rejected` | 401 / 403 |
| `auth_unavailable` | 503 且响应明说写面无鉴权可用（鉴权三态第 2 态） |
| `service_unavailable` | 503 其它（栈没起 / 依赖未装配） |
| `rate_limited` | 429 |
| `upstream_error` | 其它 5xx |
| `transport_error` | 网络层失败（连不上 / 连接中断） |
| `timeout` | 单轮超时（已请求 stop） |
| `committee_rejected` | 跑完了但交易委员会未放行（含「证据不齐 ⇒ 无法评估」） |
| `run_failed` | run 台账终态 `failed` 且不是委员会拒绝 |
| `cancelled` / `interrupted` | 被叫停 / 进程重启收尸 |
| `admission_not_convened` | 读不到准入结论（未开会）—— 不是通过 |
| `environment_failed` | **环境失败**：LLM 凭证缺失 / 鉴权失败（无 key、401/403/402 配额）。即使 agent 终端报 `completed` 也不计成功 |
| `driver_error` / `unclassified` | 驱动自身错误 / 状态无法归类 |

**环境失败 vs 模型/业务失败**：`environment_failed` 是唯一由「环境不成立」派生的分类；
`run_failed` / `committee_rejected` / `start_rejected` 等仍表示模型或业务结论。
判定只读 agent 读面的 `attempts[].degraded`（重启回读为 `run.result.tries[].result.degraded`）
的 `intent` / `causal` 两环节：`disabled`（未配 key）或 `failed` 且原因含 401/402/403 /
unauthorized / not configured。`code_artifact` 默认关闭是设计行为，不参与判定；
模型返回了但内容不可解析仍按既有 `completed` 口径（不扩大环境失败面）。

## 3. 三类结果表（报告表头必须带状态）

`report.md` 固定三张表，**表头就写状态**（「dry-run 合成自检（不是证据）」/「预跑（非 S1 出口证据）」/「未执行（blocked）」/「S1 证据轮」）：

- **表 A 成功**：仅 `terminal_state=completed` 且 `failure_class=none`；
- **表 B 失败**：其它所有执行过的轮次，逐行给失败分类；
- **表 C 未执行**：`not_executed`，没有 `run_id`、没有耗时，不折成成功也不省略。

三条硬规则：

1. `status=dry_run` / `pre_run` / `blocked` 时，`not_s1_exit_evidence` 恒为 `true`，报告第一句与每张表头都写明「不是证据 / 非 S1 出口证据 / 未执行」；
2. dry-run 每行 `synthetic=true`，备注列写「合成」，不得与真实轮次混排成一张看不出差别的表；
3. 未执行轮次不得被过滤：blocked 时全部轮次进表 C，提前停止时剩余轮次进表 C 并写明原因。

## 4. CI artifact 路径口径

> **接线状态（2026-12-15，如实）**：本节是**口径**，本批**没有**把 job 加进 `.github/workflows/ci.yml`
> —— 推送令牌缺 `workflow` scope，改 workflow 会被远端拒绝。job 内容已按下列口径设计好，另立单接线；
> 在接线前，dry-run 产物只能本地生成，不能声称「CI 已产出」。

- **目录**：`reports/s1/1a/<UTC yyyymmddThhmmssZ>-<mode>`；CI 用 `reports/s1/1a/ci-<github.run_id>-<mode>`。
- **一次运行一个目录**，四件套（`evidence.json` / `evidence.jsonl` / `manifest.json` / `report.md`）整目录上传，不挑文件。
- **artifact 名**：`s1-1a-evidence-<mode>-<github.run_id>`（`mode` ∈ `dry-run|live`），保留 30 天。
- CI 只跑 **dry-run**（合成自检，秒级、无 DB、无网络），并应加一道诚实性门：`manifest.json` 的
  `status=dry_run`、`not_s1_exit_evidence=true`、`report.md` 含「不是证据」、`evidence.jsonl` 行数 = 轮数。
  真实 live 轮次必须在隔离全栈上人工触发，artifact 由触发者上传/归档 —— CI 不持有隔离栈，也不该假装跑过。
- 本仓 `reports/s1/` 与 `reports/v2/` 的 E-ID 证据门禁是两套口径：前者是 S1 1a 的运行证据，后者是 v2 验收矩阵证据，互不登记。

## 5. 明确不做

- 不在共享 `tellurion-next` 上跑「真实 100 轮」凑证据；连不上隔离栈或没有数据集清单就写 blocked。
- 不用 dry-run / 预跑的计数冒充 S1 出口；`-phase evidence` 且 `rounds<100` 直接拒绝。
- 不发明终态或失败分类：读面给不出终态就记 `unknown` + `admission_not_convened`，不猜。
- 不把「LLM 降级后仍然 completed」当成功（S1 破坏验证腿）：凭证缺失 / 鉴权失败的一轮记
  `environment_failed`；不改 agent 侧「模型挂了按规则继续」的设计，也不改重试策略。

## 6. live 证据轮结果（2026-12-16，QA 隔离栈）

- **预跑**：`-mode live -phase pre-run -rounds 10 -strategy tpe` → 10/10 `completed`，`not_s1_exit_evidence=true`（预跑非出口证据）；产物 `reports/s1/1a/live-2026-12-16/pre-run-10-tpe/`。
- **证据轮**：`-mode live -phase evidence -rounds 100 -strategy tpe -max-tries 2 -seed 20261215` → `counts={total:100,success:100,failure:0,not_executed:0}`、逐轮 `terminal_state=completed` / `admission=passed` / `failure_class=none`、`not_s1_exit_evidence=false`；四件套在 `reports/s1/1a/live-2026-12-16/evidence-100-tpe/`（QA 宿主原目录 `/home/ruoxi/qa-evidence/2026-12-16/08-agent-s1-exit-evidence/evidence-100-tpe-run8/`）。
- **口径边界**：机器标记 false 只表示「live + evidence + ≥100 轮 + 全成功」这一事实成立，**不替代 S1 出口人工签收**（签收归主任 / core 台账）；前次失败尝试与 4 项待另立单的 agent 侧发现保留在 `docs/archive/tasks-archive-2026-12.md` 的本条条目。

### 6.1 破坏验证：断 LLM 凭证 ⇒ 环境失败（2026-12-16）

- **判据**：`go test ./tools/s1evidence -run 'TestLiveLLMCredentialFailureIsEnvironmentFailure|TestLiveModelDegradationStaysCompleted|TestLiveRecoveredLLMCredentialFailureIsEnvironmentFailure' -count=1 -v`。
- **覆盖**：无 key（`degraded.intent.state=disabled`）、key 无效 401 / 403（`state=failed`）、重启回读（`run.result.tries[].result.degraded`）；均断言 `terminal_state=failed` + `failure_class=environment_failed`、`synthetic=false`、`success=0`、退出码 3。
- **反向控制**：模型返回了但内容不可解析（非凭证问题）仍 `completed` + `none`，证明未改成功路径行为、未改重试策略。
- **前后实测**：实现前 4 条凭证用例全红（退出码 0、被记成成功）；实现后复绿。
- **未验证项**：真实隔离全栈（agent + core + data + PG16）本轮未复跑；本节的「断 key」证据来自 httptest 构造，不声称已在真实环境取证。
