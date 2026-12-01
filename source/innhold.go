package main

// Innholdslisten (kapitler/bokmerker) i en PDF, og «gå til side» i leseren.
// Ingen Windows-avhengigheter, så det kan testes overalt.

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
)

// OutlineItem er ett kapittel i innholdslisten.
type OutlineItem struct {
	Title   string
	Page    int // 0-basert; -1 hvis kapitlet ikke peker på en side
	Level   int // 0 = øverste nivå
	HasKids bool
}

const (
	maxOutlineItems = 5000 // mer enn nok for en tykk bok
	maxOutlineDepth = 20
)

// ReadOutline leser innholdslisten. En PDF uten innholdsliste gir en tom liste.
func ReadOutline(path string) (items []OutlineItem, err error) {
	defer guard(&err)
	f, err := readFile(path) // dekryptert i minnet hvis fila har passord
	if err != nil {
		return nil, err
	}
	bms, err := api.Bookmarks(bg, f, newConf())
	if err != nil {
		return nil, err
	}
	flattenOutline(bms, 0, &items)
	return items, nil
}

func flattenOutline(bms []pdfcpu.Bookmark, level int, out *[]OutlineItem) {
	if level > maxOutlineDepth {
		return
	}
	for _, b := range bms {
		if len(*out) >= maxOutlineItems {
			return
		}
		page := b.PageFrom - 1
		if page < 0 {
			page = -1
		}
		*out = append(*out, OutlineItem{Title: cleanTitle(b.Title), Page: page, Level: level, HasKids: len(b.Kids) > 0})
		flattenOutline(b.Kids, level+1, out)
	}
}

// cleanTitle fjerner linjeskift og usynlige styretegn fra en kapitteltittel.
func cleanTitle(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\r' || r == '\n' || r == '\t':
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200]) + "…"
	}
	if s == "" {
		s = "…"
	}
	return s
}

// OutlineIndexForPage finner kapitlet siden hører til: det siste kapitlet
// (i dokumentets rekkefølge) som starter på eller før siden. -1 = ingen.
func OutlineIndexForPage(items []OutlineItem, page int) int {
	best := -1
	for i, it := range items {
		if it.Page >= 0 && it.Page <= page && (best < 0 || it.Page >= items[best].Page) {
			best = i
		}
	}
	return best
}

// ParsePageInput tolker det brukeren skrev i sidefeltet («12»). Gir 0-basert
// sidenummer, begrenset til dokumentet. ok=false hvis det ikke er et tall.
func ParsePageInput(s string, pages int) (int, bool) {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil || pages <= 0 {
		return 0, false
	}
	return ClampPage(n-1, pages), true
}
