package monitor

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sisap/bpm-backend/internal/ct"
	"github.com/sisap/bpm-backend/internal/storage"
)

type fakeCTClient struct {
	sth     *ct.STH
	entries *ct.GetEntriesResponse
	err     error
}

func (f *fakeCTClient) GetSTH(_ context.Context) (*ct.STH, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.sth, nil
}

func (f *fakeCTClient) GetEntries(_ context.Context, _, _ int64) (*ct.GetEntriesResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.entries, nil
}

type fakeRepo struct {
	mu        sync.Mutex
	keywords  []string
	matches   []storage.NewMatch
	stateLast storage.MonitorState
}

func (r *fakeRepo) KeywordValues(_ context.Context) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.keywords...), nil
}

func (r *fakeRepo) InsertMatch(_ context.Context, m storage.NewMatch) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.matches = append(r.matches, m)
	return nil
}

func (r *fakeRepo) UpdateMonitorState(_ context.Context, s storage.MonitorState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stateLast = s
	return nil
}

func TestRunOnce_NoKeywordsSkipsFetch(t *testing.T) {
	ctc := &fakeCTClient{err: errors.New("should not be called")}
	repo := &fakeRepo{}

	p := New(Config{PollInterval: time.Second, BatchSize: 10, RequestTimeout: time.Second}, ctc, repo, nil)
	p.runOnce(context.Background())

	if !p.Running() {
		t.Error("expected running=true when no keywords (no error path)")
	}
	if len(repo.matches) != 0 {
		t.Error("no matches expected")
	}
}

func TestRunOnce_GetSTHErrorMarksNotRunning(t *testing.T) {
	ctc := &fakeCTClient{err: errors.New("boom")}
	repo := &fakeRepo{keywords: []string{"paypal"}}

	p := New(Config{PollInterval: time.Second, BatchSize: 10, RequestTimeout: time.Second}, ctc, repo, nil)
	p.runOnce(context.Background())

	if p.Running() {
		t.Error("expected running=false after get-sth error")
	}
	if repo.stateLast.LastError == nil {
		t.Error("expected LastError to be set")
	}
}
