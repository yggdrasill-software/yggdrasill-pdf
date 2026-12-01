package main

// Språkstøtte. Alle tekster ligger i oversettelser.go, med norsk som grunnlag.
// Mangler en tekst i et språk, brukes den norske.

import (
	"fmt"
	"strings"
)

// Language er ett språk programmet kan vises på.
type Language struct {
	Code   string             // f.eks. "nb", "en"
	Name   string             // navnet på språket, skrevet på språket selv
	Plural func(n int) string // "one", "few" eller "other"
	Text   map[string]string
}

// DefaultLanguage er språket programmet starter på første gang, før brukeren har valgt.
// Etter at brukeren har valgt et språk, huskes valget (se gui_windows.go).
const DefaultLanguage = "en"

var curLang = 0 // indeks i languages; 0 = norsk (grunnlaget for oversettelsene)

// SetLanguage bytter språk. Ukjent kode gir false og ingen endring.
func SetLanguage(code string) bool {
	for i, l := range languages {
		if l.Code == code {
			curLang = i
			return true
		}
	}
	return false
}

// CurrentLanguage returnerer koden til språket som er i bruk.
func CurrentLanguage() string { return languages[curLang].Code }

func lookup(key string) string {
	if s, ok := languages[curLang].Text[key]; ok {
		return s
	}
	if s, ok := languages[0].Text[key]; ok {
		return s
	}
	return key
}

// T henter en tekst på gjeldende språk og fyller inn eventuelle verdier.
func T(key string, a ...any) string {
	s := lookup(key)
	if len(a) == 0 {
		return s
	}
	return fmt.Sprintf(s, a...)
}

// N gir riktig flertallsform, f.eks. N("count.pages", 3) = "3 sider".
func N(key string, n int) string {
	l := languages[curLang]
	form := "other"
	if l.Plural != nil {
		form = l.Plural(n)
	}
	k := key + "." + form
	if _, ok := l.Text[k]; !ok {
		k = key + ".other"
	}
	return fmt.Sprintf(lookup(k), n)
}

// lastWords er ordene for «siste side» på alle språk, så «5-last» virker uansett språk.
func lastWords() map[string]bool {
	m := map[string]bool{}
	for _, l := range languages {
		if w, ok := l.Text["pages.last"]; ok {
			m[strings.ToLower(w)] = true
		}
	}
	return m
}

// UserError er en feilmelding som allerede er skrevet for brukeren.
type UserError struct{ msg string }

func (e *UserError) Error() string { return e.msg }

func uerr(key string, a ...any) error { return &UserError{T(key, a...)} }

// Flertallsregler.
func pluralOne(n int) string {
	if n == 1 {
		return "one"
	}
	return "other"
}

func pluralFrench(n int) string {
	if n == 0 || n == 1 {
		return "one"
	}
	return "other"
}

func pluralPolish(n int) string {
	switch {
	case n == 1:
		return "one"
	case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
		return "few"
	}
	return "other"
}

func pluralUkrainian(n int) string {
	switch {
	case n%10 == 1 && n%100 != 11:
		return "one"
	case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
		return "few"
	}
	return "other"
}

func pluralNone(int) string { return "other" }
