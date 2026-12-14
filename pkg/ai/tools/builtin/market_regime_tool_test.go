package builtin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tellurion-agent/pkg/ai/tools"
)

// ═══════════════════════════════════════════════════════════════════════
//  Mock implementation
// ═══════════════════════════════════════════════════════════════════════

// mockRegimeClient satisfies RegimeClient for testing. It records the
// (symbol, startDate, endDate) triple it received and returns a preset
// regime/error. The HTTP shape itself is covered in pkg/ai/client.
type mockRegimeClient struct {
	regime   *domain.MarketRegime
	err      error
	gotCtx   context.Context
	gotSym   string
	gotStart string
	gotEnd   string
	calls    int
}

func (m *mockRegimeClient) DetectRegime(ctx context.Context, symbol, startDate, endDate string) (*domain.MarketRegime, error) {
	m.calls++
	m.gotCtx = ctx
	m.gotSym = symbol
	m.gotStart = startDate
	m.gotEnd = endDate
	if m.err != nil {
		return nil, m.err
	}
	return m.regime, nil
}

func defaultRegime() *domain.MarketRegime {
	return &domain.MarketRegime{
		Trend:      "bull",
		Volatility: "medium",
		Sentiment:  f64ptr(0.5),
		Timestamp:  time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
	}
}

// f64ptr 取地址，用于三态字段（AD-9：nil = 未计算，0 = 中性）。
func f64ptr(v float64) *float64 { return &v }

func newMarketRegimeTool(regime *mockRegimeClient) *GetMarketRegimeTool {
	if regime == nil {
		regime = &mockRegimeClient{regime: defaultRegime()}
	}
	return NewGetMarketRegimeTool(regime)
}

// ═══════════════════════════════════════════════════════════════════════
//  Identity tests (Name / Description / Parameters / OutputSchema)
// ═══════════════════════════════════════════════════════════════════════

func TestGetMarketRegimeTool_Name(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	assert.Equal(t, "get_market_regime", tool.Name())
}

func TestGetMarketRegimeTool_Description(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	desc := tool.Description()
	assert.Contains(t, desc, "regime")
	for _, trend := range []string{"bull", "bear", "sideways"} {
		assert.Contains(t, desc, trend, "描述必须写明三值，不能只教旧口径")
	}
	assert.NotContains(t, desc, "Uses moving-average crossover",
		"工具只透传服务端判定，不再教本地算法口径")
}

func TestGetMarketRegimeTool_Parameters(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	params := tool.Parameters()
	require.Len(t, params, 3)

	// start_date — required
	assert.Equal(t, "start_date", params[0].Name)
	assert.Equal(t, "string", params[0].Type)
	assert.True(t, params[0].Required)

	// end_date — required
	assert.Equal(t, "end_date", params[1].Name)
	assert.Equal(t, "string", params[1].Type)
	assert.True(t, params[1].Required)

	// symbol — optional with default
	assert.Equal(t, "symbol", params[2].Name)
	assert.Equal(t, "string", params[2].Type)
	assert.False(t, params[2].Required)
	assert.Equal(t, DefaultMarketRegimeSymbol, params[2].Default)
}

func TestGetMarketRegimeTool_OutputSchema(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	schema := tool.OutputSchema()
	assert.Equal(t, "object", schema.Type)
	// QT-17 S3-c-1: bars_analyzed 已移除（端点不回报 bar 数，不印没量过的数字）。
	assert.Len(t, schema.Fields, 7)

	fieldNames := make(map[string]bool, len(schema.Fields))
	for _, f := range schema.Fields {
		fieldNames[f.Name] = true
	}
	expectedFields := []string{
		"symbol", "start_date", "end_date",
		"trend", "volatility", "sentiment", "as_of",
	}
	for _, name := range expectedFields {
		assert.True(t, fieldNames[name], "schema should include field %q", name)
	}
	assert.False(t, fieldNames["bars_analyzed"], "bars_analyzed 不再存在（未量过的数字不进输出）")
}

// ═══════════════════════════════════════════════════════════════════════
//  Constructor nil-panic tests
// ═══════════════════════════════════════════════════════════════════════

func TestNewGetMarketRegimeTool_NilClientPanics(t *testing.T) {
	assert.Panics(t, func() {
		NewGetMarketRegimeTool(nil)
	})
}

// ═══════════════════════════════════════════════════════════════════════
//  Execute — happy paths
// ═══════════════════════════════════════════════════════════════════════

func TestGetMarketRegimeTool_Execute_DefaultSymbol(t *testing.T) {
	regime := &mockRegimeClient{regime: &domain.MarketRegime{
		Trend:      "bull",
		Volatility: "low",
		Sentiment:  f64ptr(0.7),
		Timestamp:  time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
	}}
	tool := NewGetMarketRegimeTool(regime)

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024-06-01",
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	// The client is called with the default symbol and the caller's range.
	assert.Equal(t, DefaultMarketRegimeSymbol, regime.gotSym)
	assert.Equal(t, "2023-01-01", regime.gotStart)
	assert.Equal(t, "2024-06-01", regime.gotEnd)

	res, ok := result.(*marketRegimeResult)
	require.True(t, ok)
	assert.Equal(t, DefaultMarketRegimeSymbol, res.Symbol)
	assert.Equal(t, "2023-01-01", res.StartDate)
	assert.Equal(t, "2024-06-01", res.EndDate)
	assert.Equal(t, "bull", res.Trend)
	assert.Equal(t, "low", res.Volatility)
	require.NotNil(t, res.Sentiment, "上游算了 sentiment ⇒ 结果里必须是值")
	assert.Equal(t, 0.7, *res.Sentiment)
	assert.Equal(t, time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC), res.AsOf)
}

func TestGetMarketRegimeTool_Execute_CustomSymbol(t *testing.T) {
	regime := &mockRegimeClient{regime: &domain.MarketRegime{Trend: "bear"}}
	tool := NewGetMarketRegimeTool(regime)

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024-01-01",
		"symbol":     "600000.SH",
	})
	require.NoError(t, err)

	res := result.(*marketRegimeResult)
	assert.Equal(t, "600000.SH", res.Symbol)
	assert.Equal(t, "600000.SH", regime.gotSym)
	assert.Equal(t, "bear", res.Trend)
}

func TestGetMarketRegimeTool_Execute_TrendValues(t *testing.T) {
	for _, trend := range []string{"bull", "bear", "sideways"} {
		t.Run(trend, func(t *testing.T) {
			regime := &mockRegimeClient{regime: &domain.MarketRegime{Trend: trend}}
			tool := NewGetMarketRegimeTool(regime)

			result, err := tool.Execute(context.Background(), map[string]interface{}{
				"start_date": "2023-01-01",
				"end_date":   "2024-01-01",
			})
			require.NoError(t, err)
			assert.Equal(t, trend, result.(*marketRegimeResult).Trend)
		})
	}
}

func TestGetMarketRegimeTool_Execute_VolatilityLevels(t *testing.T) {
	for _, vol := range []string{"low", "medium", "high"} {
		t.Run(vol, func(t *testing.T) {
			regime := &mockRegimeClient{regime: &domain.MarketRegime{Volatility: vol}}
			tool := NewGetMarketRegimeTool(regime)

			result, err := tool.Execute(context.Background(), map[string]interface{}{
				"start_date": "2023-01-01",
				"end_date":   "2024-01-01",
			})
			require.NoError(t, err)
			assert.Equal(t, vol, result.(*marketRegimeResult).Volatility)
		})
	}
}

func TestGetMarketRegimeTool_Execute_SentimentRange(t *testing.T) {
	// Sentiment is [-1.0, 1.0] — verify extreme values pass through.
	// AD-9：0 是「中性」而不是「没有值」，所以 0 也必须原样透传成非 nil 的 0。
	for _, s := range []float64{-1.0, 0.0, 0.5, 1.0} {
		regime := &mockRegimeClient{regime: &domain.MarketRegime{Sentiment: f64ptr(s)}}
		tool := NewGetMarketRegimeTool(regime)

		result, err := tool.Execute(context.Background(), map[string]interface{}{
			"start_date": "2023-01-01",
			"end_date":   "2024-01-01",
		})
		require.NoError(t, err)
		got := result.(*marketRegimeResult).Sentiment
		require.NotNil(t, got, "s=%v 时应为值（0 不能被当成未提供）", s)
		assert.Equal(t, s, *got)
	}
}

// TestGetMarketRegimeTool_SentimentTriState 钉 AD-9 的三态在产物上的表现：
// nil ⇒ 结果不带 sentiment 键（未计算）；0 ⇒ 带 0（中性）；非 0 ⇒ 带原值。
// 判据看的是 JSON 形状，因为消费方（LLM/UI）看到的就是它。
func TestGetMarketRegimeTool_SentimentTriState(t *testing.T) {
	cases := []struct {
		name      string
		sentiment *float64
		wantKey   bool
		wantValue float64
	}{
		{"未计算 ⇒ 键省略", nil, false, 0},
		{"中性 ⇒ 带 0", f64ptr(0), true, 0},
		{"正值 ⇒ 原样透传", f64ptr(0.42), true, 0.42},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			regime := &mockRegimeClient{regime: &domain.MarketRegime{
				Trend: "bull", Volatility: "low", Sentiment: tc.sentiment,
				Timestamp: time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
			}}
			result, err := NewGetMarketRegimeTool(regime).Execute(context.Background(), map[string]interface{}{
				"start_date": "2023-01-01",
				"end_date":   "2024-01-01",
			})
			require.NoError(t, err)

			raw, err := json.Marshal(result)
			require.NoError(t, err)
			var body map[string]any
			require.NoError(t, json.Unmarshal(raw, &body))

			got, present := body["sentiment"]
			assert.Equal(t, tc.wantKey, present, "JSON: %s", raw)
			if tc.wantKey {
				assert.Equal(t, tc.wantValue, got, "JSON: %s", raw)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════════════
//  Golden samples — tri-state status (X-AGENT-REGIME-SAMPLE-STALE)
// ═══════════════════════════════════════════════════════════════════════

// regimeSampleStatus 是登记样例的状态三值。样例不是「要么可用要么不存在」：
//   - valid：在现行判定口径下采到的样例，可以当对拍基准；
//   - stale：口径已过期（DD-10 之前 trend 恒为 sideways），只能留作证据，
//     不得再当有效期望；
//   - undecidable：缺 provenance（trend / as_of / 区间），无法判断口径新旧。
//
// 「不可判」与「有效」必须分开：把缺字段的样例当有效，等于替服务端编一个
// 它没给过的结论。
type regimeSampleStatus string

const (
	regimeSampleValid       regimeSampleStatus = "valid"
	regimeSampleStale       regimeSampleStatus = "stale"
	regimeSampleUndecidable regimeSampleStatus = "undecidable"
)

// regimeCaliberSince 是 DD-10（CORE-REGIME-TREND-SLOPE-SIGN）修正趋势斜率取窗
// 方向的落地日。早于该日采到的样例来自「trend 恒为 sideways」的旧口径：字段
// 本身自洽，mock 夹具不会因此变红，但拿它当有效期望就是在教旧口径。
var regimeCaliberSince = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// knownRegimeTrends 是服务端唯一会返回的三个趋势值。
var knownRegimeTrends = map[string]bool{"bull": true, "bear": true, "sideways": true}

// regimeSample 是一条登记样例：服务端判定字段 + 采到它的区间（provenance）。
// 状态由字段本身推导（见 status），不是外部手填的标签 —— 手填标签会漂移。
type regimeSample struct {
	name      string
	regime    *domain.MarketRegime
	startDate string
	endDate   string
}

// status 把样例归到三值之一：
//   - 缺 trend / trend 不在三值内 / 缺 as_of / 缺区间 ⇒ undecidable（判不了口径）；
//   - as_of 早于现行口径落地日 ⇒ stale（旧口径的样例）；
//   - 其余 ⇒ valid。
func (s regimeSample) status() regimeSampleStatus {
	if s.regime == nil || !knownRegimeTrends[s.regime.Trend] ||
		s.regime.Timestamp.IsZero() || s.startDate == "" || s.endDate == "" {
		return regimeSampleUndecidable
	}
	if s.regime.Timestamp.Before(regimeCaliberSince) {
		return regimeSampleStale
	}
	return regimeSampleValid
}

// validRegimeGolden 是「拿样例当对拍基准」的唯一入口：非 valid 一律拒绝。
// 过期（旧口径）与不可判（缺字段）都不许伪装成有效期望。
func validRegimeGolden(s regimeSample) error {
	switch s.status() {
	case regimeSampleValid:
		return nil
	case regimeSampleStale:
		return fmt.Errorf("样例 %q 采于 %s 之前，属 trend 恒为 sideways 的旧口径，不能当有效期望",
			s.name, regimeCaliberSince.Format("2006-01-02"))
	default:
		return fmt.Errorf("样例 %q 缺 trend / as_of / 区间，口径不可判，不能当有效期望", s.name)
	}
}

// regimeGoldenSamples 是登记在案的样例表，三态各至少一条。
func regimeGoldenSamples() []regimeSample {
	// as_of 是服务端完成判定的时间戳（core 侧 time.Now()），因此也代表样例的
	// 采集时点：早于现行口径落地日 ⇒ 旧口径。
	validAsOf := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	return []regimeSample{
		{
			// 旧口径样例（S3-c-1 登记）：250 根、日期 2024-01-01 起逐日、
			// close = 100+i 的单边上行，DD-10 之前被判为 sideways。留作「旧口径
			// 长什么样」的证据，不再作为期望值。
			name: "legacy-sideways-pre-dd10",
			regime: &domain.MarketRegime{
				Trend: "sideways", Volatility: "low",
				Sentiment: f64ptr(0.3220913107511046),
				Timestamp: time.Date(2024, 9, 7, 0, 0, 0, 0, time.UTC),
			},
			startDate: "2024-01-01",
			endDate:   "2024-09-06",
		},
		{
			// 缺 as_of：没有服务端判定时间，无法判断口径新旧。
			name:      "missing-as-of",
			regime:    &domain.MarketRegime{Trend: "bull", Volatility: "low"},
			startDate: "2024-01-01",
			endDate:   "2024-09-06",
		},
		{
			// 缺 trend：服务端没给趋势，不能替它补一个。
			name:      "missing-trend",
			regime:    &domain.MarketRegime{Volatility: "high", Timestamp: validAsOf},
			startDate: "2025-01-01",
			endDate:   "2025-06-30",
		},
		{
			name: "current-bull",
			regime: &domain.MarketRegime{
				Trend: "bull", Volatility: "medium",
				Sentiment: f64ptr(0.62), Timestamp: validAsOf,
			},
			startDate: "2025-01-01",
			endDate:   "2025-06-30",
		},
		{
			name: "current-bear",
			regime: &domain.MarketRegime{
				Trend: "bear", Volatility: "high",
				Sentiment: f64ptr(-0.48), Timestamp: validAsOf,
			},
			startDate: "2025-07-01",
			endDate:   "2025-12-31",
		},
		{
			name: "current-sideways",
			regime: &domain.MarketRegime{
				Trend: "sideways", Volatility: "low",
				Sentiment: f64ptr(0.01), Timestamp: validAsOf,
			},
			startDate: "2025-03-01",
			endDate:   "2025-08-31",
		},
	}
}

// TestRegimeGoldenSamples_TriState 覆盖样例状态三态：旧口径 ⇒ stale、
// 缺 provenance ⇒ undecidable、现行口径 ⇒ valid。
func TestRegimeGoldenSamples_TriState(t *testing.T) {
	want := map[string]regimeSampleStatus{
		"legacy-sideways-pre-dd10": regimeSampleStale,
		"missing-as-of":            regimeSampleUndecidable,
		"missing-trend":            regimeSampleUndecidable,
		"current-bull":             regimeSampleValid,
		"current-bear":             regimeSampleValid,
		"current-sideways":         regimeSampleValid,
	}
	for _, s := range regimeGoldenSamples() {
		t.Run(s.name, func(t *testing.T) {
			expected, ok := want[s.name]
			require.True(t, ok, "样例 %q 未登记期望状态", s.name)
			assert.Equal(t, expected, s.status())
		})
	}
}

// TestRegimeGoldenSamples_StaleOrUndecidableRejected 钉住「不许把过期或缺失
// 样例伪装成有效」：对拍入口只放行 valid，其余逐个被拒并说明原因。
func TestRegimeGoldenSamples_StaleOrUndecidableRejected(t *testing.T) {
	valid := 0
	for _, s := range regimeGoldenSamples() {
		err := validRegimeGolden(s)
		if s.status() == regimeSampleValid {
			valid++
			assert.NoError(t, err, "样例 %q 是现行口径，应可当期望", s.name)
			continue
		}
		require.Error(t, err, "样例 %q 状态 %s，不能当有效期望", s.name, s.status())
	}
	require.NotZero(t, valid, "样例表里必须至少有一条现行口径的有效样例")
}

// TestGetMarketRegimeTool_GoldenSamplesPassThrough 是 S3-c-1 的对拍腿：
// 工具已不参与 regime 计算，只把服务端的结果逐字段透传。样例覆盖 bull / bear /
// sideways 三值，钉「除 provenance 外，工具不添加/不修改任何 regime 字段」。
func TestGetMarketRegimeTool_GoldenSamplesPassThrough(t *testing.T) {
	var trends []string
	for _, s := range regimeGoldenSamples() {
		if s.status() != regimeSampleValid {
			continue
		}
		t.Run(s.name, func(t *testing.T) {
			require.NoError(t, validRegimeGolden(s))
			regime := &mockRegimeClient{regime: s.regime}
			tool := NewGetMarketRegimeTool(regime)

			result, err := tool.Execute(context.Background(), map[string]interface{}{
				"start_date": s.startDate,
				"end_date":   s.endDate,
				"symbol":     "000300.SH",
			})
			require.NoError(t, err)

			res := result.(*marketRegimeResult)
			assert.Equal(t, s.regime.Trend, res.Trend)
			assert.Equal(t, s.regime.Volatility, res.Volatility)
			require.NotNil(t, res.Sentiment)
			assert.Equal(t, *s.regime.Sentiment, *res.Sentiment)
			assert.Equal(t, s.regime.Timestamp, res.AsOf)
			assert.Equal(t, "000300.SH", res.Symbol)
			assert.Equal(t, s.startDate, res.StartDate)
			assert.Equal(t, s.endDate, res.EndDate)
		})
		trends = append(trends, s.regime.Trend)
	}
	// 「补一条 bull/bear 的样例」要落到实处：三值各至少一条有效样例。
	for _, want := range []string{"bull", "bear", "sideways"} {
		assert.Contains(t, trends, want, "缺少 %s 的有效样例", want)
	}
}

// ═══════════════════════════════════════════════════════════════════════
//  Execute — argument validation errors
// ═══════════════════════════════════════════════════════════════════════

func TestGetMarketRegimeTool_Execute_MissingStartDate(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"end_date": "2024-01-01",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, tools.ErrInvalidArgs))
}

func TestGetMarketRegimeTool_Execute_MissingEndDate(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, tools.ErrInvalidArgs))
}

func TestGetMarketRegimeTool_Execute_EmptyStartDate(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "",
		"end_date":   "2024-01-01",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, tools.ErrInvalidArgs))
}

func TestGetMarketRegimeTool_Execute_WrongTypeStartDate(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": 20230101,
		"end_date":   "2024-01-01",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, tools.ErrInvalidArgs))
}

func TestGetMarketRegimeTool_Execute_WrongTypeSymbol(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024-01-01",
		"symbol":     123,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, tools.ErrInvalidArgs))
}

func TestGetMarketRegimeTool_Execute_InvalidDateFormat(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "not-a-date",
		"end_date":   "2024-01-01",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "start_date")
	assert.Contains(t, err.Error(), "YYYY-MM-DD")
}

func TestGetMarketRegimeTool_Execute_InvalidDateFormatEnd(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024/01/01",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "end_date")
	assert.Contains(t, err.Error(), "YYYY-MM-DD")
}

func TestGetMarketRegimeTool_Execute_StartAfterEnd(t *testing.T) {
	tool := newMarketRegimeTool(nil)
	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2024-06-01",
		"end_date":   "2023-01-01",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "must not be after")
}

func TestGetMarketRegimeTool_Execute_EmptyStringSymbol(t *testing.T) {
	// Empty string symbol should fall back to default.
	regime := &mockRegimeClient{regime: &domain.MarketRegime{}}
	tool := NewGetMarketRegimeTool(regime)

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024-01-01",
		"symbol":     "",
	})
	require.NoError(t, err)
	assert.Equal(t, DefaultMarketRegimeSymbol, regime.gotSym)
}

// ═══════════════════════════════════════════════════════════════════════
//  Execute — downstream errors
// ═══════════════════════════════════════════════════════════════════════

func TestGetMarketRegimeTool_Execute_DetectError(t *testing.T) {
	// Simulate core's "no OHLCV rows" (404) / "insufficient bars" errors —
	// both must surface through the tool unchanged.
	detectErr := errors.New("no OHLCV rows for symbol \"999999.SH\" between 2023-01-01 and 2024-01-01")
	regime := &mockRegimeClient{err: detectErr}
	tool := NewGetMarketRegimeTool(regime)

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024-01-01",
		"symbol":     "999999.SH",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "detect regime")
	assert.Contains(t, err.Error(), "999999.SH")
	assert.Contains(t, err.Error(), "no OHLCV rows")
}

func TestGetMarketRegimeTool_Execute_ClientNotCalledOnValidationError(t *testing.T) {
	regime := &mockRegimeClient{regime: &domain.MarketRegime{}}
	tool := NewGetMarketRegimeTool(regime)

	_, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2024-06-01",
		"end_date":   "2023-01-01",
	})
	require.Error(t, err)
	assert.Zero(t, regime.calls, "参数不合法时不该发请求")
}

// ═══════════════════════════════════════════════════════════════════════
//  Helper function tests
// ═══════════════════════════════════════════════════════════════════════

func TestValidateDateFormat_Valid(t *testing.T) {
	assert.NoError(t, validateDateFormat("2024-01-01"))
	assert.NoError(t, validateDateFormat("2024-12-31"))
	assert.NoError(t, validateDateFormat("2023-06-15"))
}

func TestValidateDateFormat_Invalid(t *testing.T) {
	assert.Error(t, validateDateFormat("not-a-date"))
	assert.Error(t, validateDateFormat("2024/01/01"))
	assert.Error(t, validateDateFormat("20240101"))
	assert.Error(t, validateDateFormat("2024-13-01")) // month 13
	assert.Error(t, validateDateFormat("2024-01-32")) // day 32
	assert.Error(t, validateDateFormat(""))
}

// ═══════════════════════════════════════════════════════════════════════
//  Integration tests
// ═══════════════════════════════════════════════════════════════════════

func TestGetMarketRegimeTool_RegisterInRegistry(t *testing.T) {
	reg := tools.NewRegistry()
	tool := newMarketRegimeTool(nil)
	require.NoError(t, reg.Register(tool))

	// Verify it's discoverable.
	listed := reg.List()
	found := false
	for _, t := range listed {
		if t.Name == "get_market_regime" {
			found = true
			break
		}
	}
	assert.True(t, found, "get_market_regime should be in registry")
}

func TestGetMarketRegimeTool_JSONMarshalable(t *testing.T) {
	regime := &mockRegimeClient{regime: &domain.MarketRegime{
		Trend:      "bull",
		Volatility: "high",
		Sentiment:  f64ptr(0.85),
		Timestamp:  time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
	}}
	tool := NewGetMarketRegimeTool(regime)

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024-06-01",
	})
	require.NoError(t, err)

	data, err := json.Marshal(result)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	// Verify key JSON fields are present.
	var m map[string]interface{}
	require.NoError(t, json.Unmarshal(data, &m))
	assert.Equal(t, "bull", m["trend"])
	assert.Equal(t, "high", m["volatility"])
	assert.Equal(t, "000300.SH", m["symbol"])
	_, hasBars := m["bars_analyzed"]
	assert.False(t, hasBars, "输出里不该有 bars_analyzed")
}

// testCtxKey 是测试专用 context key 类型，避免用内建 string 作 key（SA1029）。
type testCtxKey struct{}

func TestGetMarketRegimeTool_ContextPropagatedToClient(t *testing.T) {
	regime := &mockRegimeClient{regime: &domain.MarketRegime{}}
	tool := NewGetMarketRegimeTool(regime)

	ctx := context.WithValue(context.Background(), testCtxKey{}, "testval")
	_, err := tool.Execute(ctx, map[string]interface{}{
		"start_date": "2023-01-01",
		"end_date":   "2024-01-01",
	})
	require.NoError(t, err)
	assert.Equal(t, ctx, regime.gotCtx)
}
