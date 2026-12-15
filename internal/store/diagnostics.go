package store

import "fmt"

// SyncDiagnostics is suitable for a public issue. Only include known counters
// and states. In particular, an error can contain a private data source URL.
func (s *Store) SyncDiagnostics() string {
	st := s.Status.Get()
	phase := "idle"
	switch st.Phase {
	case Syncing:
		phase = "syncing"
	case Synced:
		phase = "synced"
	case Failed:
		phase = "failed"
	}
	return fmt.Sprintf("Database sync: %s\nCatalog loaded: %t\nProgress: %d/%d\nFiles downloaded: %d\nBytes received: %d",
		phase, s.Catalog.Get() != nil, st.Done, st.Total, st.Files, st.Bytes)
}
