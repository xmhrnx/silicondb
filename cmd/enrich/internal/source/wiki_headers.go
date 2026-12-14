package source

import "strings"

// looksLikeHeader reports whether a row names columns rather than holding
// data, judged by the words that only appear in headers.
func looksLikeHeader(row []string) bool {
	for _, c := range row {
		l := strings.ToLower(c)
		switch {
		case strings.Contains(l, "precision"),
			strings.Contains(l, "tflops"),
			strings.Contains(l, "gflops"),
			strings.Contains(l, "model name"):
			return true
		}
	}
	return false
}

// combineHeaderRows joins each column's text across the header rows, so a
// merged "Processing Power (TFLOPS)" label above "Tensor (AI) FP8 Dense"
// yields one string naming both.
func combineHeaderRows(rows [][]string) []string {
	width := 0
	for _, r := range rows {
		if len(r) > width {
			width = len(r)
		}
	}
	out := make([]string, width)
	for i := range out {
		var parts []string
		for _, r := range rows {
			if i < len(r) && r[i] != "" {
				parts = append(parts, r[i])
			}
		}
		out[i] = strings.Join(parts, " ")
	}
	return out
}

// headerRows returns how many leading rows are headers.
func headerRows(rows [][]string) int {
	n := 0
	for _, r := range rows {
		if !looksLikeHeader(r) {
			break
		}
		n++
		if n > 3 {
			break
		}
	}
	return n
}

// flopCol is a throughput column: where it is and how to scale its bare
// numbers to TFLOPS.
type flopCol struct {
	index int
	scale float64
}

func setCol(cols map[string]flopCol, key string, i int, unit string) {
	if _, ok := cols[key]; !ok {
		cols[key] = flopCol{i, scaleFor(unit)}
	}
}

// headerUnit returns the unit text for a column: its own cell if it names
// one, otherwise the merged group header above it.
func headerUnit(col, super string) string {
	if i := strings.Index(col, "tflops"); i >= 0 {
		return "tflops"
	}
	if i := strings.Index(col, "gflops"); i >= 0 {
		return "gflops"
	}
	if i := strings.Index(col, "mflops"); i >= 0 {
		return "mflops"
	}
	return super
}

// scaleFor converts a unit to a factor that turns its numbers into TFLOPS.
func scaleFor(unit string) float64 {
	switch {
	case strings.Contains(unit, "tflops"):
		return 1
	case strings.Contains(unit, "gflops"):
		return 0.001
	case strings.Contains(unit, "mflops"):
		return 1e-6
	}
	return 1
}
