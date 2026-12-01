package main

// Bokmerker i leseren: brukeren kan bokmerke sider («side 137 i boka»), og
// programmet husker selv hvilken side hver PDF sist var på, så den åpnes der
// neste gang. Lagres i %APPDATA%\Yggdrasill\YggdrasillPDF-bokmerker.json.
// Ingen Windows-avhengigheter, så det kan testes overalt.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type PageMark struct {
	Page  int       `json:"page"` // 0-basert
	Added time.Time `json:"added"`
}

type DocMarks struct {
	Path     string     `json:"path"`
	LastPage int        `json:"last_page"` // 0-basert side som sist ble vist
	LastRead time.Time  `json:"last_read"`
	Marks    []PageMark `json:"marks,omitempty"`
}

type BookmarkStore struct {
	Docs []DocMarks `json:"docs"`
}

// Så mange PDF-er huskes «sist lest» for. Dokumenter med bokmerker glemmes aldri.
const maxRememberedDocs = 300

func BookmarkFilePath(appData, exeDir string) string {
	return filepath.Join(filepath.Dir(SettingsFile(appData, exeDir)), "YggdrasillPDF-bokmerker.json")
}

func LoadBookmarks(path string) (BookmarkStore, error) {
	var st BookmarkStore
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		os.Rename(path, path+".bak")
		return BookmarkStore{}, err
	}
	var clean BookmarkStore
	for _, d := range st.Docs {
		if d.Path == "" || !filepath.IsAbs(d.Path) || clean.Doc(d.Path) != nil {
			continue
		}
		if d.LastPage < 0 {
			d.LastPage = 0
		}
		var marks []PageMark
		for _, m := range d.Marks {
			if m.Page >= 0 && !hasMark(marks, m.Page) {
				marks = append(marks, m)
			}
		}
		d.Marks = marks
		clean.Docs = append(clean.Docs, d)
	}
	return clean, nil
}

func (s *BookmarkStore) Save(path string) error {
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

func hasMark(marks []PageMark, page int) bool {
	for _, m := range marks {
		if m.Page == page {
			return true
		}
	}
	return false
}

// Doc gir oppføringen for fila, eller nil.
func (s *BookmarkStore) Doc(path string) *DocMarks {
	for i := range s.Docs {
		if samePathFold(s.Docs[i].Path, path) {
			return &s.Docs[i]
		}
	}
	return nil
}

func (s *BookmarkStore) doc(path string) *DocMarks {
	if d := s.Doc(path); d != nil {
		return d
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	s.Docs = append(s.Docs, DocMarks{Path: path})
	return &s.Docs[len(s.Docs)-1]
}

// LastPage gir siden fila sist var på (0 hvis den aldri er lest).
func (s *BookmarkStore) LastPage(path string) int {
	if d := s.Doc(path); d != nil {
		return d.LastPage
	}
	return 0
}

// SetLastPage husker hvor brukeren er i fila.
func (s *BookmarkStore) SetLastPage(path string, page int, now time.Time) {
	d := s.doc(path)
	d.LastPage, d.LastRead = max(0, page), now
	s.prune()
}

// Add bokmerker siden. Gir false hvis den alt var bokmerket.
func (s *BookmarkStore) Add(path string, page int, now time.Time) bool {
	d := s.doc(path)
	if hasMark(d.Marks, page) {
		return false
	}
	d.Marks = append(d.Marks, PageMark{Page: page, Added: now})
	sort.Slice(d.Marks, func(i, j int) bool { return d.Marks[i].Page < d.Marks[j].Page })
	return true
}

func (s *BookmarkStore) Remove(path string, page int) {
	d := s.Doc(path)
	if d == nil {
		return
	}
	for i, m := range d.Marks {
		if m.Page == page {
			d.Marks = append(d.Marks[:i], d.Marks[i+1:]...)
			return
		}
	}
}

// prune glemmer «sist lest» for de eldste filene uten bokmerker når listen blir lang.
func (s *BookmarkStore) prune() {
	if len(s.Docs) <= maxRememberedDocs {
		return
	}
	sort.SliceStable(s.Docs, func(i, j int) bool { return s.Docs[i].LastRead.After(s.Docs[j].LastRead) })
	var keep []DocMarks
	n := 0
	for _, d := range s.Docs {
		if len(d.Marks) > 0 || n < maxRememberedDocs {
			keep = append(keep, d)
			if len(d.Marks) == 0 {
				n++
			}
		}
	}
	s.Docs = keep
}

// MarkEntry er ett bokmerke slik det vises i listen.
type MarkEntry struct {
	Path    string
	Page    int
	Added   time.Time
	Current bool // i PDF-en som er åpen nå
}

// Entries gir alle bokmerker: først de i fila som er åpen (etter side),
// så de andre (nyeste først).
func (s *BookmarkStore) Entries(current string) []MarkEntry {
	var cur, other []MarkEntry
	for _, d := range s.Docs {
		isCur := current != "" && samePathFold(d.Path, current)
		for _, m := range d.Marks {
			e := MarkEntry{Path: d.Path, Page: m.Page, Added: m.Added, Current: isCur}
			if isCur {
				cur = append(cur, e)
			} else {
				other = append(other, e)
			}
		}
	}
	sort.SliceStable(cur, func(i, j int) bool { return cur[i].Page < cur[j].Page })
	sort.SliceStable(other, func(i, j int) bool {
		if !other[i].Added.Equal(other[j].Added) {
			return other[i].Added.After(other[j].Added)
		}
		return strings.ToLower(other[i].Path) < strings.ToLower(other[j].Path)
	})
	return append(cur, other...)
}
