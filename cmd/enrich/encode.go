package main

import (
	"fmt"
	"strings"
)

// encode renders n the way the database files are laid out.
func encode(n *node) []byte {
	var sb strings.Builder
	encodeValue(&sb, n, 0)
	sb.WriteString("\n")
	if n.crlf {
		return []byte(strings.ReplaceAll(sb.String(), "\n", "\r\n"))
	}
	return []byte(sb.String())
}

func encodeValue(sb *strings.Builder, n *node, depth int) {
	switch n.kind {
	case 'v':
		sb.WriteString(n.raw)
	case 'a':
		if len(n.arr) == 0 {
			sb.WriteString("[]")
			return
		}
		sb.WriteString("[\n")
		for i, e := range n.arr {
			if i > 0 {
				sb.WriteString(",\n")
			}
			writeIndent(sb, depth+1)
			encodeValue(sb, e, depth+1)
		}
		sb.WriteString("\n")
		writeIndent(sb, depth)
		sb.WriteString("]")
	case 'o':
		if len(n.obj) == 0 {
			sb.WriteString("{}")
			return
		}
		sb.WriteString("{\n")
		for i, f := range n.obj {
			if i > 0 {
				sb.WriteString(",\n")
			}
			writeIndent(sb, depth+1)
			sb.WriteString(quoteJSON(f.key))
			sb.WriteString(": ")
			encodeValue(sb, f.val, depth+1)
		}
		sb.WriteString("\n")
		writeIndent(sb, depth)
		sb.WriteString("}")
	}
}

func writeIndent(sb *strings.Builder, depth int) {
	for i := 0; i < depth; i++ {
		sb.WriteString("  ")
	}
}

// quoteJSON encodes s as a JSON string without escaping non-ASCII text, the
// same way the generator that wrote these files did.
func quoteJSON(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\b':
			sb.WriteString(`\b`)
		case '\f':
			sb.WriteString(`\f`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&sb, `\u%04x`, r)
				continue
			}
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

// formatNumber writes a float the way the existing files do: whole numbers
// without a fraction, others as the shortest text that round-trips.
func formatNumber(f float64) string {
	if f == float64(int64(f)) && f < 1e15 && f > -1e15 {
		return fmt.Sprintf("%d", int64(f))
	}
	return strings.TrimSuffix(fmt.Sprintf("%v", f), ".0")
}
