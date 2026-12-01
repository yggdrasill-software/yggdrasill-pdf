package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

// Yggdrasill Zip skal finnes ved siden av programmet, i en undermappe, eller i
// søstermappa «Yggdrasill Zip» (slik Tor har mappene). Et valgt sted går foran.
func TestFindZip(t *testing.T) {
	root := t.TempDir()
	pdfDir := filepath.Join(root, "Yggdrasill PDF")
	os.MkdirAll(pdfDir, 0o755)

	if got := FindZip(pdfDir, ""); got != "" {
		t.Errorf("fant %q, men ingenting finnes", got)
	}

	sister := filepath.Join(root, "Yggdrasill Zip", ZipExeName)
	os.MkdirAll(filepath.Dir(sister), 0o755)
	os.WriteFile(sister, []byte("x"), 0o644)
	if got := FindZip(pdfDir, ""); got != sister {
		t.Errorf("søstermappe: fikk %q", got)
	}

	beside := filepath.Join(pdfDir, ZipExeName)
	os.WriteFile(beside, []byte("x"), 0o644)
	if got := FindZip(pdfDir, ""); got != beside {
		t.Errorf("ved siden av: fikk %q", got)
	}

	chosen := filepath.Join(root, "annet", "Zip.exe")
	os.MkdirAll(filepath.Dir(chosen), 0o755)
	os.WriteFile(chosen, []byte("x"), 0o644)
	if got := FindZip(pdfDir, chosen); got != chosen {
		t.Errorf("valgt sti: fikk %q", got)
	}
	// Er den valgte fila borte, letes det videre som vanlig.
	if got := FindZip(pdfDir, filepath.Join(root, "borte.exe")); got != beside {
		t.Errorf("borte valgt sti: fikk %q", got)
	}
}

func readZip(t *testing.T, path string) map[string]string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(b)
	}
	return out
}

func TestZipFilePDF(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "Rapport æøå", 3)
	want, _ := os.ReadFile(in)
	out := filepath.Join(dir, ZipBaseName(in)+".zip")
	if filepath.Base(out) != "Rapport æøå.zip" {
		t.Errorf("uventet navn %q", filepath.Base(out))
	}
	before, after, err := ZipFile(in, out)
	if err != nil {
		t.Fatal(err)
	}
	if before != int64(len(want)) || after <= 0 {
		t.Errorf("størrelser %d → %d", before, after)
	}
	got := readZip(t, out)
	if len(got) != 1 || got["Rapport æøå.pdf"] != string(want) {
		t.Errorf("innhold: %v", keys(got))
	}
	// Ingen midlertidige filer skal bli liggende igjen.
	if left, _ := filepath.Glob(filepath.Join(dir, ".yggdrasill-*")); len(left) > 0 {
		t.Errorf("midlertidige filer ble liggende igjen: %v", left)
	}
}

func TestZipFileFolder(t *testing.T) {
	dir := t.TempDir()
	folder := filepath.Join(dir, "Rapport (sider)")
	os.MkdirAll(filepath.Join(folder, "under"), 0o755)
	os.WriteFile(filepath.Join(folder, "a.pdf"), []byte("A"), 0o644)
	os.WriteFile(filepath.Join(folder, "under", "b.pdf"), []byte("BB"), 0o644)
	if ZipBaseName(folder) != "Rapport (sider)" {
		t.Errorf("mappenavn: %q", ZipBaseName(folder))
	}
	out := filepath.Join(dir, "Rapport (sider).zip")
	before, _, err := ZipFile(folder, out)
	if err != nil {
		t.Fatal(err)
	}
	if before != 3 {
		t.Errorf("før = %d", before)
	}
	got := readZip(t, out)
	if got["Rapport (sider)/a.pdf"] != "A" || got["Rapport (sider)/under/b.pdf"] != "BB" {
		t.Errorf("innhold: %v", keys(got))
	}
}

func TestZipFileMissing(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "x.zip")
	if _, _, err := ZipFile(filepath.Join(dir, "finnes ikke.pdf"), out); err == nil {
		t.Error("ventet feil")
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("halvferdig zip ble liggende igjen")
	}
}

func TestSettingsZipPath(t *testing.T) {
	for _, st := range []Settings{
		{Language: "nb", ZipPath: `C:\Program\Yggdrasill Zip\YggdrasillZip.exe`},
		{Language: "en", ZipNoCompress: true},
	} {
		if got := ParseSettings(FormatSettings(st)); got != st {
			t.Errorf("fikk %+v, ville ha %+v", got, st)
		}
	}
	// Standard (ingen linje i ini-fila) er å komprimere først.
	if ParseSettings("language=nb\n").ZipNoCompress {
		t.Error("standard skal være å komprimere")
	}
}

// Den komprimerte kopien skal ha samme navn, være mindre, og originalen skal være urørt.
func TestCompressedCopy(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "Skann.pdf")
	j := filepath.Join(dir, "stor.jpg")
	writeJPEG(t, j, makeImage(3000, 2000, 7), 95)
	if err := ImagesToPDF([]string{j}, in); err != nil {
		t.Fatal(err)
	}
	orig, _ := os.ReadFile(in)
	tmp := t.TempDir()
	out, err := CompressedCopy(in, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if out != filepath.Join(tmp, "Skann.pdf") {
		t.Errorf("uventet sti %q", out)
	}
	small, _ := os.ReadFile(out)
	if len(small) >= len(orig) {
		t.Errorf("ble ikke mindre: %d → %d", len(orig), len(small))
	}
	if now, _ := os.ReadFile(in); string(now) != string(orig) {
		t.Error("originalen ble endret")
	}

	// Kan den ikke komprimeres (her: ikke en ekte PDF), kopieres originalen som den er.
	bad := filepath.Join(dir, "Rar.pdf")
	os.WriteFile(bad, []byte("ikke pdf"), 0o644)
	out, err = CompressedCopy(bad, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(out); string(b) != "ikke pdf" {
		t.Errorf("fikk %q", b)
	}
}

func TestWaitForZip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.zip")
	// Zip-fila dukker opp litt etter at «Yggdrasill Zip» har startet.
	go func() {
		time.Sleep(400 * time.Millisecond)
		src := filepath.Join(dir, "a.txt")
		os.WriteFile(src, []byte("hei"), 0o644)
		tmp := filepath.Join(dir, "tmp.zip")
		ZipFile(src, tmp)
		os.Rename(tmp, path)
	}()
	if err := WaitForZip(path, make(chan struct{}), 10*time.Second); err != nil {
		t.Fatalf("ventet ferdig zip, fikk %v", err)
	}

	// Programmet lukkes uten å lage noe: gi opp med en gang.
	exited := make(chan struct{})
	close(exited)
	start := time.Now()
	if err := WaitForZip(filepath.Join(dir, "aldri.zip"), exited, 10*time.Second); err == nil {
		t.Error("ventet feil")
	}
	if time.Since(start) > 3*time.Second {
		t.Error("brukte for lang tid på å gi opp")
	}
	// En halvferdig fil godtas ikke.
	half := filepath.Join(dir, "halv.zip")
	os.WriteFile(half, []byte("PK\x03\x04 halvferdig"), 0o644)
	if err := WaitForZip(half, make(chan struct{}), time.Second); err == nil {
		t.Error("halvferdig zip ble godtatt")
	}
}

func TestMoveFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.zip")
	os.WriteFile(src, []byte("innhold"), 0o644)
	dst := filepath.Join(dir, "under", "b.zip")
	os.MkdirAll(filepath.Dir(dst), 0o755)
	if err := MoveFile(src, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "innhold" {
		t.Errorf("fikk %q", b)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Error("kilden ble liggende igjen")
	}
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
