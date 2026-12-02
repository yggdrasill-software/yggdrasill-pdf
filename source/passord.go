package main

// Passordbeskyttede PDF-er. Brukeren skriver passordet én gang per fil; det ligger
// i minnet mens programmet kjører. Det lagres bare hvis brukeren selv ber om det, og da
// kryptert av Windows (passord_windows.go), aldri i klartekst eller i innstillingene. Verktøyene leser fila dekryptert i minnet, så ingen ukryptert
// kopi havner på disken. Filer som lages av en slik PDF, får ikke passord.

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

var (
	pwMu         sync.Mutex
	pdfPasswords = map[string]string{}
)

func pwKey(path string) string { return strings.ToLower(filepath.Clean(path)) }

// SetPassword husker passordet til fila (bare i minnet).
func SetPassword(path, pw string) {
	pwMu.Lock()
	defer pwMu.Unlock()
	pdfPasswords[pwKey(path)] = pw
}

// PasswordFor er passordet brukeren har skrevet for fila ("" = ingen).
func PasswordFor(path string) string {
	pwMu.Lock()
	defer pwMu.Unlock()
	return pdfPasswords[pwKey(path)]
}

// confFor er pdfcpu-oppsettet for fila, med passordet hvis brukeren har gitt det.
func confFor(path string) *model.Configuration {
	c := newConf()
	if pw := PasswordFor(path); pw != "" {
		c.UserPW, c.OwnerPW = pw, pw
	}
	return c
}

// isPasswordErr: fila trenger et (annet) passord.
func isPasswordErr(err error) bool {
	return err != nil && (errors.Is(err, pdfcpu.ErrWrongPassword) || strings.Contains(err.Error(), "correct password"))
}

// encryptedBytes: har fila en krypteringsordbok i det hele tatt? (Rask sjekk før
// den grundige, så vanlige PDF-er ikke tolkes to ganger.)
func encryptedBytes(b []byte) bool { return bytes.Contains(b, []byte("/Encrypt")) }

// NeedsPassword: fila er beskyttet med et passord som ikke er gitt (eller er feil).
// PDF-er som bare har eierpassord (utskrifts- eller kopieringssperre), åpnes uten.
func NeedsPassword(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil || !encryptedBytes(b) {
		return false
	}
	_, err = api.PageCount(bg, bytes.NewReader(b), confFor(path))
	return isPasswordErr(err)
}

// CheckPassword prøver passordet uten å huske det.
func CheckPassword(path, pw string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	c := newConf()
	c.UserPW, c.OwnerPW = pw, pw
	_, err = api.PageCount(bg, bytes.NewReader(b), c)
	return err == nil
}

// decryptBytes gir innholdet uten kryptering, i minnet. Brukes bare når
// brukeren har gitt passordet for fila.
func decryptBytes(path string, b []byte) ([]byte, error) {
	if !encryptedBytes(b) {
		return b, nil
	}
	var out bytes.Buffer
	if err := api.Decrypt(bg, bytes.NewReader(b), &out, confFor(path)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// storedPassword slår opp et passord brukeren har bedt programmet huske (kryptert av
// Windows, se passord_windows.go). nil = ingen lagring (f.eks. i tester).
var storedPassword func(path string) string

// rememberedPassword er passordet i minnet, eller et lagret passord som fortsatt virker.
func rememberedPassword(path string) string {
	if pw := PasswordFor(path); pw != "" {
		return pw
	}
	if storedPassword == nil {
		return ""
	}
	if pw := storedPassword(path); pw != "" && CheckPassword(path, pw) {
		SetPassword(path, pw)
		return pw
	}
	return ""
}

// EncryptPDF lager out som en kopi av in med passord (AES-256). Eierpassordet er det
// samme, så den som har passordet, kan gjøre alt med fila. in endres ikke.
func EncryptPDF(in, out, pw string) (err error) {
	defer guard(&err)
	r, err := readFile(in)
	if err != nil {
		return err
	}
	// Kopien merkes som PDF 2.0. Bare da skriver pdfcpu den nye AES-256-varianten
	// (R6, ISO 32000-2) med sterk passordsjekk; ellers blir det den utgåtte
	// Acrobat 9-varianten (R5), som er svak mot gjetting (funn P1, 2026-12-02).
	conf := model.NewAESConfiguration(pw, pw, 256)
	conf.Cmd = model.ENCRYPT
	ctx, err := api.ReadValidateAndOptimize(bg, r, conf, nil)
	if err != nil {
		return err
	}
	v20 := model.V20
	ctx.XRefTable.RootVersion = &v20
	return writeAtomic(out, func(w io.Writer) error { return api.WriteContext(bg, ctx, w) })
}

// DecryptPDF lager out som en kopi av in uten passord. Brukeren må ha låst opp fila
// først (passordet ligger i minnet). in endres ikke.
func DecryptPDF(in, out string) (err error) {
	defer guard(&err)
	b, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	if b, err = decryptBytes(in, b); err != nil {
		return err
	}
	return writeAtomic(out, func(w io.Writer) error { _, err := w.Write(b); return err })
}

// IsEncrypted: har fila kryptering (brukerpassord eller bare eierpassord)?
func IsEncrypted(path string) bool {
	b, err := os.ReadFile(path)
	return err == nil && encryptedBytes(b)
}
