package main

// Tekstene til bokmerkene i leseren, på norsk og engelsk. Legges inn i språkene
// ved oppstart. «about.featMarks» legges til nederst i Om-vinduets funksjonsliste.

var bokmerkeTekster = map[string]map[string]string{
	"nb": {"pan.marks": "Bokmerker", "mark.add": "🔖  Bokmerk side %d", "mark.addNone": "🔖  Bokmerk siden", "mark.added": "✓  Side %d er bokmerket",
		"mark.remove": "Fjern bokmerket", "mark.line": "Side %d · %s",
		"mark.hint":       "Ingen bokmerker ennå.\n\nTrykk på knappen over (eller Ctrl + D) for å bokmerke siden du leser.\n\nProgrammet husker også selv hvor du slapp i hver PDF, og åpner den der neste gang.",
		"mark.missing":    "Finner ikke «%s». Den kan være flyttet, gitt nytt navn eller slettet.",
		"about.featMarks": "• Bokmerker, og PDF-en åpnes der du slapp sist"},
	"en": {"pan.marks": "Bookmarks", "mark.add": "🔖  Bookmark page %d", "mark.addNone": "🔖  Bookmark this page", "mark.added": "✓  Page %d is bookmarked",
		"mark.remove": "Remove bookmark", "mark.line": "Page %d · %s",
		"mark.hint":       "No bookmarks yet.\n\nPress the button above (or Ctrl + D) to bookmark the page you are reading.\n\nThe program also remembers where you left off in each PDF and opens it there next time.",
		"mark.missing":    "Can't find “%s”. It may have been moved, renamed or deleted.",
		"about.featMarks": "• Bookmarks, and PDFs open where you left off"},
}

func init() {
	for i := range languages {
		for k, v := range bokmerkeTekster[languages[i].Code] {
			languages[i].Text[k] = v
		}
	}
}
