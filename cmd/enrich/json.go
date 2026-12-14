package main

import "encoding/json"

// The database files are written with a fixed layout: two-space indent,
// a trailing newline and consistent line endings. They are also order-sensitive:
// spec keys follow schema.json order, benchmarks last, and keys the
// schema doesn't know keep their relative order. encoding/json sorts map
// keys alphabetically and escapes HTML, so it can't round-trip them. This
// file keeps objects as ordered field lists and re-encodes scalars from
// their original text, so untouched values come back byte for byte.

// node is a JSON value. Scalars keep their source text in raw; objects and
// arrays keep their children in order.
type node struct {
	kind byte // 'o' object, 'a' array, 'v' scalar
	obj  []field
	arr  []*node
	raw  string
	crlf bool // root keeps the original document line ending
}

type field struct {
	key string
	val *node
}

func newString(s string) *node  { return &node{kind: 'v', raw: quoteJSON(s)} }
func newNumber(f float64) *node { return &node{kind: 'v', raw: formatNumber(f)} }
func newBool(b bool) *node      { return &node{kind: 'v', raw: boolText(b)} }
func newStrings(ss []string) *node {
	n := &node{kind: 'a'}
	for _, s := range ss {
		n.arr = append(n.arr, newString(s))
	}
	return n
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func (n *node) get(key string) *node {
	if n == nil || n.kind != 'o' {
		return nil
	}
	for i := range n.obj {
		if n.obj[i].key == key {
			return n.obj[i].val
		}
	}
	return nil
}

// set replaces the value of key in place, or appends it at the end.
func (n *node) set(key string, val *node) {
	for i := range n.obj {
		if n.obj[i].key == key {
			n.obj[i].val = val
			return
		}
	}
	n.obj = append(n.obj, field{key, val})
}

// remove deletes key from an object, or the matching string from an array,
// and reports whether it was there.
func (n *node) remove(key string) bool {
	if n == nil {
		return false
	}
	switch n.kind {
	case 'a':
		for i, e := range n.arr {
			if s, ok := e.str(); ok && s == key {
				n.arr = append(n.arr[:i], n.arr[i+1:]...)
				return true
			}
		}
	case 'o':
		for i := range n.obj {
			if n.obj[i].key == key {
				n.obj = append(n.obj[:i], n.obj[i+1:]...)
				return true
			}
		}
	}
	return false
}

func (n *node) str() (string, bool) {
	if n == nil || n.kind != 'v' {
		return "", false
	}
	var s string
	if json.Unmarshal([]byte(n.raw), &s) != nil {
		return "", false
	}
	return s, true
}
