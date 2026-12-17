package main

// F6：探索 run 台账的 handler 侧护栏（持久化替身）。

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion-agent/pkg/aistore"
)

type fakeExploreRunStore struct {
	mu       sync.Mutex
	runs     []aistore.ExploreRun
	byID     map[string]aistore.ExploreRun
	started  []aistore.ExploreRun
	finished map[string]aistore.ExploreRun
}

func newFakeExploreRunStore() *fakeExploreRunStore {
	return &fakeExploreRunStore{byID: map[string]aistore.ExploreRun{}, finished: map[string]aistore.ExploreRun{}}
}

func (f *fakeExploreRunStore) StartExploreRun(_ context.Context, run aistore.ExploreRun) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started = append(f.started, run)
	f.byID[run.RunID] = run
	return nil
}

func (f *fakeExploreRunStore) FinishExploreRun(_ context.Context, runID, status string, attempts int, admitted bool, failureClass, errMsg string, result json.RawMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	rec := f.byID[runID]
	rec.RunID, rec.Status, rec.Attempts, rec.Admitted, rec.FailureClass, rec.ErrorMessage, rec.Result = runID, status, attempts, admitted, failureClass, errMsg, result
	now := time.Now()
	rec.FinishedAt = &now
	f.finished[runID] = rec
	f.byID[runID] = rec
	return nil
}

func (f *fakeExploreRunStore) ListExploreRuns(context.Context, int) ([]aistore.ExploreRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.runs, nil
}

func (f *fakeExploreRunStore) GetExploreRun(_ context.Context, runID string) (aistore.ExploreRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rec, ok := f.byID[runID]
	if !ok {
		return aistore.ExploreRun{}, aistore.ErrExploreRunNotFound
	}
	return rec, nil
}

func (f *fakeExploreRunStore) finishedRecord(runID string) (aistore.ExploreRun, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rec, ok := f.finished[runID]
	return rec, ok
}

func exploreRunsRouter(h *ExploreHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.RegisterExploreRoutes(r.Group("/api"))
	return r
}

func newExploreHandlerWithRunStore(store exploreRunStore) *ExploreHandler {
	h := NewExploreHandler(nil, nil)
	h.runStore = store
	return h
}

func TestListExploreRuns_F6(t *testing.T) {
	store := newFakeExploreRunStore()
	store.runs = []aistore.ExploreRun{
		{RunID: "r2", Status: aistore.ExploreRunStatusCompleted, Attempts: 3, Admitted: true},
		{RunID: "r1", Status: aistore.ExploreRunStatusInterrupted},
	}
	h := newExploreHandlerWithRunStore(store)
	r := exploreRunsRouter(h)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/explore/runs", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body struct {
		Runs []aistore.ExploreRun `json:"runs"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Runs, 2)
	assert.Equal(t, "r2", body.Runs[0].RunID)
}

func TestStatus_FallsBackToPersistedRun_F6(t *testing.T) {
	store := newFakeExploreRunStore()
	now := time.Now()
	store.byID["gone"] = aistore.ExploreRun{
		RunID: "gone", Status: aistore.ExploreRunStatusInterrupted,
		Description: "overnight explore", Attempts: 4, ErrorMessage: aistore.ExploreRunInterruptedReason,
		StartedAt: now.Add(-time.Hour), FinishedAt: &now,
	}
	h := newExploreHandlerWithRunStore(store)
	r := exploreRunsRouter(h)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/explore/runs/gone", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body struct {
		Run       aistore.ExploreRun `json:"run"`
		Recovered bool               `json:"recovered"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.True(t, body.Recovered, "重启后读回的 run 必须显式标 recovered")
	assert.Equal(t, aistore.ExploreRunStatusInterrupted, body.Run.Status)
	assert.Equal(t, 4, body.Run.Attempts)
}

func TestStatus_UnknownRunIs404(t *testing.T) {
	store := newFakeExploreRunStore()
	h := newExploreHandlerWithRunStore(store)
	r := exploreRunsRouter(h)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/explore/runs/nope", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestListExploreRuns_NoLedgerIs503(t *testing.T) {
	h := NewExploreHandler(nil, nil)
	r := exploreRunsRouter(h)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/explore/runs", nil))
	assert.Equal(t, http.StatusServiceUnavailable, w.Code, "未装配台账不得返回空列表冒充正常")
}

func TestGetExploreRun_NotFoundSentinel(t *testing.T) {
	store := newFakeExploreRunStore()
	_, err := store.GetExploreRun(context.Background(), "nope")
	assert.True(t, errors.Is(err, aistore.ErrExploreRunNotFound))
}
