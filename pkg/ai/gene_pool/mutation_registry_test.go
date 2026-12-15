// K3b：基因池变异算子候选名单与 DSL 目录的一致性护栏。
//
// 病根（K3 切片 2 审查发现 K3b）：算子名合法集合的单一事实源是 core 的
// 表达式注册表，但 AI 侧多处**写死算子名**：
//   - gene_pool/mutation.go 的 wrapCandidates / unwrapCandidates（本文件守）
//   - ai/yaml/generator.go 的表达式模板（由 generator_gate_test.go 守）
//   - ai/agents 提示词里的示例表达式（示例性质，危害较小，登记未覆盖）
//
// 危害：注册表改名 / 删名后，这些地方会静默产出「过不了 DSL 闸门」的表达式
// ——闸门是 fail-closed 的，于是 AI 白跑一轮、报错还指向不相关的位置。
//
// ─── 对拍基准：core 快照（2026-12-15 收口 CORE-V2-GATES-UNWIRED）─────────
// QT-17 S3-c-4 之后本包不再 import core 的 expression 包；闸门实现在 core
// （`POST /api/expression/validate`）。此前两条腿都 env-gated，CI 里只有
// SKIP —— 台账把这条记为「未验证」（不是通过）。
//
// 按该条重开条件 ②「落 core 快照对拍」收口：基准改为
// `testdata/core_expression_snapshot.json`，由 core 仓
// `cmd/analysis/expression_snapshot_dump_test.go` 用**真实 handler** 产出
// （算子目录 GET /api/expression/catalog + 逐例判定 POST /api/expression/validate），
// provenance 记 RegistryVersion / registry_hash / 算子集摘要（不含 commit / 时间戳，
// 保证同一份 core 源码必得同一份字节，CI 才能做逐字节新鲜度比对）。
// 于是下面两条腿在**没有活 core 的 CI 里也常态执行**：
//
//   - 名单腿：候选算子名必须都在快照的目录里；
//   - 行为腿：每条候选包裹基准表达式后，快照里必须有一条 core 判定且 valid=true
//     ——新增候选而没刷新快照时直接红，逼着拿 core 重生成，不允许在本仓自造语义。
//
// 过期防护两把锁：
//  1. `tools/core_snapshot`（CI 的 `cross-repo-guards` job 会 checkout core main 后
//     跑 `-check`）把 core `pkg/expression/registry.go` 的算子名单与这份快照比对 ——
//     core 改名 / 删名 / 加算子而没人刷新快照就在那里红，而不是拿旧世界当通过；
//     逐例闸门判定（gate_probes）只能由 core 仓的生成器现算刷新，工具只比名单；
//  2. 本文件快照侧自证 provenance 的摘要等于 operators 实算（手改名单却不改摘要即红）。
//
// 刷新快照（core 仓执行，详见生成器文件头）：
//
//	SNAPSHOT_IN=<本文件所在 testdata 的快照> SNAPSHOT_OUT=<同路径> \
//	go test ./cmd/analysis -run '^TestDumpAgentExpressionSnapshot$'
//
// 活栈腿保留：设 `ANALYSIS_URL` 时仍直接打真 core 对拍（CI 不提供，故 CI 里
// 仍是 SKIP —— 但**不再是唯一的判据**）。
package gene_pool

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"tellurion-agent/pkg/ai/client"
)

// coreSnapshotPath 是 core 侧产出、本仓消费的对拍基准。
const coreSnapshotPath = "testdata/core_expression_snapshot.json"

// coreSnapshotBaseExpression 是行为腿的基准表达式：候选算子包裹它之后仍须
// 过 core 闸门。与 core 生成器里的探针列表逐字一致。
const coreSnapshotBaseExpression = "cs_rank(ts_pct_change(close, 20)) > 0.8"

// coreSnapshotProvenance 与 core 生成器的 provenance 逐字段对应（只含确定性
// 字段：commit / 时间戳会让快照无法逐字节复现，CI 的 diff 新鲜度校验会永远红）。
type coreSnapshotProvenance struct {
	Source            string `json:"source"`
	Capture           string `json:"capture"`
	RegistryVersion   string `json:"registry_version"`
	RegistryHash      string `json:"registry_hash"`
	OperatorSetDigest string `json:"operator_set_digest"`
}

// coreSnapshotProbe 是一条 core 闸门判定（结论由 core 现算，本仓只读）。
type coreSnapshotProbe struct {
	Expression string `json:"expression"`
	Valid      bool   `json:"valid"`
	Stage      string `json:"stage,omitempty"`
}

// coreExpressionSnapshot 是 core 生成的快照文件形状。
// Operators 复用客户端的 wire 类型——解码口径与 `GET /api/expression/catalog`
// 完全同源，不另造一份字段定义。
type coreExpressionSnapshot struct {
	Provenance coreSnapshotProvenance      `json:"provenance"`
	Operators  []client.ExpressionOperator `json:"operators"`
	GateProbes []coreSnapshotProbe         `json:"gate_probes"`
}

// operatorSetDigest 与 core 侧同算法：算子名升序、"\n" 连接后 SHA-256。
func operatorSetDigest(names []string) string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	sum := sha256.Sum256([]byte(strings.Join(sorted, "\n")))
	return hex.EncodeToString(sum[:])
}

func loadCoreSnapshot(t *testing.T) *coreExpressionSnapshot {
	t.Helper()
	raw, err := os.ReadFile(coreSnapshotPath)
	require.NoErrorf(t, err, "读取 core 对拍快照失败（%s 是本单的基准，缺失即判据失效）", coreSnapshotPath)
	var snap coreExpressionSnapshot
	require.NoErrorf(t, json.Unmarshal(raw, &snap), "解析 core 对拍快照失败（%s）", coreSnapshotPath)
	require.NotEmpty(t, snap.Operators, "core 快照的算子集为空（夹具过期或被误删）")
	require.NotEmpty(t, snap.GateProbes, "core 快照没有闸门判定探针")
	return &snap
}

// registeredOperators 返回快照目录里的算子名集合，并自证快照未被手改。
func (s *coreExpressionSnapshot) registeredOperators(t *testing.T) map[string]client.ExpressionOperator {
	t.Helper()
	names := make([]string, 0, len(s.Operators))
	out := make(map[string]client.ExpressionOperator, len(s.Operators))
	for _, op := range s.Operators {
		names = append(names, op.Name)
		out[op.Name] = op
	}
	require.Equalf(t, s.Provenance.OperatorSetDigest, operatorSetDigest(names),
		"快照 provenance.operator_set_digest 与 operators 实算不符：文件被手改过？"+
			"请用 core 仓的生成器重生成（不要手改名单）")
	return out
}

// probe 查一条表达式的 core 判定。
func (s *coreExpressionSnapshot) probe(expression string) (coreSnapshotProbe, bool) {
	for _, p := range s.GateProbes {
		if p.Expression == expression {
			return p, true
		}
	}
	return coreSnapshotProbe{}, false
}

// TestMutationCandidatesMatchCoreSnapshot 是 K3b 的名单对齐护栏（常态执行）：
// 变异候选算子名必须都在 core 快照的目录里，否则变异会产出过不了闸门的表达式。
func TestMutationCandidatesMatchCoreSnapshot(t *testing.T) {
	snap := loadCoreSnapshot(t)
	registered := snap.registeredOperators(t)

	check := func(label string, names []string) {
		if len(names) == 0 {
			t.Errorf("%s 名单为空（测试夹具过期或被误删）", label)
			return
		}
		for _, name := range names {
			if _, ok := registered[name]; !ok {
				t.Errorf("%s 的候选算子 %q 不在 core DSL 目录（快照 %s，注册表 %s）——K3b 漂移："+
					"它会产出过不了闸门的表达式。修法：改成目录里现有的算子名；若 core 是刚改的名，"+
					"先按 core 仓生成器刷新快照",
					label, name, coreSnapshotPath, snap.Provenance.RegistryVersion)
			}
		}
	}
	check("wrapCandidates", wrapCandidates)
	check("unwrapCandidates", unwrapCandidates)
}

// TestMutationCandidatesGateVerdictsFromCoreSnapshot 是行为腿（常态执行）：
// 用候选算子包裹一条合法表达式后，结果仍必须能过 core 闸门（光名单在目录里
// 还不够——包裹后的语法也要成立）。判定取自快照，不由本仓推断。
func TestMutationCandidatesGateVerdictsFromCoreSnapshot(t *testing.T) {
	snap := loadCoreSnapshot(t)
	registered := snap.registeredOperators(t)

	// 反证腿：快照里必须至少有一条 invalid 判定。全是 valid 说明这份「判定」
	// 不是真闸门产出的（橡皮章），行为腿就失去意义。
	hasInvalid := false
	for _, p := range snap.GateProbes {
		if !p.Valid {
			hasInvalid = true
			break
		}
	}
	require.True(t, hasInvalid,
		"core 快照里没有任何 invalid 判定：无法证明这些结论来自真闸门（%s）", coreSnapshotPath)

	base, ok := snap.probe(coreSnapshotBaseExpression)
	require.Truef(t, ok, "core 快照缺少基准表达式 %q 的判定", coreSnapshotBaseExpression)
	require.Truef(t, base.Valid, "基准表达式 %q 在 core 被判 invalid（stage=%s）：包裹腿的前提没了",
		coreSnapshotBaseExpression, base.Stage)

	for _, fn := range wrapCandidates {
		if _, ok := registered[fn]; !ok {
			continue // 名单腿已报，这里不重复
		}
		wrapped := fn + "(" + coreSnapshotBaseExpression + ")"
		p, found := snap.probe(wrapped)
		if !found {
			t.Errorf("core 快照缺少候选 %q 包裹后（%q）的判定：候选变了就必须用核心真实闸门重生成快照，"+
				"不允许在本仓「假设」它能过闸门", fn, wrapped)
			continue
		}
		if !p.Valid {
			t.Errorf("候选算子 %q 包裹后过不了 core 闸门 %q（stage=%s）", fn, wrapped, p.Stage)
		}
	}
}

// ─── 活栈腿（设 ANALYSIS_URL 才跑；CI 不提供活 core）──────────────────

func liveExpressionClient(t *testing.T) *client.ExpressionClient {
	t.Helper()
	base := os.Getenv("ANALYSIS_URL")
	if base == "" {
		t.Skip("set ANALYSIS_URL to run against a live analysis-service")
	}
	opts := []client.Option{client.WithInsecureLoopback()}
	if token := os.Getenv("ANALYSIS_BEARER_TOKEN"); token != "" {
		opts = append(opts, client.WithBearerToken(token))
	}
	return client.NewExpressionClient(base, opts...)
}

// TestMutationCandidatesAreRegisteredOperators 直接对拍活 core 的目录：
// 快照可能落后于部署中的 core，这条腿在活栈上不吃快照。
func TestMutationCandidatesAreRegisteredOperators(t *testing.T) {
	c := liveExpressionClient(t)
	catalog, err := c.Catalog(context.Background(), nil)
	require.NoError(t, err, "fetch expression catalog from core")

	registered := make(map[string]bool, len(catalog.Operators))
	for _, op := range catalog.Operators {
		registered[op.Name] = true
	}

	check := func(label string, names []string) {
		if len(names) == 0 {
			t.Errorf("%s 名单为空（测试夹具过期或被误删）", label)
			return
		}
		for _, name := range names {
			if !registered[name] {
				t.Errorf("%s 的候选算子 %q 不在 core DSL 目录——K3b 漂移：它会产出过不了闸门的表达式。"+
					"修法：改成目录里现有的算子名（GET /api/expression/catalog 可查）",
					label, name)
			}
		}
	}
	check("wrapCandidates", wrapCandidates)
	check("unwrapCandidates", unwrapCandidates)
}

// TestMutationCandidatesProduceGatedExpressions 直接对拍活 core 的闸门：
// 用候选算子包裹一条合法表达式后，结果仍必须能过闸门。
func TestMutationCandidatesProduceGatedExpressions(t *testing.T) {
	c := liveExpressionClient(t)

	base := coreSnapshotBaseExpression
	for _, fn := range wrapCandidates {
		wrapped := fn + "(" + base + ")"
		verdict, err := c.Validate(context.Background(), wrapped)
		require.NoError(t, err, "候选算子 %q：validate request failed", fn)
		if !verdict.Valid {
			t.Errorf("候选算子 %q 包裹后过不了闸门 %q（stage=%s, error=%s）",
				fn, wrapped, verdict.Stage, verdict.Error)
		}
	}
}
