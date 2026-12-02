package main

// Tekstene til «⚙ Innstillinger», på norsk og engelsk.
// Rekkefølge: knapp, tittel, e-postprogram, skrivere, forklaring.

var innstKeys = []string{"btn.settings", "set.title", "set.mail", "set.printers", "set.hint"}

var innstTekster = map[string][]string{
	"nb": {"⚙  Innstillinger", "Innstillinger", "✉  Velg e-postprogram (i Windows)…", "🖨  Skrivere og standardskriver (i Windows)…",
		"«Skriv ut» bruker skriverne i Windows. Knappen over åpner Windows' innstillinger for skrivere."},
	"en": {"⚙  Settings", "Settings", "✉  Choose email program (in Windows)…", "🖨  Printers and default printer (in Windows)…",
		"“Print” uses the printers in Windows. The button above opens Windows' printer settings."},
}

func init() {
	for i := range languages {
		if v, ok := innstTekster[languages[i].Code]; ok {
			for k, key := range innstKeys {
				languages[i].Text[key] = v[k]
			}
		}
		if v, ok := privacyUpdTexts[languages[i].Code]; ok {
			languages[i].Text["about.privacyUpd"] = v
		}
		if v, ok := setupUpdRec[languages[i].Code]; ok {
			languages[i].Text["setup.updRec"] = v
		}
		if v, ok := setupTexts[languages[i].Code]; ok { // velkomstvinduet (appsetup_texts.go)
			for k, key := range setupKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
