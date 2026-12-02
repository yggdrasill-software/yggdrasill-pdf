package main

// Tekstene til sidepanelet i leseren (kapitler, sider, bibliotek) og «gå til
// side», på norsk og engelsk. Legges inn i språkene ved oppstart. Linjen
// «about.featLib» legges til nederst i funksjonslisten i Om-vinduet.

var innholdTekster = map[string]map[string]string{
	"nb": {
		"view.of": "av %d", "pan.toggle": "☰  Innhold", "pan.outline": "Kapitler", "pan.pages": "Sider", "pan.library": "Bibliotek",
		"pan.noDoc": "Åpne en PDF for å se sidene her.", "pan.pageN": "Side %d", "btn.libraries": "Biblioteker",
		"lib.menuNew": "Nytt bibliotek…", "lib.menuRename": "Gi nytt navn…", "lib.menuDelete": "Slett biblioteket…",
		"lib.hintNone":      "Med biblioteker samler du PDF-er du vil finne igjen, f.eks. «Regnskap», «Bøker» og «Arbeid».\n\nTrykk på knappen over for å lage ditt første bibliotek.",
		"lib.hintEmpty":     "Biblioteket er tomt.\n\nÅpne en PDF og trykk «Legg til denne», eller trykk «Legg til filer…».",
		"lib.open":          "Åpne",
		"lib.remove":        "Fjern fra biblioteket",
		"lib.addCurrent":    "＋ Legg til denne",
		"lib.addFiles":      "Legg til filer…",
		"lib.newTitle":      "Nytt bibliotek",
		"lib.newPrompt":     "Hva skal biblioteket hete? (f.eks. Regnskap, Bøker eller Arbeid)",
		"lib.renamePrompt":  "Nytt navn på «%s»:",
		"lib.confirmDelete": "Slette biblioteket «%s»?\n\nBare listen slettes. PDF-filene blir liggende der de er.",
		"lib.confirmRemove": "Fjerne «%s» fra biblioteket?\n\nSelve fila slettes ikke.",
		"lib.errEmpty":      "Skriv et navn på biblioteket.",
		"lib.errExists":     "Det finnes allerede et bibliotek som heter «%s».",
		"lib.missing":       "Finnes ikke lenger (flyttet eller slettet?)",
		"lib.askLocate":     "Finner ikke «%s». Den kan være flyttet, gitt nytt navn eller slettet.\n\nVil du finne den selv?",
		"lib.noOpenPdf":     "Åpne en PDF i leseren først, så kan du legge den i biblioteket.",
		"lib.saveError":     "Kunne ikke lagre bibliotekene:\n%s",
		"lib.loadError":     "Fila med bibliotekene var skadet. Den er tatt vare på (som .bak), og du starter med tomme biblioteker.",
		"about.featLib":     "• Innholdsliste, gå til side og egne PDF-biblioteker i leseren",
	},
	"en": {
		"view.of": "of %d", "pan.toggle": "☰  Contents", "pan.outline": "Chapters", "pan.pages": "Pages", "pan.library": "Library",
		"pan.noDoc": "Open a PDF to see its pages here.", "pan.pageN": "Page %d", "btn.libraries": "Libraries",
		"lib.menuNew": "New library…", "lib.menuRename": "Rename…", "lib.menuDelete": "Delete library…",
		"lib.hintNone":      "Libraries let you collect PDFs you want to find again, for example “Accounts”, “Books” and “Work”.\n\nPress the button above to make your first library.",
		"lib.hintEmpty":     "This library is empty.\n\nOpen a PDF and press “Add this one”, or press “Add files…”.",
		"lib.open":          "Open",
		"lib.remove":        "Remove from library",
		"lib.addCurrent":    "＋ Add this one",
		"lib.addFiles":      "Add files…",
		"lib.newTitle":      "New library",
		"lib.newPrompt":     "What should the library be called? (for example Accounts, Books or Work)",
		"lib.renamePrompt":  "New name for “%s”:",
		"lib.confirmDelete": "Delete the library “%s”?\n\nOnly the list is deleted. The PDF files stay where they are.",
		"lib.confirmRemove": "Remove “%s” from the library?\n\nThe file itself is not deleted.",
		"lib.errEmpty":      "Type a name for the library.",
		"lib.errExists":     "There is already a library called “%s”.",
		"lib.missing":       "No longer found (moved or deleted?)",
		"lib.askLocate":     "Can't find “%s”. It may have been moved, renamed or deleted.\n\nDo you want to find it yourself?",
		"lib.noOpenPdf":     "Open a PDF in the reader first, then you can add it to the library.",
		"lib.saveError":     "Could not save the libraries:\n%s",
		"lib.loadError":     "The file with your libraries was damaged. It has been kept (as .bak), and you start with empty libraries.",
		"about.featLib":     "• Table of contents, go to page and your own PDF libraries in the reader",
	},
}

func init() {
	for i := range languages {
		for k, v := range innholdTekster[languages[i].Code] {
			languages[i].Text[k] = v
		}
	}
}
