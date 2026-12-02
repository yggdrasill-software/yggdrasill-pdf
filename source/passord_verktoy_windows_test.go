//go:build windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// «Sett passord» og «Fjern passord» lager kopier; originalen endres ikke.
func TestSetAndRemovePassword(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "plain", 2)
	orig, _ := os.ReadFile(in)
	locked := filepath.Join(dir, "locked.pdf")
	if err := EncryptPDF(in, locked, "nytt-passord"); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(in); !bytes.Equal(now, orig) {
		t.Fatal("originalen ble endret")
	}
	if !NeedsPassword(locked) || !CheckPassword(locked, "nytt-passord") || CheckPassword(locked, "feil") {
		t.Fatal("kopien har ikke riktig passord")
	}
	// P1: den nye AES-256-varianten (R6), merket som PDF 2.0.
	raw, _ := os.ReadFile(locked)
	if !bytes.HasPrefix(raw, []byte("%PDF-2.0")) {
		t.Errorf("kopien er ikke merket PDF 2.0: %q", raw[:8])
	}
	if !bytes.Contains(raw, []byte("/R 6")) {
		t.Error("kopien bruker ikke AES-256 R6")
	}
	SetPassword(locked, "nytt-passord")
	defer SetPassword(locked, "")
	open := filepath.Join(dir, "open.pdf")
	if err := DecryptPDF(locked, open); err != nil {
		t.Fatal(err)
	}
	if IsEncrypted(open) || NeedsPassword(open) {
		t.Fatal("kopien uten passord er fortsatt kryptert")
	}
	if n, err := PageCount(open); err != nil || n != 2 {
		t.Fatalf("sider: %d %v", n, err)
	}
}

// En PDF med bare eierpassord (utskriftssperre e.l.) kan også få passordet fjernet.
func TestRemoveOwnerOnlyPassword(t *testing.T) {
	p := encryptedPDF(t, "", "eier123")
	out := filepath.Join(t.TempDir(), "open.pdf")
	if err := DecryptPDF(p, out); err != nil {
		t.Fatal(err)
	}
	if IsEncrypted(out) {
		t.Fatal("fortsatt kryptert")
	}
}

// «Husk passordet» lagres kryptert av Windows (DPAPI), aldri i klartekst, og kan glemmes.
func TestRememberedPasswords(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	p := encryptedPDF(t, "hemmelig-123", "eier")
	rememberPassword(p, "hemmelig-123")
	raw, err := os.ReadFile(passwordStoreFile())
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("hemmelig-123")) || bytes.Contains(raw, []byte("locked")) {
		t.Fatal("passord eller filnavn står i klartekst")
	}
	SetPassword(p, "") // som etter omstart: ingenting i minnet
	if got := rememberedPassword(p); got != "hemmelig-123" {
		t.Fatalf("husket passord: %q", got)
	}
	if err := forgetAllPasswords(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(passwordStoreFile()); !os.IsNotExist(err) {
		t.Fatal("lagrede passord ble ikke slettet")
	}
	if got := rememberedPassword(p); got != "" {
		t.Fatalf("glemt passord kom tilbake: %q", got)
	}
}
