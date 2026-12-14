// Package store holds the app's state: the catalog, the sync status and
// the user's preferences.
package store

import (
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/silicondb/internal/data"
	"github.com/mehran9675/silicondb/internal/model"
)

// Store is the app's shared state. Catalog and Status may be read from
// the view at any time; they're updated from background goroutines.
type Store struct {
	Catalog *giode.State[*model.Catalog]
	Status  *giode.State[SyncStatus]

	repo      *data.Repository
	prefsPath string

	mu     sync.Mutex
	prefs  Prefs
	syncMu sync.Mutex

	// Preferences are written in the background so opening a chip, which
	// records it as recently viewed, doesn't wait on the disk. saveMu
	// orders the writes; written is the newest revision on disk, so an
	// older snapshot never overwrites a newer one.
	saveMu   sync.Mutex
	revision uint64
	written  uint64
}

// New returns a store keeping its files under dir. An empty dir keeps
// everything in memory.
func New(dir string) *Store {
	s := &Store{
		Catalog: giode.NewState[*model.Catalog](nil),
		Status:  giode.NewState(SyncStatus{}),
	}
	cacheDir := ""
	if dir != "" {
		cacheDir = filepath.Join(dir, "cache")
		s.prefsPath = filepath.Join(dir, "prefs.json")
	}
	s.prefs = loadPrefs(s.prefsPath)
	if s.prefs.LastSynced != 0 {
		s.Status.Set(SyncStatus{LastSynced: time.Unix(s.prefs.LastSynced, 0)})
	}
	s.repo = data.NewRepository(cacheDir, s.DataURL())
	return s
}

// Dark reports whether dark mode is on.
func (s *Store) Dark() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prefs.Dark
}

// SetDark switches dark mode on or off.
func (s *Store) SetDark(on bool) { s.updatePrefs(func(p *Prefs) { p.Dark = on }) }

// Locale returns the chosen UI language, or "" to follow the system.
func (s *Store) Locale() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prefs.Locale
}

// SetLocale chooses the UI language ("" follows the system).
func (s *Store) SetLocale(code string) { s.updatePrefs(func(p *Prefs) { p.Locale = code }) }

// Save writes the preferences to disk and returns once they're written,
// for the moment the app goes to the background.
func (s *Store) Save() {
	s.mu.Lock()
	s.revision++
	p, rev := s.prefs.clone(), s.revision
	s.mu.Unlock()
	s.write(p, rev)
}

func (s *Store) updatePrefs(fn func(p *Prefs)) {
	s.mu.Lock()
	fn(&s.prefs)
	s.revision++
	p, rev := s.prefs.clone(), s.revision
	s.mu.Unlock()
	go s.write(p, rev)
}

// write saves p unless a newer revision was saved already.
func (s *Store) write(p Prefs, rev uint64) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	if rev <= s.written {
		return
	}
	if err := savePrefs(s.prefsPath, p); err != nil {
		log.Printf("save preferences: %v", err)
		return
	}
	s.written = rev
}
