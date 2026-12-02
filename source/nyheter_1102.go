package main

// «Hva er nytt» for patch 1.10.2 (rettinger etter den uavhengige gjennomgangen), på norsk og engelsk.
var news1102Texts = map[string]string{
	"nb": "• Passord på en PDF bruker nå den moderne og sikrere AES-256-varianten (PDF 2.0).\n• Søket i leseren finner flere japanske og kinesiske tegn.\n• «Komprimer» gir litt skarpere bilder (ca. 150 dpi på en A4-side).\n• Knappene «▲ Opp» og «▼ Ned» får plass i vinduet.\n• Tryggere: Windows-filer lastes bare fra Windows' egen systemmappe.\n• Programmet finnes nå på norsk og engelsk. Ønsker du et annet språk, si fra med ✉ Tilbakemelding.",
	"en": "• Passwords on a PDF now use the modern, safer AES-256 variant (PDF 2.0).\n• Search in the reader finds more Japanese and Chinese characters.\n• “Compress” gives slightly sharper images (about 150 dpi on an A4 page).\n• The “▲ Up” and “▼ Down” buttons now fit in the window.\n• Safer: Windows files are only loaded from Windows' own system folder.\n• The program is now available in English and Norwegian. Would you like another language? Tell us with ✉ Feedback.",
}

func init() {
	for i := range languages {
		if v, ok := news1102Texts[languages[i].Code]; ok {
			languages[i].Text["news.v1102"] = v
		}
	}
}
