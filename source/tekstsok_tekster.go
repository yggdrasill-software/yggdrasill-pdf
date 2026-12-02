package main

// Tekstene til søkelinjen i leseren (Ctrl+F), på norsk og engelsk.
// Rekkefølge: hint i feltet, leser teksten (%d = prosent), feil, ingen tekst,
// ingen treff, treff (%d av %d), side (%d).

var findKeys = []string{"find.cue", "find.reading", "find.error", "find.noText", "find.none", "find.count", "find.page"}

var findTexts = map[string][]string{
	"nb": {"Søk i teksten …", "Leser teksten … %d %%", "Kunne ikke lese teksten i denne PDF-en.", "Ingen søkbar tekst (skannede sider er bare bilder).", "Ingen treff", "Treff %d av %d", "side %d"},
	"en": {"Search the text …", "Reading the text … %d %%", "Could not read the text in this PDF.", "No searchable text (scanned pages are only images).", "No matches", "Match %d of %d", "page %d"},
}

func init() {
	for i := range languages {
		if v, ok := findTexts[languages[i].Code]; ok {
			for k, key := range findKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
