package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/mehran9675/silicondb/cmd/enrich/internal/source"
)

func TestApply(t *testing.T) {
	doc, err := decode([]byte(`{"specs":{"memory_type":"DDR5-6400","cores":8},"na":["memory_speed_mts","pcie_version","socket"]}`))
	if err != nil {
		t.Fatal(err)
	}
	e := &enricher{adds: map[string]int{}}
	chip := &target{
		specs: doc.get("specs"), na: doc.get("na"),
		values: map[string]any{"memory_speed_mts": 4800.0, "cores": 16.0, "pcie_version": "5.0", "tdp_w": math.Inf(1)},
	}
	if !e.apply(chip) || e.changed != 1 || len(e.adds) != 2 {
		t.Fatalf("changed %d, added %v", e.changed, e.adds)
	}
	if got := chip.specs.get("memory_speed_mts").raw; got != "6400" {
		t.Fatalf("local memory speed overridden: %s", got)
	}
	if got := chip.specs.get("cores").raw; got != "8" {
		t.Fatalf("existing core count overridden: %s", got)
	}
	if got, ok := chip.specs.get("pcie_version").str(); !ok || got != "5.0" {
		t.Fatalf("PCIe version: %q", got)
	}
	if len(chip.na.arr) != 1 || chip.na.arr[0].raw != `"socket"` {
		t.Fatalf("na: %s", encode(chip.na))
	}
	if e.apply(chip) {
		t.Error("second application changed the chip")
	}
}

func TestMalformedSchema(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "schema.json"), []byte(`{"groups":[{}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "manufacturers"), 0700); err != nil {
		t.Fatal(err)
	}
	e := enricher{}
	if err := e.run(dir); err == nil {
		t.Fatal("accepted a schema without fields")
	}
}

func TestOfflineWorkers(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "cpu.json")
	raw := []byte(`{"manufacturer":"amd","category":"cpu","chips":[
 {"id":"a","specs":{"memory_type":"DDR5-6400"}},
 {"id":"b","specs":{"memory_type":"DDR4-3200"}}
 ]}`)
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	client := source.New(dir, true, map[string]bool{"nanoreview": true})
	for _, tt := range []struct {
		dry     bool
		changed int
	}{{true, 2}, {false, 2}, {false, 0}} {
		e := enricher{client: client, workers: 4, adds: map[string]int{}, dry: tt.dry}
		if err := e.shardFile(file); err != nil {
			t.Fatal(err)
		}
		if e.chips != 2 || e.changed != tt.changed {
			t.Fatalf("dry=%t: %d chips, %d changed, want 2 and %d", tt.dry, e.chips, e.changed, tt.changed)
		}
	}
}
