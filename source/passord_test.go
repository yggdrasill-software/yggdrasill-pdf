package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// encryptedPDF lager en passordbeskyttet kopi av en test-PDF.
func encryptedPDF(t *testing.T, userPW, ownerPW string) string {
	t.Helper()
	dir := t.TempDir()
	in := makePDF(t, dir, "plain", 3)
	out := filepath.Join(dir, "locked.pdf")
	c := model.NewAESConfiguration(userPW, ownerPW, 256)
	if err := api.EncryptFile(bg, in, out, c); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestUnlockPasswordPDF(t *testing.T) {
	p := encryptedPDF(t, "hemmelig", "eier123")
	if !NeedsPassword(p) {
		t.Fatal("skulle trenge passord")
	}
	if _, err := PageCount(p); err == nil {
		t.Fatal("skulle ikke kunne leses uten passord")
	}
	if CheckPassword(p, "feil") {
		t.Fatal("feil passord godtatt")
	}
	if !CheckPassword(p, "hemmelig") {
		t.Fatal("riktig passord avvist")
	}
	SetPassword(p, "hemmelig")
	t.Cleanup(func() { SetPassword(p, "") })
	if NeedsPassword(p) {
		t.Fatal("trenger fortsatt passord etter at det er gitt")
	}
	if n, err := PageCount(p); err != nil || n != 3 {
		t.Fatalf("sider: %d, %v", n, err)
	}
	out := filepath.Join(t.TempDir(), "uttrekk.pdf")
	if err := ExtractPages(p, out, "1-2"); err != nil {
		t.Fatal(err)
	}
	// Den nye fila har ikke passord, og originalen er urørt (fortsatt kryptert).
	if NeedsPassword(out) {
		t.Fatal("ny fil skal ikke ha passord")
	}
	if n, err := PageCount(out); err != nil || n != 2 {
		t.Fatalf("uttrekk: %d, %v", n, err)
	}
	b, _ := os.ReadFile(p)
	if !encryptedBytes(b) {
		t.Fatal("originalen er endret")
	}
	if _, err := ReadOutline(p); err != nil {
		t.Fatalf("innholdsliste: %v", err)
	}
}

// Bare eierpassord (f.eks. utskriftssperre): åpnes uten å spørre.
func TestOwnerOnlyPDFNeedsNoPassword(t *testing.T) {
	p := encryptedPDF(t, "", "eier123")
	if NeedsPassword(p) {
		t.Fatal("eierpassord alene skal ikke kreve passord")
	}
	if n, err := PageCount(p); err != nil || n != 3 {
		t.Fatalf("sider: %d, %v", n, err)
	}
}

// «Zip-fil» av en passordbeskyttet PDF: kopien beholder passordet (komprimeres ikke),
// også når brukeren har låst den opp i programmet.
func TestCompressedCopyKeepsPassword(t *testing.T) {
	p := encryptedPDF(t, "hemmelig", "eier")
	SetPassword(p, "hemmelig")
	defer SetPassword(p, "")
	out, err := CompressedCopy(p, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, _ := os.ReadFile(p)
	b, _ := os.ReadFile(out)
	if string(a) != string(b) {
		t.Fatal("kopien skal være identisk med den krypterte originalen")
	}
}
