package store

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
)

// Prefs are the user's settings, saved between runs.
type Prefs struct {
	Dark       bool     `json:"dark"`
	Locale     string   `json:"locale,omitempty"`
	DataURL    string   `json:"dataURL,omitempty"`
	Compare    []string `json:"compare,omitempty"`
	Recent     []string `json:"recent,omitempty"`
	LastSynced int64    `json:"lastSynced,omitempty"`
}

// clone copies p, lists included, so a snapshot being written in the
// background doesn't share them with the live preferences.
func (p Prefs) clone() Prefs {
	p.Compare = slices.Clone(p.Compare)
	p.Recent = slices.Clone(p.Recent)
	return p
}

func loadPrefs(path string) Prefs {
	p := Prefs{Dark: true}
	if path == "" {
		return p
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return p
	}
	if err == nil {
		err = json.Unmarshal(b, &p)
	}
	if err != nil {
		log.Printf("load preferences: %v", err)
		return Prefs{Dark: true}
	}
	return p
}

func savePrefs(path string, p Prefs) error {
	if path == "" {
		return nil
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
