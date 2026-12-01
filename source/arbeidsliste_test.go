package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkListSaveLoad(t *testing.T) {
	dir := t.TempDir()
	a := makePDF(t, dir, "a", 1)
	b := filepath.Join(dir, "borte.pdf") // finnes ikke: hoppes over
	file := WorkListFile(filepath.Join(dir, "YggdrasillPDF.ini"))
	if err := SaveWorkList(file, []string{a, b, "relativ.pdf"}); err != nil {
		t.Fatal(err)
	}
	got := LoadWorkList(file)
	if len(got) != 1 || got[0] != a {
		t.Fatalf("fikk %v", got)
	}
	if err := SaveWorkList(file, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("tom liste skal slette fila")
	}
}
