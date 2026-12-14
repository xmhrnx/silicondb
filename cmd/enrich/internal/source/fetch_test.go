package source

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSkipMiss(t *testing.T) {
	for _, tt := range []struct {
		err  error
		skip bool
	}{
		{fmt.Errorf("lookup: %w", errNotCached), true},
		{errors.New("not cached due to disk failure"), false},
		{fmt.Errorf("lookup: %w", statusError{code: http.StatusNotFound}), true},
		{statusError{code: http.StatusGone}, true},
		{statusError{code: http.StatusTooManyRequests}, false},
		{statusError{code: http.StatusForbidden}, false},
		{statusError{code: http.StatusInternalServerError}, false},
	} {
		if got := skipMiss(tt.err); got != tt.skip {
			t.Errorf("skipMiss(%v) = %t, want %t", tt.err, got, tt.skip)
		}
	}
}

func TestOfflineCache(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "specs") }))
	defer server.Close()
	dir := t.TempDir()
	f := newFetcher(dir, false)
	if b, err := f.get(server.URL); err != nil || string(b) != "specs" {
		t.Fatalf("fetch: %s, %v", b, err)
	}
	offline := newFetcher(dir, true)
	if b, err := offline.get(server.URL); err != nil || string(b) != "specs" {
		t.Fatalf("cached: %s, %v", b, err)
	}
	if _, err := offline.get(server.URL + "/absent"); !errors.Is(err, errNotCached) {
		t.Fatalf("missing page: %v", err)
	}
	bad := server.URL + "/bad"
	if err := os.Mkdir(filepath.Join(dir, cacheName(bad)), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := offline.get(bad); err == nil || skipMiss(err) {
		t.Fatalf("unreadable cache entry: %v", err)
	}
}
