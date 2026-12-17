package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestVocabulariesClosed(t *testing.T) {
	// 终态与失败分类是写进证据文件的稳定字符串；这里同时钉住「词表里有的都可达」
	// 与「代码里用的都在词表里」，防止将来新增分支时拼出一个词表外的新词。
	terminals := []string{termCompleted, termRejected, termCancelled, termFailed,
		termInterrupted, termTimeout, termNotExecuted, termUnknown}
	for _, s := range terminals {
		if !terminalStates[s] || s == "" {
			t.Errorf("终态 %q 不在词表里", s)
		}
	}
	classes := []string{failNone, failNotExecuted, failStartRejected, failAuthRejected,
		failAuthUnavailable, failServiceUnavailable, failRateLimited, failUpstreamError,
		failTransport, failTimeout, failCommitteeRejected, failRunFailed, failCancelled,
		failInterrupted, failAdmissionNotConvened, failDriverError, failUnclassified,
		failEnvironment}
	for _, c := range classes {
		if !failureClasses[c] || c == "" {
			t.Errorf("失败分类 %q 不在词表里", c)
		}
	}
	if len(terminalStates) != len(terminals) || len(failureClasses) != len(classes) {
		t.Fatalf("词表里有未登记进本测试的值: terminal=%d/%d failure=%d/%d",
			len(terminalStates), len(terminals), len(failureClasses), len(classes))
	}
	// classifyRound 只允许三种归类。
	r := roundRecord{Terminal: termCompleted, FailureClass: failNone}
	if got := classifyRound(r); got != "success" {
		t.Fatalf("completed+none 应归成功，实际 %s", got)
	}
	r = roundRecord{Terminal: termNotExecuted, FailureClass: failNotExecuted}
	if got := classifyRound(r); got != "not_executed" {
		t.Fatalf("not_executed 应归未执行，实际 %s", got)
	}
	r = roundRecord{Terminal: termTimeout, FailureClass: failTimeout}
	if got := classifyRound(r); got != "failure" {
		t.Fatalf("timeout 应归失败，实际 %s", got)
	}
}

func TestValidateOptions(t *testing.T) {
	base := func() options {
		return options{
			Mode: modeDryRun, Phase: phasePreRun, Rounds: 10, Strategy: "tpe",
			MaxTries: 5, PollInterval: 1, RoundTimeout: 1,
		}
	}
	t.Run("未知模式", func(t *testing.T) {
		o := base()
		o.Mode = "prod"
		if err := validateOptions(&o); err == nil {
			t.Fatal("未知 mode 必须拒绝")
		}
	})
	t.Run("未知策略", func(t *testing.T) {
		o := base()
		o.Strategy = "ga"
		if err := validateOptions(&o); err == nil {
			t.Fatal("未知 strategy 必须拒绝")
		}
	})
	t.Run("轮数为零", func(t *testing.T) {
		o := base()
		o.Rounds = 0
		if err := validateOptions(&o); err == nil {
			t.Fatal("rounds=0 必须拒绝")
		}
	})
	t.Run("证据轮不足 100", func(t *testing.T) {
		o := base()
		o.Mode, o.Phase, o.Rounds, o.BaseURL, o.DatasetPath = modeLive, phaseEvidence, 99, "http://x", "d.json"
		err := validateOptions(&o)
		if err == nil || !strings.Contains(err.Error(), "100") {
			t.Fatalf("证据轮 <100 必须拒绝并点名 100，实际 %v", err)
		}
	})
	t.Run("live 缺 base-url", func(t *testing.T) {
		o := base()
		o.Mode, o.DatasetPath = modeLive, "d.json"
		if err := validateOptions(&o); err == nil {
			t.Fatal("live 缺 base-url 必须拒绝")
		}
	})
	t.Run("live 缺 dataset 不在参数期硬失败（用于写 blocked）", func(t *testing.T) {
		o := base()
		o.Mode, o.BaseURL = modeLive, "http://x"
		if err := validateOptions(&o); err != nil {
			t.Fatalf("live 缺 dataset 应留给 blocked 报告，不应参数期拒绝: %v", err)
		}
		if ds, err := resolveDataset(o); err != nil || ds.SHA256 != "" || ds.Ref != "<unavailable>" {
			t.Fatalf("缺数据集身份应显式不可用: %+v %v", ds, err)
		}
	})
	t.Run("区间只给一半", func(t *testing.T) {
		o := base()
		o.StartDate = "2026-01-01"
		if err := validateOptions(&o); err == nil {
			t.Fatal("只给 start-date 必须拒绝")
		}
	})
	t.Run("合法", func(t *testing.T) {
		o := base()
		if err := validateOptions(&o); err != nil {
			t.Fatalf("合法参数被拒: %v", err)
		}
	})
}

func TestResolveDataset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(path, []byte(`{"symbols":["000001.SZ"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveDataset(options{DatasetPath: path})
	if err != nil {
		t.Fatalf("hash 数据集失败: %v", err)
	}
	if got.Ref != "dataset.json" || !strings.HasPrefix(got.SHA256, "sha256:") || got.Bytes == 0 {
		t.Fatalf("数据集身份不对: %+v", got)
	}
	// 同内容必须同 hash（可复现的前提）。
	again, err := resolveDataset(options{DatasetPath: path})
	if err != nil || again.SHA256 != got.SHA256 {
		t.Fatalf("同内容 hash 不稳定: %v %+v vs %+v", err, again, got)
	}

	syn, err := resolveDataset(options{Strategy: "mcts"})
	if err != nil {
		t.Fatal(err)
	}
	if syn.Ref != "<synthetic:dry-run>" || syn.Bytes != 0 || !strings.Contains(syn.SHA256, "sha256:") {
		t.Fatalf("合成数据集身份不对: %+v", syn)
	}
}

func TestClassifyHTTPStatus(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   string
	}{
		{401, "", failAuthRejected},
		{403, "", failAuthRejected},
		{429, "", failRateLimited},
		{503, `{"error":"auth_unavailable"}`, failAuthUnavailable},
		{503, `{"error":"依赖未装配"}`, failServiceUnavailable},
		{500, "boom", failUpstreamError},
		{400, "bad", failStartRejected},
		{404, "not found", failStartRejected},
	}
	for _, c := range cases {
		if got := classifyHTTPStatus(c.status, []byte(c.body)); got != c.want {
			t.Errorf("status=%d body=%q: got %s want %s", c.status, c.body, got, c.want)
		}
	}
}

func TestIsS1ExitEvidence(t *testing.T) {
	okRound := roundRecord{Terminal: termCompleted, FailureClass: failNone}
	badRound := roundRecord{Terminal: termFailed, FailureClass: failRunFailed}
	mk := func(n int, bad int) []roundRecord {
		out := make([]roundRecord, n)
		for i := range out {
			out[i] = okRound
		}
		for i := 0; i < bad && i < n; i++ {
			out[i] = badRound
		}
		return out
	}
	if isS1ExitEvidence(statusDryRun, mk(100, 0)) {
		t.Fatal("dry_run 永远不是 S1 出口证据")
	}
	if isS1ExitEvidence(statusPreRun, mk(100, 0)) {
		t.Fatal("pre_run 永远不是 S1 出口证据")
	}
	if isS1ExitEvidence(statusEvidence, mk(99, 0)) {
		t.Fatal("不足 100 轮不能声称证据")
	}
	if isS1ExitEvidence(statusEvidence, mk(100, 1)) {
		t.Fatal("有失败轮次不能声称连续 100 轮证据")
	}
	if !isS1ExitEvidence(statusEvidence, mk(100, 0)) {
		t.Fatal("live evidence 模式 100 轮全绿应可标为证据")
	}
}

func TestRenderReportHonesty(t *testing.T) {
	ev := evidenceFile{
		Schema:            schemaID,
		Status:            statusDryRun,
		NotS1ExitEvidence: true,
		EvidenceStatement: evidenceStatement(statusDryRun, counts{}),
		Params: params{Rounds: 3, Strategy: "tpe", Mode: modeDryRun, Phase: phasePreRun,
			Dataset: datasetID{Ref: "<synthetic:dry-run>", SHA256: "sha256:abc"}},
		Counts: counts{Total: 3, Success: 1, Failure: 1, NotExecuted: 1},
		Rounds: []roundRecord{
			{Round: 1, RunID: "r1", Strategy: "tpe", Terminal: termCompleted, FailureClass: failNone, Synthetic: true, DatasetHash: "sha256:abc"},
			{Round: 2, RunID: "r2", Strategy: "tpe", Terminal: termRejected, FailureClass: failCommitteeRejected, Error: "证据不齐 | 拒绝", Synthetic: true, DatasetHash: "sha256:abc"},
			{Round: 3, Strategy: "tpe", Terminal: termNotExecuted, FailureClass: failNotExecuted, Synthetic: true, DatasetHash: "sha256:abc"},
		},
	}
	report := renderReport(ev)

	// 表头必须带状态，且 dry-run 必须自称不是证据。
	for _, want := range []string{
		"# S1 1a 探索证据 — dry-run 合成自检（不是证据）",
		"## 表 A · 成功 —— 状态：dry-run 合成自检（不是证据）",
		"## 表 B · 失败 —— 状态：dry-run 合成自检（不是证据）",
		"## 表 C · 未执行 —— 状态：dry-run 合成自检（不是证据）",
		"是否 S1 出口证据：**否**",
		"计数：总计 3 / 成功 1 / 失败 1 / 未执行 1",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("报告缺少 %q", want)
		}
	}
	// 失败行只能在表 B 里；未执行行只能在表 C 里。
	a := strings.Index(report, "## 表 A")
	b := strings.Index(report, "## 表 B")
	c := strings.Index(report, "## 表 C")
	if !(a < b && b < c) {
		t.Fatalf("三张表顺序不对: %d %d %d", a, b, c)
	}
	if strings.Contains(report[a:b], "committee_rejected") {
		t.Fatal("失败行出现在成功表里")
	}
	if !strings.Contains(report[b:c], "committee_rejected") {
		t.Fatal("失败行没出现在失败表里")
	}
	if !strings.Contains(report[c:], failNotExecuted) {
		t.Fatal("未执行行没出现在未执行表里")
	}
	// 竖线与换行不能撑坏表格。
	if strings.Contains(report, "证据不齐 | 拒绝") {
		t.Fatal("单元格里的竖线没有被转义")
	}
}

func TestRenderReportPreRunHeader(t *testing.T) {
	ev := evidenceFile{
		Schema: schemaID, Status: statusPreRun, NotS1ExitEvidence: true,
		Params: params{Rounds: 1, Strategy: "mcts", Mode: modeLive, Phase: phasePreRun,
			Dataset: datasetID{Ref: "d.json", SHA256: "sha256:abc"}, BaseURL: "http://127.0.0.1:8085"},
		Counts: counts{Total: 1, Success: 1},
		Rounds: []roundRecord{{Round: 1, RunID: "r1", Terminal: termCompleted, FailureClass: failNone, DatasetHash: "sha256:abc"}},
	}
	report := renderReport(ev)
	if !strings.Contains(report, "预跑（非 S1 出口证据）") {
		t.Fatal("预跑状态必须写进表头")
	}
	if !strings.Contains(report, "是否 S1 出口证据：**否**") {
		t.Fatal("预跑不得声称是 S1 出口证据")
	}
}

func TestDryRunBothStrategies(t *testing.T) {
	for _, strategy := range []string{"tpe", "mcts"} {
		t.Run(strategy, func(t *testing.T) {
			out := t.TempDir()
			var stdout, stderr bytes.Buffer
			code := runCLI([]string{
				"-mode", modeDryRun, "-rounds", "4", "-strategy", strategy,
				"-max-tries", "3", "-dry-fail-every", "2", "-out", out,
			}, &stdout, &stderr)
			if code != exitOK {
				t.Fatalf("dry-run 应 exit 0，实际 %d，stderr=%s", code, stderr.String())
			}
			ev := readEvidence(t, out)
			if ev.Schema != schemaID {
				t.Fatalf("schema 不对: %s", ev.Schema)
			}
			if ev.Status != statusDryRun || !ev.NotS1ExitEvidence {
				t.Fatalf("dry-run 必须标 dry_run + 非证据: %+v", ev)
			}
			if ev.Counts.Total != 4 || ev.Counts.Success != 2 || ev.Counts.Failure != 2 || ev.Counts.NotExecuted != 0 {
				t.Fatalf("注入失败后的计数不对: %+v", ev.Counts)
			}
			for _, r := range ev.Rounds {
				if !r.Synthetic {
					t.Fatalf("dry-run 行必须标 synthetic: %+v", r)
				}
				if r.Strategy != strategy || r.DatasetHash == "" || r.DurationMS < 0 {
					t.Fatalf("证据行缺关键字段: %+v", r)
				}
			}
			// 第 2 / 4 轮是注入的整轮失败：必须落在委员会拒绝分类里。
			if ev.Rounds[1].FailureClass != failCommitteeRejected || ev.Rounds[3].FailureClass != failCommitteeRejected {
				t.Fatalf("注入轮次分类不对: %+v", ev.Rounds)
			}
			lines := countLines(t, filepath.Join(out, "evidence.jsonl"))
			if lines != 4 {
				t.Fatalf("evidence.jsonl 应有 4 行，实际 %d", lines)
			}
			report := readFile(t, filepath.Join(out, "report.md"))
			if !strings.Contains(report, "dry-run 合成自检（不是证据）") {
				t.Fatal("报告没标 dry-run")
			}
			var m manifest
			if err := json.Unmarshal([]byte(readFile(t, filepath.Join(out, "manifest.json"))), &m); err != nil {
				t.Fatalf("manifest.json 解析失败: %v", err)
			}
			if m.Schema != schemaID || m.Counts.Total != 4 {
				t.Fatalf("manifest 不对: %+v", m)
			}
		})
	}
}

func TestDryRunDeterministic(t *testing.T) {
	run := func() []roundRecord {
		out := t.TempDir()
		code := runCLI([]string{
			"-mode", modeDryRun, "-rounds", "5", "-strategy", "tpe",
			"-max-tries", "2", "-dry-fail-every", "3", "-out", out,
		}, &bytes.Buffer{}, &bytes.Buffer{})
		if code != exitOK {
			t.Fatalf("dry-run exit=%d", code)
		}
		return readEvidence(t, out).Rounds
	}
	first, second := run(), run()
	if len(first) != len(second) {
		t.Fatalf("两次轮数不同: %d vs %d", len(first), len(second))
	}
	for i := range first {
		a, b := first[i], second[i]
		if a.RunID != b.RunID || a.Terminal != b.Terminal || a.FailureClass != b.FailureClass || a.Attempts != b.Attempts {
			t.Fatalf("第 %d 轮不可复现: %+v vs %+v", i+1, a, b)
		}
	}
}

func TestLiveBlocked(t *testing.T) {
	dir := t.TempDir()
	ds := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(ds, []byte(`{"symbols":["000001.SZ"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	var stdout, stderr bytes.Buffer
	// 127.0.0.1:1 无监听：探测必然失败。
	code := runCLI([]string{
		"-mode", modeLive, "-rounds", "3", "-base-url", "http://127.0.0.1:1",
		"-dataset", ds, "-out", out, "-poll-interval", "1ms", "-round-timeout", "2s",
	}, &stdout, &stderr)
	if code != exitBlocked {
		t.Fatalf("不可达应 exit 2，实际 %d，stderr=%s", code, stderr.String())
	}
	ev := readEvidence(t, out)
	if ev.Status != statusBlocked || !ev.NotS1ExitEvidence {
		t.Fatalf("blocked 状态不对: %+v", ev)
	}
	if ev.Counts.NotExecuted != 3 || ev.Counts.Success != 0 {
		t.Fatalf("blocked 必须全部记未执行: %+v", ev.Counts)
	}
	if len(ev.Missing) == 0 || !strings.Contains(strings.Join(ev.Missing, "\n"), "隔离全栈") {
		t.Fatalf("blocked 必须写明缺什么: %+v", ev.Missing)
	}
	report := readFile(t, filepath.Join(out, "report.md"))
	if !strings.Contains(report, "未执行（blocked）") {
		t.Fatal("blocked 报告表头必须写未执行")
	}
}

func TestLiveMissingDatasetIsBlocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	out := filepath.Join(t.TempDir(), "out")
	code := runCLI([]string{
		"-mode", modeLive, "-rounds", "2", "-base-url", srv.URL, "-out", out,
		"-poll-interval", "1ms", "-round-timeout", "2s",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != exitBlocked {
		t.Fatalf("缺数据集应 blocked（exit 2），实际 %d", code)
	}
	ev := readEvidence(t, out)
	if ev.Counts.NotExecuted != 2 {
		t.Fatalf("缺数据集时不得开跑: %+v", ev.Counts)
	}
	if !strings.Contains(strings.Join(ev.Missing, "\n"), "数据集清单") {
		t.Fatalf("missing 必须点名数据集: %+v", ev.Missing)
	}
	if ev.Params.Dataset.SHA256 != "" || ev.Params.Dataset.Ref != "<unavailable>" {
		t.Fatalf("缺数据集身份不得编造哈希: %+v", ev.Params.Dataset)
	}
}

func TestLiveSuccessAndPolling(t *testing.T) {
	var polls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/api/explore/runs":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"run_id":"run-1","seed":11,"proposer":"tpe","max_tries":2}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/explore/runs/run-1":
			if atomic.AddInt32(&polls, 1) == 1 {
				_, _ = w.Write([]byte(`{"run_id":"run-1","running":true,"attempts":[],"seed":11,"proposer":"tpe"}`))
				return
			}
			_, _ = w.Write([]byte(`{"run_id":"run-1","running":false,"stopped":"exhausted",` +
				`"attempts":[{"seq":0,"ok":true},{"seq":1,"ok":true}],` +
				`"admission":{"state":"passed"},"seed":11,"proposer":"tpe"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	ds := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(ds, []byte(`{"symbols":["000001.SZ"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{
		"-mode", modeLive, "-phase", phasePreRun, "-rounds", "1",
		"-base-url", srv.URL, "-dataset", ds, "-out", out,
		"-poll-interval", "1ms", "-round-timeout", "5s",
	}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("预跑成功应 exit 0，实际 %d，stderr=%s", code, stderr.String())
	}
	ev := readEvidence(t, out)
	if ev.Status != statusPreRun || !ev.NotS1ExitEvidence {
		t.Fatalf("预跑状态不对: %+v", ev)
	}
	if ev.Counts.Success != 1 {
		t.Fatalf("应 1 轮成功: %+v", ev.Counts)
	}
	r := ev.Rounds[0]
	if r.RunID != "run-1" || r.Terminal != termCompleted || r.FailureClass != failNone || r.Attempts != 2 || r.Admission != "passed" {
		t.Fatalf("成功轮证据不对: %+v", r)
	}
	if !strings.Contains(readFile(t, filepath.Join(out, "report.md")), "预跑（非 S1 出口证据）") {
		t.Fatal("预跑报告表头缺状态")
	}
}

func TestLiveRecoveredCommitteeRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"run_id":"run-2"}`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"run":{"run_id":"run-2","status":"failed","attempts":20,"admitted":false,` +
				`"error_message":"辩论未过证据门槛，结果不予交付","result":{"admission":{"state":"rejected"}}},` +
				`"recovered":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	ds := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(ds, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	code := runCLI([]string{
		"-mode", modeLive, "-phase", phasePreRun, "-rounds", "1",
		"-base-url", srv.URL, "-dataset", ds, "-out", out,
		"-poll-interval", "1ms", "-round-timeout", "5s",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != exitPartial {
		t.Fatalf("被委员会拒绝应 exit 3，实际 %d", code)
	}
	r := readEvidence(t, out).Rounds[0]
	if r.Terminal != termRejected || r.FailureClass != failCommitteeRejected || r.Attempts != 20 {
		t.Fatalf("重启后回读的拒绝轮证据不对: %+v", r)
	}
}

func TestLiveAuthUnavailableAndConsecutiveLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"auth_unavailable: 写面不可用"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	ds := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(ds, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	code := runCLI([]string{
		"-mode", modeLive, "-phase", phasePreRun, "-rounds", "5",
		"-base-url", srv.URL, "-dataset", ds, "-out", out,
		"-poll-interval", "1ms", "-round-timeout", "2s", "-max-consecutive-failures", "2",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != exitPartial {
		t.Fatalf("鉴权不可用应 exit 3，实际 %d", code)
	}
	ev := readEvidence(t, out)
	if ev.Status != statusBlocked {
		// 探测能通，只是写面 503 —— 不是 blocked，而是预跑失败。
		if ev.Status != statusPreRun {
			t.Fatalf("状态应为 pre_run，实际 %s", ev.Status)
		}
	}
	if ev.Counts.Failure != 2 || ev.Counts.NotExecuted != 3 {
		t.Fatalf("连续失败 2 轮后应停、剩余 3 轮记未执行: %+v", ev.Counts)
	}
	for i := 0; i < 2; i++ {
		if ev.Rounds[i].FailureClass != failAuthUnavailable {
			t.Fatalf("第 %d 轮失败分类应为 auth_unavailable: %+v", i+1, ev.Rounds[i])
		}
	}
	if ev.Rounds[2].FailureClass != failNotExecuted {
		t.Fatalf("提前停止后的轮次应记未执行: %+v", ev.Rounds[2])
	}
}

func TestLiveTimeoutRequestsStop(t *testing.T) {
	var stopped int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/stop"):
			atomic.StoreInt32(&stopped, 1)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"run_id":"run-3"}`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"run_id":"run-3","running":true,"attempts":[],"seed":1,"proposer":"tpe"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	ds := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(ds, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	code := runCLI([]string{
		"-mode", modeLive, "-phase", phasePreRun, "-rounds", "1",
		"-base-url", srv.URL, "-dataset", ds, "-out", out,
		"-poll-interval", "5ms", "-round-timeout", "30ms",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != exitPartial {
		t.Fatalf("超时应 exit 3，实际 %d", code)
	}
	r := readEvidence(t, out).Rounds[0]
	if r.Terminal != termTimeout || r.FailureClass != failTimeout {
		t.Fatalf("超时轮证据不对: %+v", r)
	}
	if atomic.LoadInt32(&stopped) != 1 {
		t.Fatal("超时后必须请求 stop")
	}
}

// TestLiveLLMCredentialFailureIsEnvironmentFailure 是 S1 出口破坏验证腿的判据：
// 断掉 LLM 凭证（无 key / key 无效）时，那一轮必须记成「环境失败」，
// 不能因为 agent 的降级设计（模型挂了按规则继续）把终端 completed 当成功。
func TestLiveLLMCredentialFailureIsEnvironmentFailure(t *testing.T) {
	cases := []struct {
		name   string
		state  string
		reason string
		want   string
	}{
		{"无 key", "disabled", "AI 客户端未配置（无 key 或未指定模型）", "未配置"},
		{"key 无效 401", "failed", "AI API returned status 401", "401"},
		{"key 无效 403", "failed", "AI API returned status 403", "403"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/healthz":
					w.WriteHeader(http.StatusOK)
				case r.Method == http.MethodPost:
					_, _ = w.Write([]byte(`{"run_id":"run-env"}`))
				case r.Method == http.MethodGet:
					_, _ = w.Write([]byte(`{"run_id":"run-env","running":false,"stopped":"exhausted",` +
						`"attempts":[{"seq":0,"ok":true,"degraded":{"intent":{"state":"` + tc.state +
						`","reason":"` + tc.reason + `"}}}],` +
						`"admission":{"state":"passed"},"seed":1,"proposer":"tpe"}`))
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()

			dir := t.TempDir()
			ds := filepath.Join(dir, "dataset.json")
			if err := os.WriteFile(ds, []byte(`{}`), 0o644); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "out")
			code := runCLI([]string{
				"-mode", modeLive, "-phase", phasePreRun, "-rounds", "1",
				"-base-url", srv.URL, "-dataset", ds, "-out", out,
				"-poll-interval", "1ms", "-round-timeout", "2s",
			}, &bytes.Buffer{}, &bytes.Buffer{})
			if code != exitPartial {
				t.Fatalf("环境失败应 exit 3，实际 %d", code)
			}
			ev := readEvidence(t, out)
			if ev.Counts.Success != 0 || ev.Counts.Failure != 1 {
				t.Fatalf("凭证失败不得计入成功: %+v", ev.Counts)
			}
			if !ev.NotS1ExitEvidence {
				t.Fatal("存在环境失败的产物不得声称是 S1 出口证据")
			}
			r := ev.Rounds[0]
			if r.Terminal == termCompleted || r.FailureClass == failNone {
				t.Fatalf("断凭证后仍被记成成功: %+v", r)
			}
			if r.Terminal != termFailed || r.FailureClass != failEnvironment {
				t.Fatalf("应记终端 failed + environment_failed: %+v", r)
			}
			if r.Synthetic {
				t.Fatalf("真实环境失败不得标 synthetic: %+v", r)
			}
			if !strings.Contains(r.Error, "环境失败") || !strings.Contains(r.Error, tc.want) {
				t.Fatalf("失败原因必须点名环境与凭证问题: %q", r.Error)
			}
		})
	}
}

// TestLiveModelDegradationStaysCompleted 守住「不得改成功路径行为」：
// 模型返回了但内容不可用（非凭证问题）仍按既有降级口径继续，不改判环境失败。
func TestLiveModelDegradationStaysCompleted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"run_id":"run-model"}`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"run_id":"run-model","running":false,"stopped":"exhausted",` +
				`"attempts":[{"seq":0,"ok":true,"degraded":{"intent":{"state":"failed",` +
				`"reason":"failed to parse LLM response: unexpected end of JSON input"}}}],` +
				`"admission":{"state":"passed"},"seed":1,"proposer":"tpe"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	ds := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(ds, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	code := runCLI([]string{
		"-mode", modeLive, "-phase", phasePreRun, "-rounds", "1",
		"-base-url", srv.URL, "-dataset", ds, "-out", out,
		"-poll-interval", "1ms", "-round-timeout", "2s",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != exitOK {
		t.Fatalf("模型内容失败不是环境失败，应维持 exit 0，实际 %d", code)
	}
	r := readEvidence(t, out).Rounds[0]
	if r.Terminal != termCompleted || r.FailureClass != failNone {
		t.Fatalf("模型内容失败按既有口径仍为 completed/none: %+v", r)
	}
}

// TestLiveRecoveredLLMCredentialFailureIsEnvironmentFailure 覆盖重启后回读读面：
// 降级记录在 run.result.tries[].result.degraded 里，同样不得被折成成功。
func TestLiveRecoveredLLMCredentialFailureIsEnvironmentFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"run_id":"run-rec"}`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"run":{"run_id":"run-rec","status":"completed","attempts":2,` +
				`"admitted":true,"result":{"admission":{"state":"passed"},"Tries":[{"Result":` +
				`{"degraded":{"intent":{"state":"failed","reason":"AI API returned status 403"}}}}]}},` +
				`"recovered":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	ds := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(ds, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	code := runCLI([]string{
		"-mode", modeLive, "-phase", phasePreRun, "-rounds", "1",
		"-base-url", srv.URL, "-dataset", ds, "-out", out,
		"-poll-interval", "1ms", "-round-timeout", "2s",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != exitPartial {
		t.Fatalf("重启回读的环境失败应 exit 3，实际 %d", code)
	}
	r := readEvidence(t, out).Rounds[0]
	if r.Terminal != termFailed || r.FailureClass != failEnvironment {
		t.Fatalf("回读读面同样应判环境失败: %+v", r)
	}
}

// TestLiveServiceFailureClassIsTrusted 覆盖服务层已如实落 failure_class 的读面：
// 实时快照（admission=not_convened + failure_class=environment_failed）与重启回读
// （run.status=failed + failure_class=environment_failed）都应直接采信为环境失败，
// 不再折成 admission_not_convened / run_failed。
func TestLiveServiceFailureClassIsTrusted(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			name: "实时快照",
			body: `{"run_id":"run-svc","running":false,"stopped":"exhausted",` +
				`"attempts":[{"seq":0,"ok":true,"degraded":{"intent":{"state":"disabled","reason":"AI 客户端未配置"}}}],` +
				`"admission":{"state":"not_convened"},"failure_class":"environment_failed","seed":1,"proposer":"tpe"}`,
		},
		{
			name: "重启回读",
			body: `{"run":{"run_id":"run-svc","status":"failed","attempts":1,"admitted":false,` +
				`"failure_class":"environment_failed","error_message":"环境失败：intent 环节 disabled：AI 客户端未配置"},"recovered":true}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/healthz":
					w.WriteHeader(http.StatusOK)
				case r.Method == http.MethodPost:
					_, _ = w.Write([]byte(`{"run_id":"run-svc"}`))
				case r.Method == http.MethodGet:
					_, _ = w.Write([]byte(tc.body))
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()

			dir := t.TempDir()
			ds := filepath.Join(dir, "dataset.json")
			if err := os.WriteFile(ds, []byte(`{}`), 0o644); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "out")
			code := runCLI([]string{
				"-mode", modeLive, "-phase", phasePreRun, "-rounds", "1",
				"-base-url", srv.URL, "-dataset", ds, "-out", out,
				"-poll-interval", "1ms", "-round-timeout", "2s",
			}, &bytes.Buffer{}, &bytes.Buffer{})
			if code != exitPartial {
				t.Fatalf("服务层环境失败应 exit 3，实际 %d", code)
			}
			r := readEvidence(t, out).Rounds[0]
			if r.Terminal != termFailed || r.FailureClass != failEnvironment {
				t.Fatalf("应采信服务层 environment_failed: %+v", r)
			}
		})
	}
}

func TestRunCLIRejectsBadFlags(t *testing.T) {
	var stderr bytes.Buffer
	if code := runCLI([]string{"-mode", "prod"}, &bytes.Buffer{}, &stderr); code != exitError {
		t.Fatalf("非法 mode 应 exit 1，实际 %d", code)
	}
	if code := runCLI([]string{"-unknown-flag"}, &bytes.Buffer{}, &stderr); code != exitError {
		t.Fatalf("未知 flag 应 exit 1，实际 %d", code)
	}
}

func readEvidence(t *testing.T, dir string) evidenceFile {
	t.Helper()
	var ev evidenceFile
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, "evidence.json"))), &ev); err != nil {
		t.Fatalf("解析 evidence.json 失败: %v", err)
	}
	return ev
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s 失败: %v", path, err)
	}
	return string(b)
}

func countLines(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("打开 %s 失败: %v", path, err)
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			n++
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("扫描 %s 失败: %v", path, err)
	}
	return n
}
