package main

import (
	"regexp"
	"strconv"
)

// derived fills specs that follow from values the file already records, so
// they need no download and can't be wrong: the rated memory speed is
// written into memory_type in nearly every entry ("DDR5-6400",
// "LPDDR5X-8533", "DDR5-5600 / DDR4-3200").
var memoryRating = regexp.MustCompile(`(?:DDR|LPDDR|GDDR|HBM)[A-Za-z0-9]*\s*-\s*(\d{3,5})|(\d{4,5})\s*MT/s`)

// Accept only a single explicit PCIe link. Mixed-generation interfaces
// cannot be represented by one version and lane count.
var pcieLink = regexp.MustCompile(`^PCIe ([1-9][0-9]*\.[0-9]+)(?: x([1-9][0-9]*)| \(([1-9][0-9]*) lanes\))?$`)

// derive returns values implied by the chip's own existing specs.
func derive(specs *node) map[string]any {
	out := map[string]any{}
	if specs == nil {
		return out
	}
	if link, ok := specs.get("interface").str(); ok {
		if m := pcieLink.FindStringSubmatch(link); m != nil {
			if specs.get("pcie_version") == nil {
				out["pcie_version"] = m[1]
			}
			if lanes, err := strconv.Atoi(m[2] + m[3]); err == nil && specs.get("pcie_lanes") == nil {
				out["pcie_lanes"] = float64(lanes)
			}
		}
	}
	if specs.get("memory_speed_mts") == nil {
		if mt, ok := specs.get("memory_type").str(); ok {
			if v, ok := topRating(mt); ok {
				out["memory_speed_mts"] = v
			}
		}
	}
	return out
}

// topRating returns the fastest MT/s rating in a memory-type string such as
// "DDR5-6400 / DDR4-3200". Ratings below 100 are part numbers or capacities,
// not speeds.
func topRating(s string) (float64, bool) {
	best, found := 0.0, false
	for _, m := range memoryRating.FindAllStringSubmatch(s, -1) {
		raw := m[1]
		if raw == "" {
			raw = m[2]
		}
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v < 100 || v > 20000 {
			continue
		}
		if v > best {
			best, found = v, true
		}
	}
	return best, found
}
