package aistore

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 本文件是 QT-17 ① 的「逐表核对」腿；SVC-CORE-AI-RETIRE（2026-11-10）后
// 语义翻转为**反向护栏**：ai.* 的七张表已由 core 删表交权，本仓需钉住
// 「core 不再建有这七张表」，防止双 owner 回归。
//
// C2（2026-12-12）：不再在找不到 core 源码时 Skip。守卫读两处，按顺序：
//  1. 活 core（TELLURION_CORE / 本地同级 checkout）——开发者本地跑的就是最新事实；
//  2. 仓库内快照 pkg/aistore/testdata/core_tables.snapshot.txt——CI 的单仓 checkout
//     用这份；快照由 tools/core_snapshot 生成，CI 的 cross-repo-guards job 会在
//     checkout core 后跑 `-check`，快照过期即红。
//
// 两处都没有 ⇒ t.Fatalf。skip 不是通过：这条护栏以前在 CI 里从未真跑，
// 却一直以「绿」的形态出现在结果里。
//
// 列对拍（原 TestSchema_ColumnsMatchCore）已随 core DDL 退役同步退场：core
// 侧没有列可对了，再对就是拿一份不存在的定义当真相。ai.* 从此由本仓自持，
// 列形状以本仓 Statements 为准（如实登记在 QY-17 施工记录里）。

// retiredCoreTables 是已退役的 core 表名 → 本仓承接表名。新增表必须同时改这里
// 与 Tables，或者登记进下面的 agentOwnedTables。
var retiredCoreTables = map[string]string{
	"experiments":         "ai.experiments",
	"factor_genes":        "ai.factor_genes",
	"strategy_genes":      "ai.strategy_genes",
	"research.profile":    "ai.research_profile",
	"research.conclusion": "ai.research_conclusion",
	"research.question":   "ai.research_question",
	"factor_hypothesis":   "ai.factor_hypothesis",
}

// agentOwnedTables 是**本仓自持、core 没有对应物**的表。
//
// QT-17 的「逐表搬、不臆造」管的是搬迁：core 有的表，列必须逐一对上。
// 但它管不了「本仓新造一张 core 从未有过的表」——那类表没有 core 侧的列可比，
// 硬要它出现在 coreToAI 里只能靠臆造一个 core 表名，那正是这条护栏要防的动作。
//
// 所以这里是一条**显式豁免**，不是后门：登记了的表必须仍在 Tables 与 DDL 里
// （见 TestSchema_AgentOwnedTablesAreDeclared），且不得同时出现在 coreToAI 里
// （一张表不能既是搬迁又是自持）。键是本仓表名，值是豁免理由。
var agentOwnedTables = map[string]string{
	"ai.generation_chain":     "QT-32-A：AI 生成链的留痕。core 从未记录过生成过程（旧表只有实验日志），无 core 列可对拍。",
	"ai.adoption_ledger":      "AGENT-INTERVENTION-ADOPTION-LEDGER：干预/采纳台账与 holdout 对账集。core 从未有过采纳决策表，无 core 列可对拍。",
	"ai.ai_costs":             "AGENT-LLM-BUDGET-GATE：P1-14 日成本表的真写者。core 从未落过该表（原设计也只有进程内 map），无 core 列可对拍。",
	"ai.explore_marks":        "AGENT-EXPLORE-INTERVENTIONS：explore 结果流上的人工标记（derive/promote），轻量标注不是裁决。core 从未有过该表，无 core 列可对拍。",
	"ai.explore_runs":         "F6：探索 run 级台账（状态 / 尝试数 / 结果快照），回答「这一轮是什么、停在哪」。core 只有单次实验行，从未有过 run 台账，无 core 列可对拍。",
	"ai.mcp_tool_calls":       "V-39.P5（E-V39-4）：MCP 工具调用的审计流水（成败都记、只落入参摘要）。core 无 MCP 面，从未有过该表，无 core 列可对拍。",
	"ai.skill_runs":           "V-40.P6（E-V40-4）：技能调用审计流水（成败都记、只落摘要与版本坐标）。core 无 Skill 契约面，从未有过该表，无 core 列可对拍。",
	"ai.experience":           "V-41 P4/P5 持久化腿：经验记忆（provenance / claim_key / 解释准入；过期与矛盾召回时报出）。core 从未有过经验库，无 core 列可对拍。",
	"ai.experience_decisions": "V-41 P4/P5 持久化腿：决策 → 记忆引用归因账本（哪条记忆影响了哪个决策）。core 从未有过该表，无 core 列可对拍。",
	"ai.lock_bindings":        "V-40 候选 A 持久化腿：策略版本 → 锁指纹的跨进程绑定（只增不改，冲突即拒）。core 的锁闸门只校验单次请求，从未有过绑定台账，无 core 列可对拍。",
}

var columnNameRE = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// coreCreateTableRE 抽取 core DDL 里的表名（C2：守卫只需要名字集合，
// 不再把整份 postgres.go 读进包里比对字符串）。
var coreCreateTableRE = regexp.MustCompile(`(?i)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-z_][a-z0-9_.]*)`)

// coreTableNamesFromSource 解析 core 源码里的建表清单；行注释先剥掉——
// core 的退役说明里会提到表名，那是文档不是建表语句。
func coreTableNamesFromSource(src string) map[string]bool {
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	names := map[string]bool{}
	for _, m := range coreCreateTableRE.FindAllStringSubmatch(b.String(), -1) {
		names[strings.ToLower(m[1])] = true
	}
	return names
}

// loadCoreTableNames 读 core 的建表清单（C2，2026-12-12）：
// 活 core 优先，其次仓库内快照；两处都没有 ⇒ t.Fatalf（不再 Skip）。
func loadCoreTableNames(t *testing.T) (map[string]bool, string) {
	t.Helper()
	candidates := []string{
		func() string {
			if dir := os.Getenv("TELLURION_CORE"); dir != "" {
				return filepath.Join(dir, "pkg", "storage", "postgres.go")
			}
			return ""
		}(),
		// 本地：两仓在工作区同级。
		filepath.Join("..", "..", "..", "tellurion", "pkg", "storage", "postgres.go"),
		// CI 的 cross-repo-guards job：core checkout 到 agent 仓根的 core/。
		filepath.Join("..", "..", "core", "pkg", "storage", "postgres.go"),
	}
	for _, path := range candidates {
		if path == "" {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		names := coreTableNamesFromSource(string(raw))
		if len(names) == 0 {
			t.Fatalf("%s 里一条 CREATE TABLE 都解析不出来 —— 解析器或文件形态已变，本护栏假绿", path)
		}
		return names, path
	}

	snapshot := filepath.Join("testdata", "core_tables.snapshot.txt")
	raw, err := os.ReadFile(snapshot)
	if err != nil {
		t.Fatalf("找不到 core 的 pkg/storage/postgres.go，也没有快照 %s：\n"+
			"跨仓守卫不得 Skip。刷新快照：go run ./tools/core_snapshot -core <core 仓路径>", snapshot)
	}
	names := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		names[strings.ToLower(line)] = true
	}
	if len(names) == 0 {
		t.Fatalf("快照 %s 里没有表名 —— 快照文件已损坏，重跑 tools/core_snapshot", snapshot)
	}
	return names, snapshot
}

// aiTableColumns 从本仓 DDL 里取出某张表的列名集合。
func aiTableColumns(t *testing.T, table string) map[string]bool {
	t.Helper()
	for _, stmt := range Statements() {
		m := createTableRE.FindStringSubmatch(stmt)
		if m != nil && m[1] == table {
			return columnsOf(m[2])
		}
	}
	t.Fatalf("本仓 DDL 里找不到 %s", table)
	return nil
}

// columnsOf 抽取列名：跳过表级约束行（PRIMARY KEY / UNIQUE / CONSTRAINT）与
// 收尾括号，其余行取首个 token。列名按 PostgreSQL 未加引号标识符的形态校验。
func columnsOf(body string) map[string]bool {
	out := map[string]bool{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ","))
		if line == "" || strings.HasPrefix(line, ")") {
			continue
		}
		upper := strings.ToUpper(line)
		if strings.HasPrefix(upper, "PRIMARY KEY") || strings.HasPrefix(upper, "UNIQUE") || strings.HasPrefix(upper, "CONSTRAINT") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !columnNameRE.MatchString(fields[0]) {
			continue
		}
		out[fields[0]] = true
	}
	return out
}

// TestSchema_RetiredCoreTablesAreGone 是 SVC-CORE-AI-RETIRE 的反向护栏：
// core 的建表清单里不得再出现这七张表。core 一旦重建，就又是双 owner。
// C2：来源可以是活 core 或仓库内快照，但**不会再因找不到 core 而 Skip**。
func TestSchema_RetiredCoreTablesAreGone(t *testing.T) {
	names, source := loadCoreTableNames(t)

	for coreName, aiName := range retiredCoreTables {
		t.Run(coreName, func(t *testing.T) {
			if names[strings.ToLower(coreName)] {
				t.Errorf("core 仍保留 %s 的 CREATE TABLE（来源 %s）—— 该表已归本仓 %s；"+
					"core 重建即恢复双 owner（SVC-CORE-AI-RETIRE）", coreName, source, aiName)
			}
		})
	}
}

// TestSchema_MappingCoversTables 双向核对退役对照表与 Tables 清单：
// 两边任何一侧多/少，都会让上面那条缺表护栏静默漏表。
// 唯一的例外是显式登记过的本仓自持表（agentOwnedTables）——它没有 core 来源，
// 但**必须**在 Tables 与 DDL 里，见 TestSchema_AgentOwnedTablesAreDeclared。
func TestSchema_MappingCoversTables(t *testing.T) {
	declared := map[string]bool{}
	for _, name := range Tables {
		declared[name] = true
	}
	inMapping := map[string]bool{}
	for _, aiName := range retiredCoreTables {
		inMapping[aiName] = true
		if !declared[aiName] {
			t.Errorf("退役对照表里的 %s 不在 Tables 清单里", aiName)
		}
	}
	for name := range declared {
		if inMapping[name] {
			continue
		}
		if _, exempt := agentOwnedTables[name]; !exempt {
			t.Errorf("Tables 里的 %s 既没有 core 来源（退役对照表），也没登记为本仓自持表 —— 表清单无从核对", name)
		}
	}
}

// TestSchema_AgentOwnedTablesAreDeclared 给豁免本身装牙：豁免名单不许变成后门。
// 四条腿各钉一种夹带方式——
//  1. 登记为自持但没进 Tables：清单外凭空多一张表，清单核对永远看不到它；
//  2. 登记为自持但 DDL 里没有对应 CREATE：账上有、库里没有；
//  3. 同时在 retiredCoreTables 里：一张表不能既是 core 退役承接又是本仓自持（两条判据互斥）；
//  4. 豁免理由为空：没写理由的豁免等于没人能复核。
//
// 这条腿**不读 core 源码**，所以任何 checkout 形态都跑 —— 名单里的表若被删净，
// 这里会红。
func TestSchema_AgentOwnedTablesAreDeclared(t *testing.T) {
	declared := map[string]bool{}
	for _, name := range Tables {
		declared[name] = true
	}
	created := map[string]bool{}
	for _, stmt := range Statements() {
		if m := createTableRE.FindStringSubmatch(stmt); m != nil {
			created[m[1]] = true
		}
	}
	mapped := map[string]bool{}
	for _, aiName := range retiredCoreTables {
		mapped[aiName] = true
	}

	for name, reason := range agentOwnedTables {
		if !declared[name] {
			t.Errorf("%s 登记为本仓自持表，但不在 Tables 清单里", name)
		}
		if !created[name] {
			t.Errorf("%s 登记为本仓自持表，但 Statements 里没有对应的建表语句", name)
		}
		if mapped[name] {
			t.Errorf("%s 同时出现在搬迁对照表与自持豁免名单里：core 搬迁与本仓自持是两条互斥判据", name)
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("%s 的自持豁免没有理由 —— 没写理由的豁免无法被复核", name)
		}
	}
}
