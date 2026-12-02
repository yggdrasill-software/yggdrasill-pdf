package main

// Tekstene til «Legg ved teknisk info» i tilbakemeldingsvinduet, på norsk og engelsk
// (samme tekster som i Yggdrasill Zip). Rekkefølge: avkrysning, knapp,
// «dette sendes» (%s = alt som sendes), linje i personvern-avsnittet i Om.

var techKeys = []string{"fb.tech", "fb.techShow", "fb.techWhat", "about.privacyTech"}

var techTexts = map[string][]string{
	"nb": {"Legg ved teknisk info om PC-en (anbefales ved feil)", "Vis hva som sendes",
		"Dette sendes med meldingen:\n\n%s\n\nIngen navn, brukernavn, filnavn, mappenavn eller serienumre sendes.",
		"• Teknisk info om PC-en (prosessor, minne, skjermkort, skjerm og ledig diskplass) sendes bare hvis du selv huker av for det i tilbakemeldingsvinduet, og du kan se nøyaktig hva som sendes først."},
	"en": {"Include technical info about the PC (recommended for bugs)", "Show what is sent",
		"This is sent with your message:\n\n%s\n\nNo names, user names, file names, folder names or serial numbers are sent.",
		"• Technical info about the PC (processor, memory, graphics card, screen and free disk space) is only sent if you tick it yourself in the feedback window, and you can see exactly what is sent first."},
}

func init() {
	for i := range languages {
		if v, ok := techTexts[languages[i].Code]; ok {
			for k, key := range techKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
