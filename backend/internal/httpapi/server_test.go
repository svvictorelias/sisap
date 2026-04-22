package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sisap/bpm-backend/internal/storage"
)

type fakeRepo struct {
	keywords   []storage.Keyword
	matches    []storage.Match
	addErr     error
	deleteErr  error
	csvPayload string
	status     storage.Status
}

func (f *fakeRepo) ListKeywords(_ context.Context) ([]storage.Keyword, error) {
	return f.keywords, nil
}

func (f *fakeRepo) AddKeyword(_ context.Context, value string) (storage.Keyword, error) {
	if f.addErr != nil {
		return storage.Keyword{}, f.addErr
	}
	k := storage.Keyword{ID: len(f.keywords) + 1, Value: value, CreatedAt: time.Unix(0, 0).UTC()}
	f.keywords = append(f.keywords, k)
	return k, nil
}

func (f *fakeRepo) DeleteKeyword(_ context.Context, id int) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	out := f.keywords[:0]
	found := false
	for _, k := range f.keywords {
		if k.ID == id {
			found = true
			continue
		}
		out = append(out, k)
	}
	f.keywords = out
	if !found {
		return storage.ErrNotFound
	}
	return nil
}

func (f *fakeRepo) ListMatches(_ context.Context, _ storage.ListMatchesOpts) ([]storage.Match, int, error) {
	return f.matches, len(f.matches), nil
}

func (f *fakeRepo) StreamMatchesCSV(_ context.Context, w io.Writer) error {
	_, err := io.WriteString(w, f.csvPayload)
	return err
}

func (f *fakeRepo) GetStatus(_ context.Context, active bool) (storage.Status, error) {
	s := f.status
	s.Active = active
	return s, nil
}

type fakePoller struct{ running bool }

func (f *fakePoller) Running() bool { return f.running }

func newTestServer(repo Repo, p PollerStatus) http.Handler {
	return NewServer(repo, p, nil, []string{"http://localhost:5173"}).Handler()
}

func TestHealth(t *testing.T) {
	h := newTestServer(&fakeRepo{}, &fakePoller{})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCreateKeyword(t *testing.T) {
	repo := &fakeRepo{}
	h := newTestServer(repo, &fakePoller{})
	body := bytes.NewBufferString(`{"value":"paypal"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/keywords", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got storage.Keyword
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Value != "paypal" {
		t.Errorf("value = %q", got.Value)
	}
}

func TestCreateKeyword_EmptyValidation(t *testing.T) {
	h := newTestServer(&fakeRepo{}, &fakePoller{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/keywords", strings.NewReader(`{"value":" "}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCreateKeyword_Duplicate(t *testing.T) {
	repo := &fakeRepo{addErr: storage.ErrDuplicate}
	h := newTestServer(repo, &fakePoller{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/keywords", strings.NewReader(`{"value":"paypal"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteKeyword_NotFound(t *testing.T) {
	repo := &fakeRepo{deleteErr: storage.ErrNotFound}
	h := newTestServer(repo, &fakePoller{})
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/keywords/99", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestListMatchesAndStatus(t *testing.T) {
	repo := &fakeRepo{
		matches: []storage.Match{{ID: 1, Domain: "paypal-login.xyz", Issuer: "CA", MatchedKeyword: "paypal"}},
		status:  storage.Status{LastCycleProcessed: 100, LastCycleMatched: 1, KeywordsCount: 1, MatchesCount: 1},
	}
	h := newTestServer(repo, &fakePoller{running: true})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/matches?limit=10", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("matches status = %d", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/v1/status", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("status status = %d", rec2.Code)
	}
	var s storage.Status
	if err := json.Unmarshal(rec2.Body.Bytes(), &s); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !s.Active {
		t.Error("expected Active=true")
	}
}

func TestExportCSV(t *testing.T) {
	repo := &fakeRepo{csvPayload: "id,domain\n1,paypal-login.xyz\n"}
	h := newTestServer(repo, &fakePoller{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/export.csv", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content-type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "paypal-login.xyz") {
		t.Errorf("body = %q", rec.Body.String())
	}
}

func TestCORSPreflight(t *testing.T) {
	h := newTestServer(&fakeRepo{}, &fakePoller{})
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/keywords", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("cors origin = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
