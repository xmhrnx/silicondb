package source

import (
	"net/url"
	"regexp"
	"strings"
)

// nanoReview supplies technical specs for CPUs, APUs, SoCs and GPUs. Its
// robots.txt allows these paths; only the statistics page is disallowed and
// the tool never reads it.
type nanoReview struct {
	f *fetcher
}

// nanoSlugs guesses NanoReview page names. CPU pages use the database id
// as-is; GPU pages drop the manufacturer prefix ("nvidia-geforce-rtx-4090"
// is "geforce-rtx-4090").
func nanoSlugs(id, name, maker, category string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.Trim(s, "-")
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	switch category {
	case "gpu":
		add(strings.TrimPrefix(id, maker+"-"))
		add(slugify(name))
		add(slugify(maker + "-" + name))
	default:
		add(id)
		add(slugify(maker + "-" + name))
		add(slugify(name))
	}
	return out
}

// specs fetches the page from the matching NanoReview section.
func (n *nanoReview) specs(maker, category, id, name string) (map[string]any, error) {
	kind := category
	switch category {
	case "cpu", "apu":
		kind = "cpu"
	case "gpu", "soc":
	default:
		return nil, nil
	}
	// Page names differ from this database's ids in small ways, so try each
	// guess and keep whichever page yielded the most specs. Ambiguous pages
	// can belong to a sibling model and carry fewer rows.
	var best map[string]any
	for _, slug := range nanoSlugs(id, name, maker, category) {
		page, err := n.f.get("https://nanoreview.net/en/" + kind + "/" + url.PathEscape(slug))
		if err != nil {
			if skipMiss(err) {
				continue
			}
			return best, err
		}
		var specs map[string]any
		switch kind {
		case "gpu":
			specs = parseGPU(page)
		case "soc":
			specs = parseSoC(page)
		default:
			specs = parseCPU(page)
		}
		if len(specs) > len(best) {
			best = specs
		}
	}
	return best, nil
}

// nanoValue finds the text that follows label in a flattened NanoReview
// page, e.g. "Base Frequency (P)|4.3 GHz|Turbo Boost Frequency (P)|5.7 GHz".
func nanoValue(t, label string) string {
	rest, ok := strings.CutPrefix(t, label+"|")
	if !ok {
		_, rest, ok = strings.Cut(t, "|"+label+"|")
		if !ok {
			return ""
		}
	}
	value, _, _ := strings.Cut(rest, "|")
	return strings.TrimSpace(value)
}

var memorySpeed = regexp.MustCompile(`-(\d{3,5})`)
var listItems = regexp.MustCompile(`-\s*([A-Za-z0-9][^|]*)`)

// nanoValueKB reads a cache field, scaling a per-core figure by cores.
func nanoValueKB(body, label, perCore string, cores float64) (float64, bool) {
	v := nanoValue(body, label)
	if v == "" {
		return 0, false
	}
	kb, ok := cacheSizeKB(v)
	if !ok {
		return 0, false
	}
	if perCore != "" && strings.Contains(strings.ToLower(v), perCore) && cores > 1 {
		kb *= cores
	}
	return kb, true
}

// memoryTypes reads the bulleted memory list that follows "Memory Types".
func memoryTypes(body string) []string {
	i := strings.Index(body, "Memory Types|")
	if i < 0 {
		return nil
	}
	seg := body[i+len("Memory Types|"):]
	if j := strings.Index(seg, "Max. Memory"); j >= 0 {
		seg = seg[:j]
	}
	var out []string
	for _, m := range listItems.FindAllStringSubmatch(seg, -1) {
		s := strings.TrimSpace(m[1])
		if s != "" && s != "-" {
			out = append(out, s)
		}
	}
	return out
}

// topMemorySpeed returns the highest MT/s figure in a memory-type list such
// as "DDR5-5600 / DDR4-3200".
func topMemorySpeed(types []string) (float64, bool) {
	best, found := 0.0, false
	for _, t := range types {
		loc := memorySpeed.FindStringSubmatch(t)
		if loc == nil {
			continue
		}
		if v, _, ok := parseNumber(loc[1]); ok && v > best {
			best, found = v, true
		}
	}
	return best, found
}

// technologies joins the "Technologies" bullet list into an extension list,
// dropping the category prefixes ("Compute:", "Virtualization:") so the
// rows read as plain extension names.
func technologies(body string) []string {
	i := strings.Index(body, "Technologies|")
	if i < 0 {
		return nil
	}
	seg := body[i+len("Technologies|"):]
	if j := strings.Index(seg, "Competitors"); j >= 0 {
		seg = seg[:j]
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range listItems.FindAllStringSubmatch(seg, -1) {
		s := strings.TrimSpace(m[1])
		if k := strings.LastIndex(s, ":"); k >= 0 {
			s = strings.TrimSpace(s[k+1:])
		}
		for _, part := range strings.Split(s, ",") {
			p := strings.TrimSpace(part)
			if p == "" || p == "-" || seen[p] {
				continue
			}
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// stripParens drops a trailing parenthetical, so "Zen 5 (Granite Ridge)"
// becomes "Zen 5".
func stripParens(s string) string {
	if i := strings.Index(s, "("); i > 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}
