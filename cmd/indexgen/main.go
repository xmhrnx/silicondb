// Command indexgen validates the database under data/ and rewrites
// data/index.json with a revision for every file, so apps download only
// what changed.
//
//	go run ./cmd/indexgen            # from the repository root
//	go run ./cmd/indexgen -check     # validate only, don't write
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mehran9675/silicondb/internal/data"
	"github.com/mehran9675/silicondb/internal/model"
)

func main() {
	dir := flag.String("dir", "data", "database directory")
	check := flag.Bool("check", false, "validate without writing index.json")
	gaps := flag.Bool("report", false, "list each chip's missing specs instead of writing index.json")
	prefix := flag.String("only", "", "with -report, only chips whose id starts with this")
	flag.Parse()

	ix, report, err := build(*dir, *gaps, *prefix)
	if err != nil {
		fmt.Fprintln(os.Stderr, "indexgen:", err)
		os.Exit(1)
	}
	for _, w := range report.warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	if len(report.errors) > 0 {
		for _, e := range report.errors {
			fmt.Fprintln(os.Stderr, "error:", e)
		}
		os.Exit(1)
	}
	fmt.Printf("%d manufacturers, %d shards, %d chips\n", len(ix.Manufacturers), report.shards, report.chips)
	if report.complete != nil {
		report.complete.print()
		return
	}
	if *check {
		return
	}
	out := filepath.Join(*dir, data.IndexPath)
	if old, err := os.ReadFile(out); err == nil {
		var prev model.Index
		if json.Unmarshal(old, &prev) == nil && sameFiles(&prev, ix) {
			fmt.Println("index.json is up to date")
			return
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "indexgen:", err)
		os.Exit(1)
	}
	b, err := json.MarshalIndent(ix, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "indexgen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(out, append(b, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "indexgen:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", out)
}
