package data

import (
	"errors"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/mehran9675/silicondb/internal/model"
)

const (
	cpuPath = "manufacturers/intel/cpu.json"
	mcuPath = "manufacturers/intel/mcu.json"
)

func syncedRepo(t *testing.T) (*Repository, *remote) {
	t.Helper()
	r := &remote{files: map[string][]byte{}, hits: map[string]int{}}
	r.set("schema.json", model.Schema{Format: 1, Categories: []model.Category{{ID: "cpu", Name: "CPU"}}})
	r.set(cpuPath, shard("cpu", "intel-8008", "8008"))
	r.set(mcuPath, shard("mcu", "intel-8048", "8048"))
	r.publish()
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	repo := NewRepository(t.TempDir(), srv.URL)
	if _, _, err := repo.Sync(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	r.downloads()
	return repo, r
}

func TestFailedSyncKeepsOfflineCopy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*remote)
	}{
		{"wrong revision", func(r *remote) {
			r.set(cpuPath, shard("cpu", "intel-8008", "published"))
			r.publish()
			r.set(cpuPath, shard("cpu", "intel-8008", "unpublished"))
		}},
		{"empty schema", func(r *remote) {
			r.set("schema.json", nil)
			r.publish()
		}},
		{"empty shard", func(r *remote) {
			r.set(cpuPath, nil)
			r.publish()
		}},
		{"invalid shard", func(r *remote) {
			r.set(cpuPath, "invalid")
			r.publish()
		}},
		{"missing shard", func(r *remote) {
			r.set(cpuPath, shard("cpu", "intel-8008", "updated"))
			r.publish()
			r.mu.Lock()
			delete(r.files, cpuPath)
			r.mu.Unlock()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, r := syncedRepo(t)
			r.set(mcuPath, shard("mcu", "intel-8048", "new"))
			tc.change(r)
			if _, _, err := repo.Sync(t.Context(), nil); err == nil {
				t.Fatal("sync accepted a broken update")
			}
			cat, err := NewRepository(repo.cache.dir, "").LoadCached()
			if err != nil {
				t.Fatal(err)
			}
			if len(cat.Chips) != 2 || cat.Chip("intel-8048").Name != "8048" || cat.Chip("intel-8008").Name != "8008" {
				t.Fatal("failed sync changed offline data")
			}
		})
	}
}

func TestSyncRepairsDamagedCache(t *testing.T) {
	repo, r := syncedRepo(t)
	dir := repo.cache.dir
	for path, content := range map[string]string{revsFile: "null", cpuPath: "{}"} {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(dir, mcuPath)); err != nil {
		t.Fatal(err)
	}
	repo = NewRepository(dir, repo.client.Load().base)
	cat, res, err := repo.Sync(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Files != 2 || r.downloads() != 2 || len(cat.Chips) != 2 {
		t.Fatalf("repaired %d files, got %d chips, want 2 of each", res.Files, len(cat.Chips))
	}
}

func TestLoadCachedReportsIOError(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, IndexPath), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := NewRepository(dir, "").LoadCached()
	var pathErr *fs.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("got %v, want an index read error", err)
	}
}

func TestSyncUsesOneSourcePerUpdate(t *testing.T) {
	original, _ := syncedRepo(t)
	repo := NewRepository("", original.client.Load().base)
	cat, _, err := repo.Sync(t.Context(), func(done, total int) {
		if done == 0 {
			// Change the source between the index request and shard requests.
			repo.SetSource("")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Chips) != 2 {
		t.Fatalf("got %d chips, want 2", len(cat.Chips))
	}
	if _, _, err := repo.Sync(t.Context(), nil); err == nil {
		t.Fatal("next sync did not switch to the invalid source")
	}
}
