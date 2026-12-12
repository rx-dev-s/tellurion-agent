package repoguard

// A2（tellurion-docs:docs/reviews/2026-12-10/backend-test-validity-audit-remediation-plan.md）：
// 测试里不许无范围清表。
//
// 背景：库侧测试的断言几乎都以「表里只有本用例的数据」为前提。一条
// `DELETE FROM x` / `TRUNCATE` / `DROP TABLE` 作用到共享 `ai.*` schema 上时，会把别人的
// 数据当成自己的前置状态、再顺手删掉（审计 P0-1）。本仓库侧用例共享同一个
// `ai.*` schema 且 CI 以 `-p 1` 串行，但「记得写 WHERE」不能靠人。
// core 侧同名腿在 tellurion/internal/repoguard/test_db_cleanup_scope_test.go。
//
// 判据（AST 只看**字符串字面量**，注释与标识符不算）：
//   - `DELETE FROM` 而同一字面量里没有 `WHERE` → 红；
//   - `TRUNCATE` / `DROP TABLE` / `DISABLE TRIGGER` → 红。
//
// 豁免按「文件 + 类别 + 理由」登记，不许整文件豁免。

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type cleanupExemption struct {
	delete         bool
	truncate       bool
	dropTable      bool
	disableTrigger bool
	reason         string
}

// 这三处都是 SQL 注入攻击载荷夹具：字符串本身是被测输入，从不执行。
var unscopedCleanupExemptions = map[string]cleanupExemption{
	"pkg/ai/tools/payload_test.go": {
		delete:    true,
		dropTable: true,
		reason: "注入载荷夹具（`\"'; DROP TABLE ai.strategy; --\"` / `\"000001.SZ; DELETE FROM ai.run\"`）：" +
			"被测对象是「这些值会被拒绝或转义」，语句从不执行。",
	},
	"cmd/ai/handlers_tools_test.go": {
		dropTable: true,
		reason:    "同上：工具参数里的注入载荷（`\"'; DROP TABLE ai.strategy; --\"`），断言工具调用被拒绝。",
	},
	"pkg/ai/skill/spec_test.go": {
		dropTable: true,
		reason:    "同上：strategies 名里的注入载荷（`\"momentum; drop table users\"`），断言 spec 校验拒绝。",
	},
}

var (
	reDeleteFrom     = regexp.MustCompile(`(?is)\bdelete\s+from\b`)
	reWhere          = regexp.MustCompile(`(?is)\bwhere\b`)
	reTruncate       = regexp.MustCompile(`(?i)\btruncate\b`)
	reDropTable      = regexp.MustCompile(`(?is)\bdrop\s+table\b`)
	reDisableTrigger = regexp.MustCompile(`(?is)\bdisable\s+trigger\b`)
)

func TestTestFilesDoNotWipeTablesWithoutScope(t *testing.T) {
	t.Parallel()

	root := cleanupRepoRoot(t)
	fset := token.NewFileSet()

	var (
		scanned       int
		scopedDeletes int
		offenders     []string
	)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".workbuddy-ai", "node_modules", "vendor", "testdata", "repoguard":
				return fs.SkipDir
			}
			if strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		scanned++
		ex := unscopedCleanupExemptions[rel]

		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, unqErr := strconv.Unquote(lit.Value)
			if unqErr != nil {
				return true
			}
			line := fset.Position(lit.Pos()).Line
			add := func(kind string) {
				offenders = append(offenders, rel+":"+strconv.Itoa(line)+"  "+kind)
			}

			if reDeleteFrom.MatchString(s) {
				if reWhere.MatchString(s) {
					scopedDeletes++
				} else if !ex.delete {
					add("无 WHERE 的 DELETE FROM")
				}
			}
			if reTruncate.MatchString(s) && !ex.truncate {
				add("TRUNCATE")
			}
			if reDropTable.MatchString(s) && !ex.dropTable {
				add("DROP TABLE")
			}
			if reDisableTrigger.MatchString(s) && !ex.disableTrigger {
				add("DISABLE TRIGGER")
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历测试文件失败: %v", err)
	}

	if len(offenders) > 0 {
		t.Fatalf("这些测试里出现了无范围清表（A2：清场只能删本测试创建的数据）：\n%s\n"+
			"改法：DELETE 补 WHERE（按 run_id / proposal_id / capability 等本用例写入的标识收窄）；"+
			"确需豁免须在 unscopedCleanupExemptions 里按类别登记理由，不许整文件豁免。",
			strings.Join(offenders, "\n"))
	}

	// 自证：真扫到了测试文件，也真识别出了成规模的**已收窄** DELETE（本仓库侧
	// 用例的常规形态是 `DELETE FROM ai.x WHERE run_id=$1`）。
	if scanned < 60 {
		t.Fatalf("只扫到 %d 个测试文件（期望 >= 60）—— 扫描根可能走偏，本护栏的「零 offender」不可信", scanned)
	}
	if scopedDeletes < 20 {
		t.Fatalf("只识别出 %d 条带 WHERE 的 DELETE FROM 字面量（期望 >= 20）—— 判据可能失效", scopedDeletes)
	}
	t.Logf("无范围清表守卫：扫描 %d 个测试文件，识别 %d 条带 WHERE 的 DELETE", scanned, scopedDeletes)
}

// cleanupRepoRoot 返回仓根：本文件在 <root>/internal/repoguard/ 下。
func cleanupRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller 失败，无法定位仓根")
	}
	root, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", ".."))
	if err != nil {
		t.Fatalf("解析仓根失败: %v", err)
	}
	return root
}
