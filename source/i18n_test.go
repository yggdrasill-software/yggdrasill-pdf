package main

import (
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var verbRE = regexp.MustCompile(`%[-+# 0-9*.]*[a-zA-Z%]`)

// Alle språk skal ha alle tekster, og %d/%s skal stå i samme rekkefølge som på norsk,
// ellers blir meldingene feil eller programmet viser rare tegn.
func TestTranslationsComplete(t *testing.T) {
	base := languages[0].Text
	codes := map[string]bool{}
	for _, l := range languages {
		if codes[l.Code] {
			t.Errorf("språkkoden %q finnes to ganger", l.Code)
		}
		codes[l.Code] = true
		if l.Name == "" || l.Plural == nil {
			t.Errorf("%s: mangler navn eller flertallsregel", l.Code)
		}
		for key, nb := range base {
			// Flertallsformer: «other» må alltid finnes, de andre bare der språket bruker dem.
			if strings.HasPrefix(key, "count.") && !strings.HasSuffix(key, ".other") {
				continue
			}
			s, ok := l.Text[key]
			if !ok {
				t.Errorf("%s: mangler %q", l.Code, key)
				continue
			}
			if strings.TrimSpace(s) == "" {
				t.Errorf("%s: %q er tom", l.Code, key)
			}
			if got, want := verbRE.FindAllString(s, -1), verbRE.FindAllString(nb, -1); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %q har %v, norsk har %v", l.Code, key, got, want)
			}
		}
		for key, s := range l.Text {
			if _, ok := base[key]; !ok && !strings.HasPrefix(key, "count.") {
				t.Errorf("%s: ukjent nøkkel %q (skrivefeil?)", l.Code, key)
			}
			if strings.HasPrefix(key, "count.") && verbRE.FindAllString(s, -1)[0] != "%d" {
				t.Errorf("%s: %q må inneholde %%d", l.Code, key)
			}
		}
		// Språk med «few»-form må ha den for alle tellinger.
		if l.Plural(3) == "few" {
			for _, k := range []string{"count.pages.few", "count.files.few", "count.images.few"} {
				if _, ok := l.Text[k]; !ok {
					t.Errorf("%s: mangler %q", l.Code, k)
				}
			}
		}
		// Knappetekster skal ha to linjer (overskrift + forklaring).
		for key, s := range l.Text {
			if strings.HasPrefix(key, "act.") && strings.Count(s, "\n") != 1 {
				t.Errorf("%s: %q skal ha nøyaktig to linjer", l.Code, key)
			}
		}
	}
}

func TestPluralForms(t *testing.T) {
	defer SetLanguage("nb")
	cases := []struct {
		lang string
		n    int
		want string
	}{
		{"nb", 1, "1 side"}, {"nb", 2, "2 sider"},
		{"en", 1, "1 page"}, {"en", 5, "5 pages"},
		{"fr", 0, "0 page"}, {"fr", 2, "2 pages"},
		{"pl", 1, "1 strona"}, {"pl", 3, "3 strony"}, {"pl", 5, "5 stron"}, {"pl", 13, "13 stron"}, {"pl", 22, "22 strony"},
		{"uk", 1, "1 сторінка"}, {"uk", 4, "4 сторінки"}, {"uk", 11, "11 сторінок"}, {"uk", 21, "21 сторінка"},
		{"zh", 1, "1 页"}, {"zh", 7, "7 页"},
		{"ru", 1, "1 страница"}, {"ru", 3, "3 страницы"}, {"ru", 5, "5 страниц"}, {"ru", 21, "21 страница"},
		{"tr", 1, "1 sayfa"}, {"tr", 5, "5 sayfa"}, {"ja", 2, "2 ページ"}, {"ko", 2, "2페이지"},
	}
	for _, c := range cases {
		if !SetLanguage(c.lang) {
			t.Fatalf("ukjent språk %s", c.lang)
		}
		if got := N("count.pages", c.n); got != c.want {
			t.Errorf("%s N(%d) = %q, ville ha %q", c.lang, c.n, got, c.want)
		}
	}
}

// Samme 18 språk som Yggdrasill Zip.
func TestEighteenLanguages(t *testing.T) {
	want := []string{"nb", "en", "sv", "da", "fi", "de", "fr", "es", "pt", "it", "nl", "pl", "uk", "zh", "tr", "ru", "ja", "ko"}
	if len(languages) != len(want) {
		t.Fatalf("%d språk, ville ha %d", len(languages), len(want))
	}
	for i, c := range want {
		if languages[i].Code != c {
			t.Errorf("språk %d er %s, ville ha %s", i, languages[i].Code, c)
		}
	}
}

func TestSetLanguage(t *testing.T) {
	defer SetLanguage("nb")
	if SetLanguage("xx") {
		t.Error("ukjent språk skal avvises")
	}
	if CurrentLanguage() != "nb" {
		t.Error("standard skal være norsk")
	}
	SetLanguage("de")
	if T("btn.clear") != "Liste leeren" {
		t.Errorf("fikk %q", T("btn.clear"))
	}
}

// Feilmeldinger og filnavn skal følge valgt språk.
func TestMessagesFollowLanguage(t *testing.T) {
	defer SetLanguage("nb")
	SetLanguage("en")
	_, err := ParsePages("12", 10)
	if err == nil || FriendlyError(err) != "Page 12 does not exist. The document only has 10 pages." {
		t.Errorf("fikk %v", err)
	}
	// «last» skal virke på alle språk, uansett hvilket som er valgt.
	got, err := ParsePages("9-siste, last", 10)
	if err != nil || !reflect.DeepEqual(got, []int{9, 10, 10}) {
		t.Errorf("fikk %v, %v", got, err)
	}

	dir := t.TempDir()
	in := makePDF(t, dir, "Report", 2)
	files, err := SplitPages(in, filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(files[0]) != "Report - page 01.pdf" {
		t.Errorf("uventet filnavn %q", filepath.Base(files[0]))
	}
	if err := DeletePages(in, filepath.Join(dir, "x.pdf"), "1-2"); err == nil ||
		FriendlyError(err) != "You cannot delete all the pages. Nothing would be left." {
		t.Errorf("fikk %v", err)
	}
	if msg := FriendlyError(ErrNotSmaller); !strings.Contains(msg, "already well compressed") {
		t.Errorf("fikk %q", msg)
	}
}

// Første gang programmet åpnes skal det være på engelsk, uansett Windows-språk.
func TestDefaultLanguageIsEnglish(t *testing.T) {
	defer SetLanguage("nb")
	if DefaultLanguage != "en" {
		t.Errorf("standardspråk er %q, skal være engelsk", DefaultLanguage)
	}
	if !SetLanguage(DefaultLanguage) {
		t.Fatal("standardspråket finnes ikke i lista")
	}
	if T("btn.add") != "Add files…" {
		t.Errorf("fikk %q", T("btn.add"))
	}
}

// Hvert språk skal ha sitt eget flagg, og flaggene skal se riktige ut.
func TestFlags(t *testing.T) {
	seen := map[string]string{}
	for _, l := range languages {
		if _, ok := flags[l.Code]; !ok {
			t.Errorf("%s mangler flagg", l.Code)
			continue
		}
		img := FlagImage(l.Code, 30, 20)
		// Flagget skal ikke være likt noe annet flagg.
		sig := string(img.Pix)
		if other, dup := seen[sig]; dup {
			t.Errorf("%s og %s har likt flagg", l.Code, other)
		}
		seen[sig] = l.Code
	}
	// Stikkprøver av farger midt i ulike felt (i et stort bilde, så kantene ikke spiller inn).
	at := func(code string, x, y float64) rgb {
		img := FlagImage(code, 302, 202)
		return img.RGBAAt(1+int(x*300), 1+int(y*200))
	}
	checks := []struct {
		code string
		x, y float64
		want uint32
	}{
		{"nb", 0.1, 0.1, 0xBA0C2F}, {"nb", 0.36, 0.5, 0x00205B}, // rød bakgrunn, blått kors
		{"sv", 0.1, 0.1, 0x006AA7}, {"sv", 0.375, 0.9, 0xFECC02},
		{"de", 0.5, 0.1, 0x000000}, {"de", 0.5, 0.5, 0xDD0000}, {"de", 0.5, 0.9, 0xFFCE00},
		{"fr", 0.1, 0.5, 0x0055A4}, {"fr", 0.9, 0.5, 0xEF4135},
		{"uk", 0.5, 0.2, 0x0057B7}, {"uk", 0.5, 0.8, 0xFFD700},
		{"en", 0.5, 0.5, 0xC8102E}, {"en", 0.25, 0.05, 0x012169},
		{"zh", 0.9, 0.9, 0xEE1C25}, {"zh", 0.167, 0.25, 0xFFDE00}, // rød, stor gul stjerne
		{"pt", 0.05, 0.05, 0x009739}, {"pt", 0.5, 0.5, 0x002776}, {"pt", 0.2, 0.5, 0xFEDF00}, // Brasil
		{"ru", 0.5, 0.1, 0xFFFFFF}, {"ru", 0.5, 0.5, 0x0039A6}, {"ru", 0.5, 0.9, 0xD52B1E},
		{"tr", 0.1, 0.1, 0xE30A17}, {"tr", 0.583, 0.5, 0xFFFFFF}, // rødt, hvit stjerne
		{"ja", 0.5, 0.5, 0xBC002D}, {"ja", 0.05, 0.05, 0xFFFFFF},
		{"ko", 0.5, 0.3, 0xCD2E3A}, {"ko", 0.5, 0.7, 0x0047A0}, {"ko", 0.05, 0.5, 0xFFFFFF},
	}
	for _, ch := range checks {
		if got := at(ch.code, ch.x, ch.y); got != hx(ch.want) {
			t.Errorf("%s (%.2f, %.2f): fikk %v, ville ha %06X", ch.code, ch.x, ch.y, got, ch.want)
		}
	}
}
