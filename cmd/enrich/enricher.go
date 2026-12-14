package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/mehran9675/silicondb/cmd/enrich/internal/source"
)

type enricher struct {
	client  *source.Client
	dry     bool
	only    string
	cat     string
	since   int
	limit   int
	skip    int
	idPref  string
	verbose bool
	workers int

	sch                     schema
	chips, changed, srcHits int
	adds                    map[string]int
	files                   []string
}

type target struct {
	maker, category, id, name string
	specs, na                 *node
	values                    map[string]any
	err                       error
}

// fetchAll gives each target to exactly one worker. Apply the results in
// file order afterwards so diagnostics and edits are deterministic.
func (e *enricher) fetchAll(targets []*target) {
	jobs := make(chan *target)
	var wg sync.WaitGroup
	for range min(max(e.workers, 1), len(targets)) {
		wg.Go(func() {
			for t := range jobs {
				t.values, t.err = e.client.Lookup(t.maker, t.category, t.id, t.name)
			}
		})
	}
	for _, t := range targets {
		jobs <- t
	}
	close(jobs)
	wg.Wait()
}

// apply prefers values implied by local specs and counts each chip once.
func (e *enricher) apply(t *target) bool {
	if t.err != nil {
		fmt.Fprintf(os.Stderr, "warning: %s: %v\n", t.id, t.err)
	}
	if len(t.values) > 0 {
		e.srcHits++
	}
	local := mergeSpecs(t.specs, t.na, derive(t.specs))
	fetched := mergeSpecs(t.specs, t.na, t.values)
	if len(local)+len(fetched) == 0 {
		return false
	}
	e.changed++
	for _, k := range local {
		e.adds[k]++
	}
	for _, k := range fetched {
		e.adds[k]++
	}
	if e.verbose {
		if len(local) > 0 {
			fmt.Printf("%s: %s (derived)\n", t.id, strings.Join(local, ", "))
		}
		if len(fetched) > 0 {
			fmt.Printf("%s: %s\n", t.id, strings.Join(fetched, ", "))
		}
	}
	e.sch.sortSpecs(t.specs)
	return true
}

func (e *enricher) summary() {
	fmt.Printf("%d chips, %d changed, %d matched, %d unchanged\n", e.chips, e.changed, e.srcHits, e.chips-e.changed)
	fetched, cached := e.client.Counts()
	fmt.Printf("downloads: %d fetched, %d cached\n", fetched, cached)
	if len(e.adds) > 0 {
		keys := make([]string, 0, len(e.adds))
		for k := range e.adds {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if e.adds[keys[i]] == e.adds[keys[j]] {
				return keys[i] < keys[j]
			}
			return e.adds[keys[i]] > e.adds[keys[j]]
		})
		fmt.Println("added specs:")
		for _, k := range keys {
			fmt.Printf("  %-26s %d\n", k, e.adds[k])
		}
	}
	if len(e.files) > 0 {
		fmt.Printf("%d shards updated:\n", len(e.files))
		for _, f := range e.files {
			fmt.Println("  " + f)
		}
	}
}
