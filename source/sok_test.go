package main

import "testing"

func TestMatchFilter(t *testing.T) {
	cases := []struct {
		f    string
		want bool
	}{{"", true}, {"faktura", true}, {"FAKTURA 2025", true}, {"faktura 2024", false}, {"regnskap", true}, {"bok", false}}
	for _, c := range cases {
		if got := MatchFilter(c.f, "Faktura 2025-11.pdf", `C:\Dokumenter\Regnskap`); got != c.want {
			t.Errorf("%q: %v", c.f, got)
		}
	}
}
