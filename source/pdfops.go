package main

// Kjernefunksjonene i Yggdrasill PDF. Alt skjer lokalt på maskinen.
// Denne fila har ingen Windows-avhengigheter, så den kan testes overalt.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func init() {
	// Ikke lag konfigurasjonsmappe i %APPDATA%. Programmet skal være helt portabelt.
	api.DisableConfigDir()
}

var bg = context.Background()

func newConf() *model.Configuration {
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	conf.WriteObjectStream = true
	conf.WriteXRefStream = true
	return conf
}

// IsPDF og IsImage avgjør filtype ut fra filendelsen.
func IsPDF(path string) bool { return strings.EqualFold(filepath.Ext(path), ".pdf") }

func IsImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png":
		return true
	}
	return false
}

// readFile leser hele fila inn i minnet, slik at inndata og utdata kan være samme fil.
func readFile(path string) (*bytes.Reader, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// Passordbeskyttet PDF som brukeren har låst opp: dekrypteres i minnet (passord.go).
	if PasswordFor(path) != "" {
		if b, err = decryptBytes(path, b); err != nil {
			return nil, err
		}
	}
	return bytes.NewReader(b), nil
}

// writeAtomic skriver først til en midlertidig fil i samme mappe og bytter så navn,
// slik at en halvferdig fil aldri blir liggende hvis noe går galt.
func writeAtomic(out string, write func(w io.Writer) error) error {
	dir := filepath.Dir(out)
	tmp, err := os.CreateTemp(dir, ".yggdrasill-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(tmpName)
		}
	}()
	if err := write(tmp); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, out); err != nil {
		// Windows kan nekte å erstatte en fil som er åpen i et annet program.
		return err
	}
	ok = true
	return nil
}

// PageCount returnerer antall sider i en PDF.
func PageCount(path string) (n int, err error) {
	defer guard(&err)
	r, err := readFile(path)
	if err != nil {
		return 0, err
	}
	return api.PageCount(bg, r, newConf())
}

// Merge slår sammen PDF-er og bilder (JPG/PNG) i gitt rekkefølge til én PDF.
func Merge(inputs []string, out string) (err error) {
	defer guard(&err)
	if len(inputs) < 2 {
		return uerr("merge.needTwo")
	}
	var rs []io.ReadSeeker
	for _, in := range inputs {
		switch {
		case IsPDF(in):
			r, err := readFile(in)
			if err != nil {
				return fileErr(in, err)
			}
			rs = append(rs, r)
		case IsImage(in):
			var buf bytes.Buffer
			if err := imagesToPDF([]string{in}, &buf); err != nil {
				return fileErr(in, err)
			}
			rs = append(rs, bytes.NewReader(buf.Bytes()))
		default:
			return uerr("file.notPdfOrImage", filepath.Base(in))
		}
	}
	return writeAtomic(out, func(w io.Writer) error {
		return api.MergeRaw(bg, rs, w, false, newConf())
	})
}

// ExtractPages lager en ny PDF med de valgte sidene, i den rekkefølgen de er skrevet.
func ExtractPages(in, out, spec string) (err error) {
	defer guard(&err)
	r, err := readFile(in)
	if err != nil {
		return err
	}
	n, err := api.PageCount(bg, r, newConf())
	if err != nil {
		return err
	}
	pages, err := ParsePages(spec, n)
	if err != nil {
		return err
	}
	r.Seek(0, io.SeekStart)
	return writeAtomic(out, func(w io.Writer) error {
		return api.Collect(bg, r, w, pageStrings(pages), newConf())
	})
}

// SplitPages lagrer hver side som egen PDF i outDir. Filene heter «navn - side 01.pdf».
func SplitPages(in, outDir string) (files []string, err error) {
	defer guard(&err)
	r, err := readFile(in)
	if err != nil {
		return nil, err
	}
	n, err := api.PageCount(bg, r, newConf())
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
	width := len(fmt.Sprint(n))
	if width < 2 {
		width = 2
	}
	r.Seek(0, io.SeekStart)
	err = api.ExtractPages(bg, r, nil, func(pr io.Reader, page int) error {
		name := filepath.Join(outDir, fmt.Sprintf("%s - %s %0*d.pdf", base, T("split.page"), width, page))
		if err := writeAtomic(name, func(w io.Writer) error {
			_, err := io.Copy(w, pr)
			return err
		}); err != nil {
			return err
		}
		files = append(files, name)
		return nil
	}, newConf())
	return files, err
}

// RotatePages roterer de valgte sidene (tomt valg = alle) med 90, 180 eller 270 grader med klokka.
func RotatePages(in, out, spec string, degrees int) (err error) {
	defer guard(&err)
	if degrees%90 != 0 || degrees%360 == 0 {
		return uerr("rotate.invalid", degrees)
	}
	r, err := readFile(in)
	if err != nil {
		return err
	}
	var sel []string
	if strings.TrimSpace(spec) != "" {
		n, err := api.PageCount(bg, r, newConf())
		if err != nil {
			return err
		}
		pages, err := ParsePages(spec, n)
		if err != nil {
			return err
		}
		sel = pageStrings(UniqueSorted(pages))
		r.Seek(0, io.SeekStart)
	}
	return writeAtomic(out, func(w io.Writer) error {
		return api.Rotate(bg, r, w, degrees, sel, newConf())
	})
}

// DeletePages fjerner de valgte sidene.
func DeletePages(in, out, spec string) (err error) {
	defer guard(&err)
	r, err := readFile(in)
	if err != nil {
		return err
	}
	n, err := api.PageCount(bg, r, newConf())
	if err != nil {
		return err
	}
	pages, err := ParsePages(spec, n)
	if err != nil {
		return err
	}
	pages = UniqueSorted(pages)
	if len(pages) >= n {
		return uerr("delete.all")
	}
	r.Seek(0, io.SeekStart)
	return writeAtomic(out, func(w io.Writer) error {
		return api.RemovePages(bg, r, w, pageStrings(pages), newConf())
	})
}

// ImagesToPDF lager én PDF med ett bilde per A4-side (stående eller liggende etter bildet).
func ImagesToPDF(images []string, out string) (err error) {
	defer guard(&err)
	if len(images) == 0 {
		return uerr("images.none")
	}
	return writeAtomic(out, func(w io.Writer) error {
		return imagesToPDF(images, w)
	})
}

func imagesToPDF(images []string, w io.Writer) error {
	var prev []byte
	for _, img := range images {
		if !IsImage(img) {
			return uerr("images.notImage", filepath.Base(img))
		}
		data, wide, err := prepareImage(img)
		if err != nil {
			return fileErr(img, err)
		}
		imp := &pdfcpu.Import{
			PageDim:  &types.Dim{Width: 595, Height: 842},
			PageSize: "A4",
			UserDim:  true,
			Pos:      types.Center,
			Scale:    0.95,
			InpUnit:  types.POINTS,
		}
		if wide {
			imp.PageDim = &types.Dim{Width: 842, Height: 595}
		}
		var rs io.ReadSeeker
		if prev != nil {
			rs = bytes.NewReader(prev)
		}
		var buf bytes.Buffer
		if err := api.ImportImages(bg, rs, &buf, []io.Reader{bytes.NewReader(data)}, imp, newConf()); err != nil {
			return fileErr(img, err)
		}
		prev = buf.Bytes()
	}
	_, err := w.Write(prev)
	return err
}

func fileErr(path string, err error) error {
	return fmt.Errorf("%s: %w", filepath.Base(path), err)
}

// UniquePath finner et ledig filnavn: «navn.pdf», «navn (2).pdf», «navn (3).pdf» ...
func UniquePath(dir, base, ext string) string {
	p := filepath.Join(dir, base+ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
		p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
	}
}

// SuggestName gir et forslag til nytt filnavn ved siden av originalen, f.eks. «Rapport (rotert).pdf».
func SuggestName(in, suffix string) string {
	base := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
	return UniquePath(filepath.Dir(in), base+" ("+suffix+")", ".pdf")
}

// FriendlyError gjør feil om til en forståelig melding på gjeldende språk.
func FriendlyError(err error) string {
	if err == nil {
		return ""
	}
	var ue *UserError
	if errors.As(err, &ue) {
		// Våre egne meldinger (eventuelt med filnavn foran) er allerede skrevet for brukeren.
		return err.Error()
	}
	msg := err.Error()
	low := strings.ToLower(msg)
	switch {
	case errors.Is(err, ErrNotSmaller):
		return T("compress.notSmaller")
	case errors.Is(err, pdfcpu.ErrWrongPassword), errors.Is(err, pdfcpu.ErrEncrypted),
		strings.Contains(low, "password"), strings.Contains(low, "encrypt"):
		return T("err.passwordNeeded")
	case errors.Is(err, os.ErrNotExist):
		return T("err.notFound")
	case errors.Is(err, os.ErrPermission), strings.Contains(low, "access is denied"),
		strings.Contains(low, "being used by another process"):
		return T("err.permission")
	case strings.Contains(low, "no space left") || strings.Contains(low, "not enough space"):
		return T("err.diskFull")
	case strings.Contains(low, "unsupported") && strings.Contains(low, "image"),
		strings.Contains(low, "image: unknown format"):
		return T("err.imageFormat")
	}
	return T("err.corrupt", msg)
}
