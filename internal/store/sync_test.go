package store

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mehran9675/silicondb/internal/data"
)

func TestSwitchSourceDuringSync(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-release:
		case <-r.Context().Done():
		}
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	defer slow.Close()
	const schema = `{"categories":[{"id":"cpu","name":"CPU"}]}`
	next := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.json":
			fmt.Fprintf(w, `{"format":1,"updated":"2026-12-14","schema":{"path":"schema.json","rev":%q}}`, data.Rev([]byte(schema)))
		case "/schema.json":
			fmt.Fprint(w, schema)
		default:
			http.NotFound(w, r)
		}
	}))
	defer next.Close()
	s := New("")
	s.repo.SetSource(slow.URL)
	s.Refresh()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("sync did not start")
	}
	s.SetDataURL(" " + next.URL + " ")
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s.Status.Get().Phase == Synced {
			if cat := s.Catalog.Get(); cat == nil || cat.Updated != "2026-12-14" {
				t.Fatal("missing catalog from replacement source")
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("replacement sync failed: %+v", s.Status.Get())
}
