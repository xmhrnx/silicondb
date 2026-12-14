// Package data downloads the chip database and keeps an offline copy.
package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mehran9675/silicondb/internal/model"
)

// IndexPath is the database's table of contents.
const IndexPath = "index.json"

// parallelDownloads bounds concurrent requests during a sync.
const parallelDownloads = 6

// SupportedFormat is the newest index format this app understands.
const SupportedFormat = 1

// ErrNoCache means nothing has been downloaded yet.
var ErrNoCache = errors.New("no offline copy yet")

// SyncResult summarizes a sync.
type SyncResult struct {
	// Files is how many files were downloaded; 0 means the offline copy
	// was already current.
	Files int
	// Bytes is how much was downloaded, the index included.
	Bytes int
}

// Repository loads the database from the offline cache and brings it up
// to date from the remote source, downloading only changed files.
type Repository struct {
	mu     sync.Mutex // serialize cache reads, sync commits and clears
	cache  *Cache
	client atomic.Pointer[Client]
}

// NewRepository returns a repository caching in dir and downloading from
// base.
func NewRepository(dir, base string) *Repository {
	r := &Repository{cache: OpenCache(dir)}
	r.SetSource(base)
	return r
}

// SetSource changes where the database is downloaded from.
func (r *Repository) SetSource(base string) { r.client.Store(NewClient(base)) }

// LoadCached assembles the catalog from the offline copy.
func (r *Repository) LoadCached() (*model.Catalog, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, err := r.cache.Read(IndexPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoCache
	}
	if err != nil {
		return nil, fmt.Errorf("read offline index: %w", err)
	}
	var ix model.Index
	if err := json.Unmarshal(b, &ix); err != nil {
		return nil, fmt.Errorf("offline index: %w", err)
	}
	return assemble(&ix, r.cache.Read, true)
}

// Sync downloads the remote index and every file whose revision differs
// from the offline copy, then returns the updated catalog. progress, if
// not nil, is called from the downloading goroutines.
func (r *Repository) Sync(ctx context.Context, progress func(done, total int)) (*model.Catalog, SyncResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	client := r.client.Load() // keep a single source for the entire sync
	var res SyncResult
	// The index changes on every database update, so bypass caches.
	raw, err := client.Fetch(ctx, IndexPath, strconv.FormatInt(time.Now().Unix()/60, 10))
	if err != nil {
		return nil, res, fmt.Errorf("download index: %w", err)
	}
	res.Bytes += len(raw)
	var ix model.Index
	if err := json.Unmarshal(raw, &ix); err != nil {
		return nil, res, fmt.Errorf("index: %w", err)
	}
	if ix.Format > SupportedFormat {
		return nil, res, fmt.Errorf("the database needs a newer version of the app (format %d)", ix.Format)
	}

	// Verify the bytes, not just revs.json. A previous download may have
	// been deleted or corrupted while its recorded revision stayed intact.
	files := ix.Files()
	copies := make(map[string][]byte, len(files))
	var stale []string
	for path, rev := range files {
		if !validPath(path) || path == IndexPath || rev == "" {
			return nil, res, fmt.Errorf("invalid index entry for %q", path)
		}
		if b, err := r.cache.Read(path); err == nil && Rev(b) == rev {
			copies[path] = b
		} else {
			stale = append(stale, path)
		}
	}

	if err := client.download(ctx, stale, files, copies, &res, progress); err != nil {
		return nil, res, err
	}
	// Validate the whole update before replacing any offline files.
	cat, err := assemble(&ix, func(path string) ([]byte, error) { return copies[path], nil }, false)
	if err != nil {
		return nil, res, err
	}
	if err := ctx.Err(); err != nil {
		return nil, res, err
	}
	for _, path := range stale {
		if err := r.cache.Write(path, copies[path]); err != nil {
			return nil, res, fmt.Errorf("cache %s: %w", path, err)
		}
	}
	if err := r.cache.Write(IndexPath, raw); err != nil {
		return nil, res, fmt.Errorf("cache index: %w", err)
	}
	if err := r.cache.Retain(files); err != nil {
		return nil, res, fmt.Errorf("prune cache: %w", err)
	}
	return cat, res, nil
}

// ClearCache deletes the offline copy.
func (r *Repository) ClearCache() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cache.Clear()
}
