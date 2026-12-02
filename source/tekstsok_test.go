package main

import (
	"os"
	"strings"
	"testing"
)

func TestNormText(t *testing.T) {
	cases := map[string]string{
		"Hello   World":  "hello world",
		"for-\nklaring":  "forklaring",
		"Oslo-\nBergen":  "oslo- bergen",
		"line\nnext":     "line next",
		"ÆØÅ  æøå":       "æøå æøå",
		"it’s “ok”":      "it's \"ok\"",
		"myk­bindestrek": "mykbindestrek",
		"⽇本語":            "日本語", // P2: Kangxi-tegn fra Chrome/Edge-PDF-er
		"ﬁnne":           "finne",
		"ＡＢＣ":            "abc",
	}
	for in, want := range cases {
		rs, idx := normText([]rune(in))
		if got := string(rs); got != want {
			t.Errorf("normText(%q) = %q, vil ha %q", in, got, want)
		}
		if len(idx) != len(rs) {
			t.Errorf("normText(%q): idx har feil lengde", in)
		}
	}
	if q := normQuery("  Hei  DU "); q != "hei du" {
		t.Errorf("normQuery = %q", q)
	}
	// Markeringen: «ﬁ» blir to tegn som begge peker på samme originaltegn.
	if _, idx := normText([]rune("aﬁb")); len(idx) != 4 || idx[1] != 1 || idx[2] != 1 || idx[3] != 2 {
		t.Errorf("idx etter ligatur: %v", idx)
	}
}

func TestOccurrences(t *testing.T) {
	if got := occurrences("aaaa", "aa"); len(got) != 2 {
		t.Errorf("uten overlapp: %v", got)
	}
	if got := occurrences("abc", ""); got != nil {
		t.Errorf("tomt søk skal ikke gi treff: %v", got)
	}
}

func TestViewRects(t *testing.T) {
	r := []pdfRect{{x0: 0, y0: 692, x1: 100, y1: 792}} // øverst til venstre på en A4-ish side
	near := func(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }
	got := ViewRects(r, 0, 0, 200, 792, 0)[0]
	if !near(got.X0, 0) || !near(got.Y0, 0) || !near(got.X1, 0.5) {
		t.Errorf("rot 0: %+v", got)
	}
	got = ViewRects(r, 0, 0, 200, 792, 90)[0] // øverst til venstre havner øverst til høyre
	if !near(got.X1, 1) || !near(got.Y0, 0) {
		t.Errorf("rot 90: %+v", got)
	}
	got = ViewRects(r, 0, 0, 200, 792, 180)[0] // ... og nederst til høyre
	if !near(got.X1, 1) || !near(got.Y1, 1) {
		t.Errorf("rot 180: %+v", got)
	}
	got = ViewRects(r, 0, 0, 200, 792, 270)[0] // ... og nederst til venstre
	if !near(got.X0, 0) || !near(got.Y1, 1) {
		t.Errorf("rot 270: %+v", got)
	}
}

func TestTextSearchRealPDF(t *testing.T) {
	const path = "testdata/bok-uten-innholdsliste.pdf"
	if _, err := os.Stat(path); err != nil {
		t.Skip("mangler testfil")
	}
	calls := 0
	ts, err := OpenTextSearch(path, func(done, total int) bool { calls++; return true })
	if err != nil {
		t.Fatal(err)
	}
	if !ts.HasText() || calls == 0 {
		t.Fatalf("ingen tekst (kall=%d)", calls)
	}
	// Ta et ord fra midt i teksten og søk etter det med andre store/små bokstaver.
	var word string
	for _, txt := range ts.text {
		for _, w := range strings.Fields(txt) {
			if len([]rune(w)) >= 6 && strings.IndexFunc(w, func(r rune) bool { return r < 'a' || r > 'z' }) < 0 {
				word = w
				break
			}
		}
		if word != "" {
			break
		}
	}
	if word == "" {
		t.Fatal("fant ikke noe ord å søke etter")
	}
	hits := ts.Find(strings.ToUpper(word))
	if len(hits) == 0 {
		t.Fatalf("ingen treff på %q", word)
	}
	page := hits[0].Page
	n := 0
	for _, h := range hits {
		if h.Page == page {
			n++
		}
	}
	rects := ts.PageRects(page, word)
	if len(rects) != n {
		t.Fatalf("side %d: %d treff, men %d markeringer", page, n, len(rects))
	}
	for _, rr := range rects {
		if len(rr) == 0 {
			t.Fatal("treff uten markering")
		}
		for _, r := range rr {
			if r.X0 < -0.01 || r.Y0 < -0.05 || r.X1 > 1.01 || r.Y1 > 1.05 || r.X1 <= r.X0 || r.Y1 <= r.Y0 {
				t.Errorf("rar markering %+v", r)
			}
		}
	}
	t.Logf("%q: %d treff, første på side %d (%d der), %v", word, len(hits), page+1, n, rects[0])
	if len(ts.Find("zqxjzqxjzqxj")) != 0 {
		t.Error("treff på tull")
	}
	cancelled, err := OpenTextSearch(path, func(done, total int) bool { return false })
	if err == nil || cancelled != nil {
		t.Error("avbryting virket ikke")
	}
}
