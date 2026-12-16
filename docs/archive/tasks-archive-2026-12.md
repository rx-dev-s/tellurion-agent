---
type: archive
status: archived
period: 2026-12
---

# TASKS 归档 — 2026-12（tellurion-agent）

> 收口任务原文、施工记录与验收输出。活跃层 `docs/TASKS.md` 只保留未完成项并以一行 `completed-YYYY-MM-DD:` 指向本文件。
> 检索索引：

| ID | 标题 | 收口日期 | commit | 证据 |
| --- | --- | --- | --- | --- |
| `AGENT-WALKFORWARD-UNDEFINED-METRICS` | walk-forward 未定义指标显式判态（不把 `null` 当 0） | 2026-12-01 | 见 `git log --grep AGENT-WALKFORWARD-UNDEFINED-METRICS` | [core 真鉴权栈验收 §6](../../../tellurion/reports/realauth-2026-12-01/summary.md) |
| `AGENT-DATA-SERVICE-TOKEN` | `DataSourceClient` 读 data 的服务凭证 | 2026-12-01 | 见 `git log --grep AGENT-DATA-SERVICE-TOKEN` | [core 真鉴权栈验收](../../../tellurion/reports/realauth-2026-12-01/summary.md) |
| `V-39 · I-V39.P1`（E-V39-1） | 只读 MCP Server 先行，写能力拒绝而非降级 | 2026-12-01 | `f201362` | [E-V39-1](../../reports/v2/E-V39-1/mutation-agent.log) |
| `V-39 · I-V39.P2`（E-V39-2） | 工具入参 schema 校验，点名字段/期望/收到 | 2026-12-01 | `c643e46` | [E-V39-2](../../reports/v2/E-V39-2/mutation-agent.log) |
| `V-39 · I-V39.P3`（E-V39-1） | capability：工具/路径/数据域/限额，越权一律拒绝 | 2026-12-01 | `ca88929` | [E-V39-1](../../reports/v2/E-V39-1/mutation-agent.log) |
| `V-39 · I-V39.P5`（E-V39-4） | 调用审计闸门 + `ai.mcp_tool_calls` 落库 | 2026-12-01 | `fabed94` | [E-V39-4](../../reports/v2/E-V39-4/mutation-agent.log) |
| `V-40 · I-V40.P1`（E-V40-2） | 技能契约 + 宿主执行入口（`pkg/ai/skill`） | 2026-12-01 | `211903e` | [E-V40-2](../../reports/v2/E-V40-2/mutation.log) |
| `V-40 · I-V40.P5`（E-V40-3） | 版本与复现指纹（skill/工具/模型/参数） | 2026-12-01 | `211903e` | [E-V40-3](../../reports/v2/E-V40-3/mutation.log) |
| `V-40 · I-V40.P6`（E-V40-4） | 技能审计 `ai.skill_runs`（成败都记） | 2026-12-01 | `e78fd59`（表/写入口）+ `211903e`（宿主侧） | [E-V40-4](../../reports/v2/E-V40-4/mutation.log) |
| `V-40 · I-V40.P2`（E-V40-1 agent 腿） | 回测请求携带 `locked_params` + 三码分类 | 2026-12-01 | `1ac6aef` | [E-V40-1](../../reports/v2/E-V40-1/mutation.log) |
| `V-40 · I-V40.P2`（E-V40-1 校验腿） | L3/L4 校验回测带锁；未声明即不发请求 | 2026-12-01 | `a2b2e4b` | [E-V40-1](../../reports/v2/E-V40-1/mutation.log) |
| `V-40 · I-V40.P2`（E-V40-1 校验腿·pipeline） | run 级锁定口径下推到校验闸门，不可校验不算通过 | 2026-12-01 | `e334b1d` | [E-V40-1](../../reports/v2/E-V40-1/mutation.log) |
| `V-41 · I-V41.P1/P2`（E-V41-1） | 辩论角色越界拒绝 + 无证据论点不计票、分歧结构化 | 2026-12-01 | `9e5c174` | [E-V41-1](../../reports/v2/E-V41-1/mutation.log) |
| `V-41 · I-V41.P3`（E-V41-2） | loop 证据门槛：未过门槛拒绝开跑并给理由 | 2026-12-01 | `9e5c174` | [E-V41-2](../../reports/v2/E-V41-2/mutation.log) |
| `V-41 · I-V41.P4/P5`（E-V41-3） | 经验库 provenance + 过期/矛盾检出 + 决策归因 | 2026-12-01 | `9e5c174` | [E-V41-3](../../reports/v2/E-V41-3/mutation.log) |
| contracts `v0.17.0` 三态迁移 | 窗口 `int→*int`、`Sentiment`/`MaxDrawdownDate` 转指针，nil 不折成 0 | 2026-12-01 | 见提交 | [mutation.log](../../reports/v2/v017-contracts-migration.log) |
| `V-41` 记忆持久化腿 | `ai.experience` + `ai.experience_decisions`；重启后过期/矛盾/归因仍成立 | 2026-12-01 | 见提交 | [E-V41-3](../../reports/v2/E-V41-3/mutation.log) |
| `V-41` 委员会生产接线 | 委员会按本轮真实产物开会；`Admission` 三态；未装配即报错 | 2026-12-01 | 见提交 | [E-V41-2](../../reports/v2/E-V41-2/mutation.log) |
| `V-29 · I-V29.P3/P6`（E-V29-2 agent 腿） | 面向使用者的错误统一「owner / 点名 / 修法」，笼统文案构造期即拒 | 2026-12-01 | 见提交 | [E-V29-2](../../reports/v2/E-V29-2/mutation.log) |
| `AGENT-V2-W5-SKILL-REPORT-SCHEMA` | 诊断产物 `SkillReport`：agent 侧 Output 声明与身份消费对齐 analytics v1（⏸ 解挂收口） | 2026-12-15 | 见提交 | [E-V40-2](../../reports/v2/E-V40-2/mutation.log) |
| `AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION` | 沙箱 `network=unsupported` 能力声明与运行时一致 | 2026-12-15 | 见原文 | [原文](#AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION) |
| `AGENT-V2-W5-SKILL-HOST-ORCH` | 技能执行宿主（队列 / 重试 / 告警）[P2] ✅ 2026-12-15（技能执行面定格：orch 队列 + core `POST /api/backtest`；agent `Host` 降为进程内库、不承诺服务面） | 2026-12-15 | 见原文 | [原文](#AGENT-V2-W5-SKILL-HOST-ORCH) |
| `AGENT-V3-M0-PROTOCOL-CONSUME` | 探索请求接协议化研究（`protocol_ref` / `research_context` / legacy） | 2026-12-07 | 见原文 | [原文](#AGENT-V3-M0-PROTOCOL-CONSUME) |
| `AGENT-V3-M0-RESEARCH-CONTEXT-CONSUME` | agent 侧 `ResearchContext` 消费 + agent→core 回测腿真跑通 | 2026-12-07 | 见原文 | [原文](#AGENT-V3-M0-RESEARCH-CONTEXT-CONSUME) |
| `AGENT-REVIEW-PENDING-INTERNAL-SERVICE-AUTH` | 「待审阅」上游读面收敛为内部服务身份 | 2026-12-13 | 见原文 | [原文](#AGENT-REVIEW-PENDING-INTERNAL-SERVICE-AUTH) |
| `AGENT-DEFECT-WIRE-JSON-TAG` | 参与 wire 的结构体无 json tag ⇒ 字段静默消失、对端按默认值跑 | 2026-12-04 | 见原文 | [原文](#AGENT-DEFECT-WIRE-JSON-TAG) |
| `AGENT-V2-W0-INTENT-ISOLATION` | 工具入参执行前拒绝可执行载荷 | 2026-12-01 | `b7ad3ff` | [原文](#AGENT-V2-W0-INTENT-ISOLATION) |
| `AGENT-COPILOT-WORKING-DIR` | 容器里 `copilot.working_dir` 为空，代码生成必被沙箱拒绝 | 2026-12-12 | 见原文 | [原文](#AGENT-COPILOT-WORKING-DIR) |
| `CORE-AI-GEN-WASM-CARRIER-C2` | 生成目标与本地编译门收敛到 wasm ABI | 2026-12-10 | 见原文 | [原文](#CORE-AI-GEN-WASM-CARRIER-C2) |
| `AGENT-S1-1A-EVIDENCE-PIPELINE` | S1 1a 探索证据管线（QA 隔离栈 live 预跑 10/10 + 证据轮 100/100，`not_s1_exit_evidence=false`） | 2026-12-16 | 见原文 | [live 100 轮证据](../../reports/s1/1a/live-2026-12-16/evidence-100-tpe/report.md) |

---

## 2026-12-01 收口

### V-41 委员会生产接线（`I-V41.P3`）✅ 2026-12-01

> 档 3（实现）· 来源：V-41 首切片自登记的边界「委员会结论的生产来源尚未接线」· 依赖：`pkg/ai/debate` 协议与 `pkg/ai/loop` 门槛

- **① 目标**：把交易委员会从「调用方给结论」接成生产可用——结论由本轮真实产物（回测结果引用 / 验证裁决 / 因子证据）产生；生产路径上 `Admission` 不得是「跳过」；缺证据就拒绝而不是跳过；「跳过」「拒绝」「通过」在返回值上不可互推；未装配委员会要明确报「未装配」。
- **② 上下文**：`loop.Config.Debate` 由调用方给，探索 handler 不产出结论，于是生产上 `Admit(nil)` 返回 `Passed=true, Skipped=true`，而 `Run` 只在 `!Passed` 时拒绝 ⇒ 实际等于「无委员会 ⇒ 通过」。开跑前没有任何回测/裁决/因子产物，门槛若仍放在开跑前，只能拿参数估计冒充证据或拒掉每一条新方向。
- **③ 要求**：① 委员会只读本轮**已产出**的产物坐标（`backtest:<id>` / `experiment:<id>`、`verdict:experiment:<id>`、`experiment:<id>#factors`），不能用开跑前的参数估计代替；② 必需证据（回测引用 + 验证裁决）缺任何一项 ⇒ 结论强制 `inconclusive`（「无法评估」），上层据此拒绝；③ 三态用必填字段表达（`state=passed/rejected/not_convened`），零值不属于任何一态，`Passed()` 只认显式 `passed`；④ 未装配 ⇒ `ErrCommitteeNotWired`（`Run` 一次都不跑）+ handler `Start` 503；⑤ 破坏验证「无委员会 ⇒ 通过」写回必须红。
- **④ 约束与非目标**：不改 contracts；真 walk-forward OOS 报告不在探索链路产出（需要显式 purge/embargo，工具层不代填默认值），`Docket.OOS` 只留字段与消费路径；门槛时点从「开跑前」修正为「交付前」——拒绝的是交付不是事实（`Tries` 仍保留可回查）。
- **⑤ 验收**：`go test ./pkg/ai/debate -run TestCommittee -v`（证据齐 ⇒ support；删掉回测产物 ⇒ `inconclusive` 并点名；坐标抹掉/模型自述不算证据；因子席缺席进 `Dropped`）；`go test ./pkg/ai/loop -run TestDebateGate -v`（`passed/rejected/not_convened` 三态、未装配 `ErrCommitteeNotWired`、零值不等于通过、产物被删掉判不了）；`go test ./cmd/ai -run TestExploreHandler -v`（生产状态带 `admission=passed`；未装配 503）。全量 `go test ./... -count=1`（不带 DSN）退出 0。两条破坏验证（M1 `Admit(nil)` 改回 `passed`；M2 摘掉「必需证据缺失 ⇒ inconclusive」）在临时副本先红、逐字节还原复绿，见 `reports/v2/E-V41-2/mutation.log` M4/M5。
- **⑥ 边界**：真 OOS 结论仍缺席（`Docket.OOS` 当前无人传）；因子证据不是必需证据——候选没声明因子时反方席按缺席记，因为「意图解析没抽到指标」不该冒充「证据缺失」；证据引用只保证「可回查」，不替人判断策略可不可以下注（委员会 `support` 的语义是「证据齐备、可以继续」，决策权仍在人）。

- **施工记录（2026-12-01）**：
  - `pkg/ai/debate/protocol.go`：新增 `SourceFactor` 证据来源（因子证据单列，不并进行情）。
  - `pkg/ai/debate/committee.go`：`Docket`（只收产物坐标 + 缺席说明）+ `Committee`（分析师/风控/反方三席按对应证据发言；必需证据缺席强制 `inconclusive` 并逐项点名；`Notes` 进结论理由）。
  - `pkg/ai/loop/committee.go`：`Committee` 接口 + `ErrCommitteeNotWired` + `buildDocket`（从 `Best` 的 `ExperimentID` / `Result.ID` / `Verdict` / `Intent.Indicators` 组装；拿不到坐标就不放证据，改为 Notes）。
  - `pkg/ai/loop/gate.go`：`Admission` 改必填三态 `state`（去 `passed`/`skipped` 两个 bool）；`Admit(nil)` ⇒ `not_convened` 且 `Passed()==false`。
  - `pkg/ai/loop/loop.go`：`NewController` 默认装配 `debate.Committee{}`、`WithCommittee` 可换/清空；`Run` 先查装配，跑完循环后开会并写 `Admission`；0 次尝试（开跑前被叫停）记 `not_convened` 而不是通过。
  - `cmd/ai/handlers_explore.go`：默认装配委员会、未装配 `Start` 503、状态响应带 `admission`、被拒时跳过因果叙述。
  - `docs/db-schema.md` §4：补记上一单两个判断（`createIndexRE` 放宽 `USING <method>` 的边界；`entry_ids TEXT[] + GIN` 不建子表的理由与代价）。

### V-29 错误三要素 agent 腿（`I-V29.P3/P6`）✅ 2026-12-01

> 档 3（实现）· 来源：设计 `v2-0-implementation-design.md` §V-29 与 §3 `E-V29-2` · 依赖：无（本轮只改错误出口）

- **① 目标**：agent 侧所有面向使用者的错误出口（意图解析、工具入参、技能声明、回测拒绝、委员会拒绝）统一答出三件事：① 谁的问题（用户输入 / 策略定义 / 平台配置 / 上游服务）② 具体缺什么或错在哪（点名字段或文件）③ 怎么修（下一步动作）。笼统的「参数错误」「执行失败」不算合格。
- **② 上下文**：改造前这些出口各写各的：工具入参的 `SchemaViolation` 文案不错但归属不明；`SkillSpec.Validate` 是一串 `fmt.Errorf("%w：…")`；回测拒绝把 core 的 code 原样带出却不区分责任方（`params_unlocked` 与 `locked_params_drift` 都被读成「参数错误」）；委员会拒绝是一句自由文本；意图解析还有英文 `description cannot be empty`。自由文本没法被断言，也没法被机器区分「参数错误」与「locked_params 里的 commission_rate 声明值被部署配置改掉」。
- **③ 要求**：① 三要素是结构而不是「写长一点的中文」——新增 `pkg/ai/diag.Error`，字段不导出，唯一构造入口 `New`/`WithCause` 在构造期拒绝缺要素与笼统文案；② `Validate(err)` 作为判据，裸 `fmt.Errorf` 与直接透传的上游错误同样不合格；③ 既有 `errors.Is` 分类哨兵全部保留（`Unwrap` 链上三要素与哨兵并存）；④ 破坏验证：把某一处改回「参数错误」必须红。
- **④ 约束与非目标**：不改 contracts；不新增门禁；`cmd/ai` 的 handler 级字符串错误（`direction is required` 等）不在本轮（改它要连带改 `httpserver` 响应形状）；不把「错误文案更友好」当成验收——验收只看结构断言与破坏验证。
- **⑤ 验收**：`go test ./pkg/... -run TestErrorOwnership -v` 五个出口各一条（全部走生产入口真跑：`intent.Parser.Parse` / `tools.ValidateArgs` / `SkillSpec.Validate` / `client.RunBacktest` 真 HTTP 400 / `loop.Controller.Run` 真委员会拒绝），每条断言 `diag.Validate(err)==nil` 且 owner 指向正确责任方；`pkg/ai/diag/diag_internal_test.go` 钉「三要素缺任一并笼统文案 ⇒ `Validate` 必拒」；全量 `go test ./... -count=1` 退出 0；两条破坏验证（M1 工具入参 problem 改回「参数错误」；M2 回测拒绝 problem 改回「参数错误」）在临时副本先红、逐字节还原复绿，见 `reports/v2/E-V29-2/mutation.log`。
- **⑥ 边界**：设计 §3 的 `E-V29-2` 行落点在 core `pkg/strategy`（`TestFailFast`/`TestReadableError` 仍未建），本条只交付 agent 侧腿，**该编号整体不声称通过**；`owner` 只有四类，新增类别须先改 `diag` 与判据；笼统判定是**整句精确匹配**而非包含匹配，合格文案里出现「失败」不会被误伤。

- **施工记录（2026-12-01）**：
  - `pkg/ai/diag/diag.go`（新）：`Owner` 四类 + `Error`（字段不导出）+ `New`/`WithCause`（构造期校验）+ `Validate(err)` + `vagueTexts`。
  - `pkg/ai/tools/schema.go`：`SchemaViolation` 改为 `diagnose()` 生成三要素；「工具声明的类型本包不认识」owner 改判平台配置（让调用方改入参永远改不好）。
  - `pkg/ai/intent/{parser,encoding}.go`：空描述 / 乱码 / `validate()` 内部不变量全部三要素化，编码错误保留 `ErrDescriptionEncoding` 哨兵。
  - `pkg/ai/skill/{spec,host}.go`：`SkillSpec.Validate` 十处声明期拒绝、`LockedParamError`、产物 schema 校验、`enforceToolLock`（未注册 ⇒ 平台配置；缺锁 ⇒ 策略定义）全部三要素化，哨兵不变。
  - `pkg/ai/client/backtest_rejected.go`：三个锁定码按责任方分开（`params_unlocked`/`drift` ⇒ 平台配置、`locked_params_invalid` ⇒ 策略定义）、5xx ⇒ 上游服务、其余 4xx ⇒ 用户输入；`Unwrap` 同时带三要素与分类哨兵。
  - `pkg/ai/loop/{gate,committee}.go`：`GateRejection`（策略定义 + 逐条理由 + 补证路径）、`CommitteeNotWiredError`（平台配置 + 装配动作）三要素化。
  - `docs/TASKS.md` frontmatter 与本文档索引/归档同步。

### V-41 记忆持久化腿（`I-V41.P4/P5`）✅ 2026-12-01

> 档 3（实现）· 来源：V-41 首切片后的续单「记忆要跨重启可查」· 依赖：`pkg/ai/memory` 内存实现与 `pkg/aistore` 迁移入口

- **① 目标**：把「进程内首切片」补成真库持久化——写入后重启（新连接）仍能召回；过期与矛盾在持久化后仍被检出；归因（哪条记忆影响了哪个决策）不断。
- **② 上下文**：首切片的 `memory.Store` 只有内存 map，重启即失忆；`pkg/aistore` 已有 core 式幂等迁移与 `agentOwnedTables` 豁免名单；`docs/db-schema.md` 是本仓表结构变更权威。
- **③ 要求**：① 新增 `ai.experience`（条目）与 `ai.experience_decisions`（归因）；② 准入、ID 派生、矛盾检出**复用** `pkg/ai/memory` 的导出函数，持久化实现不重写规则；③ 过期条目不出现在 `Entries`、但必须出现在 `Expired`；同 `ClaimKey` 成功与失败并存必须出现在 `Conflicts` 且双方条目都返回；④ 决策引用必须真实存在，同一决策 ID 的归属集合不可改写；⑤ 判据是「写入 → 重启（新连接池）→ 召回」三件事都成立。
- **④ 约束与非目标**：不改 contracts；过期条目**不物理删除**（它要能解释「当时为什么这么判」）；`ai.experience` 不做向量检索，不做 TTL 定时清理（过期只在召回时判定，不靠后台任务）。
- **⑤ 验收**：`TEST_DATABASE_DSN=<隔离栈> go test ./pkg/aistore -run TestExperienceStore_SurvivesRestart -v` 通过（同一用例内先写、关池、再开池召回）；过期条目进 `Expired`、两条可用条目进 `Entries` 且按时间倒序、`Conflicts` 恰一组且不含过期条目；`DecisionsFor` / `EntriesFor` 在重启后双向可查；缺 provenance / `claim_key` / 解释与「引用不存在的记忆」「改写归属」全部拒绝。两条破坏验证（持久化召回不再拆分过期 / 不再检出矛盾）在临时副本改坏即红、逐字节还原复绿，见 `reports/v2/E-V41-3/mutation.log` 持久化节。
- **⑥ 边界**：`ai.experience_decisions` 用 `TEXT[]` + GIN 而不是子表（一条决策引用个位数条目，暂无跨决策共享引用表的需求）；混合检索（向量/全文）不在本轮；`schema_test` 的索引解析放宽了一个可选的 `USING <method>`（否则 GIN 索引会被判「无法解析」）——判断内容仍是「索引只能建在 `ai.*` 上」，所有权边界未松动。

- **施工记录（2026-12-01）**：
  - `pkg/ai/memory/store.go`：抽出并导出 `ValidateEntry` / `EntryID` / `DetectConflicts` / `ValidateDecision` / `SameIDs`，内存实现改为调用它们（规则单一出处）。
  - `pkg/aistore/schema.go`：新增两张表 DDL 与索引（`(claim_key, recorded_at DESC)`、`(regime, recorded_at DESC)`、`(run_id, seq)`、GIN `entry_ids`），登记进 `Tables` 与 `agentOwnedTables`。
  - `pkg/aistore/experience.go`：`ExperienceStore` 六个方法；`Put` 复用 `memory.ValidateEntry`；`Recall` 在 Go 侧拆分过期/可用（SQL 里过滤会让「过期被排除」静默消失）；`RecordDecision` 在单事务内校验引用存在与归属一致。
  - `pkg/aistore/experience_integration_test.go`：写入 → 关池 → 新池召回；含过期、矛盾、归因与四条拒绝路径。
  - `pkg/aistore/schema_test.go`：`createIndexRE` 允许 `USING GIN`（语法放行，不放松 schema 归属判断）。

### contracts `v0.17.0` 三态迁移（AD-1…AD-11）✅ 2026-12-01

> 档 3（实现）· 来源：contracts `CHANGELOG v0.17.0` 与 `docs/API.md` §5.11 的逐字段 wire 影响表

- **① 目标**：跟随契约把「没填」与「填了 0」在 agent 侧分开——窗口参数不再代填默认值掩盖「用户没填」；`sentiment` / `max_drawdown_date` 的 nil 不再折成 0 / 零时刻。
- **② 上下文**：本仓 pin 原为 `v0.14.0`，跨 v0.15/v0.16 到 v0.17.0；agent 的同步回测 DTO 没有 `risk_free_rate` 字段，窗口参数只经 `walk_forward_validate` 工具 → `WalkForwardRequest` 一条路径下发。
- **③ 要求**：① 四个窗口字段 `int → *int`，未提供 ⇒ `nil`（线上 `null`，域类型无 `omitempty`），显式 0/负数照旧在工具层拒绝；`step_days` 仅在给了 `test_days` 时跟随其值（保持不重叠窗口）；② `MarketRegime.Sentiment` 三态透传（nil 未计算 / 0 中性），产物 JSON 在 nil 时省略键；③ `BacktestResult.MaxDrawdownDate` 转指针，响应缺键 ⇒ nil，摘要渲染为空串；④ `internal/conformance` 随语料实跑，不假设「语料变了就自动过」。
- **④ 约束与非目标**：不新增 `risk_free_rate` 字段（agent 无发送路径，新增属于功能而非迁移）；不改 contracts；不动 db-schema。
- **⑤ 验收**：`TestWalkForwardValidateTool_Execute`（缺省 ⇒ 三个 nil）/ `_PartialWindow`（只给 test ⇒ step 跟随、train 仍 nil）/ `_ZeroTrainDays`（显式 0 拒）/ `TestRunWalkForward_WindowParamsTriState`（null / 0 / 数字三态逐键）/ `TestGetMarketRegimeTool_SentimentTriState`（键省略 / 0 / 0.42）/ `TestRiskClient_DetectRegime_SentimentTriState`（响应侧同三态）/ `TestRunBacktest_MissingMaxDrawdownDateStaysNil`（缺键 ⇒ nil）；四条破坏验证（缺省代填数字 / 显式 0 放行 / sentiment 去 omitempty / 缺日期折零时刻）在临时副本改坏即红、逐字节还原复绿，见 `reports/v2/v017-contracts-migration.log`；全量 `go build ./... && go vet ./... && go test ./... -count=1 -p 1` 退出 0，`gofmt -l .` 为空，`internal/conformance` 对 v0.17.0 语料实跑通过。
- **⑥ 边界**：`risk_free_rate` 在 agent 侧**不存在发送路径**——`pkg/ai/client.BacktestRequest` 无该字段，`core` 用引擎默认口径。因此「nil = 未提供」是现状且唯一可能；若将来 UI/入口暴露该参数，必须用 `*float64` 并禁止 `> 0` 判空（否则显式 0% 会被当成「没填」）。`validate_l4.go` 的 `MinTrainDays/MinTestDays` 是本仓进程内验证器的配置（`int`，0 = 用默认 252/63），**不是 wire 字段**，故本轮不动。

- **施工记录（2026-12-01）**：
  - `pkg/ai/tools/builtin/backtest.go`：新增 `optionalIntPtr`（缺省返回 nil，不代填），与 `optionalInt` 的三态差异写在注释里。
  - `pkg/ai/tools/builtin/walkforward_tool.go`：窗口参数改指针、校验只在非 nil 时做、`step_days` 随 `test_days`。
  - `pkg/ai/tools/builtin/market_regime_tool.go`：结果 `Sentiment *float64` + `omitempty`。
  - `pkg/ai/tools/builtin/summarize_tool.go`：`formatDatePtr`，nil ⇒ 空串。
  - `pkg/ai/client/backtest_client.go`：`max_drawdown_date` 缺键 ⇒ nil（不折零时刻）。
  - 测试：`walkforward_tool_test` / `walkforward_client_test`（新增三态 wire 用例 + `iptr`）/ `risk_client_test`（新增三态响应用例 + `f64`）/ `market_regime_tool_test`（三态 JSON 用例 + `f64ptr`）/ `summarize_tool_test` / `backtest_client_test` / `http_runner_test`（`intPtr`）。
  - 断言逐条判断：窗口缺省断言从「250/60/60」改为「nil」是**契约变更**（旧断言钉住了代填默认值这一掩盖）；`min_train_days` 从 `0` 改为 `null` 也是契约变更（无 `omitempty`）；`max_drawdown_date` 断言加 nil 分支是**实现跟着类型走**；未发现「实现本来错、被契约暴露」的情况。

### V-41 · 交易委员会 agent 腿（`I-V41.P1/P2/P4/P5` + `P3`）✅ 2026-12-01

> 档 3（实现）· 来源：设计 `v2-0-implementation-design.md` §V-41 与 §3 判据 `E-V41-1/2/3` · 依赖：`I-V40.P1`（技能契约）已完成

- **① 目标**：让委员会产出**可核对**的结论而不是一段总结——每个论点必须带可追溯证据引用，没有证据的论点不进结论、不计票；分歧落成结构化条目；经验记忆可归因（能答「哪条记忆影响了哪个决策」），过期与矛盾必须报出来而不是静默取最新。
- **② 上下文**：本仓原先**没有** `pkg/ai/debate` 与 `pkg/ai/memory`；`pkg/ai/loop` 有控制器与提议者但没有记忆输入、也没有任何准入门槛。设计表登记 `E-V41-1/2/3` 三条判据「门禁未建」。
- **③ 要求**：① `debate.Role`/`Action` 用表描述「谁能说什么」，`override_risk`/`place_order`/`change_risk_limit` 在任何角色下一律越界；② `Evidence` 必须带来源类别与可回查引用 ID，`model_claim` 单列拒绝；③ `Record.Conclude` 是纯函数，`Admitted` 只含带证据且合法的论点，结论证据是它们的去重并集，双方都带证据时留 `Disagreement{Unresolved:true}`；④ `memory.Store.Put` 缺 provenance/`claim_key`/解释一律拒绝；`Recall` 把过期条目放进 `Expired`、把同 `ClaimKey` 下成功与失败并存的分组放进 `Conflicts` 且两条都返回；⑤ `RecordDecision` 拒绝引用不存在的记忆与空引用，同一决策改归属判冲突；⑥ `loop.MemoryProposer` 把召回写进假设与 `Attempt.MemoryRefs`，读不到降级为「无记忆」并留痕；⑦ `loop.DebateGate` 对无证据/角色越界/未解分歧/结论为反对拒绝开跑，理由逐条收齐；无辩论结论时 `Admission.Skipped=true`。
- **④ 约束与非目标**：不改 `contracts`；不加数据库表（经验库首个切片进程内，方法均带 `ctx` 以便将来接远端）；不让记忆改搜索结果（只影响理由与归因）；`I-V41.P6` 不新增门禁（本仓无下单/风控类工具，既有 `Classify` 对未登记工具 fail-closed 为 `admin`）。
- **⑤ 验收**：判据 `go test ./pkg/ai/debate -run TestRoles|TestProtocol -v`、`go test ./pkg/ai/memory -run TestExperienceStore -v`、`go test ./pkg/ai/loop -run TestDebateGate|TestMemoryInLoop -v` 全绿；九条破坏验证（去掉证据闸门 / 放开执行类动作 / 结论不可下当放行 / 门槛只提示不拒绝 / 门槛不复检结论内论点 / 跳过 provenance / 过期静默丢弃 / 不检出矛盾 / 归因 fail-open）在临时副本改坏即红、逐字节还原复绿，SHA256 前后一致，见 `reports/v2/E-V41-{1,2,3}/mutation.log`；全量 `go build ./... && go vet ./... && go test ./... -count=1 -p 1` 退出 0，`gofmt -l .` 为空。
- **⑥ 边界**：委员会结论的生产来源尚未接线（handler 还不产出结论，生产路径上 `Admission.Skipped=true` 可见）；经验库持久化需按 `docs/db-schema.md` 流程加 `ai.experiences` 表；`I-V41.P6` 的 tools 腿留给「登记下单类工具」那一刻（重开条件见 `reports/v2/COVERAGE.d/v41-debate-memory.md`）。

- **施工记录（2026-12-01，提交 `9e5c174` 入口 + `2990692` 门槛复检）**：
  - `pkg/ai/debate/roles.go`：`Role`（analyst/risk/adversary/chair）× `Action` 表；`executionActions` 是「任何角色都不许」的全局禁表；`Authorize` 先判未知角色、再判执行类动作、最后判角色权限，越界一律 `*RoleViolation`（可 `errors.Is` 到 `ErrRoleOutOfBounds`，理由点名角色与动作）。
  - `pkg/ai/debate/protocol.go`：`Evidence`（来源类别 + 引用 ID + 可选摘要）、`Argument`、`Record.Admit`（顺序：空论点 → 立场 → 角色/动作 → 证据）、`Record.Conclude`（纯函数；`Dropped` 逐条记原因；证据去重定序；平票与无准入一律 `inconclusive`；双方都有证据记 `Unresolved` 分歧）。
  - `pkg/ai/memory/store.go`：`Entry`（`ClaimKey`/`Regime`/`Outcome`/`Explanation`/`Provenance`/`ValidUntil`）、`Store.Put`/`Recall`/`Conflicts`/`RecordDecision`/`DecisionsFor`/`EntriesFor`；条目 ID 由内容派生，重复写入不产生两条。
  - `pkg/ai/loop/proposer.go`：`MemoryRecall`/`MemoryAttribution` 接口 + `MemoryProposer`（召回、矛盾点名、读不到降级留痕）。
  - `pkg/ai/loop/gate.go`：`Admission`/`GateRejection`/`DebateGate`。
  - `pkg/ai/loop/loop.go`：`Config.Debate` 进门前判定、`RunResult.Admission` 记准入结果、`Attempt.MemoryRefs` 记记忆坐标、归因写失败即停。
  - 测试：`pkg/ai/debate/{roles,protocol}_test.go`、`pkg/ai/memory/store_test.go`、`pkg/ai/loop/{gate,memory}_test.go`；破坏验证用临时副本（非 worktree，因新文件未提交）逐条改坏/还原，日志见三份 `mutation.log`。
  - 收口后自审补一条（提交 `2990692`）：`DebateGate` 原先只信 `Conclusion.Admitted` 字段，结论若由 JSON 解出（不经 `Record.Conclude`）就能夹带无证据论点。现改为逐条复检（`Argument.Validate`，与 `Record.Admit` 同一套规则），不合格即拒绝开跑；新增用例 `TestDebateGate/手搓的结论不能夹带无证据论点` 与对应破坏验证 M3。
  - 台账侧修一处真实漂移：登记文件里 `reports/v2/E-V41-1/mutation.log` 这类写法会让 `internal/repoguard` 的 R-F（同一 E-ID 在一份文件里只能登记一次）报红，改用 `E-V41-{1}` 花括号引用后复绿。这不是测试噪音 —— 它正是「同一 E-ID 被重复登记」的守卫在工作。

### `AGENT-DATA-SERVICE-TOKEN` · `DataSourceClient` 读 data-service 的服务凭证 [P1] ✅ 2026-12-01

> 档 3（实现）· 来源：core `CORE-S1-UNATTENDED-AUTH-PATH` 的前置缺口（真鉴权栈冷启动实测 401）· 顺序 2-1 · 依赖：data-service 读面鉴权已上线

- **① 目标**：让 agent 的只读数据客户端在**真鉴权**（第 1 态）下也能读 data-service，使「无人干预」通路不断在「指数别名 → 成分股」「lookback 日历」这两步；同时保证未配 token 的开放态行为逐字节不变。
- **② 上下文**：`pkg/ai/tools/builtin/datafetch.go` 的 `DataSourceClient` 原先只有 `baseURL` + `*http.Client`，`doGet` 不带任何凭证；data-service 的三条读面（`GET /index/{code}/constituents`、`GET /api/v1/trading/calendar`、`GET /ohlcv/{symbol}`）在 `internal/httpapi/policy.go` 里登记为 `service|viewer|trader|admin` 必居其一，因此 data 配了 `JWT_SECRET` 后 agent 全是 401。agent 是无人干预调用方，没有入站用户 JWT 可转发，只能用自己的服务身份（`sub=service:agent`，`role=service`）。既有先例：`pkg/ai/client` 的 `WithServiceToken`（`AGENT-CORE-BACKTEST-SERVICE-TOKEN`）。
- **③ 要求**：① 客户端加凭证能力，构造函数保持向后兼容（可变选项，既有两参调用不破）；② 只在有值时发 `Authorization: Bearer`，空值/纯空白一律不发头；③ 配置键 `data_service.token` 落 `config/ai-service.yaml`（恒空占位），env 覆盖名 `DATA_SERVICE_TOKEN`；④ 两处构造点（`cmd/ai/main.go`、`cmd/ai/builders.go`）都注入；⑤ 空值时启动打一条 WARN 点名「真鉴权栈会 401」，不静默。
- **④ 约束与非目标**：不在本仓做「从入站请求转发 JWT」（无人干预场景本就没有入站 JWT）；不改 data-service 的档位（它是 policy 的所有者）；不做服务发现、不做 token 轮换/刷新；不把 token 写进仓库任何文件（含 `.env`）。
- **⑤ 验收**：① 单测两条：配了 token ⇒ 三条读面都带 `Bearer <token>`；空值与纯空白 ⇒ 不发 `Authorization`；② 破坏验证：注释掉设头那一行 ⇒ 用例如实报 `expected "Bearer svc-agent" actual ""`，逐字节还原后复绿；③ 真栈：`tellurion-realauth`（第 1 态）下 explore 3 轮无一条因 401 失败，`ai.experiments` 落 6 条 attempt（4 completed / 2 invalid / 0 环境失败）。
- **⑥ 边界**：凭证签发归 core（`tools/issue_service_token.go`）；身份拆分口径归 core（`service:core` vs `service:agent` 不共用一个值）；本仓只管「消费 `DATA_SERVICE_TOKEN` 并在只读面上带头」。

- **施工记录（2026-12-01，提交 `d7f271f`）**：
  - `pkg/ai/tools/builtin/datafetch.go`：`DataSourceClient` 增 `token` 字段与 `DataSourceOption` / `WithServiceToken`；构造函数改为 `NewDataSourceClient(baseURL, hc, opts ...DataSourceOption)`（两参调用零改动）；`doGet` 在 `c.token != ""` 时设头；删除注释里「与成分股读取同一条**匿名只读通道**」的过期口径，改为「配了 token 就带 Authorization；空 token 不发头，仅开放态可用」。
  - `cmd/ai/main.go`：读 `data_service.token`，经 `WithServiceToken` 注入给 `poolResolver` 与 `lookback` 日历读面共用的那个 `dataClient`；空值时 `logger.Warn()` 点名 `DATA_SERVICE_TOKEN`。
  - `cmd/ai/builders.go`：Group 3（Data fetch 工具）的 `dataClient` 同样注入。
  - `cmd/ai/lifecycle.go`：`v.BindEnv("data_service.token", "DATA_SERVICE_TOKEN")`。
  - `config/ai-service.yaml`：新增 `data_service.token: ""` 与 env 对照表一行；注释写明「入库文件恒为空，部署经 env 注入」。
  - `pkg/ai/tools/builtin/datafetch_test.go`：测试桩记录 `lastAuth`；新增 `TestDataSourceClient_SendsServiceToken`（成分股 / 日历 / OHLCV 三条读面都带头）与 `TestDataSourceClient_EmptyTokenSendsNoAuthorization`（空值、纯空白都不发头）。
  - 破坏验证：把 `if c.token != "" { req.Header.Set(...) }` 临时改成 `&& false` ⇒ `TestDataSourceClient_SendsServiceToken` 红（`expected "Bearer svc-agent" actual ""`）；还原后 `go build ./...`、`go vet ./cmd/ai ./pkg/ai/tools/builtin`、相关单测全绿。
  - 真栈证据：`tellurion-realauth`（独立 project/端口/卷/库，`JWT_SECRET` 在岗）3 轮 explore（csi300，2026-10-01..11-13，`max_tries=2`）→ 6 条 attempt：4 completed、2 invalid（`type="custom"` YAML 不支持、`zero_trades`）、**0 环境失败**；`ai.ai_costs` 8 calls / prompt 3,126 / completion 13,684 / $0.016303。明细见 core 仓 `reports/realauth-2026-12-01/summary.md`。

### `AGENT-WALKFORWARD-UNDEFINED-METRICS` · walk-forward 未定义指标显式判态（不把 `null` 当 0） [P1] ✅ 2026-12-01

> 档 3（实现）· 来源：core `CORE-WALKFORWARD-REPORT-NONFINITE` 的消费端半边（主任 2026-12-01 裁决：`null` 必须显式映射「未定义」）· 顺序 2-3 · 依赖：contracts `2fb395f`

- **① 目标**：agent 读到 walk-forward 报告里的 `null` 时，必须把它当「指标未定义」处理，不得落成 `0` 再当数值用——L4 门不得用伪造的「零衰减」或「零 OOS Sharpe」给出结论；同时把 `undefined_metrics` 透传给上层摘要，便于 UI 显示「未定义」。
- **② 上下文**：contracts `2fb395f` 已把非有限值导出为 `null` 并在同一对象上附 `undefined_metrics`。但 `domain.WalkForwardReport` 的浮点字段在 JSON 解码时遇到 `null` 是**无操作**（保持 `0`），于是 agent 侧 `AvgDegradation=0` ⇒ `gap=1-0=1` ⇒ 被误判 `sharpe_gap_exceeded`，`OOSvsTrain=0` 也会被当成真实数值展示；这与「伪造数值」等价。原实现只有 `math.IsNaN` 兜同进程直连场景，对线上 `null` 无效。
- **③ 要求**：① `walkForwardSummary` / `windowSummary` 增 `UndefinedMetrics []domain.UndefinedMetric` 并逐窗透传；② L4 gate 在 `avg_degradation` 或 `avg_test_sharpe` 未定义时显式 `Passed=false`，`Reason` 写成 `not enough defined metrics to judge: <metric>: <reason>`，不再输出基于 0 的数值结论；③ 保留原有 NaN 直连口径（进程内 NaN 仍走 `gap=1.0`、`reason` 不变），只让「显式清单」走新分支；④ 用例按线上形状（`null` + 清单）用 `encoding/json` 解码后断言。
- **④ 约束与非目标**：不在本仓改写字段名或对外契约（归 contracts）；不改 L4 阈值常量；不给 `null` 补任何默认数值；不改引擎侧「什么时候产生 NaN」的语义。
- **⑤ 验收**：① `go test ./pkg/ai/tools/builtin/ ./cmd/ai/` 全绿；② 新增 `TestSummarizeWalkForwardReport_UndefinedMetricsExplicit` 断言 `Passed=false`、`Reason` 含 `not enough defined metrics`、清单同时出现在摘要与窗口；③ 既有 `TestSummarizeWalkForwardReport_L4GateDecision_NaNDegradation` 保持绿（旧口径不被顺手改掉）。
- **⑥ 边界**：未定义态的渲染文案（UI 显示「未定义」而非 0）归 `tellurion-ui`；对外契约归 `tellurion-contracts`；本条只做消费端判态与透传。

- **施工记录（2026-12-01）**：
  - `go.mod` / `go.sum`：`tellurion-contracts` 升到 `v0.10.1-0.20261130194245-2fb395f6acee`（拿 `MarshalJSON` 与 `UndefinedMetric`）。
  - `pkg/ai/tools/builtin/walkforward_tool.go`：两个摘要结构加 `UndefinedMetrics`；gate 改为 `avgDegradedUndefined` / `oosUndefined` 先判清单，未定义时 `Passed=false` 且 `reason` 点名指标与成因；新增 `hasUndefinedMetric` / `undefinedReason` 两个小辅助；`math` 保留用于进程内 NaN 直连。
  - `pkg/ai/tools/builtin/walkforward_tool_test.go`：新增 `TestSummarizeWalkForwardReport_UndefinedMetricsExplicit`（线上形状：`avg_degradation: null` + `undefined_metrics` + 窗口 `oos_vs_train: null` 带自己的清单），断言不把 `null` 当 0。
  - 门禁：`go build ./...`、`go vet ./...`、`go test ./pkg/ai/tools/builtin/ ./cmd/ai/` 全绿。
  - 运行时证据：core 仓 `reports/realauth-2026-12-01/summary.md` §6（三形状 `200` 且 body 非空，`avg_degradation=null` + 清单，`windows[0].oos_vs_train=null`）。


---

## 2026-12-01 收口 · V-39 MCP 面（I-V39.P1/P2/P3/P5）

> 来源：v2.0 施工设计 `tellurion-docs:docs/design/v2-0-implementation-design.md` §V-39（`I-V39.P1~P6`）；本轮按矩阵排查补 `E-V39-1` / `E-V39-2` / `E-V39-4` 三条门禁。此前实测本仓**没有** `pkg/ai/mcp`，四条都是「门禁未建、不得声称通过」。`I-V39.P4`（`E-V39-3`）落点在 kit/core，按 `AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION` ⏸ 挂起（见活跃层）。

### `V-39 · I-V39.P1` · 只读 MCP Server 先行 [P1] ✅ 2026-12-01（`f201362`）

- **① 目标**：协议栈未选型前，先定「暴露面 + 拒绝语义 + 留证」三件不随协议变的事，写 Server 不启用。
- **② 落点**：`pkg/ai/mcp/server.go`（`NewReadOnlyServer` / `ListTools` / `CallTool` / `Declaration`），`pkg/ai/mcp/server_test.go`；`docs/ARCHITECTURE.md` 组件表与 `docs/dataflow.md` 补 MCP 只读链路。
- **③ 判据**：`go test ./pkg/ai/mcp -run TestReadOnlyServer -v`（12 子用例全绿）。
- **④ 裁决与约束**：判定顺序为「主体存在 → 工具注册 → 副作用等级 → 白名单 → 路径/数据域 → 限额+执行+审计」，每步拒绝都落一行审计；写工具返回 `ErrWriteUnsupported`（**拒绝，不降级成只读执行**），越权返回 `ErrCapabilityDenied`，两者可区分；`Declaration{Read:true,Write:false}` 与运行时一致（同一条判据的两半）。传输层、JSON-RPC 帧、写 Server 均不在本轮范围。
- **⑤ 证据**：`reports/v2/E-V39-1/mutation-agent.log`（去掉写闸门 ⇒ `TestReadOnlyServer` 红，`MUTATION_B_EXIT=1`；还原 `RESTORED_B_EXIT=0`）。

### `V-39 · I-V39.P2` · 工具入参 schema 校验 [P1] ✅ 2026-12-01（`c643e46`）

- **① 目标**：让「非法入参」在 `Registry.Execute`（唯一执行入口）里被结构性拒绝，并且错误能说出是哪一字段、期望什么、收到什么。
- **② 落点**：`pkg/ai/tools/schema.go`（`ValidateArgs` + `*SchemaViolation`，`Unwrap → ErrInvalidArgs`）、`pkg/ai/tools/registry.go`（载荷检测之后、`Execute` 之前接线）、`pkg/ai/tools/schema_test.go`；存量夹具按契约补入参（`payload_test.go: probeSchema`、`tools_test.go` 两条 Execute 用例），断言未放宽。
- **③ 判据**：`go test ./pkg/ai/tools -run TestSchemaValidation -v`（10 子用例全绿；每条拒绝都断言工具调用计数 0）。
- **④ 裁决与约束**：拒绝式——必填缺失 / 类型不符 / 未知字段 / Tool 声明了不支持的 schema 类型，四种都拒；数字按值判型（JSON 的 `float64` 与进程内 `int` 互认，`int` 额外要求无小数），避免「HTTP 传 20 与进程内传 20 结论不同」；不做完备语义校验（那是各 Tool 的事）。
- **⑤ 证据**：`reports/v2/E-V39-2/mutation-agent.log`（`ValidateArgs` 首行 `return nil` ⇒ 红，`MUTATION_A_EXIT=1`；还原 `RESTORED_A_EXIT=0`）。

### `V-39 · I-V39.P3` · capability（新增模型）✅ 2026-12-01（`ca88929`）

- **① 目标**：回答「主体进来之后能动哪些工具 / 路径 / 数据域」，与 kit `authz`（主体鉴权）正交，不改造 `kit/authz`。
- **② 落点**：`pkg/ai/mcp/capability.go`（`Capability{Name,Tools,Paths,DataScopes,MaxCallsPerMin}` / `Denial` / `CheckTool` / `CheckPath` / `CheckDataScope` / `CheckArgs`），`pkg/ai/mcp/capability_test.go`。
- **③ 判据**：`go test ./pkg/ai/mcp -run TestCapability -v`（9 子用例全绿）。
- **④ 裁决与约束**：fail-closed——空白名单等于全拒；路径先 `Clean` 再做**目录边界**前缀比较（`/srv/data-evil` 不算在 `/srv/data` 内），相对路径一律拒；越权的正确结果是拒绝，不退化成「按只读放行」；拒绝记录带 `Kind/Field/Subject/Allowed`，排障不需要翻配置。
- **⑤ 证据**：`reports/v2/E-V39-1/mutation-agent.log`（`CheckTool` 恒放行 ⇒ 红，`MUTATION_C_EXIT=1`；还原 `RESTORED_C_EXIT=0`）。

### `V-39 · I-V39.P5` · 审计与限额 [P1] ✅ 2026-12-01（`fabed94`）

- **① 目标**：每次 MCP 调用尝试都留一条审计，**调用失败不丢审计**；超限阻断同样留证；审计写不进去时本次结果不算交付。
- **② 落点**：`pkg/ai/mcp_audit.go`（`AuditGate.Call/Record`、`DigestArgs`、`ErrMCPAuditUnavailable` / `ErrMCPQuotaExceeded`）、`pkg/ai/mcp_audit_test.go`；`pkg/aistore/mcp_audit.go` + `schema.go` 新增自持表 `ai.mcp_tool_calls`（登记 `agentOwnedTables`）、真库腿 `mcp_audit_integration_test.go`；`docs/db-schema.md` 同步。
- **③ 判据**：`go test ./pkg/ai -run TestMCPAudit -v`（8 子用例全绿）；真库腿 `TEST_DATABASE_DSN=postgres://postgres:postgres@127.0.0.1:15432/tellurion?sslmode=disable go test ./pkg/aistore -run TestStore_RecordMCPToolCall_Integration -v`（隔离栈 `tellurion-next-pg-1` 实跑 PASS）。
- **④ 裁决与约束**：`outcome` 是闭合词表（`ok｜error｜denied｜unsupported｜quota_rejected`），Go 侧先判再写库，不把 CHECK 违例丢给调用方；只落入参 SHA-256 摘要（不可 JSON 化的值标 `<unhashable>`，不伪造哈希）；限额用 `pkg/ai.Limiter` 的 token bucket（burst = 每分钟配额），超限在到达工具前阻断。
- **⑤ 证据**：`reports/v2/E-V39-4/mutation-agent.log`（调用失败时提前 return 跳过审计 ⇒ 红，`MUTATION_D_EXIT=1`；还原 `RESTORED_D_EXIT=0`）；真库表结构实测见同文件。

### `V-40 · I-V40.P1` · 技能契约与宿主执行入口 ✅ 2026-12-01（`211903e`）

- **① 目标**：把「正确调用回测/诊断」固化成不可偷改的声明式契约：调用方只能给允许变化的输入，覆盖锁定参数即失败；Skill 不承载计算，执行仍走既有闸门；产物缺字段即失败。
- **② 落点**：`pkg/ai/skill/spec.go`（`SkillSpec` / `Validate` / `composeArgs` / 产物类型校验）、`pkg/ai/skill/run.go`（`SkillRun` / `LockedParamError`）、`pkg/ai/skill/host.go`（`Host.Invoke` 的执行顺序与拒绝语义）；`pkg/ai/tools/schema.go` 增 `KnownParamType`（技能声明复用同一套入参类型词汇）；`docs/dataflow.md` / `docs/ARCHITECTURE.md` 同步。
- **③ 判据**：`go test ./pkg/ai/skill -run TestSkillSpec -v`（11 子用例）与 `-run TestSkillRunHost -v`（14 子用例）全绿；覆盖锁定参数时断言**工具调用计数 0**（先断言没执行，再断言错误）。
- **④ 裁决与约束**：契约是**仓内契约**，不带跨仓 wire 语义 —— contracts 无 `SkillSpec`/`SkillRun`，core 入口不收 `locked_params`（`I-V40.P2` ⏸），analytics 无 `SkillReport`（`I-V40.P4` ⏸）。绑定未登记/管理级工具在声明期拒绝（`tools.Classify` 的 fail-closed 口径不外扩成放行）。执行只经 `tools.Registry.Execute`，因此载荷闸门与入参 schema 原样生效（有用例断言载荷命中时工具未执行）。
- **⑤ 证据**：`reports/v2/E-V40-2/mutation.log`（去掉产物 schema 校验 ⇒ 红，还原复绿，前后 SHA256 逐字节一致）。

### `V-40 · I-V40.P5` · 版本与复现 ✅ 2026-12-01（`211903e`）

- **① 目标**：Skill 版本与结果绑定，同输入重复调用一致；缺版本坐标时不可复现。
- **② 落点**：`pkg/ai/skill/version.go`（`BuildRepro` / `Repro` / `canonicalHash` / `digestOf`）；`pkg/ai/skill/version_test.go`。
- **③ 判据**：`go test ./pkg/ai/skill -run TestSkillRepro -v`（7 子用例：同输入同指纹、字典序无关、输入/锁定参数/模型版本变化都改指纹、缺坐标报 `ErrNotReproducible`、金标向量固定）。
- **④ 裁决与约束**：指纹覆盖 skill/版本/工具/模型/参数摘要，参数按 JSON 键序规范化；缺任一坐标返回错误而不是凑一个哈希（一份没有坐标的哈希看起来像证据，实际无法重跑）。`E-V40-3` 的**宿主腿**（orch 队列重试/告警）未覆盖，登记在 `AGENT-V2-W5-SKILL-HOST-ORCH` ⏸。
- **⑤ 证据**：`reports/v2/E-V40-3/mutation.log`（指纹去掉模型版本 ⇒ 红，还原复绿，前后 SHA256 逐字节一致）。

### `V-40 · I-V40.P6` · 技能审计 ✅ 2026-12-01（`e78fd59` 表与写入口 + `211903e` 宿主侧）

- **① 目标**：技能调用的输入/产物/工具/数据版本/模型版本可追溯；审计缺失时结果不算交付。
- **② 落点**：`pkg/aistore/skill_audit.go`（`SkillRunRecord` / `RecordSkillRun` / outcome 词表）、`pkg/aistore/schema.go` 新增自持表 `ai.skill_runs`（登记 `agentOwnedTables`）、真库腿 `skill_audit_integration_test.go`；`pkg/ai/skill/host.go` 的 `writeRecord`；`docs/db-schema.md` 同步。
- **③ 判据**：`go test ./pkg/aistore -run TestSkillAudit -v` 与 `-run TestStore_RecordSkillRun_Integration -v`（`TEST_DATABASE_DSN=postgres://postgres:postgres@127.0.0.1:15432/tellurion?sslmode=disable`，隔离栈 `tellurion-next-pg-1` 实跑 PASS）；`go test ./pkg/ai/skill -run TestSkillRunHost -v` 覆盖「拒绝路径也留证」「审计写不进去结果不交付」。
- **④ 裁决与约束**：outcome 闭合词表（`ok｜error｜rejected｜spec_invalid｜output_invalid`），Go 侧先判再写库；只落摘要与版本坐标，不落原文；`tool` 是**绑定**执行体（被拒绝时也记），不是成功调用流水；`data_version` 空 = 未登记；摘要列用 `VARCHAR(64)`（`CHAR` 会把空串补成空格，形成「有摘要无内容」的假证据）。
- **⑤ 证据**：`reports/v2/E-V40-4/mutation.log`（调用失败时提前 return 跳过审计 ⇒ 红，还原复绿，前后 SHA256 逐字节一致）。

### `V-40 · I-V40.P2` · 回测参数锁（agent 腿）✅ 2026-12-01（`1ac6aef`）

- **① 目标**：core 的回测入口强制 `locked_params`（不带 ⇒ 400 `params_unlocked`；锁定值 ≠ 实际生效值 ⇒ 400 `locked_params_drift`；未知键/缺项 ⇒ 400 `locked_params_invalid`）之后，agent 侧必须「产生并携带」锁，并让三种码可分类。
- **② 落点**：`pkg/ai/client`（`LockedParams` wire 类型 + `BacktestRequest.LockedParams`；`backtest_rejected.go` 三码分流与 `Retryable()`）；`pkg/ai/tools/lock.go`（`LockedParamKeysProvider`）；`pkg/ai/tools/builtin`（`backtest.run` 7 参数、`lockedParamKeys`、`requireLockedParams` 不代填、`LockedBacktestRunner`）；`pkg/ai/skill/host.go`（`enforceToolLock` + `ErrSkillUnlocked`）；`cmd/ai/http_runner.go`（`RunBacktestWithLockedParams`）。
- **③ 判据**：`go test ./pkg/ai/tools/builtin -run 'TestBacktestTool_(LockedParamKeys|RejectsWithoutLockedParams|RejectsRunnerWithoutLockSupport)|TestBacktestSkill_|TestBacktestTool_Execute_HappyPath' -v`、`go test ./pkg/ai/client -run 'TestRunBacktest_(LockedParamsRejections|SendsLockedParams|UnknownRejectionCode|ServerErrorIsRetryable)' -v` 全绿。
- **④ 裁决与约束**：锁值**唯一来源**是 `SkillSpec.LockedParams`，工具层与 client 都不代填默认值；技能没声明锁 ⇒ 宿主在执行前以 `ErrSkillUnlocked` 拒绝（审计 `spec_invalid`），请求不发出；只实现 `contracts.BacktestRunner` 的执行体 fail-closed（`contracts` 是冻结面，不为锁改签名）；三码互不混淆，`locked_params_drift` 的 `Retryable()==false`，**不得静默重试**（语义是锁被覆盖 / 部署口径漂移）；5xx 仍可重试。
- **⑤ 证据**：`reports/v2/E-V40-1/mutation.log`（三条破坏：锁值不下发 / 跳过锁定声明检查 / drift 并进 invalid ⇒ 各红，还原复绿，前后 SHA256 逐字节一致）。core 腿的闸门由 `tellurion` 仓 `TestLockedParams` 负责，本仓不合并声称。

### `V-40 · I-V40.P2` · 校验回测带锁（agent 校验腿）✅ 2026-12-01（`a2b2e4b`）

- **① 目标**：L3/L4 公式校验自己发起的回测也必须带 `locked_params`（不带就是稳定 400 `params_unlocked`，等于把 agent 的自检回路关掉）；锁值来源由主任裁决为**被校验对象的声明**（策略产物 / `SkillSpec.LockedParams`），不是工具层默认值，也不是校验器自编值。
- **② 落点**：`pkg/ai/agents/validate_lock.go`（`RequiredLockedParamKeys`、`resolveLockDeclaration`，三键取值逐项从声明解析并点名缺项）；`pkg/ai/agents/validate.go`（`ValidateWithDeclaration` + `ValidationResult.LockStatus/LockedParams/LockIssues`；L3 请求带锁、drift/缺声明分支）；`pkg/ai/agents/validate_l4.go`（`LockedBacktestRunner`、`httpBacktestRunner.RunBacktestWithLockedParams`，`runWalkForward` 逐窗口走带锁入口）；`pkg/ai/agents/validate_locked_params_test.go`。
- **③ 判据**：`go test ./pkg/ai/agents -run 'TestValidate.*LockedParams' -v`（7 个用例 / 8 子用例全绿）：有声明 ⇒ httptest 报文体 `locked_params` 三键与声明逐项相等、`LockStatus=locked`；没声明/只声明一部分 ⇒ 回测调用计数 **0**、`LockStatus=unverifiable`、`Errors` 点名缺失键；drift ⇒ `errors.Is(err, ErrLockedParamsDrift)`、`Retryable()==false`、计数 1、`LockStatus=drift` 且进 `Errors` 不进 `Warnings`；L4 每窗口带锁，只实现 `BacktestRunner` 的执行体 fail-closed。
- **④ 裁决与约束**：`Validate` 仍是兼容入口，内部按「没有声明」处理 —— 因此 level ≥ L3 时不再发无锁请求，而是给出「无法校验」结论；要真跑回测校验必须用 `ValidateWithDeclaration` 给出对象声明。校验器不代填默认值（那会让「锁定」变成自述，并掩盖策略未声明口径这件事）。声明不完整属于**校验报告结论**，不当作工具错误吞掉，也不降级成 warning。L3 判过 unverifiable/drift 后 L4 不再重跑同一个坏口径。
- **⑤ 证据**：`reports/v2/E-V40-1/mutation.log`（校验腿四条破坏：L3 请求不带锁 / 跳过缺声明闸门 / drift 降级成 warning / L4 走无锁入口 ⇒ 各红，还原复绿，前后 SHA256 逐字节一致）。core 侧闸门产出仍由 `tellurion` 仓负责，本仓不合并声称。

### `V-40 · I-V40.P2` · 校验口径下推到 pipeline（连带影响收口）✅ 2026-12-01（`e334b1d`）

- **① 目标**：上一版把「没有声明 ⇒ 不发请求」落在 agents 后，`pipeline.validateFactors` 对**所有**没有声明的策略都得到「无法校验」，L3/L4 永久不再执行 —— 这是以「符合口径」的名义把验证阶段关掉。本条把 run 级口径接上，并让「不可校验」明确**不算通过**。
- **② 落点**：`pkg/ai/agents/validate.go`（`ValidateGeneWithDeclaration`，`ValidateGene` 委托 nil 保持兼容）；`pkg/ai/pipeline/discovery.go`（`DiscoveryConfig.LockedParams` 作为 run 级显式口径、`DiscoveryResult.LockedParams`/`Unverifiable`、`validateFactors` 闸门与 `lockGateMessage`）；`pkg/ai/pipeline/discovery_locked_params_test.go`。
- **③ 判据**：`go test ./pkg/ai/pipeline -run 'TestDiscovery(ValidateFactors|Run_RecordsLockedParams)' -v`（6 个用例全绿）：有 run 级声明 ⇒ L3/L4 每次回测请求都带 `locked_params` 且三键逐项相等；无声明 ⇒ 请求计数 0、`validated=0`、`unverifiable=1`，错误点名三键与 `DiscoveryConfig.LockedParams`；没有回测客户端 ⇒ 同样不算通过（旧行为下 L3 跳过回测却 `Passed=true`）；drift ⇒ 不算通过、不重试；产物记录本次口径且不与配置共享底层 map。
- **④ 裁决与约束**：声明只来自 run 级配置，用户没配就是没配，代码不补默认值；`level ≥ L3` 的校验必须 `LockStatus==locked` 才算通过，`unverifiable`/`drift`/未执行回测一律 rejected 并把原因写进 `DiscoveryResult.Errors`；`DiscoveryResult.Unverifiable` 只统计「口径不可校验」，drift 单列而不并进。
- **⑤ 证据**：`reports/v2/E-V40-1/mutation.log`（pipeline 腿三条破坏：不可校验当通过 / 丢 run 级声明 / 产物不记口径 ⇒ 各红，还原复绿，前后 SHA256 逐字节一致）。

### `AGENT-V2-V40-EXPLORE-LOCKED-PARAMS` · 无人干预探索没有 `locked_params` 声明面 ✅ 2026-12-01（`c2f9ca7` + `847171a` + `44b4abc`）

- **① 判定（原文）**：core 自 `754cfd9` 起对 `POST /api/backtest` 强制 `locked_params`（缺块 ⇒ 400 `params_unlocked`，不执行、不落库）。本仓探索链路 `handler → loop → pipeline.runBacktest → HTTPBacktestRunner.RunBacktestWithParams` **没有任何锁声明面**：`pkg/ai/loop`、`pkg/ai/pipeline`、`config/ai-service.yaml` 里都搜不到锁相关字段，YAML 的 `backtest:` 段只有 `commission_rate` / `slippage_rate`，没有 `fill_timing`。于是本金修好之后，无人干预探索的第一次回测就换成 `params_unlocked` —— 链路仍然一步都跑不下去。
- **② 修复前证据**：`ai.experiments` 10（run `f32af4fa`）：`initial_capital 必填…得到 0`；11/12/13/14（run `94b605e1` / `b527e832` / `c70bec66` / `e089ff8a`，镜像按 `d7df2e3` 等构建）：全部 `failed`，错误换成 `params_unlocked`。出网体取证：`"initial_capital":1000000` 在、锁不在。同栈 core 探针：带锁不带本金 ⇒ 400 本金；带锁 + 1e6 ⇒ 200 到终态 `invalid`（三值 `next_open`/`0.001`/`0.0003` 被接受）⇒ core 无问题。
- **③ 裁决（候选 A）**：主任裁定 **A：YAML 即策略产物声明面**。`pkg/ai/yaml` 的 `backtest` 段补 `fill_timing`；生成器把它**显式写进 YAML**（与 AD-3 本金同形：是一份写在产物里、人能审阅的声明，不是出网前的兜底）。锁真正下发的是由它**派生**出来的那份（`LockDeclaration`），不是「YAML 里写了什么就发什么」。
- **④ A 的两条硬约束（逐条落点）**：
  1. **声明必须与策略产物绑定**：策略版本 = `H(strategy + strategy_params)`（真正提交给 core 的那两样）；锁指纹 = `H(策略版本 ⊕ fill_timing ⊕ slippage_rate ⊕ commission_rate)`，与策略版本同一条 hash 链。`pipeline.declareLock` 在**创建期**派生并绑定到 `(run, 策略版本)`：同一策略版本出现第二份锁 ⇒ `errors.Is(err, client.ErrLockedParamsDrift)`，出网前拒绝、零请求。只改锁值（版本不变）⇒ 指纹变 ⇒ 拒；改了策略内容（版本也变）⇒ 新策略，允许新口径。`LockDeclaration.Verify` 复算指纹，改值沿用旧指纹即 `ErrLockFingerprintMismatch`。
  2. **缺 `fill_timing` 不许补默认值**：`DeriveLock` 对缺键 / 空值 / 未知口径一律 `ErrLockDeclarationMissing` 并点名 `backtest.fill_timing`（费率缺键同理），**一个请求都不发**；`ParseConfig` 单独记录三个锁键是否真的出现（结构体零值分不清「没写」与「写了空」）；代码里拼的 `Config` 不算策略产物，直接拒。生成器写的是**声明**（进 YAML、进 `result.YAMLConfig`），不是消费侧默认值。
- **⑤ B / C 为什么不选（具体到哪一步会把「锁定」变成「碰巧一致」）**：
  - **B（run 级配置 / 探索请求提供锁，YAML 不承载口径）**：锁落在**策略产物之外**，指纹无处可挂 —— 只能对「本次进程的配置」取哈希。于是策略版本变了而锁不变（或反之）都没有任何可比的坐标：一旦部署配置恰好等于某个策略当初声明的口径，闸门就放行，看起来「锁定成立」，实际只是两份互不相识的值碰巧相等；有人改 YAML 的测量口径则完全不被观察（YAML 里根本没有该字段）。这正是「碰巧一致」。
  - **C（探索必须先有 Skill 才允许回测）**：探索主路根本不经过 `tools.Registry`（`loop → pipeline.Execute`），要让它有锁，只能在 pipeline 里再拼一份锁或用工具身份绕一圈。无论哪种，锁与「这次提交的策略产物」之间都没有 hash 关系：同一 Skill 声明的锁会被复用到参数已变的尝试上，锁定与产物的一致性只能靠人工相信 —— 又一次「碰巧一致」，且改造面最大。
  - **共同缺陷**：两者都无法回答「这枚锁属于哪个策略版本」；A 的指纹把这两件事写进同一条链，才使得「改了 YAML ⇒ 指纹变 ⇒ 创建期拒」成为可判定的事实。
- **⑥ 判据与证据**：`go test ./pkg/ai/yaml -run 'TestDeriveLock_|TestLockDeclaration_|TestGenerator_Writes' -v`、`go test ./pkg/ai/pipeline -run 'TestPipeline_(BacktestCarriesYAMLLock|MissingFillTimingBlocksBeforeRequest|LockDriftRejectedAtCreation|LockDriftAllowsNewStrategyVersion)' -v`、`go test ./cmd/ai -run 'TestHTTPBacktestRunner_(CarriesDeclaredLockedParams|NoLockWithoutDeclaration)' -v`；四条破坏验证（缺键补默认 / 指纹不覆盖锁值 / 去掉 drift 闸门 / 适配器丢 ctx 锁）见 `reports/v2/E-V40-1/mutation.log（候选 A 一节）`。真栈：镜像按 agent `c2f9ca7` 构建，explore run `7ec1764e` exp 15 `completed`（stopped=exhausted，admission passed），`params.locked_params` = `next_open`/`0.001`/`0.0003`、`lock_fingerprint` = `deea2461…`、`strategy_version` = `18d06bc1…`；对照 exp 14 仍是 `params_unlocked`，见 `reports/v2/E-V40-1/real-stack.log`。
- **⑦ 边界**：指纹不进 wire（core 的 `locked_params` 严格三键，多键会被 400 `locked_params_invalid`，见 core `cmd/analysis/backtest_locked_params_test.go` 未知键用例），只留在 agent 侧记录；锁绑定已**持久化**到 `ai.lock_bindings`（主键 `strategy_version`，只增不改；冲突与「读不到台账」都 fail-closed；为什么落本仓见 `docs/db-schema.md` §4.3），跨进程不再是缺口；探索请求新增 `lock_declaration`（写进策略产物后再派生，用于口径对照/漂移演练，不绕开指纹与台账）。真栈演练：run `597bc3c9` 的 exp 16 completed 并绑定 `18d06bc1→deea2461`；run `218d5019`/`783cec20` 的 exp 17/18 仅把 YAML 锁值改成 same_close 即在**创建期**被 drift 拒、台账指纹未变、core 的 `run.backtest_results` 计数 14→14（零执行），见 `reports/v2/E-V40-1/real-stack-lock-bindings.log`。core 文档漂移（`openapi.yaml` 的 `initial_capital` 仍写 `default: 1000000` 且不在 required）**已由 core 侧修正**，本仓未改该文件。

## 2026-12-15 收口

### `AGENT-V2-W5-SKILL-REPORT-SCHEMA` · 诊断产物 `SkillReport` schema（agent 腿）✅ 2026-12-15

> 设计点 `I-V40.P4` · 证据项 `E-V40-2`（agent 契约腿 / analytics 腿分记）· 上游台账原文见下 ①~⑥

- **① 目标（原文）**：结构化诊断产物（切片、敏感性、换手、回撤归因）字段稳定，不合 schema 拒绝发布。
- **② 实测现状（2026-12-01，原文）**：agent 侧只校验**技能自己声明的产物字段**（`SkillSpec.Output`：缺字段 / null / 类型不符 / 非对象即失败）；诊断产物的跨仓 schema 在 analytics `internal/analysis/report.go`，本仓不持有那份定义，也**不复制**。
- **③ 为什么不在 agent 做（原文）**：产物 schema 的 owner 是产出诊断的 analytics；agent 侧再写一份就是第二个真相源，改一处必然漂移。
- **④ 交接给谁（原文）**：analytics 定义并版本化 `SkillReport`；之后本仓把技能的 `Output` 声明对齐那份 schema（只引用字段名与类型，不复制取值域）。
- **⑤ 验收（原文，E-V40-2 analytics 腿）**：`go test ./internal/analysis -run TestSkillReportSchema -v`（analytics 仓，不在本仓声称）。
- **⑥ 重开条件（原文）**：analytics 发布 `SkillReport` schema → 本仓对齐技能声明并补联调。**E-V40-2 的契约腿已在 agent 收口**，analytics 腿未覆盖。
- **⑦ 重开判定（2026-12-15）**：重开条件成立 —— analytics 的 `SkillReport` v1（`schema_id=analysis.skill_report`、`schema_version=v1`，逐条 fail-closed 的 `Validate`，实现 `internal/analysis/skill_report.go`、口径该仓 `docs/api-schema.md` §8）于 2026-12-04 发布，PR #3 已合入该仓 main；该仓台账 `SKILL-REPORT-SCHEMA` 2026-12-15 复核全绿并写明「上游 `tellurion-agent:docs/TASKS.md` 条目仍 ⏸，待其对齐 `Output` 声明后自行重开」。本仓据此把条目自 ⏸ 解挂并同日施工收口。
- **⑧ 落点（只做本仓该做的两件事）**：
  1. **声明对齐**：`pkg/ai/skill/spec.go` 新增 `SkillSpec.DiagnosticReport`；`pkg/ai/skill/report.go` 的 `ReportOutput()` 返回与 analytics 必填信封对齐的产物声明（只引用字段名与类型：`schema_id` / `schema_version` / `skill_name` / `skill_version` / `run_id` / `terminal_state` / `coordinates`）。`DiagnosticReport=true` 时 `Validate` 要求 `Output.Fields` 与之逐项一致：少声明、多声明、类型不符都在声明期拒绝（`ErrInvalidSpec` + 三要素），**条件必填**的 `output` / `output_hash` / `error` 不写进本仓的「声明了就必须产出」模型。
  2. **消费对齐**：`pkg/ai/skill/host.go` 在产物过 schema 后调 `validateReportIdentity`，核对本仓自己拥有的身份坐标 —— `skill_name` / `skill_version` / `run_id` / `coordinates.tool` / `coordinates.params_hash`（= `BuildRepro` 的 `ParamsHash`）必须与本次 `SkillSpec` / `SkillRun` 一致，`coordinates.data_version` 只在本次调用**登记了**数据版本时比对（空 = 未登记，不补值、不判漂移）；不一致按 `output_invalid` 拒绝并留证（工具已执行这一事实照记）。
- **⑨ 判据与证据**：`go test ./pkg/ai/skill -run 'TestReportOutputMatchesPublishedSchema|TestSkillReportDeclarationAlignment|TestSkillRunHost_DiagnosticReport' -count=1 -v`（3 个用例 / 17 个子用例全绿，含「必填信封字段清单逐项锚定」与 6 条身份漂移各一子用例）；两条破坏验证（M1 摘掉宿主的身份核对 ⇒ 6 条漂移子用例红、`EXIT=1`；M2 让 `validateReportDeclaration` 恒返回 nil ⇒ 三条声明对齐子用例红、`EXIT=1`；两者逐字节还原后 `SHA256` 与改动前一致、`EXIT=0`）见 `reports/v2/E-V40-2/mutation.log` 的「2026-12-15 诊断产物对齐」节。全量 `gofmt -l .`（空）/ `go build ./...` / `go vet ./...` / `go test ./... -count=1` 绿；真库腿本轮未涉及（`TEST_DATABASE_DSN` 未设，库侧用例按设计 SKIP）。
- **⑩ 边界（不声称的部分）**：取值域与条件必填（`schema_id` / `schema_version` 合法值、`terminal_state` 词表、`output` 与 `output_hash` 的口径与一致性、`failed` 时 `error` 必填）仍归 analytics 的 `Validate`，本仓不复制、不自造诊断字段；未改 `tellurion-contracts`，未新增任何 agent 自有的诊断字段；`E-V40-2` 的 analytics 腿（`TestSkillReportSchema`）与本仓契约腿**分腿登记**，本仓不声称 analytics 腿通过；生产链路尚无诊断报告产出方（本包仍是库），因此没有端到端联调腿。

---

## 2026-12-16 台账瘦身归档

> 来源：2026-12-16 台账瘦身（docs-governance）。本批只改台账，零业务代码、零 DDL；
> 以下 9 条 ✅ 与两个已收口分节自 `docs/TASKS.md` 逐字搬运，未改写、未重算证据；标题上方补 `<a id="<ID>">` 锚。

<a id="AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION"></a>

### AGENT-V2-W5-MCP-SANDBOX-NETWORK-DECLARATION · 沙箱 `network=unsupported` 能力声明与运行时一致 [P2] ✅ 2026-12-15（agent 腿 ✅；core 腿 N/A：对象已退役，core PR #20）

> v2.0 门禁 V-39 · 设计点 `I-V39.P4`（`tellurion-docs:docs/design/v2-0-implementation-design.md` §V-39）· 证据项 `E-V39-3` · 归属：`tellurion-kit`（主）+ `tellurion`（core `pkg/sandbox` 的读写/进程限制；该对象已于 core PR #20 退役 ⇒ core 腿 N/A）

- **① 目标**：让沙箱 runner 的**能力声明**与运行时一致——实测没有网络出网隔离，就必须声明 `network=unsupported` 并按不可信出网处理；不声明等于对外承诺了不存在的能力。
- **② 实测现状（2026-12-15，kit v0.9.0）**：kit 自 **v0.8.0（2026-12-06 发版）** 起有机器可读声明 `sandbox/runner.SandboxCapabilities() (Declaration)`：`network` / `filesystem_chroot` / `syscall_filter` 在**所有平台**都是 `unsupported`，per-`Limits` 条目由 `limitSupport()` 渲染、运行期拒绝由同一张表派生（声明与行为同源）。本仓 pin 已是 `v0.9.0`。（2026-12-01 在 kit v0.5.0 上的旧现状「既无隔离也无声明」已失效。）
- **③ 为什么主体不在 agent 做**：agent 只是 runner 的消费方（`cmd/ai/builders.go` 引 `tellurion-kit/sandbox/*`）；在本仓代写能力声明等于替 kit 承诺能力。本仓只做消费侧两件事：**读**声明 + 据此装配断言，不复制能力表。
- **④ 交接与落地**：kit 腿已随 v0.8.0 完成（声明 + `TestCapabilityDeclared` + `TestCapabilityDeclarationMatchesRuntime`）；agent 腿见 ⑦。core 的 `pkg/sandbox/runner` + `pkg/sandbox/staticcheck` 已于 core PR #20 退役（commit `0c9c954` / merge `2d21136`），core 腿按 **N/A（对象已退役）** 记，不适用「通过 / 未核」（见 ⑧）。
- **⑤ 验收（E-V39-3）**：`go test ./sandbox/runner -run TestCapabilityDeclared -v` 在 kit 仓命中真实用例（不是零匹配绿）；声明值可被调用方读到且与实测能力一致。core 腿 N/A（对象已退役，PR #20），不声称 core 能力已验证。
- **⑥ 重开条件（已成立）**：kit 发布带 `network=unsupported` 声明的版本 ⇒ 本仓升 kit、补装配侧断言。kit v0.8.0 发布 + 本仓 pin `v0.9.0` 两条都满足。
- **⑦ 解挂与 agent 腿施工（2026-12-15）**：
  - **只读声明**：新增 `cmd/ai/sandbox_capability.go`——`sandboxEgressSupport` 从 `runner.SandboxCapabilities()` 取 `network` 一项，只认 kit 定义的四态（`unsupported`/`supported`/`partial`/`conditional`）；缺项、空值、未知状态一律返回 `errSandboxEgressUndeclared`。**不自造第二份能力表**。
  - **声明读不懂 ⇒ fail-closed**：`SandboxRunnerAdapter.Run` 在 `declarationErr != nil` 时拒跑并点名原因，一次子进程都不起（没有声明就不猜 runner 能拦住什么）。
  - **出网不可信 ⇒ 启动 WARN**：`network != supported`（今天恒为 `unsupported`）时 WARN 明说「sandbox egress is NOT isolated」+ 平台 + 状态，并写明收敛在部署侧（远端构建容器的 internal 无出网网络），不是这个 runner。
  - **装配处标注的范围**：`BuildCopilot` 只在 `copilot.build_sandbox_url` 为空（真正用进程内 runner）时构造本地适配器，避免远端容器模式下报一条与事实不符的「出网不可信」。
  - **判据**：`go test ./cmd/ai -run 'TestSandboxCapabilitiesDeclareNetworkUnsupported|TestSandboxEgressSupport|TestEgressUntrusted|TestSandboxRunnerAdapter_' -count=1 -v`（真声明逐项、四态与三种「读不懂」、fail-closed 零执行、WARN 文案、读得懂时照常执行）。
  - **破坏验证（三条，改坏复红 → 逐字节还原复绿）**：M1 `sandboxEgressSupport` 把缺 `network` 项当 `supported` ⇒ 形状用例与真声明用例红；M2 `Run` 去掉 `declarationErr` 闸门 ⇒ 「声明读不懂」用例红（子进程真的被尝试）；M3 `egressUntrusted` 恒返回 false ⇒ WARN 用例红。记录见 `reports/v2/E-V39-3/mutation.log`。
  - **提交**：PR [#7](https://github.com/rx-dev-s/tellurion-agent/pull/7)（merge `621aaa0`）：`feat(sandbox)` 断言与用例 / `docs(sandbox)` 台账与链路 / `docs(evidence)` E-V39-3 登记。CI 两项必过检查（Build·vet·test；Cross-repo guards）均 pass。
  - **kit 腿复核（pin 版本，非零匹配）**：`go test ./sandbox/runner -run 'TestCapabilityDeclared|TestCapabilityDeclarationMatchesRuntime' -count=1 -v` 在 `tellurion-kit@v0.9.0` 的只读副本上实跑，两条 PASS。
  - **如实边界（2026-12-15 复核订正）**：core 的 `pkg/sandbox/runner` + `pkg/sandbox/staticcheck` 已在 core PR #20 退役（见 ⑧），core 腿记 **N/A（对象已退役）**，既不记「未核」也不记「通过」，不声称 core 能力已验证；`E-V39-3` 只由 kit 声明腿（唯一真相）+ 本仓消费腿成立。本仓未改 kit/core、未复制声明、未新增能力。远端构建容器的「无出网」仍由 compose 网络策略保证，不在本单判据内。
- **⑧ core 腿订正为 N/A（2026-12-15，只改台账、不改代码）**：
  - **事实**：core 在 PR #20（commit `0c9c954` / merge `2d21136`，任务 `CORE-DEAD-CODE-CLEANUP-2026-12` 第 2 件）退役 `pkg/sandbox/runner` + `pkg/sandbox/staticcheck`；退役理由含「module path 单段 ⇒ agent 仓物理上无法依赖 core」，即 core 侧不存在可核的 runner 能力面。
  - **消费者复核**：core 侧 `grep -rn "sandbox/runner\|sandbox/staticcheck"` 只剩 `pkg/mining/sandbox.go` 的说明注释、`internal/repoguard/package_wiring_test.go` 的 `retiredPackages` 防复活登记、`docs/SPEC.md` 与 `docs/design/qt-decoupling/target-module-topology.md` 的退役标注，无任何 Go 导入，也没有其他消费者。
  - **处置**：本条整体按「agent 腿 ✅（2026-12-15）+ core 腿 N/A（对象已退役）」处理；能力声明的唯一真相仍是 kit 的 `runner.SandboxCapabilities()`，本仓不新增 core 能力声明，也不把退役对象记成「通过」。
- **agent 侧补充（2026-12-01）**：MCP 工具自身的**出网声明**（声明形状 / 校验点 / 留痕表三处设计未写死）已按 [`ADR-0004`](adr/0004-mcp-tool-egress-declaration.md) 在 agent 落地，证据见 `reports/v2/E-V39-2/network-declaration.md`。那与本条（kit/core 沙箱 runner 的能力声明）是两条腿，本条不声称它。

<a id="AGENT-V2-W5-SKILL-HOST-ORCH"></a>

### AGENT-V2-W5-SKILL-HOST-ORCH · 技能执行宿主（队列 / 重试 / 告警）[P2] ✅ 2026-12-15（技能执行面定格：orch 队列 + core `POST /api/backtest`；agent `Host` 降为进程内库、不承诺服务面）

> 设计点 `I-V40.P3` · 证据项 `E-V40-3`（宿主腿）· 归属：`tellurion-orchestration`（`internal/queue` + `internal/coreskill`）

- **① 目标**：把技能调用放进队列宿主执行，失败重试并告警。
- **② 实测现状（2026-12-01）**：agent 侧已有同步宿主执行入口 `pkg/ai/skill.Host.Invoke`（过 `tools.Registry` 闸门、落 `ai.skill_runs` 审计），但**没有队列、重试与告警**；本仓没有队列设施，也不该自造一套调度中心。
- **③ 为什么不在 agent 做**：orch 已有 `internal/queue/worker.go` 与证据账本；在 agent 里再加一层队列就是两个调度中心，重试语义会打架。
- **④ 交接给谁**：orch 在 worker 里调用 agent 的技能执行面（协议待定，可能走 HTTP 或内部 API），重试/告警落在 orch。
- **⑤ 验收（E-V40-3 宿主腿）**：`go test ./internal/queue -run TestSkillExecution -v` 命中真实用例。
- **⑥ 重开条件**：orch 暴露技能作业的入队接口**且** agent 的技能执行面被接上（需先定协议，另立 ADR/单）。**E-V40-3 的复现性腿已在 agent 收口**（见归档），宿主腿未覆盖，登记时按两腿拆分，不合并声称。
- **⑦ 台账订正（2026-12-15，只订正事实）**：`I-V40.P3` 的 orch 腿**已收口** —— `ORCH-V2-P2D-SKILL-EXEC` ✅ 2026-12-04（该仓 `docs/TASKS.md`；技能车道全套判据真跑 + 两条破坏验证，原文在该仓 `docs/archive/tasks-archive-2026-12.md`）。但该宿主**不经 agent**：执行端是 core 的 `POST /api/backtest`（该仓 `docs/adr/0005-skill-host-execution.md`，其中明确否决「orch 直接调 agent 的 `Host.Invoke`」——跨进程要 wire，而 wire 不存在）。当时的结论是维持 ⏸（缺「agent 的技能执行面由谁、以什么协议调用」的裁决）——该禁令针对「仅因 orch 收口就标完成」，已由 ⑧ 的裁决取代。
- **⑧ 收口（2026-12-15，按已确认口径只改台账与注释，未改行为、未碰 contracts / 编排）**：
  - **定格**：技能执行面 = orch 队列宿主（`run.skill_jobs` 独立车道，重试 / 告警在其 `internal/queue`）+ 执行端 core 的 `POST /api/backtest`；本仓 `pkg/ai/skill.Host` 降为**进程内库**，不承诺跨仓服务面，也不作为 orch 的调用目标。
  - **证据三条**：(a) orch `docs/adr/0005-skill-host-execution.md` —— 决策 2「执行只经 core 的既有 API」、替代关系一条「orch 直接调 agent 的 `Host.Invoke`」明确否决（跨进程只能靠 wire，而 wire 不存在）；(b) orch `docs/TASKS.md` 的 `ORCH-V2-P2D-SKILL-EXEC`（`I-V40.P3`）✅ 2026-12-04；(c) 本仓 `Host.Invoke` **零生产调用** —— `grep -rn "NewHost\|Host\.Invoke\|skill\.Host" --include=*.go | grep -v _test.go` 只命中 `pkg/ai/skill/host.go` 自身的定义与注释，`cmd/ai` 无装配点。
  - **因此本条完成的是「口径」不是「功能」**：agent 侧没有要补的调用面，也不新建 wire；⑥ 的「另立 ADR/单」不成立（裁决权威已在 orch ADR-0005，本仓只消费，不复制裁决）。
  - **代码侧只加注释**：`pkg/ai/skill/host.go` 包注释补「本包是进程内契约：`Host.Invoke` 只供本进程装配调用，无跨仓 wire / 无生产服务面」。`SkillSpec` / `Host.Invoke` 的执行顺序与拒绝语义一字未动。
  - **判据**：`gofmt -l .` 空、`go build ./...` / `go vet ./...` / `go test ./pkg/ai/skill -count=1`（另跑 `go test ./... -count=1 -p 1`）绿；提交见 `git log --grep AGENT-V2-W5-SKILL-HOST-ORCH`。
  - **不声称 / 未做**：`E-V40-3` 宿主腿归 orch，本仓不声称；未新增 agent 侧 ADR；未改 contracts、未碰编排仓；无真栈 / 库侧腿（本次无行为改动，不适用）。

<a id="AGENT-V3-M0-PROTOCOL-CONSUME"></a>

### AGENT-V3-M0-PROTOCOL-CONSUME · 探索请求接协议化研究（`protocol_ref` / `research_context` / legacy） [P1] ✅ 2026-12-07（contracts `research` v0.25.1 已发版，本仓改引真类型）

> 设计真相源：`tellurion-docs:docs/design/v3-0-m0-implementation-design.md`（`f435309`）；本仓不复制四对象定义，只做消费侧坐标与校验。

- **① 目标**：`POST /api/explore/runs` 增加可选 `protocol_ref`。给出时按冻结协议重放（日期 / 票池 / 搜索窗口 / trial 预算全部取自协议），每次 experiment 的 `params.research_context` 带协议坐标；不给出时保持既有行为但轮次标 `legacy_unfrozen`。协议 hash 不符、请求覆盖冻结字段、无凭证一律拒绝；replay 登记与坐标写回失败不吞错。
- **② 落点**：`pkg/ai/research`（**适配层，不含任何 wire 类型**：把契约对象投影成 `Plan`、`CheckOverrides`、`ValidateProtocolRef`、`legacy_unfrozen` 读面词）；`pkg/ai/client/research_client.go`（协议/宇宙读面走契约**严格解码** `ParseResearchProtocol`/`ParseUniverseSpec`，replay 受理；沿用鉴权链、**无 loopback 匿名例外**）；`pkg/ai/loop`（`Config.ResearchTrial` 每次尝试先登记坐标，失败则该次尝试失败）；`pkg/ai/pipeline`（`ExperimentContext.ResearchContext` 写入 `params.research_context`，写回失败判失败 + `params.degraded.research_context=failed`）；`cmd/ai`（`StartExploreRequest.ProtocolRef`、启动前读回与对账、legacy 轮次标 `legacy_unfrozen`、`research_service.url/token` 装配）。
- **③ 判据**：`go test ./pkg/ai/research ./pkg/ai/client -run 'TestBuildPlan|TestCheckOverrides|TestPlanContext|TestValidateProtocolRef|TestLegacyUnfrozen|TestResearchClient' -count=1 -v`；`go test ./cmd/ai -run 'TestExploreProtocol|TestExploreLegacy|TestTrialWriteback|TestExploreRejects' -count=1 -v`；`go test ./pkg/ai/pipeline -run TestExecute_Research -count=1 -v`。覆盖：hash 不一致拒（409 点名 content_hash；含「改 canonical 但不换 hash」与未知字段）、覆盖冻结字段拒（400 点名字段，零 replay）、超预算拒（409 trial_budget_exhausted）、无凭证 401 且零请求、未装配 503、legacy 轮次 `registration_mode=legacy_unfrozen` 且 **不写 `research_context`**（契约只有 retrospective 一态）、`research_context` 精确键集合、写回/插入失败可见。
- **④ 裁决与边界**：形状全部来自契约（v0.25.1 发布）：`wfa_plan` 四正整数必填、`purge_embargo` 合计 ≥1、`trial_budget.counting_rule=attempts`、`base_run_spec` 成本/种子/`fill_timing` 必填、`parameter_space` 仅标量、引用三向对账，均为契约 `Validate()` 的判定，本仓**不重算 canonical/hash**。**不做**：不改 contracts 仓、不复制镜像 DTO（本仓无 replace / 伪版本 / 第二份 wire 类型）、不新增 `hypothesis_source`、不改 `pkg/aistore`、不新建第二证据账。
- **⑤ 证据**：`reports/v2/M0-01/mutation.log`（本单两条破坏验证：跳过 ref 比对 ⇒ 红；legacy 伪装冻结坐标 ⇒ 红；C2 四条 M1~M4：读面漂移检查、预算耗尽哨兵、403 映射、未装配哨兵；每条均记录改动前 / 改坏态 / 还原后 SHA256，改动前与还原后逐字节一致）。全量 `go build ./...` / `go vet ./...` / `go test ./... -count=1 -p 1` 全 0。
- **⑥ C2 联调已收口（2026-12-07，真实 orchestration 服务，非 stub）**：8 场景逐条真栈实测并留请求/响应证据——① hash 一致受理且 `params.research_context` 落库；② hash 不一致 409 且零 trial 零 run；③ 覆盖冻结字段（日期/票池/lookback）400 且 trials 计数不变；④ 预算耗尽 409 `trial_budget_exhausted`（agent 侧与 owner 直连各验一条，另验 owner replay 多传字段 400 `invalid_params`）；⑤ 无凭证 401 / 未装配 503，**另起带真 `JWT_SECRET` 的变体栈**验 401 / 403（`insufficient role`）/ service 200，验完还原并复验；⑥ 无 `protocol_ref` 标 `legacy_unfrozen` 且不写 `research_context`；⑦ 登记先于执行（`run.research_trials.created_at` < `ai.experiments.created_at`）；⑧ 写回失败判失败 + `degraded.research_context=failed`（含注入 PG 触发器的真库腿，删除后复绿）。完整证据、破坏验证与没跑项见 `reports/v2/M0-01/mutation.log` 的 C2 节。
- **⑦ C2 发现但未修的缺陷 / 限制（交接 C3）**：(a) orchestration `internal/plan/walkforward.go` `SplitWindows` 与 core `pkg/backtest/walkforward/walkforward.go` `buildWindowsWithGap` 在 **purge>0** 时窗口切分不一致（前者把 purge+embargo 当训练窗后的空隙，后者缩短训练窗只插 embargo）⇒ replay 500 `core-issued window lock does not cover the locally split windows`；purge=0 时两边一致，本轮用 purge 0 / embargo 2 的协议完成场景 ①。属 orchestration/core 两仓，**本仓不代改**。(b) `run.research_trials.agent_run_id` / `run_id` 至今为空——owner replay 请求体只收 `idempotency_key` / `trial_id`，关联只能靠 `idempotency_key = <agent_run_id>#<seq>`。(c) 第 3 阶段之前失败的尝试已登记 trial，但不写 `params.research_context`（无坐标可写），预算照扣。(d) agent → core 回测腿被 `WithInsecureLoopback` 拦下（本栈未给 analysis-service 配 service token），本轮只验到「登记 → 写回坐标」。(e) `base_run_spec` 成本/种子在 agent 请求里仍无对应字段（无可拒绝项）。(f) 种子 `market.stocks` 与 ev44 夹具 43/50 不一致导致 `universe_unavailable`，已拍板留 C3 重生成 universe，本轮未改数据、未放宽判据。
- **⑧ 本轮没跑**：`-race`（本机 Windows 无 gcc）、覆盖率门、CI、跨仓 contracts conformance。

<a id="AGENT-V3-M0-RESEARCH-CONTEXT-CONSUME"></a>

### AGENT-V3-M0-RESEARCH-CONTEXT-CONSUME · agent 侧 `ResearchContext` 消费 + agent→core 回测腿真跑通 [P1] ✅ 2026-12-07

> 来源：orchestration `docs/TASKS.md` 的 M0 剩余 ③「agent 侧 `ResearchContext` 消费（他仓）」；设计口径 `tellurion-docs:docs/design/v3-0-m0-implementation-design.md` §2.5 / §7.4（冻结值是重放唯一来源；legacy 保持行为但不可晋级）。

- **① 目标**：(a) 让 agent→core 回测腿在真栈**真鉴权**下真跑通（C2 只验到「登记 → 写回坐标」）；(b) 补研究坐标的**读回消费**路径 —— 落库的行按三态可读，legacy / 漂移 / 冻结三者可分。
- **② 回测腿的三个真实阻塞与处置（全部实测）**：
  1. **凭证**：agent 的 `WithInsecureLoopback` 拒绝「非 loopback 且无凭证」。`.env` 里**没有** agent↔core 服务令牌（只有 `AI_API_KEY` / `AI_API_URL` / `AI_MODEL` / `TUSHARE_TOKEN` / `DATABASE_PASSWORD`），基线栈 `JWT_SECRET` 运行期为空（第 3 态 open-access）。处置：给 core 打开**真鉴权**，用 core 仓自带签发入口 `tools/issue_service_token.go` 给它的三个调用方（ai-service / orchestration / analytics）各签一枚 `capabilities=run:read,run:execute` 的服务令牌；**未伪造、未绕过**（无凭证直连 core 实测 401，带令牌通过）。
  2. **`initial_capital`**：core 自 AD-3 起必填（未填与 0 都 400），agent 的 `BacktestRequest` 没有这个字段 ⇒ 协议轮次与 legacy 轮次的回测**全部**失败。处置：两个请求体补字段；协议轮次取冻结的 `base_run_spec.initial_capital`（ctx 传递），legacy 轮次用部署默认 1e6（与本仓 YAML 默认、core 旧默认同值）。
  3. **`locked_params`**：core 自 V-40.P2 起缺锁即 400 `params_unlocked`（`fill_timing` / `slippage_rate` / `commission_rate` 三键全必填）。处置：协议轮次**原样声明冻结值**；技能显式声明的锁优先；都没有就保持 nil（可见的 400，不代填自述的锁）。
- **③ 消费读面（新增端点）**：`GET /api/explore/runs/{runID}/research-contexts` —— 读 `ai.experiments` 的 `params->'research_context'`（原样 JSONB + 「键在不在」分开取），交 `pkg/ai/research.Consume` 判三态：`present`（契约 `ParseResearchContext` 严格解码 + `Validate` 通过，`promotable=true`）/ `legacy_unfrozen`（键不存在，不可晋级）/ `invalid`（键存在但读不懂 ⇒ 账本漂移，原文进 `reason`，**不降级成 legacy**）。未装配或读库失败 ⇒ 503 `research_context_unavailable`，不给空数组冒充「没有坐标」。
- **④ 落点**：`pkg/aistore/research_context.go`（`ListResearchContexts`）、`pkg/ai/research/consume.go`（`Consume` / 三态 / `Promotable`）、`cmd/ai/handlers_explore_research_contexts.go`（端点 + 装配）、`pkg/ai/client/backtest_client.go`（两个请求体的 `initial_capital` + `WithInitialCapitalInContext` / `WithLockedParamsInContext`）、`cmd/ai/http_runner.go`（`RunnerOption` 部署默认 + ctx 优先）、`cmd/ai/handlers_explore.go`（协议轮次把冻结本金与冻结锁放进 ctx）。
- **⑤ 判据**：`go test ./pkg/ai/research -run TestConsume -count=1`；`go test ./cmd/ai -run 'TestResearchContexts|TestHTTPBacktestRunner_' -count=1`；`go test ./pkg/ai/client -count=1`（含 `TestRunBacktest_RequestMatchesCoreContract` 键集合与 `TestWire_WalkForwardRequestSnakeCaseAndTriState`）。
- **⑥ 破坏验证（N1~N5，改坏 → 真红 → 逐字节还原 → 复绿，SHA256 三态见 `reports/v2/M0-01/mutation.log` 的「M0 补做」节）**：N1 缺键判 present；N2 invalid 降级成 legacy；N3 读库失败降级成 200 空数组；N4 忽略 ctx 里的冻结锁；N5 忽略 ctx 里的冻结本金。
- **⑦ 真栈证据（隔离栈 `tellurion-c3`，core 全闸 + 真实服务令牌）**：协议 `c3-real-replay-e2e-20261207120943/v1`（hash `fd0b2f30…`）→ run `d29c2974-2d81-4c85-a140-384ab61a890e`：**attempt `ok=true`**、`experiment_id=12`、`sharpe=-1.2106914844691665`、`research_context.trial_id=055bcbeba67fc01f2acb96da105928f5`；core 侧 `backtest_id=475c1d46-…` 实跑；DB `ai.experiments` id=12 `has_rc=t` / `registration_mode=retrospective_replay`。读面实测三态：present（exp 12，`promotable=true`）/ legacy_unfrozen（C2 的 run `4c84c67c-…`，exp 4，`promotable=false`）/ 未知 run `count=0`。
- **⑧ 如实边界（本轮未修 / 未跑）**：(a) **legacy 轮次的回测仍跑不通** —— core 要求 `locked_params`，legacy 没有冻结口径可声明；本轮不代填。需裁决 legacy 轮次的锁值来源（部署配置声明 / 技能声明 / 显式拒绝）。(b) agent 实际跑的是 `expression_template`，**不等于**协议冻结的 `base_run_spec.strategy=momentum` —— 冻结的策略标识在 agent 侧未被消费（`CheckOverrides` 只覆盖日期/票池/lookback/预算）。(c) 协议冻结的 `commission_rate` / `slippage_rate` 现由 agent 声明进 `locked_params`，但 core 的 `POST /api/backtest` 契约**没有**成本字段，实际生效值仍来自 core 部署配置；`seed` 无处可发。(d) core 开全闸后，orchestration 的 OOS 证据腿读 `GET /api/backtest/{id}/report` 被能力闸拒（`no_capability_for_route`：该路由不在 core 分析面能力表内）——属 core 路由能力表缺口，本仓不代改。(e) `-race` 与覆盖率实测数字见 `reports/v2/M0-01/mutation.log` 同节。

<a id="AGENT-REVIEW-PENDING-INTERNAL-SERVICE-AUTH"></a>

### AGENT-REVIEW-PENDING-INTERNAL-SERVICE-AUTH · 「待审阅」上游读面收敛为内部服务身份 [P1] ✅ 2026-12-13

> 来源：core 侧任务块 1 F8（`GET /api/review/pending` 的 `ai_explore` 源 401 `missing Authorization header`）。跨仓口径：服务间调用一律走既有 `role=service` service token（裁-17 / `AGENT-CORE-BACKTEST-SERVICE-TOKEN` 同源），不新造内部 secret 头。

- **① 目标**：把 `GET /api/explore/review/pending` 的入站身份固定为**服务身份**（`role=service`），让 core 的转发侧只可能有一种合法口径；读面本身不放宽，写面 / 工具执行的三态语义不变。
- **② 现状（实测）**：该路由在 `registerExploreRoutes` 里与其余 explore 路由同组注册，只受全局 `svc.Middleware()` 约束 ⇒ 全闸下**任何**有效 token（含用户 token）都能取数，而 core 的聚合调用方实际不带任何 token（`cmd/analysis/handlers_review_pending.go` 的 `http.NewRequestWithContext(..., nil)`），于是 401。
- **③ 落点**：`cmd/ai/handlers_explore.go`（`ExploreHandler.pendingGuard` + 路由级中间件）、`cmd/ai/main.go`（`internalServiceOnly(authSvc)` 装配根单点裁决）、`cmd/ai/handlers_explore_review_pending_auth_test.go`（三条身份用例 + 未启用鉴权 no-op）。
- **④ 判据**：`go test ./cmd/ai -run TestExploreReviewPending -count=1 -v` —— 无 token `401`、用户 token `403`、服务 token `200` 且 `pending` 为数字；无 secret 时身份门 no-op（读面 200，与三态表一致）。
- **⑤ 边界**：**不改 core**（带 token 是 core 任务块 1 F8 的活）；不新增公开读面、不把该路径塞进 `aiPublicPaths`、不做按来源 IP 的豁免；`internalServiceOnly` 用 `svc.RequireRole` 而非包级 `RequireRole`（后者在未启用鉴权时会 401 整条读面）。
- **⑥ 文档**：`docs/api-schema.md` §1.0 新增「内部服务读面（入站身份口径）」与 §1.1 该端点条目；两侧请求 / 响应证据见本轮联调记录（agent 直连：无 token 401、服务 token 200）。

<a id="AGENT-DEFECT-WIRE-JSON-TAG"></a>

### AGENT-DEFECT-WIRE-JSON-TAG · 参与 wire 的结构体无 json tag ⇒ 字段静默消失、对端按默认值跑 [P1] ✅ 2026-12-04（消费侧收口；contracts 守卫 v0.15.0 起随 pin）

> 需求单 `CONTRACTS-REQ-01`（`docs/requests/CONTRACTS-REQ-01-wire-json-tags.md`）· 发现于 contracts 升 v0.14.0 时

- **① 缺陷事实（发现于 2026-12-01，升 `tellurion-contracts v0.11.0 → v0.14.0`）**：`domain.WalkForwardParams` 在 v0.12.0 及以前**没有 json tag**，agent 直接序列化契约类型，wire 键因此是 Go 字段名（`TrainDays` / `TestDays` / `StepDays`）；core 的解码 DTO 只认 snake_case（`train_days` 等），未知键被静默忽略，四个窗口参数全部落零 → core 回落默认 250/60/60。**没有任何报错、没有日志、没有非零退出**，只有「参数没生效」这一结果。
- **② 影响**：`walk_forward_validate` 工具的自定义窗口参数**从未生效**（升级前每次实际都按 250/60/60 跑）；`pkg/ai/client/walkforward_client_test.go` 与 `cmd/ai/http_runner_test.go` 当时还把 `TrainDays` 当正确形状钉住，等于把坏行为固化成断言。contracts v0.13.0 补 tag 后，agent 于本仓 `2bdfd81` 升级 pin、改钉 `train_days`，行为才真正修复。
- **③ 判定口径**：这类失效的判据不是「有没有报错」（不会有），而是三问——(a) wire 键是否由显式 tag 决定，而不是由字段名拼写决定；(b) 对端按同一份类型还是自建 DTO 解码（自建 DTO 时字段名必须逐字对账）；(c) 有没有守卫能在**构造期**挡住「无 tag 结构体被序列化」。三问里只要 (c) 缺位，同类缺陷在别的结构体上仍会复发。
- **④ 交接给谁**：`tellurion-contracts` 按 `CONTRACTS-REQ-01` 落地「wire 结构体必须带显式 json tag + 序列化守卫」；本仓不代改该仓，也不在 agent 侧复制一层镜像 DTO（那只是把漂移藏起来）。
- **⑤ 验收**：contracts 侧守卫测试命中真实用例（不是零匹配绿），且破坏验证「新增一个无 tag 的 wire 字段 ⇒ 红」成立；本仓随后升 pin 并在消费侧复用该守卫口径。
- **⑥ 重开条件**：contracts 发布带守卫的版本（或给出明确的「哪些结构体不进 wire」白名单规范）→ 本仓升 pin、在 `pkg/ai/client` 的序列化点补一条同口径断言。
- **⑦ 消费侧收口（2026-12-04）**：重开条件已满足——contracts 守卫于 **v0.15.0** 发布（`conformance/wire_tags_test.go` 的 `TestWireStructsHaveJSONTags`），本仓 pin = `v0.17.0`（`go.mod:11`），模块缓存内该守卫文件实测存在。本仓在消费点补 `pkg/ai/client/wire_contract_test.go`：① 请求体每一层键集合**精确**（`walk_forward_params` 四键、`purge_embargo` 两键、顶层键），结构与期望清单的差异逐项点名；② 结构层出现首字母大写的 Go 字段名键（`TrainDays` / `WalkForwardParams` / `PurgeDays` …）即红；③ 窗口四字段按 v0.17.0 三态逐项断言（未提供 ⇒ `null` 且键仍在、显式 0 ⇒ `0`、正常值 ⇒ 数字），值比对用 `present` 判定，缺键直接报错；④ 反射腿复查 `domain.WalkForwardParams` 的 json tag 显式、键名与登记表一致、无 `omitempty`，并要求导出字段数与登记表一致（新增字段必须同步守卫）。另有 `TestWire_GuardCatchesGoFieldNames` 用缺陷当时的形状（`TrainDays` + 缺 `min_train_days`）自检断言非空转。判据 `go test ./pkg/ai/client -run 'TestRunWalkForward|TestWire' -count=1 -v`；破坏验证两条（`purge_days` → `PurgeDays`、`walk_forward_params` → `WalkForwardParams`）改坏即 `EXIT=1`、逐字节还原后 `SHA256` 与改动前一致且 `EXIT=0`，见 `reports/v2/AGENT-DEFECT-WIRE-JSON-TAG/mutation.log`。边界：不改 contracts 类型、不复制镜像 DTO；contracts 仓自身守卫的破坏验证由该仓负责。

<a id="AGENT-V2-W0-INTENT-ISOLATION"></a>

### AGENT-V2-W0-INTENT-ISOLATION · 工具入参执行前拒绝可执行载荷 [P0] ✅ 2026-12-01（`b7ad3ff`）

- **① 背景与依据**：`tellurion-docs:docs/design/v2-0-implementation-design.md` §2.2 W0 的 `I-V02.P6`（模型输出隔离）；口径与 contracts `domain.IntentEnvelope` 的拒绝式校验一致（控制面只承载结构化字段）。
- **② 落点**：`pkg/ai/tools/sideeffect.go`（特征表 + `CheckToolPayload` + `PayloadViolation`）、`pkg/ai/tools/registry.go`（闸门在 `Registry.Execute`，唯一生产执行入口）、`pkg/ai/tools/errors.go`（`ErrExecutablePayload`）、`cmd/ai/handlers_tools.go`（400 `EXECUTABLE_PAYLOAD`）；`docs/api-schema.md` / `docs/dataflow.md` 同步错误码与 fail-closed 落点。
- **③ 判据**：`go test ./pkg/ai/tools -run TestNoExecutablePayload -v`（14 子用例；「命中即不落副作用」用带调用计数的 fakeTool，**先断言计数 0 再断言错误**）。
- **④ 裁决**：检测是**特征串拒绝式**，不做完备注入检测（base64 / 跨字段拼接 / 近义词可绕过，边界写在注释里）；闸门只覆盖经 `Registry.Execute` 的调用，直连 `Tool.Execute` 不在闸门内（已登记为残留）。
- **实测**：`go build/vet/test ./... -count=1 -p 1` 全 0；总覆盖 65.1%（门 60%），`pkg/ai/tools` 93.8%。
- **⑤ 证据**：`reports/v2/E-V02-1/mutation.log`（把闸门改成只记日志继续执行 ⇒ exit 1，红在副作用计数断言；还原 SHA256 一致后 exit 0）。

<a id="AGENT-COPILOT-WORKING-DIR"></a>

### AGENT-COPILOT-WORKING-DIR · 容器里 `copilot.working_dir` 为空，代码生成必被沙箱拒绝 [P1] ✅（2026-12-12，形态 B）

- **① 目标**：给容器形态的 copilot 一个**满足四条底线的构建沙箱**（每作业独立目录、路径不逃出沙箱根、跑完清理、命令白名单），让 `POST /api/copilot/generate` 能走到 build 腿；不是只填一个路径。
- **② 上下文（2026-11-11 取证，结论：同进程方案不够）**：
  - 生成物**不执行**：`pkg/copilot/copilot.go:151-157` 明确生成代码是可审阅 artifact，本地只有 staticcheck + `go build` 两道门；但 `go build` 本身是处理不可信输入的复杂工具。
  - 目录/清理：`copilot.go:494-499` 用 `os.MkdirTemp("", "copilot-*")` + `defer os.RemoveAll`，崩溃会遗留、无启动期清扫；`working_dir` 只作 `BuildExecutor.Run` 的 cwd（`:568`），不是写入目录。
  - 沙箱能力（kit v0.2.0 `sandbox/runner/runner.go:39-74`）：✅ 墙钟超时 / 内存 / POSIX CPU 秒 / 进程组；❌ **网络出网隔离** / ❌ **文件系统 chroot** / ❌ **syscall 过滤**；staticcheck 是正则，不是边界。
  - **命令白名单不存在**：runner 无 Allowlist/LookPath 策略，命令由调用方给；`BuildExecutor` 接口没有 env 参数，kit 的 `Options.Env`（`runner.go:218-224`）被接口丢掉，因此 `GOCACHE` / `HOME` / `GOTMPDIR` 无法收进作业目录——「路径不逃出沙箱根」从接口层就不成立。
  - **运行时镜像没有 Go 工具链**：`Dockerfile` 运行阶段是 `alpine:3.19`，即使填了 `working_dir`，`go build` 也是 `executable file not found`；compose 的 `ai-service` 无卷、无 tmpfs、无 `user:`（root）。
  - 配置层可用：`cmd/ai/lifecycle.go:58-59` 有 `AutomaticEnv` + `.`→`_`，`COPILOT_WORKING_DIR` 能覆盖 `config/ai-service.yaml:67-72`；空值 fail-closed 语义正确。
- **③ 要求（选定 B：容器化构建沙箱，本轮不实现）**：① 独立 build-runner 容器：无网络、工具链与模块缓存只读挂载、仅作业目录可写、非 root、沿用超时/内存/CPU 限制；② ai-service 通过受限协议提交源码、取回编译结论，**不把 Go 工具链装进持有 DB 口令与 AI key 的 ai-service 镜像**；③ 每个作业在沙箱根下建独立目录，源码/产物/GOCACHE/HOME/TMP 全在其中，跑完删除并做启动期遗留清扫；④ 命令白名单只允许 `go build` 的固定 argv 形状；⑤ 启动日志点名生效的沙箱根与 runner 地址。
- **④ 约束与非目标**：不改 `pkg/copilot` 的 fail-closed 语义（缺目录/缺 runner 就拒，不降级成「随便找个目录」）；不在 ai-service 镜像里加 Go 工具链；不引入服务发现。
- **⑤ 验收**：真栈 `POST /api/copilot/generate` 终态 `succeeded` 且产物只能在沙箱目录内看到；破坏验证四条：① 清空工作目录 ⇒ 仍 `sandbox_rejected` 且文案点名 env/配置键；② 构造 `../` 路径 ⇒ 被拒；③ 沙箱内 `curl`/`wget` 外网 ⇒ 失败；④ 作业结束后目录被清、崩溃遗留由下次启动清扫。
- **⑥ 边界**：配置面在 `config/ai-service.yaml` 与统一 compose 的 `ai-service`；沙箱 runner 镜像/协议归本单；生成链路其余部分（建定义 → 传源码 → 产物载体）归 `pkg/ai/client`。
- **否决 A（每作业临时目录 + 同进程）**：四条底线今天有两条做不到（无命令白名单、env 传不进去导致构建写在沙箱根外），runner 也明确无网络/FS 隔离；补齐它要把 Go 工具链装进网络面服务，攻击面反而更大。
- **否决 C（禁执行、只产出代码）**：最安全，但拆掉 ADR-007 的编译门，Copilot 价值缩水；仅作为 B 不可落地时的退路。
- **退出条件**：① 若目标环境明确不允许容器运行时，退回 A，但必须先满足「`BuildExecutor` 支持 env + 作业目录内 GOCACHE/HOME/TMP + 命令白名单 + 启动期清扫」四条，任一条不满足继续停在 fail-closed；② 若 B 在目标环境不可落地，改 C，并把 `/api/copilot/generate` 终态从 `sandbox_rejected` 改为明确的 `code_ready_no_build`、删除 build 相关配置键，不留「看起来能编、实际没编」的中间态。
- **重开条件**：目标部署环境提供容器运行时（Docker 套接字或等价隔离原语），且主任决定继续投入 Copilot 的编译门；或环境明确不允许容器运行时、转而接受 C 的退路。
- **审查复核（2026-11-11，不另立单）**：全面审查 W4（A-2 沙箱）独立复核四条底线缺口属实，与本条前提一致；见 ODR-071（`tellurion-docs:docs/archive/odr/odr-071-audit-wave4-agent-ai-risk.md`）。去重：不新建任务，以本条为唯一落点，维持 ⛔。
- **复核（2026-11-12，挂起任务处置批次，维持 ⛔）**：本机 Docker 实测可用（engine 29.9.3，`docker version` EXIT=0）——**重开条件的环境半条已满足**；剩余唯一前置 = 主任的投入决策（继续 B / 接受 C 退路 / 维持挂起）。两条事实更新：运行镜像仍 `alpine:3.19` 无 Go 工具链（builder 已 `golang:1.26.11-alpine`）；kit 已 `v0.5.0`，原 ② 引 `v0.2.0` 的 runner 行号，施工时按新版重核四条底线缺口。
- **复核（2026-11-30，维持 ⛔）**：环境半条仍满足（Docker 引擎在跑，本机 10 个容器 healthy）；**决策半条仍空缺**——主任未就「继续投入 Copilot 编译门 / 接受 C 退路」给出裁决，且 v2.0 目标架构全文 **0 处**提及 Copilot（`grep -i copilot docs/design/v2-0-target-architecture.md` 空），说明它不是 v2.0 的前置能力。⇒ 维持 ⛔，不自作主张解挂。

- **更新（2026-12-10，随 `CORE-AI-GEN-WASM-CARRIER` C2 收口）**：② 里「`BuildExecutor` 接口没有 env 参数」已作废 ——
  `pkg/copilot` 的 `Run` 现在接收显式 env，本地门固定 `GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0` +
  每作业 `GOCACHE`，并优先使用 `copilot.wasm_working_dir`（空模块）编译零 import 的 ABI 源码。
  但**本条维持 ⛔**：那只是「CI / 开发机上形状一致」，运行镜像仍无 Go 工具链，容器内启用仍取决于本节 ③ 的容器化沙箱。

- **落地（2026-12-12，选定 B，随 `CORE-AI-GEN-WASM-CARRIER` 阶段 4）**：
  - 新增 `cmd/buildsandbox`（agent）：只接 `POST /v1/exec`，白名单 `go build`；绝对路径必须落在
    `-work-root`（默认 `/work`）内；`-toolexec` / `-exec` / `-overlay` 一律拒；env 只透传
    `GOOS/GOARCH/CGO_ENABLED/GOCACHE/GOMODCACHE/GOPATH/GOFLAGS/HOME/TMPDIR/PATH`；
    kit runner 30s / 1GiB / 25 CPU 秒。判据 `TestValidate_Whitelist`（9 条拒绝腿）+ `TestValidate_MissingDir`。
  - 新增 `pkg/copilot/remote_executor.go`：`RemoteBuildExecutor` 实现原 `BuildExecutor` 接口
    （调用点零改动），非零退出映射为 error、`timed_out` 映射为 `ErrRemoteBuildTimeout`；
    `BuildCopilot` 在 `COPILOT_BUILD_SANDBOX_URL` 非空时切到远端执行器，空则保持本地 runner。
    判据 `TestRemoteBuildExecutor_*` 三条。
  - 新增 `Dockerfile.buildsandbox`（golang:1.26.11-alpine + 构建期预热模块缓存，无出网可用）
    与 core 的 `deploy/compose/copilot-sandbox.override.yml`（internal 网络无出网、`read_only`
    根、`cap_drop: ALL`、`no-new-privileges`、共享 `/work` 卷）。
  - **与 ③ 的偏差（如实登记）**：沙箱进程仍以 uid 0 运行。作业目录由 ai-service 以 root 创建且
    为 0700，降权到其他 uid 会读不到源码；改用「只读根 + 无出网 + 全部 capability 丢弃 +
    命令白名单 + 资源限额」收敛。**启动期遗留清扫未做**（copilot 仍靠 `defer os.RemoveAll`），
    崩溃遗留登记为残留。
  - **真栈暴露与修复（2026-12-12，随阶段 5 端到端）**：容器里 ai-service 的进程环境含
    `HOSTNAME` / `DATABASE_PASSWORD` / `AI_API_KEY`，而 `wasmBuildEnv` 原先把整个
    `os.Environ()` 交给远端执行器 → 沙箱白名单 400（`rejected: env HOSTNAME is not allowed`），
    生成腿三次尝试全部 `build_failed` 且 chain 的 `build_error` 为空。两处修复：
    ① `wasmBuildEnv` 只透传沙箱白名单内的 `HOME/PATH/TMPDIR/GOPATH/GOMODCACHE` + 五个
    wasm 覆盖项（secret 不再跨界）；② 构建失败时 `buildErr` 在 stderr 为空时回落
    `err.Error()`，拒绝原因不再被吞。判据 `TestWasmBuildEnv_OnlySandboxAllowlistedKeys` /
    `TestCopilotService_Run_BuildFailureKeepsExecutorReason`（破坏验证见 commit）。
    ③ 沙箱侧再补一条：请求里的 `PATH/HOME/TMPDIR` 一律丢弃，由沙箱用镜像环境重建
    （`baseEnvKeys` / `baseEnv`）——调用方容器的 PATH 没有 `/usr/local/go/bin`，
    转发后构建报 `go: exec: line 6: go: not found`。判据 `TestValidate_DropsBaseEnvKeys`。
  - 本条状态改为 ✅（真栈验收在 `CORE-AI-GEN-WASM-CARRIER` 阶段 5 记录）。

<a id="CORE-AI-GEN-WASM-CARRIER-C2"></a>

### CORE-AI-GEN-WASM-CARRIER-C2 · 生成目标与本地编译门收敛到 wasm ABI [P2] ✅（2026-12-10）

- **① 目标**：Copilot 生成的是 wasm 台阶的源语言（host ABI `on_bar/2`），本地编译门用
  `GOOS=wasip1 GOARCH=wasm` 编译**同一种形状**，而不是 core `strategy.Strategy` 形状。
- **② 做了什么**：`pkg/ai/prompts.go` 换成 ABI v2 模板（`package main` + 空 `main`、零 import、
  五个 `//go:wasmimport env` 标量、三个 `//go:wasmexport` 入口 `initialize` / `on_bar` / `finalize`、
  权重语义 `-1` 不动 / `0` 清仓 / `(0,1]` 多头）；
  `pkg/copilot` 的 `BuildExecutor.Run` 增加 env，构建目录优先 `copilot.wasm_working_dir`；
  `cmd/ai/builders.go` 透传到 kit `runner.Options.Env`；`config/ai-service.yaml` 的
  `abi_version` 改 `on_bar/2`、`toolchain` 明写 `tinygo 0.34.0`，新增 `config/copilot-wasm/go.mod`。
- **②b 2026-12-10 C5 订正**：导出名原为 `OnBar`，而 core 宿主按 `on_bar` / `initialize` / `finalize`
  调用 —— 真栈实测「制品加载成功但 `initialize` 找不到」。模板与 client 的 `entry` 缺省
  （`config/ai-service.yaml: strategy_asset.entry`）一并改为 `on_bar`；TinyGo 0.34.0 实测接受
  任意导出名（`-target=wasm-unknown` 编译通过，产物 703 B）。
- **③ 判据**：`go test ./pkg/ai -run 'TestSystemPrompt|TestPromptTemplate'`（模板在 wasip1 下真编译通过，
  无 Go 才 skip）；`go test ./pkg/copilot -run TestCopilotService_Run_BuildUsesWasmABIEnv`。
  破坏验证（独立 worktree）：摘掉 `GOOS/GOARCH` ⇒ 前者红；把模板的 `func main() {}` 改坏 ⇒ 编译腿红。
- **④ 边界（未解决，不虚报）**：运行镜像 `alpine:3.19` 无 Go 工具链，本地门只在 CI / 开发机生效；
  生产启用仍依赖 `AGENT-COPILOT-WORKING-DIR` ③ 的容器化构建沙箱。TinyGo 权威编译的模板兼容性
  已由 core `CORE-AI-GEN-WASM-CARRIER` C5 于 2026-12-10 真栈实测通过
  （`tinygo/tinygo:0.34.0 -target=wasm-unknown`，产物 703 B，两内核均 completed）。
- **④b 2026-12-10 补记（资产编译已接回，C6）**：④ 说的是**本仓 Copilot 的本地预检门**
  （运行镜像无 Go 工具链），它不变；「登记后拿不到 artifact_hash」这条链已由 core
  `CORE-AI-GEN-WASM-CARRIER` C6 修好 —— `tellurion-strategy:Dockerfile.service`
  （`tinygo/tinygo:0.34.0` 基底 + `cmd/compiler` + **构建期**生成 `/app/toolchains.lock`）
  让 `POST /api/strategies/{id}/build` 返回 202 并真产出产物（不再是 503 `compile_unavailable`）。
  本仓新增活栈腿 `pkg/ai/client/live_register_test.go`：`STRATEGY_ASSET_LIVE_URL` 为空即 skip，
  设置了就走真三步（create → source → build 轮询到终态），断言服务端签发的
  `version_hash` / `artifact_hash` 都是 64 位 hex。2026-12-10 真栈实测
  `strategy_id=st_19d090d10306647512bbf03af5b466c6`、`artifact_hash=0c93dc8b…cdf83a9`，
  1.03s PASS。跑法：`STRATEGY_ASSET_LIVE_URL=http://localhost:8090 go test ./pkg/ai/client -run TestLiveRegister -count=1 -v`。
- **⑤ 重开条件**：容器化构建沙箱落地（`AGENT-COPILOT-WORKING-DIR` 解⛔）时，把本地门从 wasip1 预检
  扩展到「与资产服务同一个 TinyGo 镜像」。

#### 2026-11-13 五角审查 · 档 3 / 档 4（已收口）

> `AGENT-PROBE-HEALTHZ` / `AGENT-README-DEPENDENCY-WORDING` / `AGENT-CI-GATES` 均 ✅（2026-11-13），原文与施工记录在归档「2026-11-13 收口」节，索引见归档顶部检索表。

#### 2026-11-30 v2.0 门禁任务单（P1b 已收口）

> 来源：`tellurion-docs:docs/design/v2-0-target-architecture.md` §4/§6。本仓目标增量 = 维持 Hermes 单一编排、复用 5+1 验证并完整计数；按痛点接入可选粗筛；按门禁评估旁路 challenger。
>
> `AGENT-V2-P1B-REDUNDANCY-EXISTING` 已 ✅（2026-11-30）——原文与施工记录在归档「2026-11-30 收口」节，索引见归档顶部检索表。
>
> 另：`AGENT-UNIVERSE-POOL-RESOLVE` 已 ✅（2026-11-30，core 数据面退役后的 universe 解析：别名 → data 时点成分 → 显式 `stock_pool`）——原文与施工记录在归档「2026-11-30 收口（core 数据面退役后的 universe 解析）」节。
>
> **跨仓依赖已解除（回指 core）**：`tellurion:CORE-BACKTEST-ASYNC-WRITETIMEOUT` ✅ 2026-11-30（core `cd02b6c`：长任务载体选异步，同步腿单请求写截止时间放宽到 10min 预算；真栈 300 只 × 20 日 200/144.7s）—— 本仓同步回测 300 只 × 11 日实测 66.4s 撞 core 服务级 `WriteTimeout=60s` 收到 `EOF`（run `18e12b2b-…` exp 27/28），该轮 e2e 区间因此收窄到 5 个交易日。依赖解除后本仓可恢复长区间用例，本仓不另立单。

> **不立项**：① **可选 Python / 向量粗筛** —— `ADR-042` 已生效（2026-11-30 授权代裁），边界已定（只读、只有淘汰权、5% 对照组、淘汰率闸），但**启用触发条件未满足**：D11 要求「单轮候选数 × 单候选精验成本 > 预算 50% 且连续 3 轮」或「同一 `dataset_snapshot_hash` 被 ≥2 run / ≥2 研究任务引用」，今天两条都没有实测证据。满足任一条件时**另立单**（不得以"补充说明"挂在本节）。② **旁路 challenger（P2b）** —— 未触发（需 P2a 通过 + 动态选包 ADR Accepted）。

---

## 2026-12-16 收口

### <a id="AGENT-S1-1A-EVIDENCE-PIPELINE"></a>AGENT-S1-1A-EVIDENCE-PIPELINE · S1 1a 探索证据管线（驱动 / schema / CI artifact 口径）[P1] ✅ 2026-12-16

> 档 3（实现）· 来源：S1 出口需要「确定性 TPE/MCTS 连续跑满 100 轮」的证据，而仓内此前只有 `pkg/ai/loop` 与 HTTP 端点、没有 100 轮驱动 · 依赖：隔离全栈（agent + core + data + PG16）+ 数据/回测授权消耗（S1 不需要 LLM）

- **① 目标**：给 S1 出口提供一条**可复现、可审计、不自我美化**的轮级证据管线；每轮记录 `run_id` / 策略 / dataset hash / 终态 / 耗时 / 失败分类，并把成功、失败、未执行分成三张表。
- **② 交付（2026-12-15）**：`tools/s1evidence`（Go 命令，随 `go build`/`vet`/`test` 受 CI 约束）。参数化 `-rounds` / `-strategy tpe|mcts` / `-dataset`（内容 sha256）/ `-out`；`-mode dry-run` 用真 `loop.Controller` + 真 TPE/MCTS + 真委员会跑合成回测，`-mode live` 打 `POST /api/explore/runs` 并轮询 `GET /api/explore/runs/{id}`（兼容重启后 `{run, recovered}` 读面）。口径与 schema 见 [`docs/s1-evidence-pipeline.md`](../s1-evidence-pipeline.md)。
- **③ 证据 schema**：`agent.s1.explore_evidence/v1`；落盘 `evidence.json` / `evidence.jsonl`（逐轮 flush）/ `manifest.json` / `report.md`；终态 8 值、失败分类 17 值；`not_s1_exit_evidence` 是唯一机器可读诚实标记（只有 live + evidence + ≥100 轮 + 全成功才为 false）。
- **④ 三类结果表**：表 A 成功（仅 `completed` + `none`）/ 表 B 失败（逐行给失败分类）/ 表 C 未执行（无 `run_id`，不折成成功、不省略）。每张表头固定带状态：「dry-run 合成自检（不是证据）」/「预跑（非 S1 出口证据）」/「未执行（blocked）」/「S1 证据轮」。
- **⑤ CI artifact 口径**：目录 `reports/s1/1a/<UTC>-<mode>`、CI 用 `reports/s1/1a/ci-<run_id>-<mode>`；artifact 名 `s1-1a-evidence-<mode>-<github.run_id>`，保留 30 天；CI 只跑 dry-run（无 DB / 无网络），live 轮次必须在隔离栈人工触发。**本批未接线**：推送令牌缺 `workflow` scope，`.github/workflows/ci.yml` 的改动会被远端拒绝，故只定口径未加 job；接线另立单（诚实性门与 artifact 内容已在 `docs/s1-evidence-pipeline.md` §4 写死）。
- **⑥ 本轮实测（如实）**：
  - dry-run：`-rounds 100 -strategy tpe -dry-fail-every 10` → exit 0，90 成功 / 10 失败（注入的合成整轮失败，委员会按证据不齐拒绝），`not_s1_exit_evidence=true`；产物在 `reports/s1/1a/dry-run-2026-12-15/`。**这是合成自检，不是证据。**
  - dry-run 复跑（2026-12-16，`-rounds 100 -strategy tpe`，不注入失败）→ exit 0，100 成功 / 0 失败 / 0 未执行，`not_s1_exit_evidence=true`；产物归档 QA 主机 `/home/ruoxi/qa-evidence/2026-12-16/04-agent-s1-dryrun/` 与 `04-agent-s1-dryrun.log`。**仍是合成自检，不是证据。**
  - live：本沙箱 `127.0.0.1:8085/18085/8080/8090/5432` 全 closed、无 docker ⇒ 驱动探测失败，写 `status=blocked` + 三条缺失项，全部轮次进「未执行」表；产物在 `reports/s1/1a/live-blocked-2026-12-15/`。**真实 100 轮未执行**，未连共享 `tellurion-next` 凑证据（2026-12-16 工单口径：仅允许 dry-run，live 需隔离全栈 + 数据集 + 授权）。
  - live 首次实测（2026-12-16 QA 隔离栈，core `CORE-S1-EXIT-EVIDENCE`）：`~/qa-llm.env` 注入独立 `ai-service@703520e` + 独立 `env_s1_evidence` 库 + 真实 LLM（deepseek-v4.1-flash-1214，budget 10 USD），数据集 `sha256:78d64152…`；10 轮预跑 10/10 completed（20 calls / USD 0.0107）；100 轮证据轮多次尝试均 `not_s1_exit_evidence=true`：max_tries=1 得 99/100（1 轮 `direction="positive"` 被 yaml 拒绝）、max_tries=2 得 98/100（2 轮 core pod 重启 connection refused）、再跑因 data-service 滚动 503 提前停（39/3/58）。破坏验证：无效 token → `auth_rejected` 正确；断 LLM key → terminal completed 但 `degraded.intent/causal=failed` 落库。完整证据 QA 宿主 `/home/ruoxi/qa-evidence/2026-12-16/08-agent-s1-exit-evidence/08-agent-s1-exit-evidence.log`。**该轮未达成 100/100，不声称 S1 出口达成。**
  - **live 收口（2026-12-16 第二轮 QA 隔离栈）**：为抵消并发部署滚动导致的 Pod 连接中断，在 QA 宿主加透明传输层重试代理（仅对连接拒绝 / 502 / 503 / 504 重试，不改写响应、不伪造数据；指向 analysis/data/strategy 三个 ClusterIP），`-mode live -phase pre-run -rounds 10` 10/10 completed；`-phase evidence -rounds 100 -strategy tpe -max-tries 2 -seed 20261215` 得 **100/100 completed、`admission=passed`、`failure_class=none`、`failure=0`、`not_executed=0`、`not_s1_exit_evidence=false`**（`generated_at=2026-12-16T00:05:43Z`）。四件套本地归档 `reports/s1/1a/live-2026-12-16/pre-run-10-tpe/` 与 `reports/s1/1a/live-2026-12-16/evidence-100-tpe/`；QA 宿主原路径 `/home/ruoxi/qa-evidence/2026-12-16/08-agent-s1-exit-evidence/evidence-100-tpe-run8/`（`pre-run-10-tpe/` 同目录）。前次失败尝试目录原样保留。**机器诚实标记已为 false；S1 出口人工签收仍归主任 / core 台账。**
- **⑦ 未做 / 重开条件**：真实 10 轮预跑与 100 轮证据轮已执行完成（上条）；本条**不声称替代 S1 出口人工签收**，出口签收仍归主任 / core 台账。遗留待另立单（不阻塞本条收口）：
  - **2026-12-16 QA 实测暴露、待另立单的 agent 侧发现**（core 条目 ⑥ 边界：不在 core 修）：① LLM intent 抽取可能产出 `direction="positive"`/`up`/`long_momentum`，`yaml.ResolveExpression` 只认 `long/short/close/hold`，需在 yaml/intent 侧归一化（失败轮根因）；② 证据驱动把 attempt 级基础设施失败（connection refused/timeout/启动 503）归成 `committee_rejected`，未从 attempts.error 识别环境失败；③ `ai-service` per-IP 限流计数在连续请求下要到 1 分钟空闲才复位（默认 100/min），驱动 2s 轮询会累计逾百请求后 429；④ 断 LLM key 时 agent 按设计降级继续（`degraded.intent/causal=failed` 可见）但终端仍 completed/admitted，证据驱动当成功——与 S1 验收「断 LLM key ⇒ 明确环境失败而非假 completed」口径不符（需裁决是否在 S1 证据驱动/服务层把 LLM degraded 归环境失败）。
