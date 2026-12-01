package main

import "testing"

func TestSettingsRoundTrip(t *testing.T) {
	for _, st := range []Settings{
		{Language: "nb", Dark: true},
		{Language: "zh", Dark: false},
	} {
		if got := ParseSettings(FormatSettings(st)); got != st {
			t.Errorf("fikk %+v, ville ha %+v", got, st)
		}
	}
}

func TestSettingsDefaults(t *testing.T) {
	// Ingen fil / tom fil: ikke valgt språk (= engelsk) og lys modus.
	if got := ParseSettings(""); got != (Settings{}) {
		t.Errorf("fikk %+v", got)
	}
	// Eldre ini-fil fra versjon 1.1/1.2 uten «theme» skal fortsatt virke.
	if got := ParseSettings("; Yggdrasill PDF\r\nlanguage=de\r\n"); got != (Settings{Language: "de"}) {
		t.Errorf("fikk %+v", got)
	}
	// Tåler mellomrom, store bokstaver og rot.
	if got := ParseSettings("tull\n  Theme = DARK \nlanguage= sv\n"); got != (Settings{Language: "sv", Dark: true}) {
		t.Errorf("fikk %+v", got)
	}
}

func TestThemeTranslations(t *testing.T) {
	defer SetLanguage("nb")
	for _, l := range languages {
		SetLanguage(l.Code)
		if T("theme.dark") == T("theme.light") {
			t.Errorf("%s: lys og mørk modus har lik tekst", l.Code)
		}
	}
	SetLanguage("en")
	if T("theme.dark") != "Dark mode" {
		t.Errorf("fikk %q", T("theme.dark"))
	}
}
