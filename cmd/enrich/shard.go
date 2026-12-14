package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mehran9675/silicondb/internal/model"
)

func (e *enricher) run(dir string) error {
	schemaBytes, err := os.ReadFile(filepath.Join(dir, "schema.json"))
	if err != nil {
		return err
	}
	var schemaDoc model.Schema
	if err := json.Unmarshal(schemaBytes, &schemaDoc); err != nil {
		return fmt.Errorf("schema.json: %w", err)
	}
	e.sch = newSchema(&schemaDoc)
	if len(e.sch) == 0 {
		return fmt.Errorf("schema.json: no spec fields")
	}
	e.adds = map[string]int{}

	makers, err := os.ReadDir(filepath.Join(dir, "manufacturers"))
	if err != nil {
		return err
	}
	var files []string
	for _, m := range makers {
		if !m.IsDir() || (e.only != "" && m.Name() != e.only) {
			continue
		}
		dirs, err := os.ReadDir(filepath.Join(dir, "manufacturers", m.Name()))
		if err != nil {
			return err
		}
		for _, f := range dirs {
			name := f.Name()
			if f.IsDir() || name == "manufacturer.json" || !strings.HasSuffix(name, ".json") {
				continue
			}
			if e.cat != "" && strings.TrimSuffix(name, ".json") != e.cat {
				continue
			}
			files = append(files, filepath.Join(dir, "manufacturers", m.Name(), name))
		}
	}
	sort.Strings(files)

	for _, file := range files {
		if err := e.shardFile(file); err != nil {
			return err
		}
	}
	sort.Strings(e.files)
	return nil
}

func (e *enricher) shardFile(file string) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	doc, err := decode(raw)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	chips := doc.get("chips")
	if chips == nil || chips.kind != 'a' {
		return fmt.Errorf("%s: no chips", file)
	}
	maker, _ := doc.get("manufacturer").str()
	category, _ := doc.get("category").str()

	// Pick the chips worth fetching first, so the worker pool only does the
	// requests keepable results depend on.
	var targets []*target
	for _, chip := range chips.arr {
		id, _ := chip.get("id").str()
		name, _ := chip.get("name").str()
		if e.idPref != "" && !strings.HasPrefix(id, e.idPref) {
			continue
		}
		if y := chipYear(chip); e.since > 0 && y > 0 && y < e.since {
			continue
		}
		if e.skip > 0 {
			e.skip--
			continue
		}
		if e.limit > 0 && e.chips >= e.limit {
			break
		}
		if specs := chip.get("specs"); specs == nil || specs.kind != 'o' {
			return fmt.Errorf("%s: %s: missing or invalid specs object", file, id)
		}
		e.chips++
		targets = append(targets, &target{
			maker: maker, category: category,
			specs: chip.get("specs"), na: chip.get("na"), id: id, name: name,
		})
	}
	if len(targets) == 0 {
		return nil
	}
	e.fetchAll(targets)
	dirty := false
	for _, t := range targets {
		if e.apply(t) {
			dirty = true
		}
	}
	if !dirty {
		return nil
	}
	rel := path.Join("manufacturers", maker, category+".json")
	if e.dry {
		e.files = append(e.files, rel+" (would change)")
		return nil
	}
	if err := os.WriteFile(file, encode(doc), 0o644); err != nil {
		return err
	}
	e.files = append(e.files, rel)
	return nil
}

// chipYear reads the release year from a chip's "released" field.
func chipYear(chip *node) int {
	s, _ := chip.get("released").str()
	if len(s) < 4 {
		return 0
	}
	y := 0
	for i := 0; i < 4; i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		y = y*10 + int(s[i]-'0')
	}
	return y
}
