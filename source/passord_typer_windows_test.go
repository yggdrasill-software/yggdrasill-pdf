//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Alle vanlige krypteringstyper: RC4 40 og 128 bit, AES-128 og AES-256.
// For hver: trenger passord, feil passord avvises, både brukerpassord og eierpassord
// låser opp, verktøyene virker, leseren viser siden, og ingen dekryptert kopi havner
// i temp-mappen.
func TestPasswordEncryptionTypes(t *testing.T) {
	types := []struct {
		name string
		conf func(u, o string) *model.Configuration
	}{
		{"RC4-40", func(u, o string) *model.Configuration { return model.NewRC4Configuration(u, o, 40) }},
		{"RC4-128", func(u, o string) *model.Configuration { return model.NewRC4Configuration(u, o, 128) }},
		{"AES-128", func(u, o string) *model.Configuration { return model.NewAESConfiguration(u, o, 128) }},
		{"AES-256", func(u, o string) *model.Configuration { return model.NewAESConfiguration(u, o, 256) }},
	}
	for _, typ := range types {
		for _, which := range []string{"user", "owner"} {
			t.Run(typ.name+"/"+which, func(t *testing.T) {
				dir := t.TempDir()
				in := makePDF(t, dir, "plain", 2)
				p := filepath.Join(dir, "locked.pdf")
				if err := api.EncryptFile(bg, in, p, typ.conf("bruker1", "eier2")); err != nil {
					t.Fatal(err)
				}
				pw := map[string]string{"user": "bruker1", "owner": "eier2"}[which]
				if !NeedsPassword(p) {
					t.Fatal("skulle trenge passord")
				}
				if CheckPassword(p, "feil") {
					t.Fatal("feil passord godtatt")
				}
				if !CheckPassword(p, pw) {
					t.Fatalf("%s-passordet avvist", which)
				}
				before := tempEntries(t)
				SetPassword(p, pw)
				defer SetPassword(p, "")
				if n, err := PageCount(p); err != nil || n != 2 {
					t.Fatalf("sider: %d %v", n, err)
				}
				out := filepath.Join(dir, "ut.pdf")
				if err := RotatePages(p, out, "1", 90); err != nil {
					t.Fatalf("roter: %v", err)
				}
				if NeedsPassword(out) {
					t.Fatal("ny fil skal ikke ha passord")
				}
				onEngineWait(func() {
					v, err := OpenPdfView(p, pw)
					if err != nil {
						t.Fatalf("leseren: %v", err)
					}
					defer v.Close()
					if v.Pages != 2 {
						t.Errorf("leseren: %d sider", v.Pages)
					}
					if _, err := v.Render(0, 200); err != nil {
						t.Errorf("tegne: %v", err)
					}
				})
				if after := tempEntries(t); after != before {
					t.Fatalf("noe ble lagt i temp-mappen (%s -> %s)", before, after)
				}
			})
		}
	}
}

// tempEntries er en enkel oversikt over hva som ligger øverst i temp-mappen
// (utenom testens egne mapper), så vi ser om en dekryptert kopi dukker opp.
func tempEntries(t *testing.T) string {
	es, err := os.ReadDir(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range es {
		if filepath.Ext(e.Name()) == ".pdf" || e.Name() == "Yggdrasill PDF" {
			n++
		}
	}
	return fmt.Sprint(n)
}
