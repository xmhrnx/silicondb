// Package source collects missing chip specifications from public pages.
package source

import (
	"errors"
	"fmt"
	"sync"
)

// Client shares a page cache and a Wikipedia index across lookups.
// It is safe for concurrent use.
type Client struct {
	f       *fetcher
	enabled map[string]bool
	once    sync.Once
	wiki    wikiIndex
}

// New creates a client for the selected sources.
func New(cacheDir string, offline bool, enabled map[string]bool) *Client {
	return &Client{f: newFetcher(cacheDir, offline), enabled: enabled}
}

// Counts returns the number of downloaded and cached pages used.
func (c *Client) Counts() (fetched, cached int) {
	c.f.mu.Lock()
	defer c.f.mu.Unlock()
	return c.f.fetched, c.f.cached
}

// Lookup returns partial results even when a source fails. Wikipedia list
// errors are reported once, by the first lookup that needs the index.
func (c *Client) Lookup(maker, category, id, name string) (map[string]any, error) {
	vals := map[string]any{}
	var errs []error
	if c.enabled["nanoreview"] {
		n := nanoReview{c.f}
		got, err := n.specs(maker, category, id, name)
		if err != nil {
			errs = append(errs, fmt.Errorf("nanoreview: %w", err))
		}
		allowed := nanoKeys(category)
		for k, v := range got {
			if allowed[k] {
				vals[k] = v
			}
		}
	}
	if c.enabled["wikipedia"] && category == "gpu" {
		c.once.Do(func() {
			c.wiki = wikiIndex{}
			if err := c.wiki.load(c.f); err != nil {
				errs = append(errs, fmt.Errorf("wikipedia: %w", err))
			}
		})
		allowed := allowedWiki()
		for k, v := range c.wiki.lookup(name, maker) {
			if allowed[k] {
				vals[k] = v
			}
		}
	}
	if c.enabled["cpumonkey"] {
		m := cpuMonkey{c.f}
		got, err := m.benchmarks(maker, category, id, name)
		if err != nil {
			errs = append(errs, fmt.Errorf("cpu-monkey: %w", err))
		}
		for k, v := range got {
			vals[k] = v
		}
	}
	return vals, errors.Join(errs...)
}
