package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// ---------- Hjelpere ----------

// makeImage lager et fargerikt testbilde (støy gjør at det ikke komprimeres for godt).
func makeImage(w, h int, seed int64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	r := rand.New(rand.NewSource(seed))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 255 / w), uint8(y * 255 / h), uint8(r.Intn(256)), 255})
		}
	}
	return img
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func writeJPEG(t *testing.T, path string, img image.Image, q int) {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: q}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// makePDF lager en PDF med n sider. Side i får et bilde med bredde 100+i piksler, slik
// at vi kan kjenne igjen sidene etterpå (A4-siden er lik, men bildet er ulikt).
func makePDF(t *testing.T, dir, name string, n int) string {
	t.Helper()
	var imgs []string
	for i := 1; i <= n; i++ {
		p := filepath.Join(dir, name+"-bilde"+string(rune('a'+i-1))+".png")
		writePNG(t, p, makeImage(100+i, 50, int64(i)))
		imgs = append(imgs, p)
	}
	out := filepath.Join(dir, name+".pdf")
	if err := ImagesToPDF(imgs, out); err != nil {
		t.Fatal(err)
	}
	return out
}

func pages(t *testing.T, path string) int {
	t.Helper()
	n, err := PageCount(path)
	if err != nil {
		t.Fatalf("PageCount(%s): %v", filepath.Base(path), err)
	}
	return n
}

// imageWidths returnerer bredden på bildet på hver side (i sideordning).
func imageWidths(t *testing.T, path string) []int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ctx, err := api.ReadAndValidate(context.Background(), f, newConf())
	if err != nil {
		t.Fatal(err)
	}
	var out []int
	for p := 1; p <= ctx.PageCount; p++ {
		d, _, _, err := ctx.PageDict(context.Background(), p, false)
		if err != nil {
			t.Fatal(err)
		}
		res, _ := ctx.DereferenceDict(d["Resources"])
		xo, _ := ctx.DereferenceDict(res["XObject"])
		w := 0
		for _, v := range xo {
			sd, _, err := ctx.DereferenceStreamDict(v)
			if err == nil && sd != nil && sd.Image() {
				w = *sd.IntEntry("Width")
			}
		}
		out = append(out, w)
	}
	return out
}

func rotations(t *testing.T, path string) []int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ctx, err := api.ReadAndValidate(context.Background(), f, newConf())
	if err != nil {
		t.Fatal(err)
	}
	var out []int
	for p := 1; p <= ctx.PageCount; p++ {
		_, _, inh, err := ctx.PageDict(context.Background(), p, false)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, ((inh.Rotate%360)+360)%360)
	}
	return out
}

// ---------- Sidevalg ----------

func TestParsePages(t *testing.T) {
	cases := []struct {
		in   string
		want []int
	}{
		{"1", []int{1}},
		{"1-3", []int{1, 2, 3}},
		{"1-3, 5", []int{1, 2, 3, 5}},
		{"8-", []int{8, 9, 10}},
		{"-2", []int{1, 2}},
		{"3-1", []int{3, 2, 1}},
		{"siste", []int{10}},
		{"9-siste", []int{9, 10}},
		{"1 – 2; 4", []int{1, 2, 4}},
		{"2 til 4", []int{2, 3, 4}},
		{"1 3 5", []int{1, 3, 5}},
		{" 2 - 3 ", []int{2, 3}},
		{"5,5", []int{5, 5}},
	}
	for _, c := range cases {
		got, err := ParsePages(c.in, 10)
		if err != nil {
			t.Errorf("ParsePages(%q): uventet feil %v", c.in, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParsePages(%q) = %v, ville ha %v", c.in, got, c.want)
		}
	}
}

func TestParsePagesErrors(t *testing.T) {
	for _, in := range []string{"", "  ", "0", "11", "abc", "1-x", "-", "1-11", "-0"} {
		if _, err := ParsePages(in, 10); err == nil {
			t.Errorf("ParsePages(%q) skulle gitt feil", in)
		}
	}
	_, err := ParsePages("12", 10)
	if err == nil || !strings.Contains(err.Error(), "bare 10 sider") {
		t.Errorf("forventet forklarende feilmelding, fikk %v", err)
	}
}

func TestUniqueSorted(t *testing.T) {
	got := UniqueSorted([]int{5, 1, 3, 1, 5})
	if !reflect.DeepEqual(got, []int{1, 3, 5}) {
		t.Errorf("fikk %v", got)
	}
}

// ---------- PDF-operasjoner ----------

func TestImagesToPDF(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.png")
	j := filepath.Join(dir, "b.jpg")
	writePNG(t, p, makeImage(300, 200, 1)) // liggende
	writeJPEG(t, j, makeImage(200, 300, 2), 90)
	out := filepath.Join(dir, "ut.pdf")
	if err := ImagesToPDF([]string{p, j}, out); err != nil {
		t.Fatal(err)
	}
	if n := pages(t, out); n != 2 {
		t.Fatalf("fikk %d sider, ville ha 2", n)
	}
	// Første side skal være liggende A4, andre stående.
	f, _ := os.Open(out)
	defer f.Close()
	dims, err := api.PageDims(context.Background(), f, newConf())
	if err != nil {
		t.Fatal(err)
	}
	if !(dims[0].Width > dims[0].Height) || !(dims[1].Width < dims[1].Height) {
		t.Errorf("feil sideretning: %v", dims)
	}
}

func TestImagesToPDFRejectsNonImage(t *testing.T) {
	dir := t.TempDir()
	txt := filepath.Join(dir, "x.txt")
	os.WriteFile(txt, []byte("hei"), 0o644)
	if err := ImagesToPDF([]string{txt}, filepath.Join(dir, "ut.pdf")); err == nil {
		t.Error("skulle feilet")
	}
	fake := filepath.Join(dir, "falsk.jpg")
	os.WriteFile(fake, []byte("ikke et bilde"), 0o644)
	if err := ImagesToPDF([]string{fake}, filepath.Join(dir, "ut.pdf")); err == nil {
		t.Error("skulle feilet på ødelagt bilde")
	}
	if _, err := os.Stat(filepath.Join(dir, "ut.pdf")); err == nil {
		t.Error("halvferdig fil ble liggende igjen")
	}
}

func TestMergeKeepsOrder(t *testing.T) {
	dir := t.TempDir()
	a := makePDF(t, dir, "a", 2) // bredder 101, 102
	b := makePDF(t, dir, "b", 3) // bredder 101, 102, 103
	img := filepath.Join(dir, "c.png")
	writePNG(t, img, makeImage(150, 50, 9))

	out := filepath.Join(dir, "samlet.pdf")
	if err := Merge([]string{b, img, a}, out); err != nil {
		t.Fatal(err)
	}
	got := imageWidths(t, out)
	want := []int{101, 102, 103, 150, 101, 102}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rekkefølge: fikk %v, ville ha %v", got, want)
	}
}

func TestMergeNeedsTwo(t *testing.T) {
	dir := t.TempDir()
	a := makePDF(t, dir, "a", 1)
	if err := Merge([]string{a}, filepath.Join(dir, "x.pdf")); err == nil {
		t.Error("skulle krevd minst to filer")
	}
}

func TestExtractPages(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "doc", 5)
	out := filepath.Join(dir, "utdrag.pdf")
	if err := ExtractPages(in, out, "4, 1-2"); err != nil {
		t.Fatal(err)
	}
	got := imageWidths(t, out)
	if !reflect.DeepEqual(got, []int{104, 101, 102}) {
		t.Errorf("fikk %v", got)
	}
	if err := ExtractPages(in, out, "9"); err == nil {
		t.Error("side 9 finnes ikke, skulle feilet")
	}
}

func TestSplitPages(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "Rapport", 3)
	outDir := filepath.Join(dir, "deler")
	files, err := SplitPages(in, outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("fikk %d filer", len(files))
	}
	for i, f := range files {
		if pages(t, f) != 1 {
			t.Errorf("%s har ikke 1 side", f)
		}
		if w := imageWidths(t, f); w[0] != 101+i {
			t.Errorf("%s har feil innhold: %v", f, w)
		}
	}
	if filepath.Base(files[0]) != "Rapport - side 01.pdf" {
		t.Errorf("uventet filnavn %q", filepath.Base(files[0]))
	}
}

func TestRotatePages(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "doc", 3)
	out := filepath.Join(dir, "rotert.pdf")
	if err := RotatePages(in, out, "2", 90); err != nil {
		t.Fatal(err)
	}
	if got := rotations(t, out); !reflect.DeepEqual(got, []int{0, 90, 0}) {
		t.Errorf("fikk %v", got)
	}
	if err := RotatePages(in, out, "", 180); err != nil {
		t.Fatal(err)
	}
	if got := rotations(t, out); !reflect.DeepEqual(got, []int{180, 180, 180}) {
		t.Errorf("alle sider: fikk %v", got)
	}
	// Overskrive originalen skal også gå bra (inndata leses først).
	if err := RotatePages(in, in, "1", 270); err != nil {
		t.Fatal(err)
	}
	if got := rotations(t, in); !reflect.DeepEqual(got, []int{270, 0, 0}) {
		t.Errorf("på stedet: fikk %v", got)
	}
}

func TestDeletePages(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "doc", 4)
	out := filepath.Join(dir, "kortere.pdf")
	if err := DeletePages(in, out, "2, 4"); err != nil {
		t.Fatal(err)
	}
	if got := imageWidths(t, out); !reflect.DeepEqual(got, []int{101, 103}) {
		t.Errorf("fikk %v", got)
	}
	if err := DeletePages(in, out, "1-4"); err == nil {
		t.Error("skulle ikke kunne slette alle sider")
	}
}

func TestCompressShrinksBigImages(t *testing.T) {
	dir := t.TempDir()
	// Et stort bilde i høy kvalitet, slik som et bilde rett fra mobilen.
	j := filepath.Join(dir, "stort.jpg")
	writeJPEG(t, j, makeImage(3000, 2000, 7), 95)
	// Et ukomprimert/tapsfritt bilde (PNG blir FlateDecode i PDF).
	p := filepath.Join(dir, "skjerm.png")
	writePNG(t, p, makeImage(1200, 900, 8))
	in := filepath.Join(dir, "stor.pdf")
	if err := ImagesToPDF([]string{j, p}, in); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "liten.pdf")
	res, err := Compress(in, out)
	if err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(out)
	if st.Size() != res.After || res.After >= res.Before/2 {
		t.Errorf("for lite gevinst: før %d, etter %d (fil %d)", res.Before, res.After, st.Size())
	}
	if res.Images != 2 {
		t.Errorf("ville ha 2 bilder komprimert, fikk %d", res.Images)
	}
	if pages(t, out) != 2 {
		t.Error("sidetallet endret seg")
	}
	// Resultatet skal være en gyldig PDF, og bildet skal være skalert ned.
	if err := api.ValidateFile(context.Background(), out, newConf(), nil); err != nil {
		t.Errorf("ugyldig PDF etter komprimering: %v", err)
	}
	// P4: A4-side ved 150 dpi = 1754 piksler på lengste side.
	if w := imageWidths(t, out); w[0] != 1754 {
		t.Errorf("bildet ble ikke skalert ned til 150 dpi på A4: bredde %d", w[0])
	}
}

func TestMaxSideFor(t *testing.T) {
	cases := map[float64]int{0: 1754, 842: 1754, 792: 1650, 1191: 2481, 100: 1000, 100000: 6000}
	for pt, want := range cases {
		if got := maxSideFor(pt); got != want {
			t.Errorf("maxSideFor(%v) = %d, vil ha %d", pt, got, want)
		}
	}
}

func TestCompressAlreadySmall(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "liten", 1)
	out := filepath.Join(dir, "x.pdf")
	_, err := Compress(in, out)
	if err != nil && err != ErrNotSmaller {
		t.Fatal(err)
	}
	if err == ErrNotSmaller {
		if _, statErr := os.Stat(out); statErr == nil {
			t.Error("skulle ikke laget fil når den ikke ble mindre")
		}
	}
}

func TestPasswordProtectedPDF(t *testing.T) {
	dir := t.TempDir()
	in := makePDF(t, dir, "hemmelig", 1)
	enc := filepath.Join(dir, "kryptert.pdf")
	conf := model.NewAESConfiguration("bruker", "eier", 256)
	if err := api.EncryptFile(context.Background(), in, enc, conf); err != nil {
		t.Fatal(err)
	}
	_, err := PageCount(enc)
	if err == nil {
		t.Fatal("skulle feilet på passordbeskyttet fil")
	}
	if msg := FriendlyError(err); !strings.Contains(msg, "passordbeskyttet") {
		t.Errorf("uklar feilmelding: %q (original: %v)", msg, err)
	}
}

func TestCorruptPDF(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "ødelagt.pdf")
	os.WriteFile(bad, []byte("%PDF-1.4\nbare tull her"), 0o644)
	_, err := PageCount(bad)
	if err == nil {
		t.Fatal("skulle feilet")
	}
	if msg := FriendlyError(err); !strings.Contains(msg, "skadet") {
		t.Errorf("uklar feilmelding: %q", msg)
	}
}

func TestUniquePathAndSuggestName(t *testing.T) {
	dir := t.TempDir()
	if got := UniquePath(dir, "a", ".pdf"); got != filepath.Join(dir, "a.pdf") {
		t.Errorf("fikk %s", got)
	}
	os.WriteFile(filepath.Join(dir, "a.pdf"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "a (2).pdf"), nil, 0o644)
	if got := UniquePath(dir, "a", ".pdf"); got != filepath.Join(dir, "a (3).pdf") {
		t.Errorf("fikk %s", got)
	}
	if got := SuggestName(filepath.Join(dir, "Rapport.pdf"), "rotert"); got != filepath.Join(dir, "Rapport (rotert).pdf") {
		t.Errorf("fikk %s", got)
	}
}

// ---------- EXIF-rotering av mobilbilder ----------

// withOrientation legger inn et minimalt EXIF-segment med gitt orientering.
func withOrientation(jpg []byte, o uint16) []byte {
	var tiff bytes.Buffer
	tiff.WriteString("II*\x00")
	binary.Write(&tiff, binary.LittleEndian, uint32(8))
	binary.Write(&tiff, binary.LittleEndian, uint16(1))
	binary.Write(&tiff, binary.LittleEndian, uint16(0x0112))
	binary.Write(&tiff, binary.LittleEndian, uint16(3))
	binary.Write(&tiff, binary.LittleEndian, uint32(1))
	binary.Write(&tiff, binary.LittleEndian, o)
	binary.Write(&tiff, binary.LittleEndian, uint16(0))
	binary.Write(&tiff, binary.LittleEndian, uint32(0))
	seg := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	var out bytes.Buffer
	out.Write(jpg[:2])
	out.Write([]byte{0xFF, 0xE1})
	binary.Write(&out, binary.BigEndian, uint16(len(seg)+2))
	out.Write(seg)
	out.Write(jpg[2:])
	return out.Bytes()
}

func TestJPEGOrientation(t *testing.T) {
	var buf bytes.Buffer
	jpeg.Encode(&buf, makeImage(40, 20, 1), nil)
	if o := jpegOrientation(buf.Bytes()); o != 1 {
		t.Errorf("uten EXIF: fikk %d", o)
	}
	rot := withOrientation(buf.Bytes(), 6)
	if o := jpegOrientation(rot); o != 6 {
		t.Errorf("med EXIF 6: fikk %d", o)
	}
	// Et mobilbilde tatt stående (lagret liggende + EXIF 6) skal bli en stående side.
	dir := t.TempDir()
	p := filepath.Join(dir, "mobil.jpg")
	os.WriteFile(p, rot, 0o644)
	_, wide, err := prepareImage(p)
	if err != nil {
		t.Fatal(err)
	}
	if wide {
		t.Error("bildet skulle blitt stående etter EXIF-rotering")
	}
}

func TestApplyOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	red := color.RGBA{255, 0, 0, 255}
	src.Set(0, 0, red) // rød øverst til venstre
	// 6 = roter 90° med klokka: rød havner øverst til høyre i et 1x2-bilde.
	dst := applyOrientation(src, 6)
	if b := dst.Bounds(); b.Dx() != 1 || b.Dy() != 2 {
		t.Fatalf("feil størrelse %v", b)
	}
	if c := color.RGBAModel.Convert(dst.At(0, 0)).(color.RGBA); c != red {
		t.Errorf("piksel feil plassert: %v", c)
	}
	dst = applyOrientation(src, 3) // 180°
	if c := color.RGBAModel.Convert(dst.At(1, 0)).(color.RGBA); c != red {
		t.Errorf("180°: piksel feil plassert: %v", c)
	}
}
