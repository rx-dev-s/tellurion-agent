# S1 1a 探索证据 — S1 证据轮

- 证据 schema：`agent.s1.explore_evidence/v1`
- 生成时间：2026-12-16T00:05:43Z
- 模式 / 阶段：`live` / `evidence`
- 参数：轮数 100、策略 `tpe`、seed 基准 20261215、max_tries 2
- 数据集：`dataset-qa-2025-8sym.json` / `sha256:78d6415213437b3b83a097d6915fbc5fe1af5807753e08ea21d3e40f35519616`（608 字节）
- Agent 地址：`http://127.0.0.1:18086`
- 计数：总计 100 / 成功 100 / 失败 0 / 未执行 0
- 是否 S1 出口证据：**是**

> S1 证据轮：100 轮全部成功（仍需人工签收，不由脚本自证）

## 表 A · 成功 —— 状态：S1 证据轮

> 本表只收「终态 completed 且无失败分类」的轮次；S1 证据轮。

| 轮次 | run_id | 策略 | dataset hash | 终态 | 准入 | 耗时(ms) | 尝试数 | 失败分类 | 备注 |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 3c319774-1c0c-4cbd-a14d-94838b846945 | tpe | sha256:78d641521343… | completed | passed | 12024 | 2 | none | — |
| 2 | 88274551-869a-44c6-b1bc-852852441820 | tpe | sha256:78d641521343… | completed | passed | 10019 | 2 | none | — |
| 3 | c04f8d34-4e83-4d37-b8c3-a168d98dfa5a | tpe | sha256:78d641521343… | completed | passed | 14026 | 2 | none | — |
| 4 | 2c5ce749-4d32-408c-90a7-b72ecb65c6f9 | tpe | sha256:78d641521343… | completed | passed | 14037 | 2 | none | — |
| 5 | 7b5c9c29-f5be-4f8f-9f06-bea4232b76ed | tpe | sha256:78d641521343… | completed | passed | 14024 | 2 | none | — |
| 6 | 7fa74dde-379f-470e-a08c-ffc6f9d24240 | tpe | sha256:78d641521343… | completed | passed | 12031 | 2 | none | — |
| 7 | 6ed5e5a5-24fb-4ccc-930a-53c505c09035 | tpe | sha256:78d641521343… | completed | passed | 12020 | 2 | none | — |
| 8 | d4481689-8303-467c-adf2-6787dfdfacdc | tpe | sha256:78d641521343… | completed | passed | 12031 | 2 | none | — |
| 9 | bea00c2c-ad95-4437-ba75-b88716f3b668 | tpe | sha256:78d641521343… | completed | passed | 12024 | 2 | none | — |
| 10 | b4dc1682-4594-4981-a431-1bec5f044a75 | tpe | sha256:78d641521343… | completed | passed | 12023 | 2 | none | — |
| 11 | e98a8b25-906b-4eae-9fec-017a8202e84d | tpe | sha256:78d641521343… | completed | passed | 10023 | 2 | none | — |
| 12 | 4235bddb-5fd8-4dd2-8903-14b720ba9fff | tpe | sha256:78d641521343… | completed | passed | 12034 | 2 | none | — |
| 13 | d8386108-5495-4eb8-b6b0-ec7fca57c8a4 | tpe | sha256:78d641521343… | completed | passed | 12028 | 2 | none | — |
| 14 | df6fc279-536d-48c4-965e-f8d007ec7990 | tpe | sha256:78d641521343… | completed | passed | 12019 | 2 | none | — |
| 15 | c26657b4-ea65-4300-b7a2-c061fc1d6449 | tpe | sha256:78d641521343… | completed | passed | 14036 | 2 | none | — |
| 16 | 18e8e834-9bce-42fd-9078-c39271d7bc64 | tpe | sha256:78d641521343… | completed | passed | 14020 | 2 | none | — |
| 17 | 2f51be5d-8afd-4816-a123-2c5b11884947 | tpe | sha256:78d641521343… | completed | passed | 12020 | 2 | none | — |
| 18 | 587dacef-a229-4608-8a4f-041f1c6d4eb3 | tpe | sha256:78d641521343… | completed | passed | 12020 | 2 | none | — |
| 19 | eb5c2f98-39f5-49a7-bbcb-593dd198cd3c | tpe | sha256:78d641521343… | completed | passed | 12029 | 2 | none | — |
| 20 | 62e70f86-0747-40c8-bfab-88b9e819bdce | tpe | sha256:78d641521343… | completed | passed | 14030 | 2 | none | — |
| 21 | f47358e9-18a3-444f-a548-fdf22b4568dd | tpe | sha256:78d641521343… | completed | passed | 12030 | 2 | none | — |
| 22 | 49b3e6ed-593f-411b-9bea-cc68ba9b16eb | tpe | sha256:78d641521343… | completed | passed | 12039 | 2 | none | — |
| 23 | e813e88f-fcc6-4806-a334-e33322d725fb | tpe | sha256:78d641521343… | completed | passed | 18041 | 2 | none | — |
| 24 | cbeb2591-5783-4994-90d7-7cdecb760610 | tpe | sha256:78d641521343… | completed | passed | 12031 | 2 | none | — |
| 25 | f541c0c6-3ba2-43a5-98ce-2dc0851b5124 | tpe | sha256:78d641521343… | completed | passed | 14027 | 2 | none | — |
| 26 | 0a1e7553-79c8-4efb-895f-82b5cb84f6c0 | tpe | sha256:78d641521343… | completed | passed | 10028 | 2 | none | — |
| 27 | 8544cba9-d8c1-4add-9418-ce31b321bf95 | tpe | sha256:78d641521343… | completed | passed | 12024 | 2 | none | — |
| 28 | c5ae6e2f-c653-41ca-8843-aa58d55913ff | tpe | sha256:78d641521343… | completed | passed | 16029 | 2 | none | — |
| 29 | 790c2953-27fe-4b65-8563-3bc25cbff32f | tpe | sha256:78d641521343… | completed | passed | 12025 | 2 | none | — |
| 30 | 5abc70f2-8027-4e91-8504-778d620490d2 | tpe | sha256:78d641521343… | completed | passed | 12031 | 2 | none | — |
| 31 | 3c3316e5-f3b3-464a-8747-485300079018 | tpe | sha256:78d641521343… | completed | passed | 12033 | 2 | none | — |
| 32 | 02805684-a0fe-4974-ae9e-45c376d25180 | tpe | sha256:78d641521343… | completed | passed | 14029 | 2 | none | — |
| 33 | f0b2a0f4-2c0f-4944-a68c-ee351f92a113 | tpe | sha256:78d641521343… | completed | passed | 14038 | 2 | none | — |
| 34 | 7f1f8ead-8ad0-47f1-9a12-74ed4b37cca6 | tpe | sha256:78d641521343… | completed | passed | 14035 | 2 | none | — |
| 35 | 9c750856-84db-4ca9-bb58-8b9564d821d6 | tpe | sha256:78d641521343… | completed | passed | 10030 | 2 | none | — |
| 36 | 7e479a5d-b67a-4274-8d92-bdc599e87b35 | tpe | sha256:78d641521343… | completed | passed | 14033 | 2 | none | — |
| 37 | b075d620-b19f-4b30-b7a7-b1e524221708 | tpe | sha256:78d641521343… | completed | passed | 14034 | 2 | none | — |
| 38 | b75b7361-56bf-4376-a145-54f5188cec8f | tpe | sha256:78d641521343… | completed | passed | 12032 | 2 | none | — |
| 39 | f7566614-d691-4189-a458-8587667be5d5 | tpe | sha256:78d641521343… | completed | passed | 12028 | 2 | none | — |
| 40 | 3fef4748-b0f0-43a2-8e46-2013deacb6bc | tpe | sha256:78d641521343… | completed | passed | 12026 | 2 | none | — |
| 41 | 140f62ec-635d-40ec-b071-512db60cecef | tpe | sha256:78d641521343… | completed | passed | 14037 | 2 | none | — |
| 42 | b53ee536-71c1-4e1b-91c8-29123d1072ff | tpe | sha256:78d641521343… | completed | passed | 12033 | 2 | none | — |
| 43 | 053ae2b6-c118-494b-9fa4-407374b9d201 | tpe | sha256:78d641521343… | completed | passed | 14032 | 2 | none | — |
| 44 | e5dad5ce-28ec-4ce5-a133-8870e9ee3b40 | tpe | sha256:78d641521343… | completed | passed | 10029 | 2 | none | — |
| 45 | 3cd5dcd1-af80-4734-8472-ed7f64477eb8 | tpe | sha256:78d641521343… | completed | passed | 12029 | 2 | none | — |
| 46 | 79b4a0e8-901e-45d5-bf5c-8b4fe655ca5f | tpe | sha256:78d641521343… | completed | passed | 12028 | 2 | none | — |
| 47 | 119db8b3-51dd-4927-a452-64665ecda34c | tpe | sha256:78d641521343… | completed | passed | 12041 | 2 | none | — |
| 48 | 5d0130d3-f244-4b0f-97dc-f8279c070e06 | tpe | sha256:78d641521343… | completed | passed | 14034 | 2 | none | — |
| 49 | e282ddce-9f02-4ff7-967b-52af813e2e54 | tpe | sha256:78d641521343… | completed | passed | 12030 | 2 | none | — |
| 50 | 5d053333-6694-40dd-bef9-a73aee057666 | tpe | sha256:78d641521343… | completed | passed | 10026 | 2 | none | — |
| 51 | 25b25674-9b93-4137-a8d7-cd5252738b04 | tpe | sha256:78d641521343… | completed | passed | 14031 | 2 | none | — |
| 52 | fa5905b1-4875-4837-a08e-223d79d8ce7a | tpe | sha256:78d641521343… | completed | passed | 14030 | 2 | none | — |
| 53 | a836ff30-c2ad-4e48-b4ca-c83f96fc6a8d | tpe | sha256:78d641521343… | completed | passed | 12033 | 2 | none | — |
| 54 | 044cd136-b29a-488a-9f8e-03ce96ebe1b9 | tpe | sha256:78d641521343… | completed | passed | 12027 | 2 | none | — |
| 55 | 8de38f7a-1aeb-4583-b22a-3e67ba376557 | tpe | sha256:78d641521343… | completed | passed | 12033 | 2 | none | — |
| 56 | b8813b04-b1b7-436d-8c15-aeccc8e03752 | tpe | sha256:78d641521343… | completed | passed | 12028 | 2 | none | — |
| 57 | 5da16c2a-b7f6-4d43-817c-b618440a400c | tpe | sha256:78d641521343… | completed | passed | 14028 | 2 | none | — |
| 58 | 1c98dcd5-4a8e-4e56-b733-1d874beb8326 | tpe | sha256:78d641521343… | completed | passed | 12035 | 2 | none | — |
| 59 | f1b4326d-b0fa-4fd3-8b78-befcd2e3ff81 | tpe | sha256:78d641521343… | completed | passed | 14024 | 2 | none | — |
| 60 | 7804fc96-4334-4913-aa4f-d3a8c1c97e4b | tpe | sha256:78d641521343… | completed | passed | 12035 | 2 | none | — |
| 61 | 16253045-e83e-478b-a505-571538c6a59b | tpe | sha256:78d641521343… | completed | passed | 10026 | 2 | none | — |
| 62 | 965ad617-2f20-4385-b5c4-37df23b56216 | tpe | sha256:78d641521343… | completed | passed | 14031 | 2 | none | — |
| 63 | c89f4676-fd08-4ae1-8056-493a42f174fa | tpe | sha256:78d641521343… | completed | passed | 12031 | 2 | none | — |
| 64 | 30d3d186-9489-4c94-ab75-c5a50ffbfa49 | tpe | sha256:78d641521343… | completed | passed | 12034 | 2 | none | — |
| 65 | 4eaf3723-73c6-4234-8511-0e0b421030f5 | tpe | sha256:78d641521343… | completed | passed | 12030 | 2 | none | — |
| 66 | 24c9b103-874d-4e4b-bef0-d201307063ab | tpe | sha256:78d641521343… | completed | passed | 12032 | 2 | none | — |
| 67 | 418fd211-7192-4d10-a415-44d714eb46c8 | tpe | sha256:78d641521343… | completed | passed | 14034 | 2 | none | — |
| 68 | adfa3712-792f-4538-9b10-7fa1e891fd31 | tpe | sha256:78d641521343… | completed | passed | 10030 | 2 | none | — |
| 69 | a251df09-06bb-494d-945f-11cb6420462e | tpe | sha256:78d641521343… | completed | passed | 12032 | 2 | none | — |
| 70 | c3a4a763-9443-47d0-b5e7-270e6d129813 | tpe | sha256:78d641521343… | completed | passed | 12031 | 2 | none | — |
| 71 | 914d103e-f9fc-4414-b0e2-075e7ca6b033 | tpe | sha256:78d641521343… | completed | passed | 12027 | 2 | none | — |
| 72 | 72e442ad-e438-423c-81e9-2d5f0d02959f | tpe | sha256:78d641521343… | completed | passed | 12033 | 2 | none | — |
| 73 | fe5d058a-6cd9-46f0-ab03-5cb7c9f50199 | tpe | sha256:78d641521343… | completed | passed | 14034 | 2 | none | — |
| 74 | 7f208794-c165-43a2-bd9e-3bf9d2ea7c41 | tpe | sha256:78d641521343… | completed | passed | 14026 | 2 | none | — |
| 75 | 1be752f4-8c54-4748-a743-58dd063be432 | tpe | sha256:78d641521343… | completed | passed | 20042 | 2 | none | — |
| 76 | 2c7c6f6b-1927-4d3d-9177-06cba167f717 | tpe | sha256:78d641521343… | completed | passed | 14034 | 2 | none | — |
| 77 | 5b5f4cbd-fc05-4419-a964-fcd79ba18f88 | tpe | sha256:78d641521343… | completed | passed | 12026 | 2 | none | — |
| 78 | ad86fbca-0f1e-443a-9ec8-01f3d1e88690 | tpe | sha256:78d641521343… | completed | passed | 12029 | 2 | none | — |
| 79 | e1238b25-8879-4780-b1a6-690646383a4f | tpe | sha256:78d641521343… | completed | passed | 12024 | 2 | none | — |
| 80 | 2130cfb2-1238-4450-a278-f5e21ee619cf | tpe | sha256:78d641521343… | completed | passed | 12029 | 2 | none | — |
| 81 | 9956eb4d-ad35-4fcc-bcdb-e32882e22c4c | tpe | sha256:78d641521343… | completed | passed | 12023 | 2 | none | — |
| 82 | 990b6618-228a-427b-9c27-2639510c0fb7 | tpe | sha256:78d641521343… | completed | passed | 16030 | 2 | none | — |
| 83 | 46f409d9-1ca1-4667-9ce7-88f6de12f652 | tpe | sha256:78d641521343… | completed | passed | 12028 | 2 | none | — |
| 84 | 0df3e72a-9b72-4118-9443-0e0fde7cedf3 | tpe | sha256:78d641521343… | completed | passed | 14022 | 2 | none | — |
| 85 | ca4c38f3-d156-4604-824a-a75ee1acd474 | tpe | sha256:78d641521343… | completed | passed | 16032 | 2 | none | — |
| 86 | 9e1be38c-4f1b-4933-a8a7-e3392f1f3792 | tpe | sha256:78d641521343… | completed | passed | 12024 | 2 | none | — |
| 87 | f3338eff-9121-46ed-8541-4746f1a8d0a4 | tpe | sha256:78d641521343… | completed | passed | 10023 | 2 | none | — |
| 88 | 052ab182-0b52-4605-959e-dce9c8bf7038 | tpe | sha256:78d641521343… | completed | passed | 14030 | 2 | none | — |
| 89 | cd23376c-6e2d-4659-8635-ebd506edd4bc | tpe | sha256:78d641521343… | completed | passed | 12031 | 2 | none | — |
| 90 | 8d1d81f1-578a-4e4e-8b8c-2fdb2b7667c3 | tpe | sha256:78d641521343… | completed | passed | 14033 | 2 | none | — |
| 91 | f4fbd89c-73d3-4bbd-93f1-b571ada2f107 | tpe | sha256:78d641521343… | completed | passed | 14027 | 2 | none | — |
| 92 | 3fc4eb02-8d36-41b3-9273-77ed35d2bae6 | tpe | sha256:78d641521343… | completed | passed | 10028 | 2 | none | — |
| 93 | 712f2bcd-d6f7-4922-ada1-0646fb86e679 | tpe | sha256:78d641521343… | completed | passed | 12033 | 2 | none | — |
| 94 | 89521433-2796-4403-adce-035e74400385 | tpe | sha256:78d641521343… | completed | passed | 12024 | 2 | none | — |
| 95 | 9d8ccf4c-bed3-4846-8534-38853dbe236b | tpe | sha256:78d641521343… | completed | passed | 14035 | 2 | none | — |
| 96 | 953a9a88-c918-4693-b738-413c61513c71 | tpe | sha256:78d641521343… | completed | passed | 14035 | 2 | none | — |
| 97 | 43a2ae62-1786-42ba-93fd-7353d9ed9eef | tpe | sha256:78d641521343… | completed | passed | 12033 | 2 | none | — |
| 98 | 0cfa060b-063a-420f-a9b1-c78d0faaa4f8 | tpe | sha256:78d641521343… | completed | passed | 10031 | 2 | none | — |
| 99 | de8ce1ce-d887-482e-91ec-2f45aaa9f1b9 | tpe | sha256:78d641521343… | completed | passed | 14033 | 2 | none | — |
| 100 | a949f9a7-612f-49b7-a30a-a525e81635fd | tpe | sha256:78d641521343… | completed | passed | 12034 | 2 | none | — |

## 表 B · 失败 —— 状态：S1 证据轮

> 本表收启动被拒 / 鉴权失败 / 超时 / 委员会拒绝 / 链路失败等一切非成功轮次；失败分类见列。

_无（本模式下没有失败轮次）_

## 表 C · 未执行 —— 状态：S1 证据轮

> 未执行 = 没有真实回测、没有 run_id，不折成成功，也不省略。

_无（所有轮次都已执行）_

