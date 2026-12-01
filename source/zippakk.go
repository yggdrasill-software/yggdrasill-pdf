package main

// Pakke en fil (eller en mappe) til zip. Helst sendes den til søsterprogrammet
// Yggdrasill Zip, som lager zip-fila ved siden av originalen (og kan sette passord).
// Finnes ikke Yggdrasill Zip, kan Yggdrasill PDF lage en vanlig zip-fil selv.
//
// Merk: PDF-er er allerede komprimert inni, så zip gjør dem sjelden mye mindre.

import (
	"archive/zip"
	"compress/flate"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CompressedCopy lager en komprimert kopi av PDF-en src i mappa dir, med samme
// filnavn (så fila inni zip-en heter det samme som originalen). Blir den ikke
// mindre, eller kan den ikke komprimeres (f.eks. passordbeskyttet), kopieres
// originalen som den er, så pakkingen likevel blir gjort. Originalen endres aldri.
func CompressedCopy(src, dir string) (string, error) {
	out := filepath.Join(dir, filepath.Base(src))
	// Passordbeskyttet PDF: pakkes som den er, så passordet beholdes i zip-fila og
	// ingen ukryptert kopi lages (heller ikke midlertidig).
	if IsEncrypted(src) {
		return out, copyFile(src, out)
	}
	if _, err := Compress(src, out); err == nil {
		return out, nil
	}
	os.Remove(out)
	return out, copyFile(src, out)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

// WaitForZip venter til Yggdrasill Zip er ferdig med zip-fila path: den må finnes,
// kunne leses som en hel zip-fil og ha samme størrelse to ganger på rad.
// Lukkes Yggdrasill Zip (exited) uten at fila kommer, eller går det for lang tid,
// gis det opp.
func WaitForZip(path string, exited <-chan struct{}, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	last := int64(-1)
	gone := false
	for {
		if st, err := os.Stat(path); err == nil {
			if st.Size() == last && st.Size() > 0 {
				if zr, err := zip.OpenReader(path); err == nil {
					zr.Close()
					return nil
				}
			}
			last = st.Size()
		} else if gone {
			return uerr("zip.cancelled")
		}
		if time.Now().After(deadline) {
			return uerr("zip.cancelled")
		}
		select {
		case <-exited:
			gone = true // én runde til, i tilfelle fila ble ferdig rett før
			exited = nil
		case <-time.After(300 * time.Millisecond):
		}
	}
}

// MoveFile flytter en fil, også til en annen disk. Windows kan holde fila låst et
// lite øyeblikk etter at et annet program er ferdig med den, så det prøves noen ganger.
func MoveFile(src, dst string) error {
	var err error
	for i := 0; i < 25; i++ {
		if err = os.Rename(src, dst); err == nil {
			return nil
		}
		if err = copyFile(src, dst); err == nil {
			os.Remove(src)
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return err
}

// ZipExeName er filnavnet til Yggdrasill Zip.
const ZipExeName = "YggdrasillZip.exe"

// ZipCandidates er stedene vi leter etter Yggdrasill Zip, i rekkefølge:
// stien brukeren har valgt før, ved siden av Yggdrasill PDF, i en undermappe
// «Yggdrasill Zip», og i en søstermappe «Yggdrasill Zip» (slik mappene ligger
// når begge programmene er pakket ut ved siden av hverandre).
func ZipCandidates(exeDir, saved string) []string {
	var out []string
	if saved != "" {
		out = append(out, saved)
	}
	return append(out,
		filepath.Join(exeDir, ZipExeName),
		filepath.Join(exeDir, "Yggdrasill Zip", ZipExeName),
		filepath.Join(filepath.Dir(exeDir), "Yggdrasill Zip", ZipExeName),
	)
}

// FindZip gir stien til Yggdrasill Zip, eller "" hvis det ikke finnes.
func FindZip(exeDir, saved string) string {
	for _, p := range ZipCandidates(exeDir, saved) {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// ZipBaseName er navnet zip-fila får (uten .zip): «Rapport.pdf» → «Rapport»,
// mens en mappe beholder hele navnet sitt.
func ZipBaseName(src string) string {
	base := filepath.Base(src)
	if st, err := os.Stat(src); err == nil && st.IsDir() {
		return base
	}
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// ZipFile pakker src (en fil eller en mappe) til en vanlig zip-fil dst, som kan
// åpnes i Windows, Yggdrasill Zip, 7-Zip osv. Svarer med størrelsen før og etter.
// Går noe galt, blir det ikke liggende igjen en halvferdig zip-fil.
func ZipFile(src, dst string) (before, after int64, err error) {
	st, err := os.Stat(src)
	if err != nil {
		return 0, 0, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".yggdrasill-*.zip")
	if err != nil {
		return 0, 0, err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	zw := zip.NewWriter(tmp)
	zw.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(w, flate.BestCompression)
	})
	add := func(path, name string, fi os.FileInfo) error {
		hdr, err := zip.FileInfoHeader(fi)
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(name)
		if fi.IsDir() {
			hdr.Name += "/"
			_, err = zw.CreateHeader(hdr)
			return err
		}
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		n, err := io.Copy(w, f)
		before += n
		return err
	}

	if st.IsDir() {
		root := filepath.Dir(src)
		err = filepath.Walk(src, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !fi.Mode().IsRegular() && !fi.IsDir() {
				return nil // snarveier o.l. hoppes over
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			return add(path, rel, fi)
		})
	} else {
		err = add(src, filepath.Base(src), st)
	}
	if err != nil {
		return 0, 0, err
	}
	if err = zw.Close(); err != nil {
		return 0, 0, err
	}
	if err = tmp.Close(); err != nil {
		return 0, 0, err
	}
	os.Remove(dst) // brukeren har allerede sagt ja til å erstatte den i lagringsdialogen
	if err = os.Rename(tmp.Name(), dst); err != nil {
		return 0, 0, err
	}
	zst, err := os.Stat(dst)
	if err != nil {
		return 0, 0, err
	}
	return before, zst.Size(), nil
}
