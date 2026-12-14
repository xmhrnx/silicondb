package source

import (
	"regexp"
	"strings"
)

var (
	// coreLine matches a layout line such as "1x 3.25 GHz – Cortex-X4".
	coreLine = regexp.MustCompile(`(\d+)\s*x\s*([0-9.]+\s*(?:GHz|MHz))(?:\s*[-–—]\s*([\w-]+))?`)
	// gb6Pair matches "Geekbench 6 CPU 2186 / 7422".
	gb6Pair = regexp.MustCompile(`Geekbench 6 CPU (\d[\d,]*)\s*/\s*(\d[\d,]*)`)
)

// socCoreConfig summarises the core layout and returns the counts of the
// fastest core design and the remaining cores. A design may span clocks.
func socCoreConfig(raw string) (cfg string, cores, perf, eff int) {
	i := strings.Index(raw, "Detailed specifications")
	if i < 0 {
		i = 0
	}
	soc := raw[i:]
	// The flattened text separates each token, so the label reads
	// "CPU|Architecture".
	j := strings.Index(soc, "CPU|Architecture|")
	if j < 0 {
		return "", 0, 0, 0
	}
	seg := soc[j+len("CPU|Architecture|"):]
	if k := strings.Index(seg, "Cores"); k >= 0 {
		seg = seg[:k]
	}
	var parts []string
	var fastest string
	best := 0.0
	counts := map[string]int{}
	for _, m := range coreLine.FindAllStringSubmatch(seg, -1) {
		n := atoiDefault(m[1], 0)
		mhz, ok := clockMHz(m[2])
		if !ok || n <= 0 || mhz <= 0 {
			continue
		}
		cores += n
		parts = append(parts, strings.TrimSpace(m[0]))
		counts[m[3]] += n
		if mhz > best {
			best = mhz
			fastest = m[3]
		}
	}
	// Frequencies alone don't distinguish core types.
	if counts[""] == 0 && len(counts) == 2 {
		perf = counts[fastest]
		eff = cores - perf
	}
	return strings.Join(parts, " + "), cores, perf, eff
}

// graphicsSection returns the part of the page describing the GPU, so labels
// that also appear in the CPU block ("Architecture") are read from there.
func graphicsSection(body string) string {
	i := strings.Index(body, "GPU name|")
	if i < 0 {
		return body
	}
	seg := body[i:]
	if j := strings.Index(seg, "AI Accelerator"); j >= 0 {
		seg = seg[:j]
	}
	return seg
}

// socGeekbench reads the Geekbench 6 pair NanoReview shows for an SoC.
func socGeekbench(body string) (single, multi float64, ok bool) {
	m := gb6Pair.FindStringSubmatch(body)
	if m == nil {
		return 0, 0, false
	}
	s, _, ok1 := parseNumber(m[1])
	mu, _, ok2 := parseNumber(m[2])
	if !ok1 || !ok2 {
		return 0, 0, false
	}
	return s, mu, true
}

// afterX returns the text after the first "x" in a channel count such as
// "4x 16 Bit".
func afterX(s string) string {
	if i := strings.IndexByte(s, 'x'); i >= 0 {
		return s[i+1:]
	}
	return ""
}
