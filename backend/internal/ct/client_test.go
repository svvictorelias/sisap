package ct

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetSTH(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/ct/v1/get-sth") {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(STH{
			TreeSize:  123456,
			Timestamp: 1710000000000,
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	sth, err := c.GetSTH(context.Background())
	if err != nil {
		t.Fatalf("GetSTH: %v", err)
	}
	if sth.TreeSize != 123456 {
		t.Errorf("tree_size = %d", sth.TreeSize)
	}
}

func TestGetEntries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("start") != "10" || r.URL.Query().Get("end") != "20" {
			t.Fatalf("unexpected query: %v", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(GetEntriesResponse{
			Entries: []RawLogEntry{{LeafInput: "aGVsbG8=", ExtraData: "d29ybGQ="}},
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	resp, err := c.GetEntries(context.Background(), 10, 20)
	if err != nil {
		t.Fatalf("GetEntries: %v", err)
	}
	if got := len(resp.Entries); got != 1 {
		t.Fatalf("entries = %d", got)
	}
	if resp.Entries[0].LeafInput != "aGVsbG8=" {
		t.Errorf("leaf_input = %s", resp.Entries[0].LeafInput)
	}
}

func TestGetEntries_InvalidRange(t *testing.T) {
	c := NewClient("http://example.invalid/", time.Second)
	if _, err := c.GetEntries(context.Background(), 5, 4); err == nil {
		t.Fatal("expected error for invalid range")
	}
}

func TestGetSTH_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := NewClient(srv.URL, time.Second)
	if _, err := c.GetSTH(context.Background()); err == nil {
		t.Fatal("expected error on 500 response")
	}
}
