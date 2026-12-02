package main

// Flere punkter i «Hva er nytt» for 1.10, på norsk og engelsk.
var news110Texts = map[string]string{
	"nb": "• Søk i Bibliotek og Bokmerker, «📚 Legg i bibliotek ▾» og «Husk lista til neste gang».\n• Fremdriftslinje mens programmet jobber, og rullefelt i ⚙ Innstillinger på små skjermer.",
	"en": "• Search in Library and Bookmarks, “📚 Add to library ▾” and “Remember the list for next time”.\n• A progress line while the program works, and a scroll bar in ⚙ Settings on small screens.",
}

func init() {
	for i := range languages {
		if v, ok := news110Texts[languages[i].Code]; ok {
			languages[i].Text["news.more110"] = v
		}
	}
}
