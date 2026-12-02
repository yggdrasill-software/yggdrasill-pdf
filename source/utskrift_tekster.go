package main

// Tekstene til «Skriv ut», «Del» og «Tilpass» i leseren, på norsk og engelsk.
// Rekkefølge: Skriv ut, Del, Tilpass, «skriver ut x av y», feil, e-post, kopier,
// Utforsker, «kopiert», «fant ikke e-postprogram».

var utskriftKeys = []string{"view.print", "view.share", "view.fit", "print.busy", "print.error",
	"share.mail", "share.copy", "share.explorer", "share.copied", "share.noMail"}

var utskriftTekster = map[string][]string{
	"nb": {"🖨  Skriv ut", "Del  ▾", "Tilpass", "Skriver ut %d av %d…", "Kunne ikke skrive ut:\n%s",
		"Del med e-post, Teams og andre apper…", "Kopier fila (lim inn i e-post, chat eller mappe)", "Vis i Utforsker",
		"Fila er kopiert. Lim den inn (Ctrl + V) i en e-post, en chat eller en mappe.",
		"Fant ikke noe e-postprogram som kan legge ved filer. Fila er kopiert i stedet: lim den inn (Ctrl + V) i e-posten."},
	"en": {"🖨  Print", "Share  ▾", "Fit", "Printing %d of %d…", "Could not print:\n%s",
		"Share by email, Teams and other apps…", "Copy the file (paste into email, chat or a folder)", "Show in Explorer",
		"The file has been copied. Paste it (Ctrl + V) into an email, a chat or a folder.",
		"No email program that can attach files was found. The file has been copied instead: paste it (Ctrl + V) into your email."},
}

func init() {
	for i := range languages {
		if v, ok := utskriftTekster[languages[i].Code]; ok {
			for k, key := range utskriftKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
