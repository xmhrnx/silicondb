package data

import (
	"context"
	"fmt"
	"sync"
)

// download stages changed files in memory. The first failure stops the
// remaining workers without replacing any of the previous offline copy.
func (c *Client) download(ctx context.Context, paths []string, revisions map[string]string, copies map[string][]byte, res *SyncResult, progress func(int, int)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	if progress != nil {
		progress(0, len(paths))
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	jobs := make(chan string, len(paths))
	for _, path := range paths {
		jobs <- path
	}
	close(jobs)
	for range min(parallelDownloads, len(paths)) {
		wg.Go(func() {
			for path := range jobs {
				if ctx.Err() != nil {
					return
				}
				b, err := c.Fetch(ctx, path, revisions[path])
				if err != nil {
					cancel(fmt.Errorf("download %s: %w", path, err))
					return
				}
				if Rev(b) != revisions[path] {
					cancel(fmt.Errorf("download %s: revision mismatch", path))
					return
				}
				mu.Lock()
				copies[path] = b
				res.Files++
				res.Bytes += len(b)
				if progress != nil {
					progress(res.Files, len(paths))
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return context.Cause(ctx)
}
