package main

// PDF-biblioteker: brukeren lager navngitte samlinger (f.eks. «Regnskap», «Bøker»,
// «Arbeid») og legger PDF-er i dem for å finne dem igjen. Filene kopieres ikke;
// biblioteket husker bare hvor de ligger. Lagres i
// %APPDATA%\Yggdrasill\YggdrasillPDF-biblioteker.json.
// Ingen Windows-avhengigheter, så det kan testes overalt.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

type LibraryFile struct {
	Path  string    `json:"path"`
	Added time.Time `json:"added"`
}

type Library struct {
	Name  string        `json:"name"`
	Files []LibraryFile `json:"files"`
}

type LibraryStore struct {
	Libraries []Library `json:"libraries"`
	Current   string    `json:"current"` // biblioteket som sist ble vist
}

const maxLibraryName = 60

// LibraryFilePath er fila bibliotekene lagres i (ved siden av YggdrasillPDF.ini).
func LibraryFilePath(appData, exeDir string) string {
	return filepath.Join(filepath.Dir(SettingsFile(appData, exeDir)), "YggdrasillPDF-biblioteker.json")
}

// LoadLibraries leser bibliotekene. Finnes ikke fila, er det ingen biblioteker ennå.
// Er fila skadet, tas den vare på som «….json.bak», og det startes på nytt (err sier fra).
func LoadLibraries(path string) (LibraryStore, error) {
	var st LibraryStore
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		os.Rename(path, path+".bak")
		return LibraryStore{}, err
	}
	// Rydd: tomme navn, like navn og filer som ikke er PDF-er hoppes over.
	clean := LibraryStore{Current: st.Current}
	for _, l := range st.Libraries {
		name, err := cleanLibraryName(l.Name)
		if err != nil || clean.Find(name) != nil {
			continue
		}
		nl := Library{Name: name}
		for _, f := range l.Files {
			if f.Path != "" && IsPDF(f.Path) && filepath.IsAbs(f.Path) && !nl.Has(f.Path) {
				nl.Files = append(nl.Files, f)
			}
		}
		clean.Libraries = append(clean.Libraries, nl)
	}
	return clean, nil
}

// Save skriver bibliotekene trygt (først til en midlertidig fil, så bytte navn).
func (s *LibraryStore) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// cleanLibraryName rydder navnet: fjerner styretegn og doble mellomrom, korter ned.
func cleanLibraryName(name string) (string, error) {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, name)
	name = strings.Join(strings.Fields(name), " ")
	if r := []rune(name); len(r) > maxLibraryName {
		name = strings.TrimSpace(string(r[:maxLibraryName]))
	}
	if name == "" {
		return "", uerr("lib.errEmpty")
	}
	return name, nil
}

// Find gir biblioteket med navnet (store/små bokstaver likt), eller nil.
func (s *LibraryStore) Find(name string) *Library {
	for i := range s.Libraries {
		if strings.EqualFold(s.Libraries[i].Name, name) {
			return &s.Libraries[i]
		}
	}
	return nil
}

// Names gir navnene sortert alfabetisk.
func (s *LibraryStore) Names() []string {
	var out []string
	for _, l := range s.Libraries {
		out = append(out, l.Name)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

// Create lager et nytt, tomt bibliotek og gir navnet slik det ble lagret.
func (s *LibraryStore) Create(name string) (string, error) {
	name, err := cleanLibraryName(name)
	if err != nil {
		return "", err
	}
	if l := s.Find(name); l != nil {
		return "", uerr("lib.errExists", l.Name)
	}
	s.Libraries = append(s.Libraries, Library{Name: name})
	s.Current = name
	return name, nil
}

// Rename gir et bibliotek nytt navn.
func (s *LibraryStore) Rename(old, name string) (string, error) {
	l := s.Find(old)
	if l == nil {
		return "", uerr("lib.errEmpty")
	}
	name, err := cleanLibraryName(name)
	if err != nil {
		return "", err
	}
	if other := s.Find(name); other != nil && other != l {
		return "", uerr("lib.errExists", other.Name)
	}
	if strings.EqualFold(s.Current, l.Name) {
		s.Current = name
	}
	l.Name = name
	return name, nil
}

// Delete sletter biblioteket (bare listen, aldri filene).
func (s *LibraryStore) Delete(name string) {
	for i := range s.Libraries {
		if strings.EqualFold(s.Libraries[i].Name, name) {
			s.Libraries = append(s.Libraries[:i], s.Libraries[i+1:]...)
			break
		}
	}
	if strings.EqualFold(s.Current, name) {
		s.Current = ""
		if names := s.Names(); len(names) > 0 {
			s.Current = names[0]
		}
	}
}

func (l *Library) Has(path string) bool {
	for _, f := range l.Files {
		if samePathFold(f.Path, path) {
			return true
		}
	}
	return false
}

// AddFiles legger til PDF-er som ikke er der fra før. Gir antall som ble lagt til.
func (l *Library) AddFiles(paths []string, now time.Time) int {
	n := 0
	for _, p := range paths {
		if !IsPDF(p) {
			continue
		}
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		if l.Has(p) {
			continue
		}
		l.Files = append(l.Files, LibraryFile{Path: p, Added: now})
		n++
	}
	return n
}

func (l *Library) Remove(path string) {
	for i, f := range l.Files {
		if samePathFold(f.Path, path) {
			l.Files = append(l.Files[:i], l.Files[i+1:]...)
			return
		}
	}
}

// Relocate bytter stien til en fil som er flyttet.
func (l *Library) Relocate(old, nu string) {
	if l.Has(nu) && !samePathFold(old, nu) {
		l.Remove(old) // den nye plasseringen er der allerede
		return
	}
	for i := range l.Files {
		if samePathFold(l.Files[i].Path, old) {
			l.Files[i].Path = nu
			return
		}
	}
}

// LibraryEntry er én fil slik den vises i listen.
type LibraryEntry struct {
	Path    string
	Missing bool
}

// Entries gir filene sortert etter navn. Filer som er borte, prøves funnet igjen
// (samme filnavn i en av de andre mappene biblioteket bruker); da oppdateres
// stien og changed=true. Ellers merkes de Missing.
func (l *Library) Entries() (out []LibraryEntry, changed bool) {
	for _, f := range l.Files {
		if !fileExists(f.Path) {
			if nu := l.findMoved(f.Path); nu != "" {
				l.Relocate(f.Path, nu)
				changed = true
			}
		}
	}
	for _, f := range l.Files {
		out = append(out, LibraryEntry{Path: f.Path, Missing: !fileExists(f.Path)})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := strings.ToLower(filepath.Base(out[i].Path)), strings.ToLower(filepath.Base(out[j].Path))
		if a != b {
			return a < b
		}
		return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path)
	})
	return out, changed
}

// findMoved leter etter en fil med samme navn i mappene til de andre filene i
// biblioteket (typisk når noen har ryddet filer inn i en annen mappe).
func (l *Library) findMoved(missing string) string {
	name := filepath.Base(missing)
	seen := map[string]bool{strings.ToLower(filepath.Dir(missing)): true}
	for _, f := range l.Files {
		d := filepath.Dir(f.Path)
		if seen[strings.ToLower(d)] {
			continue
		}
		seen[strings.ToLower(d)] = true
		if p := filepath.Join(d, name); fileExists(p) && !l.Has(p) {
			return p
		}
	}
	return ""
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
