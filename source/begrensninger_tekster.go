package main

// «Kjente begrensninger» nederst i Om-vinduet, på norsk og engelsk. Ærlig og nøkternt,
// uten å love datoer (tekst fra «Styring\Kjente svakheter og planer.md»).
// Passordbeskyttede PDF-er kan åpnes fra 1.9.1, og tekstsøk kom i 1.10.1, så de punktene er tatt ut.

var limitsTexts = map[string]string{
	"nb": "Kjente begrensninger: programmet er ikke digitalt signert ennå, så Windows kan advare første gang. Leseren kan ikke fylle ut skjemaer, og skannede sider uten tekst kan ikke søkes i. Vi retter meldte feil først, og legger til én ny ting om gangen, uten å love noen dato. Programmet finnes på norsk og engelsk. Ønsker du et annet språk, si fra med ✉ Tilbakemelding, så vurderer vi det.",
	"en": "Known limitations: the program is not digitally signed yet, so Windows may warn the first time. The reader can't fill in forms, and scanned pages without text can't be searched. We fix reported bugs first, and add one new thing at a time, without promising dates. The program is available in English and Norwegian. If you would like another language, let us know with ✉ Feedback and we will consider it.",
}

func init() {
	for i := range languages {
		if v, ok := limitsTexts[languages[i].Code]; ok {
			languages[i].Text["about.limits"] = v
		}
	}
}
