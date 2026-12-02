package main

// Tekstene for passordbeskyttede PDF-er, på norsk og engelsk.
// Rekkefølge: tittel, spørsmål (%s = filnavn), feil passord (%s = filnavn),
// melding i leseren når passordet ikke ble skrevet, feilmelding i verktøyene.

var pwKeys = []string{"pw.title", "pw.prompt", "pw.wrong", "pw.locked", "err.passwordNeeded"}

var pwTexts = map[string][]string{
	"nb": {"Passordbeskyttet PDF", "«%s» er beskyttet med passord. Skriv passordet for å åpne den.\n\nFiler du lager av denne PDF-en, får ikke passord.",
		"Feil passord for «%s». Prøv igjen.", "PDF-en er passordbeskyttet. Åpne den på nytt og skriv inn passordet.",
		"PDF-en er passordbeskyttet, og passordet er ikke skrevet inn. Legg den til på nytt (eller åpne den) og skriv passordet."},
	"en": {"Password-protected PDF", "“%s” is protected with a password. Type the password to open it.\n\nFiles you make from this PDF don't get a password.",
		"Wrong password for “%s”. Try again.", "The PDF is password protected. Open it again and type the password.",
		"The PDF is password protected, and the password has not been entered. Add it again (or open it) and type the password."},
}

func init() {
	for i := range languages {
		if v, ok := pwTexts[languages[i].Code]; ok {
			for k, key := range pwKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
