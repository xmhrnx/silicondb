package data

import (
	"encoding/json"
	"fmt"

	"github.com/mehran9675/silicondb/internal/model"
)

// Only offline reads tolerate missing or unreadable shards.
func assemble(ix *model.Index, read func(string) ([]byte, error), offline bool) (*model.Catalog, error) {
	b, err := read(ix.Schema.Path)
	if err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	schema := new(model.Schema)
	if err := json.Unmarshal(b, schema); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	if !offline && len(schema.Categories) == 0 {
		return nil, fmt.Errorf("schema %s has no categories", ix.Schema.Path)
	}
	makers := make([]*model.Manufacturer, 0, len(ix.Manufacturers))
	var shards []*model.Shard
	for i := range ix.Manufacturers {
		e := &ix.Manufacturers[i]
		m := e.Manufacturer
		makers = append(makers, &m)
		for _, ref := range e.Shards {
			b, err := read(ref.Path)
			s := new(model.Shard)
			if err == nil {
				err = json.Unmarshal(b, s)
			}
			if err != nil {
				if offline {
					continue
				}
				return nil, fmt.Errorf("load shard %s: %w", ref.Path, err)
			}
			if s.Manufacturer == "" {
				s.Manufacturer = m.ID
			}
			if s.Category == "" {
				s.Category = ref.Category
			}
			if !offline && (s.Manufacturer != m.ID || s.Category != ref.Category || len(s.Chips) != ref.Count) {
				return nil, fmt.Errorf("shard %s does not match the index", ref.Path)
			}
			shards = append(shards, s)
		}
	}
	return model.NewCatalog(schema, ix.Updated, makers, shards), nil
}
