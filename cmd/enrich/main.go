// Command enrich fills in missing specifications from public sources.
//
//	go run ./cmd/enrich                 # fill every shard
//	go run ./cmd/enrich -dry            # report what would be added
//	go run ./cmd/enrich -only intel     # one manufacturer
//	go run ./cmd/enrich -sources nanoreview
//
// It only adds specs a chip lacks and removes them from its "na" list, so
// hand-written values always win. Some values need no network at all:
// memory_speed_mts is derived from the chip's own memory_type. Downloads are
// cached under .cache/enrich; pass -offline to work from the cache alone. Run
// cmd/indexgen afterwards to refresh data/index.json.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mehran9675/silicondb/cmd/enrich/internal/source"
)

func main() {
	dir := flag.String("dir", "data", "database directory")
	cacheDir := flag.String("cache", ".cache/enrich", "download cache")
	dry := flag.Bool("dry", false, "report changes without writing files")
	only := flag.String("only", "", "only this manufacturer id")
	sources := flag.String("sources", "nanoreview,wikipedia", "comma-separated sources to use (cpumonkey is opt-in)")
	category := flag.String("category", "", "only shards of this category")
	since := flag.Int("since", 2005, "skip chips released before this year")
	limit := flag.Int("limit", 0, "stop after this many chips (0 for no limit)")
	skip := flag.Int("skip", 0, "skip this many chips first (for trying one era)")
	idPrefix := flag.String("id", "", "only chips whose id starts with this")
	offline := flag.Bool("offline", false, "use the download cache only")
	workers := flag.Int("workers", 4, "pages fetched in parallel")
	verbose := flag.Bool("v", false, "print every added spec")
	flag.Parse()

	enabled := map[string]bool{}
	for _, s := range strings.Split(*sources, ",") {
		enabled[strings.TrimSpace(s)] = true
	}

	tool := &enricher{
		client:  source.New(*cacheDir, *offline, enabled),
		dry:     *dry,
		only:    *only,
		cat:     *category,
		since:   *since,
		limit:   *limit,
		skip:    *skip,
		idPref:  *idPrefix,
		verbose: *verbose,
		workers: *workers,
	}
	if err := tool.run(*dir); err != nil {
		fmt.Fprintln(os.Stderr, "enrich:", err)
		os.Exit(1)
	}
	tool.summary()
}
