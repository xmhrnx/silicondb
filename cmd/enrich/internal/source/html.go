package source

import (
	"bytes"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// text flattens an HTML document to visible text. Block-level elements end
// a line and inline elements are joined with spaces, so a label and its
// value in a spec table stay adjacent without touching.
func text(doc []byte) string {
	z := html.NewTokenizer(bytes.NewReader(doc))
	var sb strings.Builder
	skip := 0
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		switch tt {
		case html.StartTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "script", "style", "noscript", "svg":
				skip++
			case "br", "div", "p", "li", "tr", "td", "th", "dd", "dt", "h1", "h2", "h3", "h4", "section", "table":
				sb.WriteByte('|')
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "script", "style", "noscript", "svg":
				if skip > 0 {
					skip--
				}
			case "div", "p", "li", "tr", "td", "th", "dd", "dt", "h1", "h2", "h3", "h4", "section", "table":
				sb.WriteByte('|')
			}
		case html.TextToken:
			if skip == 0 {
				sb.Write(z.Text())
			}
		}
	}
	return tidy(sb.String())
}

// tidy collapses whitespace and separators into a single line of
// "label|value|label|value|..." runs.
func tidy(s string) string {
	var sb strings.Builder
	for field := range strings.SplitSeq(s, "|") {
		value := strings.Join(strings.Fields(field), " ")
		if value == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte('|')
		}
		sb.WriteString(value)
	}
	return sb.String()
}

// table is an HTML table: its rows, each a list of cell texts. Cells with
// rowspan or colspan are repeated so column indexes line up with headers.
type table struct {
	rows [][]string
}

// tables extracts every <table> in the document.
func tables(doc []byte) []*table {
	root, err := html.Parse(bytes.NewReader(doc))
	if err != nil {
		return nil
	}
	var out []*table
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "table" {
			// Wikipedia nests data tables inside layout tables, so keep
			// descending after collecting this one.
			if t := buildTable(n); t != nil {
				out = append(out, t)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return out
}

func buildTable(n *html.Node) *table {
	t := &table{}
	// pending holds cells that extend into lower rows from a rowspan.
	type span struct {
		value     string
		remaining int
	}
	pending := map[int]span{}
	var walkRows func(*html.Node)
	walkRows = func(node *html.Node) {
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.Data {
			case "thead", "tbody", "tfoot":
				walkRows(c)
			case "tr":
				row := map[int]string{}
				for col, cell := range pending {
					row[col] = cell.value
					cell.remaining--
					if cell.remaining == 0 {
						delete(pending, col)
					} else {
						pending[col] = cell
					}
				}
				col := 0
				for cell := c.FirstChild; cell != nil; cell = cell.NextSibling {
					if cell.Type != html.ElementNode || (cell.Data != "td" && cell.Data != "th") {
						continue
					}
					for {
						if _, occupied := row[col]; !occupied {
							break
						}
						col++
					}
					v := cellText(cell)
					rowspan, colspan := 1, 1
					for _, a := range cell.Attr {
						if a.Key == "rowspan" {
							rowspan = atoiDefault(a.Val, 1)
						} else if a.Key == "colspan" {
							colspan = min(atoiDefault(a.Val, 1), 1000) // HTML colspan limit
						}
					}
					for i := 0; i < colspan; i++ {
						row[col+i] = v
						if rowspan > 1 {
							pending[col+i] = span{value: v, remaining: rowspan - 1}
						}
					}
					col += colspan
				}
				width := col
				for i := range row {
					width = max(width, i+1)
				}
				cells := make([]string, width)
				for i := 0; i < width; i++ {
					cells[i] = row[i]
				}
				t.rows = append(t.rows, cells)
			}
		}
	}
	walkRows(n)
	if len(t.rows) == 0 {
		return nil
	}
	return t
}

// cellText returns a cell's text with tags flattened to single spaces.
func cellText(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		if n.Type == html.ElementNode && n.Data == "br" {
			sb.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(strings.ReplaceAll(sb.String(), "\u00a0", " ")), " ")
}

func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
