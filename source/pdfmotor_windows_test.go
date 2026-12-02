//go:build windows

package main

import (
	"path/filepath"
	"testing"
)

// Sjekker at Windows' PDF-motor kan åpne og tegne en side.
func TestPdfViewRender(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "vis", 3)

	onEngineWait(func() {
		v, err := OpenPdfView(in, "")
		if err != nil {
			t.Fatalf("åpne: %v", err)
		}
		defer v.Close()
		if v.Pages != 3 {
			t.Errorf("fikk %d sider, ville ha 3", v.Pages)
		}
		w, h, err := v.PageSize(0)
		// Testsidene er liggende A4 (bildene er bredere enn høye).
		if err != nil || w < 837 || w > 847 || h < 590 || h > 600 {
			t.Errorf("sidestørrelse %v x %v (%v), ville ha liggende A4 842 x 595", w, h, err)
		}
		img, err := v.Render(1, 400)
		if err != nil {
			t.Fatalf("tegne: %v", err)
		}
		b := img.Bounds()
		if b.Dx() < 398 || b.Dx() > 402 || b.Dy() < 279 || b.Dy() > 287 {
			t.Errorf("bildestørrelse %v", b)
		}
		// Hjørnet skal være hvitt papir, midten skal ha farge fra testbildet.
		if c := img.RGBAAt(2, 2); c.R < 250 || c.G < 250 || c.B < 250 {
			t.Errorf("hjørnet er ikke hvitt: %v", c)
		}
		if c := img.RGBAAt(200, b.Dy()/2); c.R > 245 && c.G > 245 && c.B > 245 {
			t.Errorf("midten er hvit, bildet ble ikke tegnet: %v", c)
		}
		// Andre gang skal størrelsen også stemme (skaleringen er lært).
		if img2, err := v.Render(0, 300); err != nil || abs(img2.Bounds().Dx()-300) > 2 {
			t.Errorf("andre tegning: %v, %v", img2.Bounds(), err)
		}
		if _, err := v.Render(5, 100); err == nil {
			t.Error("side 6 finnes ikke, skulle feilet")
		}
	})
}

func TestPdfViewBadFile(t *testing.T) {
	dir := t.TempDir()
	onEngineWait(func() {
		if _, err := OpenPdfView(filepath.Join(dir, "finnes-ikke.pdf"), ""); err == nil {
			t.Error("skulle feilet for fil som ikke finnes")
		}
	})
}

// En PDF som «Sett passord» har laget (PDF 2.0, AES-256 R6), skal leseren
// kunne vise med riktig passord (P1). Windows' egen motor (Windows.Data.Pdf)
// kan ikke R6 (0x80048040), så dette går via dekryptering i minnet.
func TestPdfViewOwnEncryptedR6(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "r6", 2)
	locked := filepath.Join(dir, "r6-locked.pdf")
	if err := EncryptPDF(in, locked, "Blåbær-123"); err != nil {
		t.Fatal(err)
	}
	onEngineWait(func() {
		SetPassword(locked, "feil")
		if v, err := OpenPdfView(locked, "feil"); err == nil {
			v.Close()
			t.Error("åpnet med feil passord")
		}
		SetPassword(locked, "Blåbær-123")
		defer SetPassword(locked, "")
		v, err := OpenPdfView(locked, "Blåbær-123")
		if err != nil {
			t.Fatalf("leseren åpnet ikke R6-fila: %v", err)
		}
		defer v.Close()
		if v.Pages != 2 {
			t.Errorf("fikk %d sider", v.Pages)
		}
		if _, err := v.Render(0, 300); err != nil {
			t.Errorf("tegne: %v", err)
		}
	})
}

// En passordbeskyttet PDF åpnes i Windows' PDF-motor bare med riktig passord.
func TestPdfViewPassword(t *testing.T) {
	p := encryptedPDF(t, "hemmelig", "eier123")
	onEngineWait(func() {
		if v, err := OpenPdfView(p, ""); err == nil {
			v.Close()
			t.Error("åpnet uten passord")
		}
		if v, err := OpenPdfView(p, "feil"); err == nil {
			v.Close()
			t.Error("åpnet med feil passord")
		}
		v, err := OpenPdfView(p, "hemmelig")
		if err != nil {
			t.Fatalf("med riktig passord: %v", err)
		}
		defer v.Close()
		if v.Pages != 3 {
			t.Errorf("fikk %d sider", v.Pages)
		}
		if _, err := v.Render(0, 300); err != nil {
			t.Errorf("tegne: %v", err)
		}
	})
}
