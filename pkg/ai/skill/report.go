package skill

// 技能诊断产物的声明与消费对齐（V-40 · I-V40.P4 / E-V40-2 的 agent 腿）。
//
// 契约 owner 是 tellurion-analytics（`internal/analysis/skill_report.go`，口径登记在该仓
// `docs/api-schema.md` §8）：`schema_id=analysis.skill_report`、`schema_version=v1`。那份定义
// 本仓**不持有、也不复制** —— 这里只做两件本仓自己该做的事：
//
//  1. **声明对齐**：技能把 `DiagnosticReport` 置 true 时，`SkillSpec.Output.Fields` 必须
//     逐项声明 analytics `SkillReport` v1 的**无条件必填**信封字段（只引用字段名与类型，
//     见 `ReportOutput`）。声明不一致在 `SkillSpec.Validate` 阶段拒绝，不等到产物回来。
//  2. **消费对齐**：宿主拿到产物后核对**本仓自己拥有的身份坐标** —— 技能身份
//     （`skill_name` / `skill_version`）、执行身份（`run_id`）、执行体（`coordinates.tool`）、
//     参数指纹（`coordinates.params_hash` = `BuildRepro` 的 `ParamsHash`）、以及已登记的
//     数据版本（`coordinates.data_version`）必须与本次 `SkillSpec` / `SkillRun` 一致。
//
// **不做的事**（边界，写死在这里免得后来人扩张）：不判 `schema_id` / `schema_version` 的
// 合法取值、不判 `terminal_state` 词表、不判 `output` 与 `output_hash` 的口径与一致性、
// 不判 `failed` 时 `error` 的必填 —— 那些取值域与条件必填规则归 analytics 的 `Validate`。
// 本仓只保证「产物在说它是本仓这一次执行产出的那份报告」，不替 analytics 判它合格。

import (
	"fmt"
	"sort"

	"tellurion-agent/pkg/ai/diag"
	"tellurion-agent/pkg/ai/tools"
)

// ReportOutput 返回与 analytics `SkillReport` v1 对齐的产物声明。
//
// 只列**无条件必填**的顶层字段（字段名与类型引用 tellurion-analytics:docs/api-schema.md §8）。
// `output` / `output_hash` / `error` 是条件必填（`succeeded` 与 `failed` 的要求不同），
// 写进「所有声明字段都必须产出」的本包产物模型会把合法报告判死；它们的判定归 analytics。
// `coordinates` 的子字段同理由 analytics 判，本仓只核对其中属于本仓的身份坐标
// （见 `validateReportIdentity`）。
func ReportOutput() tools.OutputSchema {
	return tools.OutputSchema{
		Type: "object",
		Description: "analytics SkillReport v1 信封（字段名/类型对齐 tellurion-analytics:docs/api-schema.md §8；" +
			"取值域与条件必填由 analytics 的 Validate 判定）",
		Fields: []tools.OutputField{
			{Name: "schema_id", Type: "string"},
			{Name: "schema_version", Type: "string"},
			{Name: "skill_name", Type: "string"},
			{Name: "skill_version", Type: "string"},
			{Name: "run_id", Type: "string"},
			{Name: "terminal_state", Type: "string"},
			{Name: "coordinates", Type: "object"},
		},
	}
}

// validateReportDeclaration 校验「声明对齐」：诊断产物的产物声明必须与 `ReportOutput` 逐项一致。
//
// 少声明、多声明、类型不符都拒绝：少一项就少一道「产物缺字段即失败」的判据，多一项
// （例如把条件必填的 `output` / `error` 写成无条件必填）会把 analytics 认可的报告判死；
// 两种都是与已发布 schema 的漂移，要在声明期看见。
func (s SkillSpec) validateReportDeclaration() error {
	want := ReportOutput()
	declared := make(map[string]string, len(s.Output.Fields))
	for _, field := range s.Output.Fields {
		declared[field.Name] = field.Type
	}

	// 缺项 / 类型不符按 schema 声明顺序判：同一份坏声明每次得到同一条拒绝原因。
	wanted := make(map[string]struct{}, len(want.Fields))
	for _, field := range want.Fields {
		wanted[field.Name] = struct{}{}
		gotType, ok := declared[field.Name]
		if !ok {
			return specError("字段 SkillSpec.Output.Fields",
				fmt.Sprintf("技能 %q 声明了诊断产物（DiagnosticReport），但产物声明缺少 analytics `SkillReport` v1 的必填字段 %q（类型 %s）",
					s.Name, field.Name, field.Type),
				fmt.Sprintf("在 Output.Fields 里补上 %q（类型 %s）；字段清单引用 tellurion-analytics:docs/api-schema.md §8",
					field.Name, field.Type))
		}
		if gotType != field.Type {
			return specError(fmt.Sprintf("字段 SkillSpec.Output.Fields.%s.Type", field.Name),
				fmt.Sprintf("技能 %q 的产物字段 %q 声明类型 %q，与 analytics `SkillReport` v1 的 %q 不一致",
					s.Name, field.Name, gotType, field.Type),
				fmt.Sprintf("把该字段类型改成 %q（字段清单引用 tellurion-analytics:docs/api-schema.md §8）", field.Type))
		}
	}

	extra := make([]string, 0, len(s.Output.Fields))
	for _, field := range s.Output.Fields {
		if _, ok := wanted[field.Name]; !ok {
			extra = append(extra, field.Name)
		}
	}
	if len(extra) > 0 {
		sort.Strings(extra)
		return specError(fmt.Sprintf("字段 SkillSpec.Output.Fields.%s", extra[0]),
			fmt.Sprintf("技能 %q 的产物声明多出字段 %q —— analytics `SkillReport` v1 没有该字段（`output` / `output_hash` / `error` 是条件必填，由 analytics 判定）",
				s.Name, extra[0]),
			"删掉该字段；诊断产物的条件字段不要写成本仓的必填声明")
	}
	return nil
}

// validateReportIdentity 校验「消费对齐」：诊断产物里的身份坐标必须与本次执行一致。
//
// 只比对本仓拥有的事实：技能身份与版本来自 `SkillSpec`，run 坐标来自 `SkillRun`，执行体
// 来自 `SkillSpec.Tool`，参数指纹来自 `BuildRepro`；`data_version` 只在本次调用**登记了**
// 数据版本时比对（空 = 未登记，本仓不替它补一个值，也不把「未登记」判成漂移）。
// 其余字段（终态、输出与 hash、错误结构）原样留给 analytics。
func (s SkillSpec) validateReportIdentity(run SkillRun, repro Repro, output map[string]interface{}) error {
	if !s.DiagnosticReport {
		return nil
	}

	identity := []struct {
		field  string
		got    string
		want   string
		origin string
	}{
		{"skill_name", reportString(output, "skill_name"), s.Name, "本次调用的技能名"},
		{"skill_version", reportString(output, "skill_version"), s.Version, "本次调用的技能版本"},
		{"run_id", reportString(output, "run_id"), run.RunID, "本次调用的 RunID"},
	}
	for _, item := range identity {
		if item.got != item.want {
			return reportMisaligned(s.Name, "产物字段 "+item.field,
				fmt.Sprintf("产物自述 %q，与%s %q 不一致", item.got, item.origin, item.want),
				fmt.Sprintf("让执行体按本次调用填写 %s=%q 后重试", item.field, item.want))
		}
	}

	// 产物声明保证 coordinates 是 object；这里仍按值取一次，不假定调用方先跑过 Validate。
	coordinates, ok := output["coordinates"].(map[string]interface{})
	if !ok {
		return reportMisaligned(s.Name, "产物字段 coordinates",
			"复现坐标不是对象（analytics `SkillReport` v1 要求 coordinates 是对象）",
			"让执行体返回包含 tool / params_hash / data_version 的 coordinates 对象后重试")
	}
	if got := reportString(coordinates, "tool"); got != s.Tool {
		return reportMisaligned(s.Name, "产物字段 coordinates.tool",
			fmt.Sprintf("产物自述 %q，与本次技能绑定的执行体 %q 不一致", got, s.Tool),
			fmt.Sprintf("让执行体按本次调用填写 coordinates.tool=%q 后重试", s.Tool))
	}
	if got := reportString(coordinates, "params_hash"); got != repro.ParamsHash {
		return reportMisaligned(s.Name, "产物字段 coordinates.params_hash",
			fmt.Sprintf("产物自述 %q，与本次调用的参数指纹 %q 不一致", got, repro.ParamsHash),
			"让执行体填写本仓复现坐标里的 params_hash（即 BuildRepro 的 ParamsHash）后重试")
	}
	if run.DataVersion != "" {
		if got := reportString(coordinates, "data_version"); got != run.DataVersion {
			return reportMisaligned(s.Name, "产物字段 coordinates.data_version",
				fmt.Sprintf("产物自述 %q，与本次调用登记的数据版本 %q 不一致", got, run.DataVersion),
				fmt.Sprintf("让执行体按本次调用填写 coordinates.data_version=%q 后重试", run.DataVersion))
		}
	}
	return nil
}

// reportString 取一个字符串字段；缺失或非字符串按空串返回（随后必然判不一致）。
func reportString(source map[string]interface{}, key string) string {
	value, _ := source[key].(string)
	return value
}

// reportMisaligned 把「产物与本仓执行坐标对不上」折成三要素错误（E-V29-2）。
//
// owner 记上游服务：产物是执行体交回来的，让调用方去改这份产物是找不到人的。
func reportMisaligned(skillName, subject, problem, remedy string) error {
	return diag.WithCause(diag.OwnerUpstream, "skill.validateReportIdentity",
		fmt.Sprintf("技能 %q 的%s", skillName, subject),
		problem, remedy, ErrOutputSchema)
}
