package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/mehran9675/silicondb/internal/data"
	"github.com/mehran9675/silicondb/internal/model"
)

func build(dir string, gaps bool, prefix string) (*model.Index, *report, error) {
	rep := &report{}
	schemaRaw, err := os.ReadFile(filepath.Join(dir, "schema.json"))
	if err != nil {
		return nil, nil, err
	}
	var schema model.Schema
	if err := strictDecode(schemaRaw, &schema); err != nil {
		return nil, nil, fmt.Errorf("schema.json: %w", err)
	}
	if gaps {
		rep.complete = newCompleteness(&schema, prefix)
		rep.gaps = rep.complete.add
	}
	ix := &model.Index{
		Format:  data.SupportedFormat,
		Updated: time.Now().UTC().Format(time.DateOnly),
		Schema:  model.FileRef{Path: "schema.json", Rev: data.Rev(schemaRaw)},
	}

	root := filepath.Join(dir, "manufacturers")
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, err
	}
	ids := map[string]string{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		entry, ok := readMaker(root, e.Name(), &schema, ids, rep)
		if ok {
			ix.Manufacturers = append(ix.Manufacturers, *entry)
		}
	}
	sort.Slice(ix.Manufacturers, func(i, j int) bool {
		return strings.ToLower(ix.Manufacturers[i].Name) < strings.ToLower(ix.Manufacturers[j].Name)
	})
	return ix, rep, nil
}

func readMaker(root, id string, schema *model.Schema, ids map[string]string, rep *report) (*model.IndexEntry, bool) {
	dir := filepath.Join(root, id)
	raw, err := os.ReadFile(filepath.Join(dir, "manufacturer.json"))
	if err != nil {
		rep.errorf("%s: %v", id, err)
		return nil, false
	}
	entry := &model.IndexEntry{}
	if err := strictDecode(raw, &entry.Manufacturer); err != nil {
		rep.errorf("%s/manufacturer.json: %v", id, err)
		return nil, false
	}
	if entry.ID != id {
		rep.errorf("%s/manufacturer.json: id %q doesn't match its folder", id, entry.ID)
	}
	if entry.Name == "" {
		rep.errorf("%s/manufacturer.json: name is empty", id)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		rep.errorf("%s: %v", id, err)
		return nil, false
	}
	for _, f := range files {
		name := f.Name()
		if f.IsDir() || name == "manufacturer.json" || !strings.HasSuffix(name, ".json") {
			continue
		}
		cat := strings.TrimSuffix(name, ".json")
		rel := path.Join("manufacturers", id, name)
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			rep.errorf("%s: %v", rel, err)
			continue
		}
		n := validateShard(rel, b, id, cat, schema, ids, rep)
		if n == 0 {
			continue
		}
		entry.Shards = append(entry.Shards, model.ShardRef{Path: rel, Category: cat, Count: n, Rev: data.Rev(b)})
		rep.shards++
		rep.chips += n
	}
	if len(entry.Shards) == 0 {
		rep.warnf("%s: no chips", id)
		return nil, false
	}
	return entry, true
}

// sameFiles reports whether two indexes list the same files and
// manufacturers, so the date isn't bumped when nothing changed.
func sameFiles(a, b *model.Index) bool {
	return a.Schema == b.Schema && a.Format == b.Format && slices.EqualFunc(a.Manufacturers, b.Manufacturers, func(x, y model.IndexEntry) bool {
		return x.Manufacturer == y.Manufacturer && slices.Equal(x.Shards, y.Shards)
	})
}

func strictDecode(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after JSON value")
	}
	return nil
}
