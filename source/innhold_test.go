package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
)

func TestReadOutline(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "Bok", 6)
	out := filepath.Join(dir, "med-kapitler.pdf")
	bms := []pdfcpu.Bookmark{
		{Title: "Forord", PageFrom: 1},
		{Title: "  Kapittel   1  Start ", PageFrom: 2, Kids: []pdfcpu.Bookmark{
			{Title: "1.1 Om æøå", PageFrom: 3},
			{Title: "1.2", PageFrom: 4},
		}},
		{Title: "Kapittel 2", PageFrom: 5},
	}
	if err := api.AddBookmarksFile(bg, in, out, bms, true, newConf()); err != nil {
		t.Fatal(err)
	}
	got, err := ReadOutline(out)
	if err != nil {
		t.Fatal(err)
	}
	want := []OutlineItem{
		{"Forord", 0, 0, false},
		{"Kapittel 1 Start", 1, 0, true},
		{"1.1 Om æøå", 2, 1, false},
		{"1.2", 3, 1, false},
		{"Kapittel 2", 4, 0, false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fikk %+v", got)
	}
	// Uten innholdsliste: tom liste, ingen feil.
	if items, err := ReadOutline(in); err != nil || len(items) != 0 {
		t.Fatalf("%v %v", items, err)
	}
	// Ødelagt fil: feil, men ingen krasj.
	bad := filepath.Join(dir, "ødelagt.pdf")
	os.WriteFile(bad, []byte("%PDF-1.7\n1 0 obj << /Type /Catalog /Outlines 2 0 R >>"), 0o644)
	if _, err := ReadOutline(bad); err == nil {
		t.Error("ventet feil for ødelagt fil")
	}
}

func TestOutlineIndexForPage(t *testing.T) {
	items := []OutlineItem{{Page: 0}, {Page: 1}, {Page: 2, Level: 1}, {Page: -1}, {Page: 4}}
	for page, want := range map[int]int{0: 0, 1: 1, 2: 2, 3: 2, 4: 4, 9: 4} {
		if got := OutlineIndexForPage(items, page); got != want {
			t.Errorf("side %d: %d, ville ha %d", page, got, want)
		}
	}
	if OutlineIndexForPage([]OutlineItem{{Page: 3}}, 1) != -1 {
		t.Error("før første kapittel skal gi -1")
	}
}

func TestParsePageInput(t *testing.T) {
	cases := map[string]struct {
		p  int
		ok bool
	}{"1": {0, true}, " 12 ": {11, true}, "0": {0, true}, "999": {19, true}, "": {0, false}, "abc": {0, false}, "-3": {0, true}}
	for in, want := range cases {
		p, ok := ParsePageInput(in, 20)
		if p != want.p || ok != want.ok {
			t.Errorf("%q: %d %v, ville ha %d %v", in, p, ok, want.p, want.ok)
		}
	}
	if _, ok := ParsePageInput("3", 0); ok {
		t.Error("uten dokument skal det ikke gå")
	}
}

func TestCleanTitle(t *testing.T) {
	if got := cleanTitle("  Del\u202e 1 \t\n slutt "); got != "Del 1 slutt" {
		t.Errorf("%q", got)
	}
	if got := cleanTitle(strings.Repeat("x", 500)); len([]rune(got)) != 201 {
		t.Errorf("for lang tittel ble ikke kortet: %d", len([]rune(got)))
	}
	if cleanTitle("\x00") != "…" {
		t.Error("tom tittel")
	}
}

func TestLibraries(t *testing.T) {
	defer SetLanguage("nb")
	SetLanguage("nb")
	dir := t.TempDir()
	path := filepath.Join(dir, "Yggdrasill", "YggdrasillPDF-biblioteker.json")
	st, err := LoadLibraries(path)
	if err != nil || len(st.Libraries) != 0 {
		t.Fatal(st, err)
	}
	if _, err := st.Create("   "); err == nil || err.Error() != "Skriv et navn på biblioteket." {
		t.Fatalf("tomt navn: %v", err)
	}
	if n, err := st.Create("  Regnskap\t2025 "); err != nil || n != "Regnskap 2025" {
		t.Fatal(n, err)
	}
	if _, err := st.Create("regnskap 2025"); err == nil || !strings.Contains(err.Error(), "Regnskap 2025") {
		t.Fatalf("likt navn: %v", err)
	}
	st.Create("Bøker")
	if st.Current != "Bøker" {
		t.Error("nytt bibliotek skal bli valgt")
	}
	if !reflect.DeepEqual(st.Names(), []string{"Bøker", "Regnskap 2025"}) {
		t.Fatal(st.Names())
	}

	a, b := makePDF(t, dir, "Faktura", 1), makePDF(t, dir, "Avtale", 1)
	img := filepath.Join(dir, "bilde.jpg")
	lib := st.Find("regnskap 2025")
	if n := lib.AddFiles([]string{a, b, a, img}, time.Now()); n != 2 {
		t.Fatalf("la til %d", n)
	}
	entries, _ := lib.Entries()
	if len(entries) != 2 || filepath.Base(entries[0].Path) != "Avtale.pdf" || entries[0].Missing {
		t.Fatalf("%+v", entries)
	}
	if err := st.Save(path); err != nil {
		t.Fatal(err)
	}
	st2, err := LoadLibraries(path)
	if err != nil || len(st2.Find("Regnskap 2025").Files) != 2 || st2.Current != "Bøker" {
		t.Fatalf("%+v %v", st2, err)
	}

	// Flyttet fil i en mappe biblioteket alt bruker: finnes igjen av seg selv.
	sub := filepath.Join(dir, "arkiv")
	os.MkdirAll(sub, 0o755)
	c := makePDF(t, sub, "Kvittering", 1)
	lib.AddFiles([]string{c}, time.Now())
	moved := filepath.Join(sub, "Faktura.pdf")
	if err := os.Rename(a, moved); err != nil {
		t.Fatal(err)
	}
	entries, changed := lib.Entries()
	if !changed || !lib.Has(moved) || lib.Has(a) {
		t.Fatalf("flyttet fil ble ikke funnet: %+v", entries)
	}
	// Slettet fil: merkes, men blir stående til brukeren fjerner den.
	os.Remove(b)
	entries, _ = lib.Entries()
	missing := 0
	for _, e := range entries {
		if e.Missing {
			missing++
		}
	}
	if missing != 1 || len(entries) != 3 {
		t.Fatalf("%+v", entries)
	}
	lib.Relocate(b, c) // pekt på en fil som alt er der: den gamle fjernes
	if lib.Has(b) || len(lib.Files) != 2 {
		t.Fatalf("%+v", lib.Files)
	}
	lib.Remove(c)
	if lib.Has(c) {
		t.Fatal("ble ikke fjernet")
	}

	// Bytte navn og slette.
	if _, err := st.Rename("Bøker", "Regnskap 2025"); err == nil {
		t.Fatal("kan ikke få samme navn som et annet bibliotek")
	}
	if n, err := st.Rename("Bøker", "Bøker og blader"); err != nil || n != "Bøker og blader" || st.Current != "Bøker og blader" {
		t.Fatal(n, err, st.Current)
	}
	st.Delete("bøker og blader")
	if st.Find("Bøker og blader") != nil || st.Current != "Regnskap 2025" {
		t.Fatalf("%+v", st)
	}
	if _, err := os.Stat(moved); err != nil {
		t.Fatal("filene skal aldri slettes")
	}
}

func TestLibrariesDamagedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "b.json")
	os.WriteFile(path, []byte("{ikke json"), 0o644)
	st, err := LoadLibraries(path)
	if err == nil || len(st.Libraries) != 0 {
		t.Fatal("skadet fil skal gi feil og tomme biblioteker")
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal("den skadede fila skal tas vare på")
	}
	// Rare data i fila ryddes bort.
	os.WriteFile(path, []byte(`{"libraries":[{"name":"  A "},{"name":"a"},{"name":""},
		{"name":"B","files":[{"path":"relativ.pdf"},{"path":"C:\\x\\bilde.png"},{"path":"C:\\x\\ok.pdf"},{"path":"c:\\X\\OK.PDF"}]}]}`), 0o644)
	st, err = LoadLibraries(path)
	if err != nil || !reflect.DeepEqual(st.Names(), []string{"A", "B"}) || len(st.Find("B").Files) != 1 {
		t.Fatalf("%+v %v", st, err)
	}
}

func TestPanelSettings(t *testing.T) {
	st := ParseSettings(FormatSettings(Settings{Language: "nb", PanelHidden: true, PanelTab: "library"}))
	if !st.PanelHidden || st.PanelTab != "library" {
		t.Fatalf("%+v", st)
	}
	if st := ParseSettings("paneltab=tull\r\n"); st.PanelTab != "" || st.PanelHidden {
		t.Fatalf("%+v", st)
	}
	if !strings.HasSuffix(LibraryFilePath(`C:\AD`, `C:\exe`), filepath.Join("Yggdrasill", "YggdrasillPDF-biblioteker.json")) {
		t.Fatal(LibraryFilePath(`C:\AD`, `C:\exe`))
	}
}
