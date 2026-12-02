package main

// Endringsloggen for tidligere publiserte versjoner av Yggdrasill PDF, på norsk og engelsk
// (vises i «Hva er nytt – alle versjoner»). Rekkefølge: 1.8, 1.7.

var oldNewsKeys = []string{"news.v18", "news.v17"}

var oldNewsTexts = map[string][]string{
	"nb": {"• Om-vinduet med versjon, dato og litt om Yggdrasill.\n• 18 språk, de samme som i Yggdrasill Zip (nytt: tyrkisk, russisk, japansk og koreansk).\n• «Zip-fil» komprimerer PDF-en først, så zip-fila blir mindre.",
		"• Første versjon: slå sammen, del opp, roter, slett og hent ut sider, komprimer PDF og gjør bilder om til PDF.\n• Innebygd PDF-leser med zoom og bla.\n• Pakk til zip med Yggdrasill Zip, send tilbakemelding og se etter oppdateringer fra programmet.\n• 14 språk og lys/mørk modus."},
	"en": {"• About window with version, date and a little about Yggdrasill.\n• 18 languages, the same as Yggdrasill Zip (new: Turkish, Russian, Japanese and Korean).\n• “Zip file” compresses the PDF first, so the zip file gets smaller.",
		"• First version: merge, split, rotate, delete and extract pages, compress PDFs and turn images into PDF.\n• Built-in PDF reader with zoom and page browsing.\n• Pack to zip with Yggdrasill Zip, send feedback and check for updates from the program.\n• 14 languages and light/dark mode."},
}

func init() {
	for i := range languages {
		code := languages[i].Code
		if v, ok := oldNewsTexts[code]; ok {
			for k, key := range oldNewsKeys {
				languages[i].Text[key] = v[k]
			}
		}
		if v, ok := rollbackTexts[code]; ok { // rollback_texts.go (felles med Zip)
			for k, key := range rollbackKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
