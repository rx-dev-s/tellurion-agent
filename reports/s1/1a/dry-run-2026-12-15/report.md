# S1 1a 探索证据 — dry-run 合成自检（不是证据）

- 证据 schema：`agent.s1.explore_evidence/v1`
- 生成时间：2026-12-15T11:54:01Z
- 模式 / 阶段：`dry-run` / `dry-run`
- 参数：轮数 100、策略 `tpe`、seed 基准 20261215、max_tries 20
- 数据集：`<synthetic:dry-run>` / `sha256:508a0969db333bf1351cf909ed84b28c3a8ebaab1e2d45086c76e93ae4935cec`（0 字节）
- 计数：总计 100 / 成功 90 / 失败 10 / 未执行 0
- 是否 S1 出口证据：**否**

> dry-run 合成自检：全部轮次为进程内模拟，不产生真实回测，不是 S1 出口证据

## 表 A · 成功 —— 状态：dry-run 合成自检（不是证据）

> 本表只收「终态 completed 且无失败分类」的轮次；dry-run 合成自检（不是证据）。

| 轮次 | run_id | 策略 | dataset hash | 终态 | 准入 | 耗时(ms) | 尝试数 | 失败分类 | 备注 |
|---|---|---|---|---|---|---|---|---|---|
| 1 | dryrun-tpe-0001 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 2 | dryrun-tpe-0002 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 3 | dryrun-tpe-0003 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 4 | dryrun-tpe-0004 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 5 | dryrun-tpe-0005 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 6 | dryrun-tpe-0006 | tpe | sha256:508a0969db33… | completed | passed | 1 | 20 | none | 合成（dry-run） |
| 7 | dryrun-tpe-0007 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 8 | dryrun-tpe-0008 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 9 | dryrun-tpe-0009 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 11 | dryrun-tpe-0011 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 12 | dryrun-tpe-0012 | tpe | sha256:508a0969db33… | completed | passed | 1 | 20 | none | 合成（dry-run） |
| 13 | dryrun-tpe-0013 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 14 | dryrun-tpe-0014 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 15 | dryrun-tpe-0015 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 16 | dryrun-tpe-0016 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 17 | dryrun-tpe-0017 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 18 | dryrun-tpe-0018 | tpe | sha256:508a0969db33… | completed | passed | 1 | 20 | none | 合成（dry-run） |
| 19 | dryrun-tpe-0019 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 21 | dryrun-tpe-0021 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 22 | dryrun-tpe-0022 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 23 | dryrun-tpe-0023 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 24 | dryrun-tpe-0024 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 25 | dryrun-tpe-0025 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 26 | dryrun-tpe-0026 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 27 | dryrun-tpe-0027 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 28 | dryrun-tpe-0028 | tpe | sha256:508a0969db33… | completed | passed | 1 | 20 | none | 合成（dry-run） |
| 29 | dryrun-tpe-0029 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 31 | dryrun-tpe-0031 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 32 | dryrun-tpe-0032 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 33 | dryrun-tpe-0033 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 34 | dryrun-tpe-0034 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 35 | dryrun-tpe-0035 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 36 | dryrun-tpe-0036 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 37 | dryrun-tpe-0037 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 38 | dryrun-tpe-0038 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 39 | dryrun-tpe-0039 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 41 | dryrun-tpe-0041 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 42 | dryrun-tpe-0042 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 43 | dryrun-tpe-0043 | tpe | sha256:508a0969db33… | completed | passed | 1 | 20 | none | 合成（dry-run） |
| 44 | dryrun-tpe-0044 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 45 | dryrun-tpe-0045 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 46 | dryrun-tpe-0046 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 47 | dryrun-tpe-0047 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 48 | dryrun-tpe-0048 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 49 | dryrun-tpe-0049 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 51 | dryrun-tpe-0051 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 52 | dryrun-tpe-0052 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 53 | dryrun-tpe-0053 | tpe | sha256:508a0969db33… | completed | passed | 1 | 20 | none | 合成（dry-run） |
| 54 | dryrun-tpe-0054 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 55 | dryrun-tpe-0055 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 56 | dryrun-tpe-0056 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 57 | dryrun-tpe-0057 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 58 | dryrun-tpe-0058 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 59 | dryrun-tpe-0059 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 61 | dryrun-tpe-0061 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 62 | dryrun-tpe-0062 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 63 | dryrun-tpe-0063 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 64 | dryrun-tpe-0064 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 65 | dryrun-tpe-0065 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 66 | dryrun-tpe-0066 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 67 | dryrun-tpe-0067 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 68 | dryrun-tpe-0068 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 69 | dryrun-tpe-0069 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 71 | dryrun-tpe-0071 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 72 | dryrun-tpe-0072 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 73 | dryrun-tpe-0073 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 74 | dryrun-tpe-0074 | tpe | sha256:508a0969db33… | completed | passed | 1 | 20 | none | 合成（dry-run） |
| 75 | dryrun-tpe-0075 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 76 | dryrun-tpe-0076 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 77 | dryrun-tpe-0077 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 78 | dryrun-tpe-0078 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 79 | dryrun-tpe-0079 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 81 | dryrun-tpe-0081 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 82 | dryrun-tpe-0082 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 83 | dryrun-tpe-0083 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 84 | dryrun-tpe-0084 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 85 | dryrun-tpe-0085 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 86 | dryrun-tpe-0086 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 87 | dryrun-tpe-0087 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 88 | dryrun-tpe-0088 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 89 | dryrun-tpe-0089 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 91 | dryrun-tpe-0091 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 92 | dryrun-tpe-0092 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 93 | dryrun-tpe-0093 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 94 | dryrun-tpe-0094 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 95 | dryrun-tpe-0095 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 96 | dryrun-tpe-0096 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 97 | dryrun-tpe-0097 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 98 | dryrun-tpe-0098 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |
| 99 | dryrun-tpe-0099 | tpe | sha256:508a0969db33… | completed | passed | 0 | 20 | none | 合成（dry-run） |

## 表 B · 失败 —— 状态：dry-run 合成自检（不是证据）

> 本表收启动被拒 / 鉴权失败 / 超时 / 委员会拒绝 / 链路失败等一切非成功轮次；失败分类见列。

| 轮次 | run_id | 策略 | dataset hash | 终态 | 准入 | 耗时(ms) | 尝试数 | 失败分类 | 备注 |
|---|---|---|---|---|---|---|---|---|---|
| 10 | dryrun-tpe-0010 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 20 | dryrun-tpe-0020 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 30 | dryrun-tpe-0030 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 40 | dryrun-tpe-0040 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 50 | dryrun-tpe-0050 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 60 | dryrun-tpe-0060 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 70 | dryrun-tpe-0070 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 80 | dryrun-tpe-0080 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 90 | dryrun-tpe-0090 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |
| 100 | dryrun-tpe-0100 | tpe | sha256:508a0969db33… | rejected | rejected | 0 | 20 | committee_rejected | 合成：策略定义错误（loop.DebateGate）：议题 "S1 1a 确定性探索证据：低波动动量方向" 的交付产物 —— 辩论未过证据门槛，结果不予交付：结论不可下：没有任何带证据的论点进入结… |

## 表 C · 未执行 —— 状态：dry-run 合成自检（不是证据）

> 未执行 = 没有真实回测、没有 run_id，不折成成功，也不省略。

_无（所有轮次都已执行）_

