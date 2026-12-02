package main

// «Hva er nytt» for patch 1.10.1 (tekstsøk i leseren), på norsk og engelsk.
var news1101Texts = map[string]string{
	"nb": "• Søk i teksten i leseren: trykk Ctrl+F eller 🔍. Enter går til neste treff, og treffene markeres med gult.",
	"en": "• Search the text in the reader: press Ctrl+F or 🔍. Enter goes to the next match, and matches are highlighted in yellow.",
}

func init() {
	for i := range languages {
		if v, ok := news1101Texts[languages[i].Code]; ok {
			languages[i].Text["news.v1101"] = v
		}
	}
}
