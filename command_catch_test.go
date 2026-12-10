package main

import "testing"

func TestCaught(t *testing.T) {
	cases := []struct {
		name string
		roll int
		want bool
	}{
		{"lowest roll catches", 0, true},
		{"last winning roll", catchThreshold - 1, true},
		{"first losing roll", catchThreshold, false},
		{"high roll escapes", 305, false},
	}

	for _, c := range cases {
		if got := caught(c.roll); got != c.want {
			t.Errorf("%s: caught(%d) = %v, want %v", c.name, c.roll, got, c.want)
		}
	}
}
