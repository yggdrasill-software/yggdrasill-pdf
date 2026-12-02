package main

// Punktene om passord i «Hva er nytt» for 1.9.1, på norsk og engelsk.
var newsPwTexts = map[string]string{
	"nb": "• Passordbeskyttede PDF-er kan nå åpnes, både i leseren og i verktøyene.\n• Nytt verktøy «🔒 Passord»: lag en kopi av en PDF med eller uten passord. Programmet kan også huske passord hvis du huker av for det (kryptert av Windows).",
	"en": "• Password-protected PDFs can now be opened, both in the reader and in the tools.\n• New tool “🔒 Password”: make a copy of a PDF with or without a password. The program can also remember passwords if you tick the box (encrypted by Windows).",
}

func init() {
	for i := range languages {
		if v, ok := newsPwTexts[languages[i].Code]; ok {
			languages[i].Text["news.pw"] = v
		}
	}
}
