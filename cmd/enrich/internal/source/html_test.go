package source

import (
	"slices"
	"testing"
)

func TestRowSpans(t *testing.T) {
	doc := []byte(`<table>
 <tr><td rowspan="3">a</td><td rowspan="2"></td><td>b</td></tr>
 <tr><td>c</td></tr>
 <tr><td colspan="2">d</td></tr>
 </table>`)
	rows := tables(doc)[0].rows
	for i, want := range [][]string{{"a", "", "b"}, {"a", "", "c"}, {"a", "d", "d"}} {
		if !slices.Equal(rows[i], want) {
			t.Errorf("row %d = %q, want %q", i, rows[i], want)
		}
	}
}
