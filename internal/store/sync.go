package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mehran9675/silicondb/internal/config"
)

// Start shows the offline copy right away and then syncs in the
// background.
func (s *Store) Start() {
	go func() {
		if cat, err := s.repo.LoadCached(); err == nil {
			s.Catalog.Set(cat)
		}
		s.sync(false)
	}()
}

// Refresh coalesces ordinary refresh requests. A forced reload always runs
// after any current download so a source change cannot be lost.
func (s *Store) Refresh() { go s.sync(false) }

// ClearCache deletes the offline copy and downloads everything again.
func (s *Store) ClearCache() { go s.sync(true) }

func (s *Store) sync(clear bool) {
	if clear {
		s.syncMu.Lock()
	} else if !s.syncMu.TryLock() {
		return
	}
	defer s.syncMu.Unlock()

	last := s.Status.Get().LastSynced
	s.Status.Set(SyncStatus{Phase: Syncing, LastSynced: last})
	if clear {
		if err := s.repo.ClearCache(); err != nil {
			s.Status.Set(SyncStatus{Phase: Failed, Err: fmt.Sprintf("clear cache: %v", err), LastSynced: last})
			return
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cat, res, err := s.repo.Sync(ctx, func(done, total int) {
		s.Status.Update(func(st SyncStatus) SyncStatus {
			st.Done, st.Total = done, total
			return st
		})
	})
	if err != nil {
		s.Status.Set(SyncStatus{Phase: Failed, Err: err.Error(), LastSynced: last})
		return
	}
	now := time.Now()
	s.Catalog.Set(cat)
	s.Status.Set(SyncStatus{Phase: Synced, Files: res.Files, Bytes: res.Bytes, LastSynced: now})
	s.updatePrefs(func(p *Prefs) { p.LastSynced = now.Unix() })
}

// DataURL returns the database source in use.
func (s *Store) DataURL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prefs.DataURL != "" {
		return s.prefs.DataURL
	}
	return config.DataURL
}

// SetDataURL changes the database source ("" restores the default) and
// downloads from it.
func (s *Store) SetDataURL(u string) {
	u = strings.TrimSpace(u)
	if u == config.DataURL {
		u = ""
	}
	s.updatePrefs(func(p *Prefs) { p.DataURL = u })
	s.repo.SetSource(s.DataURL())
	s.ClearCache()
}
