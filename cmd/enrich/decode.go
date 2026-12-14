package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// decode parses JSON into a node tree, keeping numbers and strings raw.
func decode(b []byte) (*node, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	n, err := decodeValue(d)
	if err != nil {
		return nil, err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("trailing data after JSON value")
	}
	n.crlf = bytes.Contains(b, []byte("\r\n"))
	return n, nil
}

func decodeValue(d *json.Decoder) (*node, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch v := t.(type) {
	case json.Delim:
		switch v {
		case '{':
			obj := &node{kind: 'o'}
			for d.More() {
				kt, err := d.Token()
				if err != nil {
					return nil, err
				}
				key, ok := kt.(string)
				if !ok {
					return nil, fmt.Errorf("object key is %T, not a string", kt)
				}
				val, err := decodeValue(d)
				if err != nil {
					return nil, err
				}
				obj.obj = append(obj.obj, field{key, val})
			}
			if _, err := d.Token(); err != nil { // closing }
				return nil, err
			}
			return obj, nil
		case '[':
			arr := &node{kind: 'a'}
			for d.More() {
				val, err := decodeValue(d)
				if err != nil {
					return nil, err
				}
				arr.arr = append(arr.arr, val)
			}
			if _, err := d.Token(); err != nil { // closing ]
				return nil, err
			}
			return arr, nil
		}
		return nil, fmt.Errorf("unexpected delimiter %q", v)
	case string:
		return newString(v), nil
	case json.Number:
		return &node{kind: 'v', raw: v.String()}, nil
	case bool:
		return &node{kind: 'v', raw: boolText(v)}, nil
	case nil:
		return &node{kind: 'v', raw: "null"}, nil
	}
	return nil, fmt.Errorf("unexpected token %T", t)
}
