package main

// «Hva er nytt»: vises én gang etter en oppdatering, og fra Om-vinduet. På norsk og engelsk.
// Rekkefølge: knappen i Om, overskrift (%s = versjon), punktene for denne versjonen.
// Oppdateres for hver nye versjon (kort og i vanlig språk).

var newsKeys = []string{"news.btn", "news.title", "news.body"}

var newsTexts = map[string][]string{
	"nb": {"Hva er nytt", "Nytt i Yggdrasill PDF %s", "• Leseren har fått kapitler, sidebilder, bokmerker og bibliotek, og husker hvor du slapp.\n• Gå rett til en side, skriv ut, og del filer (også rett fra hovedvinduet).\n• ⚙ Innstillinger, og et velkomstvindu der du kan gjøre programmet til standard for PDF.\n• Tryggere: ødelagte filer og enorme bilder gir en melding i stedet for å krasje.\n• Personvern står i Om-vinduet: programmet samler ikke inn noe."},
	"en": {"What's new", "New in Yggdrasill PDF %s", "• The reader now has chapters, page thumbnails, bookmarks and libraries, and remembers where you left off.\n• Go straight to a page, print, and share files (also straight from the main window).\n• ⚙ Settings, and a welcome window where you can make the program your default for PDF.\n• Safer: damaged files and huge images give a message instead of a crash.\n• Privacy is described in the About window: the program collects nothing."},
}

func init() {
	for i := range languages {
		if v, ok := newsTexts[languages[i].Code]; ok {
			for k, key := range newsKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
