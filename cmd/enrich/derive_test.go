package main

import "testing"

// TestDeriveMemorySpeed checks the local derivation from memory_type.
func TestDeriveMemorySpeed(t *testing.T) {
	cases := []struct {
		typ  string
		want float64
		ok   bool
	}{
		{"DDR5-6400", 6400, true},
		{"DDR5-5600 / DDR4-3200", 5600, true},
		{"LPDDR5X-8533", 8533, true},
		{"DDR5", 0, false},
		{"DDR4 (registered)", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		got, ok := topRating(c.typ)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("topRating(%q) = %v, %v; want %v, %v", c.typ, got, ok, c.want, c.ok)
		}
	}
}

func TestDerivePCIe(t *testing.T) {
	for _, tc := range []struct {
		spec           string
		version, lanes any
	}{
		{`{"interface":"PCIe 3.0 x16"}`, "3.0", 16.0},
		{`{"interface":"PCIe 5.0 (28 lanes)"}`, "5.0", 28.0},
		{`{"interface":"PCIe 4.0"}`, "4.0", nil},
		{`{"interface":"PCIe 5.0 / 4.0 (92 lanes)"}`, nil, nil},
		{`{"interface":"DMI 4.0 x8"}`, nil, nil},
		{`{"interface":"PCIe 4.0 x8","pcie_version":"4.0","pcie_lanes":8}`, nil, nil},
	} {
		n, err := decode([]byte(tc.spec))
		if err != nil {
			t.Fatal(err)
		}
		got := derive(n)
		if got["pcie_version"] != tc.version || got["pcie_lanes"] != tc.lanes {
			t.Errorf("derive(%s) = %v, want version %v and lanes %v", tc.spec, got, tc.version, tc.lanes)
		}
	}
}
