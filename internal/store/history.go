package store

import (
	"slices"

	"github.com/mehran9675/silicondb/internal/config"
)

const maxRecent = 12

// Compare returns the ids of the chips in the comparison.
func (s *Store) Compare() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.prefs.Compare)
}

// InCompare reports whether id is in the comparison.
func (s *Store) InCompare(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Contains(s.prefs.Compare, id)
}

// ToggleCompare adds id to the comparison or removes it. Adding to a full
// comparison drops the oldest entry. It returns whether id is now in it.
func (s *Store) ToggleCompare(id string) bool {
	in := false
	s.updatePrefs(func(p *Prefs) {
		if i := slices.Index(p.Compare, id); i >= 0 {
			p.Compare = slices.Delete(p.Compare, i, i+1)
			return
		}
		p.Compare = append(p.Compare, id)
		if len(p.Compare) > config.MaxCompare {
			p.Compare = p.Compare[len(p.Compare)-config.MaxCompare:]
		}
		in = true
	})
	return in
}

// ClearCompare empties the comparison.
func (s *Store) ClearCompare() { s.updatePrefs(func(p *Prefs) { p.Compare = nil }) }

// Recent returns recently viewed chip ids, most recent first.
func (s *Store) Recent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.prefs.Recent)
}

// Viewed records that the chip id was opened.
func (s *Store) Viewed(id string) {
	s.updatePrefs(func(p *Prefs) {
		if i := slices.Index(p.Recent, id); i >= 0 {
			p.Recent = slices.Delete(p.Recent, i, i+1)
		}
		p.Recent = slices.Insert(p.Recent, 0, id)
		if len(p.Recent) > maxRecent {
			p.Recent = p.Recent[:maxRecent]
		}
	})
}
