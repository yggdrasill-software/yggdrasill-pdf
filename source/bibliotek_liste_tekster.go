package main

// Tekstene til «📚 Legg i bibliotek ▾» i hovedvinduet, på norsk og engelsk.
// Rekkefølge: knappen, ingen PDF-er i listen, lagt til (%s = antall filer, %s = bibliotek),
// alle lå der fra før (%s = bibliotek).

var libListKeys = []string{"btn.addToLib", "lib.noPdfsInList", "lib.addedFromList", "lib.alreadyAll"}

var libListTexts = map[string][]string{
	"nb": {"📚  Legg i bibliotek  ▾", "Det er ingen PDF-er i listen. Legg til filer først.", "La %s i biblioteket «%s».", "Alle PDF-ene i listen ligger allerede i «%s»."},
	"en": {"📚  Add to library  ▾", "There are no PDFs in the list. Add files first.", "Added %s to the library “%s”.", "All the PDFs in the list are already in “%s”."},
}

func init() {
	for i := range languages {
		if v, ok := libListTexts[languages[i].Code]; ok {
			for k, key := range libListKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
