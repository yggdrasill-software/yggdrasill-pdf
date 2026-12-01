package main

// Vern mot ødelagte og ondsinnede filer: en PDF eller et bilde skal aldri få
// programmet til å krasje eller bruke opp hele minnet.

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// maxPixels: bilder med flere piksler enn dette (250 megapiksler, mer enn de
// største mobilkameraene) behandles ikke. Et slikt bilde ville trengt over 1 GB
// minne, og er som regel laget for å krasje programmer.
const maxPixels = 250_000_000

// tooManyPixels sier om et bilde på w × h piksler er for stort til å behandles.
func tooManyPixels(w, h int) bool {
	if w <= 0 || h <= 0 || w > maxPixels || h > maxPixels { // (hindrer også overflyt under)
		return true
	}
	return int64(w)*int64(h) > maxPixels
}

// guard gjør en panikk i PDF-biblioteket (typisk på grunn av en ødelagt eller
// ondsinnet fil) om til en vanlig feilmelding i stedet for at programmet krasjer.
// Brukes slik: defer guard(&err).
func guard(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("intern feil ved lesing av fila: %v", r)
	}
}

// cleanStaleTemp fjerner gamle midlertidige mapper fra tidligere kjøringer
// (f.eks. hvis programmet ble avsluttet midt i en jobb).
func cleanStaleTemp() {
	dirs, _ := filepath.Glob(filepath.Join(os.TempDir(), "Yggdrasill PDF *"))
	for _, d := range dirs {
		if st, err := os.Lstat(d); err == nil && st.IsDir() && time.Since(st.ModTime()) > 24*time.Hour {
			os.RemoveAll(d)
		}
	}
}
