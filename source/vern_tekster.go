package main

// Tekstene til vernet mot ondsinnede filer (vern.go), på norsk og engelsk.
// Legges inn i språkene ved oppstart.

var vernTekster = map[string]map[string]string{
	"nb": {"dlg.yes": "Ja", "dlg.no": "Nei", "images.tooLarge": "Bildet er for stort (over 250 megapiksler) og kan ikke brukes."},
	"en": {"dlg.yes": "Yes", "dlg.no": "No", "images.tooLarge": "The image is too large (over 250 megapixels) and cannot be used."},
}

func init() {
	for i := range languages {
		for k, v := range vernTekster[languages[i].Code] {
			languages[i].Text[k] = v
		}
	}
}
