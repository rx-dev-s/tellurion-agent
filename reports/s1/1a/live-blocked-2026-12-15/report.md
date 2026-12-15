# S1 1a 探索证据 — 未执行（blocked）

- 证据 schema：`agent.s1.explore_evidence/v1`
- 生成时间：2026-12-15T11:54:02Z
- 模式 / 阶段：`live` / `pre-run`
- 参数：轮数 100、策略 `tpe`、seed 基准 20261215、max_tries 20
- 数据集：`<unavailable>`（未提供内容哈希：本份证据不能归因到具体数据）
- Agent 地址：`http://127.0.0.1:8085`
- 计数：总计 100 / 成功 0 / 失败 0 / 未执行 100
- 是否 S1 出口证据：**否**

> blocked：未执行任何真实轮次（前置条件不满足，缺什么见 missing）

**缺失项（blocked 原因）：**

- agent 不可达：GET http://127.0.0.1:8085/healthz 与 /health 均失败（Get "http://127.0.0.1:8085/health": dial tcp 127.0.0.1:8085: connect: connection refused）
- 隔离全栈未运行：真实轮次需要 agent + core + data + PG16 的隔离环境；本驱动不连共享 tellurion-next，也不拿它凑证据
- 真实轮次需要数据 / 回测资源与授权消耗（S1 本身不需要 LLM，本驱动不调用模型）
- 数据集清单未提供（-dataset）：没有内容哈希就无法把轮次归因到一份数据，拒绝开跑

## 表 A · 成功 —— 状态：未执行（blocked）

> 本表只收「终态 completed 且无失败分类」的轮次；未执行（blocked）。

_无_

## 表 B · 失败 —— 状态：未执行（blocked）

> 本表收启动被拒 / 鉴权失败 / 超时 / 委员会拒绝 / 链路失败等一切非成功轮次；失败分类见列。

_无（本模式下没有失败轮次）_

## 表 C · 未执行 —— 状态：未执行（blocked）

> 未执行 = 没有真实回测、没有 run_id，不折成成功，也不省略。

| 轮次 | run_id | 策略 | dataset hash | 终态 | 准入 | 耗时(ms) | 尝试数 | 失败分类 | 备注 |
|---|---|---|---|---|---|---|---|---|---|
| 1 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 2 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 3 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 4 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 5 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 6 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 7 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 8 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 9 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 10 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 11 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 12 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 13 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 14 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 15 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 16 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 17 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 18 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 19 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 20 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 21 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 22 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 23 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 24 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 25 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 26 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 27 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 28 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 29 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 30 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 31 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 32 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 33 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 34 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 35 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 36 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 37 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 38 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 39 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 40 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 41 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 42 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 43 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 44 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 45 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 46 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 47 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 48 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 49 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 50 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 51 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 52 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 53 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 54 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 55 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 56 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 57 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 58 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 59 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 60 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 61 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 62 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 63 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 64 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 65 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 66 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 67 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 68 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 69 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 70 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 71 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 72 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 73 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 74 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 75 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 76 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 77 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 78 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 79 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 80 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 81 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 82 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 83 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 84 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 85 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 86 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 87 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 88 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 89 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 90 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 91 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 92 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 93 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 94 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 95 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 96 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 97 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 98 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 99 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |
| 100 | — | tpe | — | not_executed | — | — | — | not_executed | blocked：前置条件不满足，本轮未执行（见 missing） |

