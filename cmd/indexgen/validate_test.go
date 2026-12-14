package main

import (
	"testing"

	"github.com/mehran9675/silicondb/internal/model"
)

func TestValidDate(t *testing.T) {
	for _, tt := range []struct {
		date  string
		valid bool
	}{
		{"1972", true}, {"1972-04", true}, {"2024-02-29", true},
		{"2023-02-29", false}, {"2025-04-31", false}, {"2001-14", false}, {"2001-1", false}, {"", false},
	} {
		if got := validDate(tt.date); got != tt.valid {
			t.Errorf("validDate(%q) = %t, want %t", tt.date, got, tt.valid)
		}
	}
}

func TestStrictDecode(t *testing.T) {
	for _, s := range []string{"{}{}", "{} trailing", `{"unknown":1}`} {
		if err := strictDecode([]byte(s), &model.Manufacturer{}); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	if err := strictDecode([]byte("{}\n"), &model.Manufacturer{}); err != nil {
		t.Fatal(err)
	}
}

func TestSameFiles(t *testing.T) {
	a := &model.Index{Updated: "2025-01-01", Manufacturers: []model.IndexEntry{{Shards: []model.ShardRef{{Rev: "abc"}}}}}
	b := &model.Index{Updated: "2026-01-01", Manufacturers: []model.IndexEntry{{Shards: []model.ShardRef{{Rev: "abc"}}}}}
	if !sameFiles(a, b) {
		t.Fatal("update date alone should not trigger a rewrite")
	}
	b.Manufacturers[0].Shards[0].Rev = "def"
	if sameFiles(a, b) {
		t.Fatal("missed shard revision change")
	}
}
