package main

import "strings"

// MatchFilter: inneholder feltene alle ordene i søket (uten forskjell på store og små bokstaver)?
// Tomt søk passer med alt.
func MatchFilter(filter string, fields ...string) bool {
	hay := strings.ToLower(strings.Join(fields, " "))
	for _, w := range strings.Fields(strings.ToLower(filter)) {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

// Plassholderteksten i søkefeltet, på alle 18 språk.
var searchCueTexts = map[string]string{
	"nb": "Søk …", "en": "Search …", "sv": "Sök …", "da": "Søg …", "fi": "Hae …", "de": "Suchen …",
	"fr": "Rechercher …", "es": "Buscar …", "pt": "Pesquisar …", "it": "Cerca …", "nl": "Zoeken …", "pl": "Szukaj …",
	"tr": "Ara …", "uk": "Пошук …", "ru": "Поиск …", "zh": "搜索 …", "ja": "検索 …", "ko": "검색 …",
}

func init() {
	for i := range languages {
		if v, ok := searchCueTexts[languages[i].Code]; ok {
			languages[i].Text["search.cue"] = v
		}
	}
}
