// Command silicondb launches the offline chip catalog.
package main

import (
	"log"
	"path/filepath"

	gioapp "gioui.org/app"

	"github.com/mehran9675/silicondb/internal/store"
)

func newStore() *store.Store {
	dir, err := gioapp.DataDir()
	if err != nil {
		log.Printf("using in-memory storage: %v", err)
		dir = ""
	} else {
		dir = filepath.Join(dir, "silicondb")
	}
	return store.New(dir)
}
