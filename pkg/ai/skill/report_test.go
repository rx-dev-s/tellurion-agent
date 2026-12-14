package skill

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion-agent/pkg/ai/diag"
	"tellurion-agent/pkg/ai/tools"
	"tellurion-agent/pkg/aistore"
)

// 本文件钉住 I-V40.P4 / E-V40-2 的 agent 腿：技能产物声明与 analytics 已发布的
// `SkillReport` v1 对齐（字段名 + 类型），且消费侧核对产物里的身份坐标与本次
// 执行一致。取值域（schema id/version、终态词表、output 与 hash 口径、error 必填）
// 归 analytics 的 `Validate`，本文件的用例**不**替它判。

// reportSpec 是「产物是诊断报告」的技能夹具：执行体沿用具名的 backtest.run
// （工具名必须在副作用表里非 admin 级），技能身份与 baseSpec 区分开。
func reportSpec() SkillSpec {
	spec := baseSpec()
	spec.Name = "diagnostic_report"
	spec.Output = ReportOutput()
	spec.DiagnosticReport = true
	return spec
}

func reportRun() SkillRun {
	run := baseRun()
	run.SkillName = "diagnostic_report"
	return run
}

// reportPayload 造一份与本次调用自洽的诊断产物（含 analytics 的条件字段 output，
// 它不在本仓的必填声明里 —— 产物可以多字段，声明不能）。
func reportPayload(t *testing.T, spec SkillSpec, run SkillRun) map[string]interface{} {
	t.Helper()
	args, err := spec.composeArgs(run.Inputs)
	require.NoError(t, err)
	repro, err := BuildRepro(spec, run, args)
	require.NoError(t, err)
	return map[string]interface{}{
		"schema_id":      "analysis.skill_report",
		"schema_version": "v1",
		"skill_name":     spec.Name,
		"skill_version":  spec.Version,
		"run_id":         run.RunID,
		"terminal_state": "succeeded",
		"output":         map[string]interface{}{"ic": 0.12},
		"coordinates": map[string]interface{}{
			"tool":         spec.Tool,
			"params_hash":  repro.ParamsHash,
			"data_version": run.DataVersion,
		},
	}
}

func TestReportOutputMatchesPublishedSchema(t *testing.T) {
	// 跨仓锚点：analytics 升 `SkillReport` 版本时必须在这里同批改，不允许悄悄漂移。
	// 只锚字段名与类型（取值域在 analytics 仓）。
	want := []tools.OutputField{
		{Name: "schema_id", Type: "string"},
		{Name: "schema_version", Type: "string"},
		{Name: "skill_name", Type: "string"},
		{Name: "skill_version", Type: "string"},
		{Name: "run_id", Type: "string"},
		{Name: "terminal_state", Type: "string"},
		{Name: "coordinates", Type: "object"},
	}
	got := ReportOutput()
	require.Equal(t, "object", got.Type)
	require.Len(t, got.Fields, len(want), "必填信封字段数量必须与 analytics `SkillReport` v1 一致")
	for i, field := range want {
		assert.Equal(t, field.Name, got.Fields[i].Name)
		assert.Equal(t, field.Type, got.Fields[i].Type)
	}
	// 条件必填字段不进声明：本包的产物模型是「声明了就必须产出」，写进来会把
	// analytics 认可的合法报告（failed 且无 output / succeeded 且只给 hash）判死。
	for _, name := range []string{"output", "output_hash", "error"} {
		for _, field := range got.Fields {
			assert.NotEqual(t, name, field.Name, "%q 是条件必填字段，由 analytics 判定", name)
		}
	}
}

func TestSkillReportDeclarationAlignment(t *testing.T) {
	t.Run("对齐声明通过", func(t *testing.T) {
		require.NoError(t, reportSpec().Validate())
	})

	t.Run("非诊断技能不按报告 schema 约束", func(t *testing.T) {
		spec := baseSpec()
		require.False(t, spec.DiagnosticReport)
		require.NoError(t, spec.Validate())
	})

	t.Run("缺必填字段 ⇒ 拒绝并点名", func(t *testing.T) {
		spec := reportSpec()
		spec.Output = tools.OutputSchema{Type: "object", Fields: []tools.OutputField{
			{Name: "schema_id", Type: "string"},
			{Name: "schema_version", Type: "string"},
			{Name: "skill_name", Type: "string"},
			{Name: "skill_version", Type: "string"},
			// run_id 缺失
			{Name: "terminal_state", Type: "string"},
			{Name: "coordinates", Type: "object"},
		}}
		err := spec.Validate()
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrInvalidSpec))
		assert.Contains(t, err.Error(), "run_id")
		assert.NoError(t, diag.Validate(err), "声明拒绝必须带三要素")
	})

	t.Run("字段类型不符 ⇒ 拒绝并点名", func(t *testing.T) {
		spec := reportSpec()
		spec.Output.Fields[6].Type = "string" // coordinates
		err := spec.Validate()
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrInvalidSpec))
		assert.Contains(t, err.Error(), "coordinates")
		assert.NoError(t, diag.Validate(err))
	})

	t.Run("多声明条件字段 ⇒ 拒绝（不许把条件必填写成无条件必填）", func(t *testing.T) {
		spec := reportSpec()
		spec.Output.Fields = append(spec.Output.Fields, tools.OutputField{Name: "output_hash", Type: "string"})
		err := spec.Validate()
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrInvalidSpec))
		assert.Contains(t, err.Error(), "output_hash")
		assert.NoError(t, diag.Validate(err))
	})
}

func TestSkillRunHost_DiagnosticReport(t *testing.T) {
	invoke := func(t *testing.T, spec SkillSpec, run SkillRun, result interface{}) (*SkillResult, *fakeSink, *fakeTool, error) {
		t.Helper()
		reg, tool := newRegistry(t)
		tool.result = result
		sink := &fakeSink{}
		host, err := NewHost(reg, sink)
		require.NoError(t, err)
		res, callErr := host.Invoke(context.Background(), spec, run)
		return res, sink, tool, callErr
	}

	t.Run("身份坐标一致 ⇒ 交付并记 ok", func(t *testing.T) {
		spec, run := reportSpec(), reportRun()
		res, sink, tool, err := invoke(t, spec, run, reportPayload(t, spec, run))
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, tool.calls)
		assert.Equal(t, "analysis.skill_report", res.Output["schema_id"])
		require.Len(t, sink.records, 1)
		assert.Equal(t, aistore.SkillOutcomeOK, sink.records[0].Outcome)
	})

	t.Run("产物身份与本次执行不一致 ⇒ output_invalid", func(t *testing.T) {
		cases := []struct {
			name string
			mut  func(map[string]interface{})
		}{
			{"skill_name", func(p map[string]interface{}) { p["skill_name"] = "other_skill" }},
			{"skill_version", func(p map[string]interface{}) { p["skill_version"] = "0.9.0" }},
			{"run_id", func(p map[string]interface{}) { p["run_id"] = "run-other" }},
			{"coordinates.tool", func(p map[string]interface{}) {
				p["coordinates"].(map[string]interface{})["tool"] = "another.tool"
			}},
			{"coordinates.params_hash", func(p map[string]interface{}) {
				p["coordinates"].(map[string]interface{})["params_hash"] = "deadbeef"
			}},
			{"coordinates.data_version", func(p map[string]interface{}) {
				p["coordinates"].(map[string]interface{})["data_version"] = "ds-other"
			}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				spec, run := reportSpec(), reportRun()
				payload := reportPayload(t, spec, run)
				c.mut(payload)
				_, sink, tool, err := invoke(t, spec, run, payload)
				require.Error(t, err)
				assert.True(t, errors.Is(err, ErrOutputSchema), "身份漂移按产物不合声明分类：%v", err)
				assert.Contains(t, err.Error(), c.name)
				assert.NoError(t, diag.Validate(err), "身份拒绝必须带三要素")
				assert.Equal(t, 1, tool.calls, "产物回来了才核对身份：工具已执行是事实，不掩盖")
				require.Len(t, sink.records, 1)
				assert.Equal(t, aistore.SkillOutcomeOutputInvalid, sink.records[0].Outcome)
			})
		}
	})

	t.Run("未登记数据版本时不替它判漂移", func(t *testing.T) {
		spec, run := reportSpec(), reportRun()
		run.DataVersion = ""
		payload := reportPayload(t, spec, run)
		payload["coordinates"].(map[string]interface{})["data_version"] = "ds-upstream"
		_, _, _, err := invoke(t, spec, run, payload)
		require.NoError(t, err)
	})

	t.Run("非诊断技能不做身份核对", func(t *testing.T) {
		spec, run := baseSpec(), baseRun()
		payload := map[string]interface{}{
			"total_return": 0.12,
			"total_trades": 34,
			"skill_name":   "别的技能",
			"run_id":       "run-other",
		}
		_, _, _, err := invoke(t, spec, run, payload)
		require.NoError(t, err)
	})
}
