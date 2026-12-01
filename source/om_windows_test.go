//go:build windows

package main

import (
	"strings"
	"testing"
	"time"
)

// Om-teksten skal finnes på alle språk, med navnet ditt, prisløftet og alle funksjonene.
func TestAboutText(t *testing.T) {
	defer SetLanguage("nb")
	for _, l := range languages {
		SetLanguage(l.Code)
		text := AboutText()
		for _, want := range []string{"Yggdrasill Software", "Yggdrasill", "\r\n"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: Om-teksten mangler %q", l.Code, want)
			}
		}
		if strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\n") {
			t.Errorf("%s: linjeskift uten \\r (vises feil i Windows)", l.Code)
		}
		if n := strings.Count(T("about.features"), "\n• "); n != 7 {
			t.Errorf("%s: %d funksjoner i lista, ville ha 7", l.Code, n)
		}
		if strings.Count(T("about.text"), "\n\n") != 4 {
			t.Errorf("%s: Om-teksten skal ha overskrift og fire avsnitt", l.Code)
		}
	}
	SetLanguage("nb")
	if !strings.Contains(AboutText(), "betaler én gang og eier programmet for alltid") {
		t.Error("prisløftet mangler i den norske teksten")
	}
}

// Datoen skal skrives riktig på hvert språk, og alle språk skal ha 12 måneder.
func TestFormatDate(t *testing.T) {
	defer SetLanguage("nb")
	want := map[string]string{
		"nb": "1. desember 2026", "en": "December 1, 2026", "de": "1. Dezember 2026",
		"fr": "1 décembre 2026", "es": "1 de diciembre de 2026", "fi": "1. joulukuuta 2026",
		"pl": "1 grudnia 2026", "zh": "2026年12月1日",
	}
	for _, l := range languages {
		SetLanguage(l.Code)
		if n := len(strings.Split(T("date.months"), ",")); n != 12 {
			t.Errorf("%s: %d måneder", l.Code, n)
		}
		got := FormatDate("2026-12-01")
		if strings.ContainsAny(got, "{}") || !strings.Contains(got, "2026") {
			t.Errorf("%s: %q", l.Code, got)
		}
		if w, ok := want[l.Code]; ok && got != w {
			t.Errorf("%s: fikk %q, ville ha %q", l.Code, got, w)
		}
	}
	if FormatDate("tull") != "tull" {
		t.Error("ugyldig dato skal vises som den er")
	}
	if _, err := time.Parse("2006-01-02", ReleaseDate); err != nil {
		t.Errorf("ReleaseDate %q er ikke en gyldig dato", ReleaseDate)
	}
}

// Siste linje i Om-teksten: uavhengig utvikler, med hjelp av AI (Claude).
func TestAboutCredit(t *testing.T) {
	defer SetLanguage("nb")
	for _, l := range languages {
		SetLanguage(l.Code)
		if !strings.Contains(T("about.text"), "(Claude)") && !strings.Contains(T("about.text"), "（Claude）") {
			t.Errorf("%s: mangler «AI (Claude)»", l.Code)
		}
	}
	SetLanguage("nb")
	if !strings.HasSuffix(T("about.text"), "Laget av Yggdrasill Software, Norge (uavhengig utvikler), med hjelp av AI (Claude).") {
		t.Error("feil siste linje på norsk")
	}
}

func TestRepoURL(t *testing.T) {
	if RepoURL != "https://github.com/yggdrasill-software/yggdrasill-pdf" {
		t.Errorf("fikk %s", RepoURL)
	}
}
