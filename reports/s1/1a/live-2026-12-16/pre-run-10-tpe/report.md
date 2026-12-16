# S1 1a 探索证据 — 预跑（非 S1 出口证据）

- 证据 schema：`agent.s1.explore_evidence/v1`
- 生成时间：2026-12-15T22:35:59Z
- 模式 / 阶段：`live` / `pre-run`
- 参数：轮数 10、策略 `tpe`、seed 基准 20261215、max_tries 1
- 数据集：`dataset-qa-2025-8sym.json` / `sha256:78d6415213437b3b83a097d6915fbc5fe1af5807753e08ea21d3e40f35519616`（608 字节）
- Agent 地址：`http://127.0.0.1:18086`
- 计数：总计 10 / 成功 10 / 失败 0 / 未执行 0
- 是否 S1 出口证据：**否**

> 预跑：10 轮真实链路预跑，不是 S1 出口证据（S1 出口要求连续 100 轮成功）

## 表 A · 成功 —— 状态：预跑（非 S1 出口证据）

> 本表只收「终态 completed 且无失败分类」的轮次；预跑（非 S1 出口证据）。

| 轮次 | run_id | 策略 | dataset hash | 终态 | 准入 | 耗时(ms) | 尝试数 | 失败分类 | 备注 |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 0fed0dc4-8cbf-4441-910c-74c007895091 | tpe | sha256:78d641521343… | completed | passed | 12022 | 1 | none | — |
| 2 | c85d6cd7-4595-4e21-986d-d54d921e2a26 | tpe | sha256:78d641521343… | completed | passed | 10036 | 1 | none | — |
| 3 | 081f6a1b-6187-4fee-acaa-d776f6cc89d3 | tpe | sha256:78d641521343… | completed | passed | 10027 | 1 | none | — |
| 4 | 8340fc62-2885-459d-8d8b-3b8798f9177d | tpe | sha256:78d641521343… | completed | passed | 14029 | 1 | none | — |
| 5 | 9b858689-d447-4543-b850-81418e4c620a | tpe | sha256:78d641521343… | completed | passed | 8023 | 1 | none | — |
| 6 | 8630b72e-b4f6-4944-ad53-adb39a5dc2e9 | tpe | sha256:78d641521343… | completed | passed | 12020 | 1 | none | — |
| 7 | 253f2f2e-2f4b-4c08-a2c7-68dd1ed0d026 | tpe | sha256:78d641521343… | completed | passed | 8024 | 1 | none | — |
| 8 | 55071c5a-8fc3-4f21-8fa6-085237169f5f | tpe | sha256:78d641521343… | completed | passed | 10024 | 1 | none | — |
| 9 | 974326b6-2b1c-4eea-a1bb-b98706d8604f | tpe | sha256:78d641521343… | completed | passed | 10019 | 1 | none | — |
| 10 | 40f9e302-5013-4ed1-aa27-b1b295b930eb | tpe | sha256:78d641521343… | completed | passed | 12028 | 1 | none | — |

## 表 B · 失败 —— 状态：预跑（非 S1 出口证据）

> 本表收启动被拒 / 鉴权失败 / 超时 / 委员会拒绝 / 链路失败等一切非成功轮次；失败分类见列。

_无（本模式下没有失败轮次）_

## 表 C · 未执行 —— 状态：预跑（非 S1 出口证据）

> 未执行 = 没有真实回测、没有 run_id，不折成成功，也不省略。

_无（所有轮次都已执行）_

