# 0005 · `hypothesis_source`：来源词表、空值语义与 S1 数据的关系

- **状态**：提议（草案，2026-12-15，未裁决；按 `AGENT-S2-HYPOTHESIS-SOURCE` 的重开条件「S2 启动时另立施工单，并配一条 ADR」先起草，等 S1 出口后由主任裁决）
- **场景**：
  - S2 出口要求实验/假设可追溯「这个假设从哪来」，`hypothesis_source` 在 12 仓 grep 零命中 —— 属「确实缺功能」，不是「能力已具备未暴露」。
  - 2026-11-13 裁决（ODR-074 D9）明确：**不砍字段、不抢跑、不预冻结形状**。形状要由 S1 出口后的真实探索数据决定；当时连「一轮探索写了哪些坐标」都还没有连续证据。
  - 2026-12-15 S1 1a 证据管线落地（`tools/s1evidence` + `docs/s1-evidence-pipeline.md`），首次把**轮级**可复现坐标固定下来：`run_id` / 策略（`tpe|mcts`）/ `seed` / `dataset_sha256` / 终态 / 准入 / 失败分类。ADR-0003 的候选生成归本仓、V-41 P5 的记忆归因、G2 的人类指方向也都已落地，来源的种类第一次是可枚举的。
  - 因此本条先定**词表与空值语义**，供 S2 施工单直接引用；不预冻结存储形态，也**不改 schema / 不加列 / 不合并且不写库**。
- **决策（草案）**：
  1. **形状**：`hypothesis_source` 是一个对象（不是字符串），四个必填字段 + 一个可选说明：
     - `kind`：来源类别，词表 `human | template | search | memory | llm | unknown`；
     - `algorithm`：算法坐标，`tpe | mcts | genetic | none`；`kind=search` 时必须非 `none`，`kind=memory` 时可为 `none`（记忆直接给参数），其余 `kind` 必须为 `none`；
     - `attribution`：归属的可核对程度，`direct`（写入时直接记录）/ `derived`（由可回查坐标推导）/ `unknown`；
     - `evidence_refs`：字符串数组，指向可回查坐标；坐标语法见第 3 条；
     - `note`：可选人类可读说明，**不得**代替结构化字段（消费方不解析它做判断）。
  2. **词表边界**（每一类只回答「假设为什么被提出」，不回答「策略好不好」）：
     | `kind` | 含义 | 典型来源 |
     |---|---|---|
     | `human` | 人给了假设或方向 | G2 指方向、追问、手工提交的研究问题 |
     | `template` | 规则模板/默认方向，无搜索、无模型 | 生成器的默认意图 |
     | `search` | 确定性搜索算出来的参数 | TPE / MCTS / 基因池变异交叉 |
     | `memory` | 由经验库召回驱动 | `MemoryProposer` 召回的历史条目 |
     | `llm` | 模型生成的假设或策略 | Copilot / LLM 提议器 |
     | `unknown` | 采集链路存在，但来源不在当前词表 | 新算法/新入口未登记 |
  3. **`evidence_refs` 坐标语法**（只引用本仓能回查的行，不引用叙述）：
     - `run:<run_id>#<seq>`：本轮探索的第 seq 次尝试（`ai.experiments` 的 run_id + seq）；
     - `experiment:<id>`：已落库实验行；
     - `memory:<entry_id>`：V-41 P5 经验条目；
     - `steer:<run_id>#<n>`：G2 第 n 条人工指方向。
     不允许 `model_claim` 一类自述当引用（与 ADR-0004 / V-41 的证据口径一致）。
  4. **主来源规则**：参数由提议器给出、人只改方向时，`kind` 记提议器（`search` / `memory`），人的指方向进 `evidence_refs`（`steer:...`）与 `note`，**不**把 `kind` 改成 `human`。一次尝试只允许一个主来源；多个来源并存时，`kind` 是参数来源，其余进引用。
- **空值语义（四态，互不折叠）**：
  1. **字段缺失** = `unrecorded`：S2 落地前的历史行，从未采集。读侧必须当「未记录」，**不得**当 `kind=unknown`，**不得**补默认 `template`，也**不得**在统计里算作某一类。
  2. **显式 `null`** = `undetermined`：本行按 S2 口径评估过，但手上没有可回查的来源坐标（例如 legacy_unfrozen 轮次不写 `research_context`、或提议器未留 seed）。与缺失的区别是「评估过但没有」。
  3. **`kind=unknown`**（`note` 必填）= 「有来源，但不在词表」：采集链路工作正常，来源属于新算法/新入口。它与 `null` 的区别是「知道有，但不知道归哪类」。
  4. **空字符串 / 空对象 = 非法**：写入侧 fail-closed 拒绝；读侧遇到按 `invalid` 报并点名字段，不折成 `unknown`。
  - `evidence_refs` 为空：仅 `human`（直接输入文本）与 `template` 允许；其它 `kind` 必须至少一条引用，否则 `kind` 必须是 `unknown` 且 `note` 说明为什么没有坐标。
- **与 S1 数据的关系**：
  1. **层级不同**：S1 1a 证据是**轮级**（一轮一条 `run_id`），`hypothesis_source` 是**尝试级**（`ai.experiments` 一行）。S1 证据提供来源的脊柱（run/策略/seed/数据集），`hypothesis_source` 只挂在这条脊柱上，不复制轮级字段。
  2. **可直接映射的部分**：`run_id` + `Attempt.Seq` → `run:<run_id>#<seq>`；`Attempt.ExperimentID` → `experiment:<id>`；S1 的 `strategy`（`tpe|mcts`）→ `kind=search` + `algorithm=<strategy>`；`Suggestion.ParentSeq` → 追加一条 `run:<run_id>#<parent_seq>`；`Suggestion.MemoryRefs` → `kind=memory` + `memory:<entry_id>`。
  3. **不可映射的部分**：S1 证据的终态、准入、失败分类、耗时**不是**来源，禁止据此反推 `hypothesis_source`（跑得好不等于假设来自某个来源）。
  4. **不修改 S1 1a schema**：`agent.s1.explore_evidence/v1` 不加 `hypothesis_source` 字段。将来若要把来源导出到证据文件，走「尝试级导出」新版本，不改 v1 语义。
- **理由**：
  - 为什么是**两级 `kind` + `algorithm`**：来源类别与算法是正交的两件事（记忆召回也可能走 TPE），单一扁平枚举表达不了；两级里 `kind` 稳定、`algorithm` 可扩，新增算法的爆炸半径小。
  - 为什么 `attribution` 不用 `high/medium/low`：那会被读成「策略可信度」。`direct/derived/unknown` 只描述归属本身是否直接记录，不评价策略。
  - 为什么空值要分四态：S2 的历史行、评估过但没有、有新来源但未登记、写坏了，这四种如果都折成 `unknown`，S2 出口的「空值语义明确（未知 ≠ 空字符串）」就无法机械检查。
  - 为什么现在**不**定存储形态（列 vs `params` JSON）：词表要先在真实 S1 轮次上核一遍；提前加列又会在形状变化时留下迁移债。施工单再定，且必须同步 `docs/db-schema.md` 与 `docs/api-schema.md`。
- **代价 / 后果**：
  - 词表是**封闭集合**：新增入口（新提议器 / 新记忆实现）必须显式改本 ADR 或升词表，否则只能写 `unknown`；这是刻意的，避免「什么都能塞进 unknown」。
  - `kind=unknown` 与 `null` 容易被实现者混用：判据必须同时覆盖两者（见下），只测一种不算。
  - 本条不产出运行证据、不声称 S2 达成；S2 施工单仍 ⏸ 到 S1 出口。
  - 旧行永远保持 `unrecorded`，不做回填（回填只能靠推断，而推断不是来源）。
- **判据（草案，S2 施工单落地时执行）**：
  - 写入侧：空字符串 / 空对象 / `kind` 不在词表 / `kind=search` 而 `algorithm=none` / 非 `human|template` 而 `evidence_refs` 为空 ⇒ 一律拒绝并点名字段。
  - 读回侧：`unrecorded`（缺失）、`undetermined`（null）、`unknown`（kind+note）、`invalid`（空值）四态可区分；`unknown` 不因缺 `note` 而静默降级。
  - 破坏验证：把 `null` 读成 `kind=template` ⇒ 契约用例红；把 `kind=unknown` 读成 `null` ⇒ 红；去掉 `evidence_refs` 非空校验 ⇒ 红。
- **替代关系**：无。与 ADR-0003（候选生成归本仓）互补：0003 定「候选怎么来」，本条只记「来的那个假设属于哪类来源」。不改 ADR-041 冻结的验证器语义。
- **不做 / 未决**：
  - 不发明因果算法、不做「自动因果推断」，只记录来源。
  - 不在本条改 `ai.*` DDL、不加列、不改 `api-schema`、不改 S1 1a 证据 schema。
  - 存储形态（列 vs JSON）、`attribution=derived` 的推导规则、UI 展示与 core 反代均留给 S2 施工单与对应仓另立单。
