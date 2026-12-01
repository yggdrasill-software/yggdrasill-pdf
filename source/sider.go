package main

import (
	"sort"
	"strconv"
	"strings"
)

// ParsePages tolker et sidevalg som "1-3, 5, 8-" for et dokument med count sider.
// Rekkefølgen beholdes slik brukeren skrev den. Tomt valg gir en feil; kalleren
// avgjør selv om tomt betyr «alle sider».
//
// Støttet:
//
//	7       én side
//	2-5     fra og med 2 til og med 5 (5-2 gir baklengs rekkefølge)
//	8-      fra side 8 til siste side
//	-3      fra side 1 til side 3
//	siste   siste side (også «last», «sista» osv. på alle språkene; 5-siste virker)
func ParsePages(spec string, count int) ([]int, error) {
	if count <= 0 {
		return nil, uerr("pages.none")
	}
	s := strings.ToLower(strings.TrimSpace(spec))
	// Godta tankestrek og «til» som bindestrek, og semikolon/kinesisk komma som skille.
	s = strings.NewReplacer("–", "-", "—", "-", " til ", "-", ";", ",", "，", ",", "、", ",").Replace(s)
	if s == "" {
		return nil, uerr("pages.empty")
	}

	var parts []string
	for _, p := range strings.Split(s, ",") {
		// "1 3 5" (bare mellomrom) skal også fungere.
		parts = append(parts, strings.Fields(strings.ReplaceAll(p, " - ", "-"))...)
	}
	if len(parts) == 0 {
		return nil, uerr("pages.empty")
	}

	last := lastWords()
	num := func(t string) (int, error) {
		if last[t] {
			return count, nil
		}
		n, err := strconv.Atoi(t)
		if err != nil {
			return 0, uerr("pages.bad", t)
		}
		if n < 1 {
			return 0, uerr("pages.tooSmall", n)
		}
		if n > count {
			return 0, uerr("pages.notExist", n, N("count.pages", count))
		}
		return n, nil
	}

	var out []int
	for _, p := range parts {
		if i := strings.Index(p, "-"); i >= 0 {
			a, b := strings.TrimSpace(p[:i]), strings.TrimSpace(p[i+1:])
			if a == "" && b == "" {
				return nil, uerr("pages.bad", p)
			}
			from, to := 1, count
			var err error
			if a != "" {
				if from, err = num(a); err != nil {
					return nil, err
				}
			}
			if b != "" {
				if to, err = num(b); err != nil {
					return nil, err
				}
			}
			if from <= to {
				for n := from; n <= to; n++ {
					out = append(out, n)
				}
			} else {
				for n := from; n >= to; n-- {
					out = append(out, n)
				}
			}
			continue
		}
		n, err := num(p)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

// UniqueSorted fjerner duplikater og sorterer stigende.
func UniqueSorted(pages []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, p := range pages {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Ints(out)
	return out
}

// pageStrings gjør om sidetall til formatet pdfcpu bruker.
func pageStrings(pages []int) []string {
	out := make([]string, len(pages))
	for i, p := range pages {
		out[i] = strconv.Itoa(p)
	}
	return out
}
