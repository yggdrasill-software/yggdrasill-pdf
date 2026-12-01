package main

// Tester med ødelagte og ondsinnede PDF-er og bilder. Alle lages i testen.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func shaHex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// within kjører f og feiler hvis den henger lenger enn d.
func within(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s: krasj som slapp gjennom: %v", what, r)
			}
		}()
		f()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s: hang i mer enn %v", what, d)
	}
}

// allOps kjører alle funksjonene som leser en PDF. Ingen av dem skal krasje eller henge.
func allOps(t *testing.T, p, outDir string) {
	within(t, 60*time.Second, filepath.Base(p), func() {
		PageCount(p)
		Compress(p, filepath.Join(outDir, "k.pdf"))
		RotatePages(p, filepath.Join(outDir, "r.pdf"), "", 90)
		DeletePages(p, filepath.Join(outDir, "d.pdf"), "1")
		ExtractPages(p, filepath.Join(outDir, "e.pdf"), "1")
		SplitPages(p, filepath.Join(outDir, "s"))
		Merge([]string{p, p}, filepath.Join(outDir, "m.pdf"))
	})
}

// Hundrevis av ødelagte varianter av en ekte PDF: avkuttet og med tilfeldige feil.
func TestMangledPDFsDoNotCrashOrHang(t *testing.T) {
	dir := t.TempDir()
	good := makePDF(t, dir, "god", 3)
	data, _ := os.ReadFile(good)
	rnd := rand.New(rand.NewSource(42))
	n := 120
	if testing.Short() {
		n = 20
	}
	for i := 0; i < n; i++ {
		b := bytes.Clone(data)
		switch i % 3 {
		case 0: // kuttet av
			b = b[:rnd.Intn(len(b))]
		case 1: // noen tilfeldige byte endret
			for k := 0; k < 1+rnd.Intn(20); k++ {
				b[rnd.Intn(len(b))] = byte(rnd.Intn(256))
			}
		case 2: // en bit fra midten kopiert inn et annet sted
			a, c := rnd.Intn(len(b)), rnd.Intn(len(b))
			if a > c {
				a, c = c, a
			}
			b = append(b[:a:a], append(b[c:], b[a:c]...)...)
		}
		p := filepath.Join(dir, fmt.Sprintf("ødelagt-%03d.pdf", i))
		os.WriteFile(p, b, 0o644)
		out := filepath.Join(dir, fmt.Sprintf("ut-%03d", i))
		os.MkdirAll(out, 0o755)
		allOps(t, p, out)
	}
}

// Håndlagde ondsinnede PDF-er: løkker i sidetreet og xref-tabellen, enorme tall o.l.
func TestHostilePDFs(t *testing.T) {
	dir := t.TempDir()
	samples := map[string]string{
		"tom.pdf":     "",
		"bare-hode":   "%PDF-1.7\n",
		"sidelokke":   "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[2 0 R 3 0 R]/Count 2>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 10 10]>>endobj\ntrailer<</Root 1 0 R/Size 4>>\n%%EOF",
		"xreflokke":   "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[]/Count 0>>endobj\nxref\n0 3\n0000000000 65535 f \n0000000009 00000 n \n0000000054 00000 n \ntrailer<</Root 1 0 R/Size 3/Prev 100>>\nstartxref\n100\n%%EOF",
		"stortall":    "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 99999999999999999999>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 99999999999 -99999999999]>>endobj\ntrailer<</Root 1 0 R/Size 4>>\n%%EOF",
		"selvref":     "%PDF-1.4\n1 0 obj 1 0 R endobj\ntrailer<</Root 1 0 R/Size 2>>\n%%EOF",
		"dyp":         "%PDF-1.4\n1 0 obj<</Type/Catalog/X " + strings.Repeat("[", 5000) + strings.Repeat("]", 5000) + ">>endobj\ntrailer<</Root 1 0 R/Size 2>>\n%%EOF",
		"strømlengde": "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/Contents 4 0 R/MediaBox[0 0 10 10]>>endobj\n4 0 obj<</Length 999999999999>>stream\nBT ET\nendstream endobj\ntrailer<</Root 1 0 R/Size 5>>\n%%EOF",
	}
	for name, body := range samples {
		p := filepath.Join(dir, name+".pdf")
		os.WriteFile(p, []byte(body), 0o644)
		out := filepath.Join(dir, "ut-"+name)
		os.MkdirAll(out, 0o755)
		allOps(t, p, out)
	}
}

// pngHeader lager en PNG som bare har et hode som påstår at bildet er w × h.
func pngHeader(w, h uint32) []byte {
	var b bytes.Buffer
	b.Write([]byte("\x89PNG\r\n\x1a\n"))
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 2 // 8 bit RGB
	binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	chunk := append([]byte("IHDR"), ihdr...)
	b.Write(chunk)
	binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	return b.Bytes()
}

// Et bilde som påstår å være 60 000 × 60 000 piksler avvises med en klar melding
// i stedet for å bruke opp minnet.
func TestHugeImageRejected(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "enorm.png")
	os.WriteFile(p, pngHeader(60000, 60000), 0o644)
	var err error
	within(t, 20*time.Second, "enormt bilde", func() {
		err = ImagesToPDF([]string{p}, filepath.Join(dir, "ut.pdf"))
	})
	defer SetLanguage(DefaultLanguage)
	SetLanguage("nb")
	err = ImagesToPDF([]string{p}, filepath.Join(dir, "ut.pdf"))
	if err == nil || !strings.Contains(FriendlyError(err), "megapiksler") {
		t.Errorf("fikk %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ut.pdf")); !os.IsNotExist(err) {
		t.Error("halvferdig PDF ble liggende igjen")
	}
}

func TestTooManyPixels(t *testing.T) {
	for _, c := range []struct {
		w, h int
		bad  bool
	}{{4000, 3000, false}, {16320, 12240, false}, {60000, 60000, true}, {0, 10, true}, {-5, 10, true}, {1 << 31, 1 << 31, true}} {
		if tooManyPixels(c.w, c.h) != c.bad {
			t.Errorf("%d×%d", c.w, c.h)
		}
	}
	if rawToImage(make([]byte, 10), 1<<40, 1<<40, 3) != nil {
		t.Error("rawToImage godtok absurd størrelse")
	}
}

func TestGuardTurnsPanicIntoError(t *testing.T) {
	f := func() (err error) {
		defer guard(&err)
		var m map[string]int
		m["x"]++
		return nil
	}
	err := f()
	if err == nil || !strings.Contains(FriendlyError(err), "intern feil") {
		t.Errorf("fikk %v", err)
	}
}

func TestVernTeksterAllLanguages(t *testing.T) {
	for _, l := range languages {
		if s := l.Text["images.tooLarge"]; s == "" || (l.Code != "nb" && s == languages[0].Text["images.tooLarge"]) {
			t.Errorf("%s: images.tooLarge mangler: %q", l.Code, s)
		}
	}
}

// Nedlastinger der innholdet ikke stemmer med SHA-256 fra GitHub, avvises.
func TestDownloadChecksSHA256(t *testing.T) {
	exe := append([]byte("MZ"), make([]byte, 5000)...)
	srv := fakeGitHub(t, "v9.9", exe, 0)
	defer srv.Close()
	rel, err := CheckLatest(context.Background(), srv.URL+"/latest", srv.URL+"/dl/")
	if err != nil || rel.AssetSHA != shaHex(exe) {
		t.Fatalf("digest ble ikke lest: %q %v", rel.AssetSHA, err)
	}
	dest := filepath.Join(t.TempDir(), "ny.exe")
	if err := DownloadUpdate(context.Background(), rel.AssetURL, rel.AssetSize, strings.Repeat("0", 64), dest, nil); err == nil {
		t.Error("feil sjekksum ble godtatt")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Error("ugyldig fil ble liggende igjen")
	}
	if err := DownloadUpdate(context.Background(), rel.AssetURL, rel.AssetSize, rel.AssetSHA, dest, nil); err != nil {
		t.Errorf("riktig fil ble avvist: %v", err)
	}
}

func TestRedirectsOnlyToGitHub(t *testing.T) {
	for u, ok := range map[string]bool{
		"https://objects.githubusercontent.com/x": true,
		"https://github.com/a":                    true,
		"http://github.com/a":                     false,
		"https://evil.example.com/a":              false,
		"https://github.com.evil.example/a":       false,
	} {
		req, _ := http.NewRequest("GET", u, nil)
		if err := updateClient.CheckRedirect(req, nil); (err == nil) != ok {
			t.Errorf("%s: tillatt=%v", u, err == nil)
		}
	}
	if SafePage("C:\\Windows\\System32\\calc.exe") != UpdatePage ||
		SafePage("https://github.com/yggdrasill-software/yggdrasill-pdf/releases/tag/v9.9") == UpdatePage {
		t.Error("SafePage slipper gjennom feil adresse")
	}
}
