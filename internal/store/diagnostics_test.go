package store

import (
	"strings"
	"testing"
)

func TestSyncDiagnosticsForPublicReports(t *testing.T) {
	s := New("")
	s.prefs.DataURL = "https://private.example/data/?key=secret"
	s.Status.Set(SyncStatus{Phase: Failed, Err: "GET " + s.prefs.DataURL + ": 403"})
	got := s.SyncDiagnostics()
	if !strings.Contains(got, "failed") || !strings.Contains(got, "Catalog loaded: false") {
		t.Fatalf("missing failure context: %q", got)
	}
	for _, private := range []string{"private.example", "secret", "403"} {
		if strings.Contains(got, private) {
			t.Fatalf("public report includes private sync details: %q", got)
		}
	}
}
