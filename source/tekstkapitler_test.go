package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFindTextChaptersRealPDF(t *testing.T) {
	// Laget med Microsoft Edge («Skriv ut til PDF»): ingen innebygd innholdsliste,
	// Type0-skrifter med ToUnicode, og en innholdsfortegnelse med prikker.
	if items, err := ReadOutline("testdata/bok-uten-innholdsliste.pdf"); err != nil || len(items) != 0 {
		t.Fatalf("testfila skal ikke ha innebygd innholdsliste: %v %v", items, err)
	}
	got, err := FindTextChapters("testdata/bok-uten-innholdsliste.pdf")
	if err != nil {
		t.Fatal(err)
	}
	want := []OutlineItem{
		{Title: "Chapter 1 – The Beginning", Page: 1},
		{Title: "Chapter 2 – Æsir and Vanir", Page: 2},
		{Title: "Chapter 3 – The End", Page: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fikk %+v", got)
	}
}

func lines(sz float64, txt ...string) []textLine {
	var out []textLine
	for _, t := range txt {
		out = append(out, textLine{Text: t, Size: sz})
	}
	return out
}

func TestChaptersFromLinesBooks(t *testing.T) {
	body := "And it came to pass in those days that a long line of ordinary text was written here."
	pages := [][]textLine{
		lines(11, "CONTENTS", "PREFACE", "BOOK I. Containing The Interval", "CHAPTER 1. The Constitution Of The World", "CHAPTER 2. Concerning Adam", "CHAPTER 3. Concerning The Flood", "BOOK II."),
		lines(11, "PREFACE", body, body),
		lines(11, body, "BOOK I. Containing The Interval Of Three", "Thousand Years.", "CHAPTER 1. The Constitution Of The World And The", body),
		lines(11, body, "CHAPTER 2. Concerning The Posterity Of Adam", body, body),
		lines(11, "BOOK II. Containing The Interval", "CHAPTER 1. How Esau Sold His Birthright", body),
	}
	got := ChaptersFromLines(pages)
	want := []OutlineItem{
		{Title: "PREFACE", Page: 1, Level: 1},
		{Title: "BOOK I. Containing The Interval Of Three", Page: 2, Level: 0, HasKids: true},
		{Title: "CHAPTER 1. The Constitution Of The World And The", Page: 2, Level: 1},
		{Title: "CHAPTER 2. Concerning The Posterity Of Adam", Page: 3, Level: 1},
		{Title: "BOOK II. Containing The Interval", Page: 4, Level: 0, HasKids: true},
		{Title: "CHAPTER 1. How Esau Sold His Birthright", Page: 4, Level: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fikk\n%+v", got)
	}
}

func TestChaptersFromLinesRunningHeaderAndLanguages(t *testing.T) {
	body := "Vanlig tekst i boka, litt lang for at den skal telle som brødtekst her."
	pages := [][]textLine{
		lines(11, "Kapittel 1 – Start", body),
		lines(11, "Kapittel 1 – Start", body), // topptekst som gjentas
		lines(11, "Kapittel 2 – Videre 23", body),
		lines(11, "Kapitel 3", body),
	}
	got := ChaptersFromLines(pages)
	if len(got) != 3 || got[1].Title != "Kapittel 2 – Videre" || got[2].Page != 3 {
		t.Fatalf("%+v", got)
	}
}

func TestChaptersFromLinesBigHeadings(t *testing.T) {
	body := "Ordinary body text that goes on and on across the page for a while."
	pages := [][]textLine{
		append(lines(30, "My Big Book"), lines(11, body)...),
		lines(11, body, body),
		append(lines(24, "The First Part"), lines(11, body, body)...),
		lines(11, body, body),
		append(lines(24, "Another Story"), lines(11, body)...),
	}
	got := ChaptersFromLines(pages)
	if len(got) != 3 || got[1].Title != "The First Part" || got[2].Page != 4 {
		t.Fatalf("%+v", got)
	}
	// Ingen overskrifter i det hele tatt: ingen kapitler.
	if got := ChaptersFromLines([][]textLine{lines(11, body), lines(11, body)}); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestParseToUnicode(t *testing.T) {
	cmap := []byte(`/CIDInit /ProcSet findresource begin
2 begincodespacerange <0000> <FFFF> endcodespacerange
2 beginbfchar
<0003> <0020>
<0011> <00E6>
endbfchar
2 beginbfrange
<0024> <0026> <0041>
<0030> <0031> [<0078> <D83DDE00>]
endbfrange`)
	m := parseToUnicode(cmap)
	want := map[uint32]string{3: " ", 0x11: "æ", 0x24: "A", 0x25: "B", 0x26: "C", 0x30: "x", 0x31: "😀"}
	if !reflect.DeepEqual(m, want) {
		t.Fatalf("%v", m)
	}
}

func TestContentLexer(t *testing.T) {
	f := &pdfFont{enc: winAnsi, dw: 500}
	content := []byte(`BT /F1 12 Tf 1 0 0 1 72 700 Tm (Hello \(world\)) Tj 0 -14 Td [(Ny) -300 (linje)] TJ ET
BI /W 2 /H 1 ID ` + "\x00\xff EI" + ` BT /F1 24 Tf 72 600 Td <4B6170> Tj ET`)
	got := runContent(content, map[string]*pdfFont{"F1": f})
	want := []textLine{{"Hello (world)", 12}, {"Ny linje", 12}, {"Kap", 24}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

func TestChaptersUseTOCTitles(t *testing.T) {
	body := "Ordinary body text that goes on and on across the page for a while."
	pages := [][]textLine{
		lines(12, "Table of Contents", "Chapter 1 – The First Light........ 1", "Chapter 2 – After the Sun ........ 3", "Chapter 3 – End of It ........ 5"),
		append(lines(12, "1"), append(lines(22, "Chapter1"), lines(18, "TheFirstLight")...)...),
		lines(12, "2", body),
		append(lines(12, "3"), append(lines(22, "Chapter 2"), lines(18, "AftertheSun")...)...),
		lines(12, "4", body),
		append(lines(12, "5"), append(lines(22, "CHAPTER 3"), lines(18, "END OF IT")...)...),
	}
	got := ChaptersFromLines(pages)
	want := []string{"Chapter 1 – The First Light", "Chapter 2 – After the Sun", "Chapter 3 – End of It"}
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	for i, w := range want {
		if got[i].Title != w || got[i].Page != 1+2*i {
			t.Errorf("%d: %+v", i, got[i])
		}
	}
}

func TestChaptersFromTOCOnly(t *testing.T) {
	// Overskriftene er tegnet som figurer (ingen tekst), men innholdsfortegnelsen finnes,
	// og sidetallene står nederst på sidene (forskjøvet med to sider).
	body := "Ordinary body text that goes on and on across the page for a while."
	pages := [][]textLine{
		lines(30, "My Book"),
		lines(12, "Contents", "Preface ........ 1", "The Journey ........ 2", "The Return ........ 4"),
	}
	for n := 1; n <= 5; n++ {
		pages = append(pages, lines(12, body, body, fmt.Sprint(n)))
	}
	got := ChaptersFromLines(pages)
	want := []OutlineItem{{Title: "Preface", Page: 2}, {Title: "The Journey", Page: 3}, {Title: "The Return", Page: 5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

// En side der all teksten ligger inni et skjema-objekt (Form XObject), slik
// «Skriv ut til PDF» og mange e-bok-verktøy lager det.
func TestTextInsideFormXObject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "form.pdf")
	writeFormPDF(t, path, []string{"Chapter 1 - Start", "Chapter 2 - Middle", "Chapter 3 - End"})
	got, err := FindTextChapters(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1].Title != "Chapter 2 - Middle" || got[2].Page != 2 {
		t.Fatalf("%+v", got)
	}
}

// writeFormPDF lager en enkel PDF for hånd: hver side tegner et skjema-objekt med en overskrift.
func writeFormPDF(t *testing.T, path string, titles []string) {
	var objs []string
	n := len(titles)
	kids := ""
	for i := range titles {
		kids += fmt.Sprintf("%d 0 R ", 4+3*i)
	}
	objs = append(objs, "<< /Type /Catalog /Pages 2 0 R >>")
	objs = append(objs, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, n))
	objs = append(objs, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	for i, title := range titles {
		pageNr, contentNr, formNr := 4+3*i, 5+3*i, 6+3*i
		_ = pageNr
		objs = append(objs, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 400] /Resources << /XObject << /X1 %d 0 R >> >> /Contents %d 0 R >>", formNr, contentNr))
		c := "q 1 0 0 1 0 0 cm /X1 Do Q"
		objs = append(objs, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(c), c))
		f := fmt.Sprintf("BT /F1 24 Tf 20 350 Td (%s) Tj ET BT /F1 11 Tf 20 300 Td (Some ordinary body text on the page goes here.) Tj ET", title)
		objs = append(objs, fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 300 400] /Resources << /Font << /F1 3 0 R >> >> /Length %d >>\nstream\n%s\nendstream", len(f), f))
	}
	var b strings.Builder
	b.WriteString("%PDF-1.7\n")
	offs := make([]int, len(objs))
	for i, o := range objs {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, x)
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
