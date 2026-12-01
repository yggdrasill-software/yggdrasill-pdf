package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBookmarks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Yggdrasill", "YggdrasillPDF-bokmerker.json")
	st, err := LoadBookmarks(path)
	if err != nil || len(st.Docs) != 0 {
		t.Fatal(st, err)
	}
	book, other := filepath.Join(dir, "Bok.pdf"), filepath.Join(dir, "Annen.pdf")
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	if st.LastPage(book) != 0 {
		t.Fatal("ny bok skal starte på side 1")
	}
	st.SetLastPage(book, 136, t0)
	if !st.Add(book, 136, t0) || st.Add(book, 136, t0) {
		t.Fatal("bokmerket skal legges til én gang")
	}
	st.Add(book, 10, t0)
	st.Add(other, 3, t0.Add(time.Hour))
	if err := st.Save(path); err != nil {
		t.Fatal(err)
	}
	st2, err := LoadBookmarks(path)
	if err != nil || st2.LastPage(filepath.Join(dir, "BOK.pdf")) != 136 {
		t.Fatalf("siste side ble ikke husket: %+v %v", st2, err)
	}
	got := st2.Entries(book)
	want := []struct {
		path string
		page int
		cur  bool
	}{{book, 10, true}, {book, 136, true}, {other, 3, false}}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i, w := range want {
		if got[i].Path != w.path || got[i].Page != w.page || got[i].Current != w.cur {
			t.Errorf("%d: %+v", i, got[i])
		}
	}
	st2.Remove(book, 10)
	if d := st2.Doc(book); len(d.Marks) != 1 || d.Marks[0].Page != 136 {
		t.Fatalf("%+v", d)
	}
	if len(st2.Entries("")) != 2 {
		t.Fatal("uten åpen fil skal alle bokmerker vises")
	}
}

func TestBookmarksPruneKeepsMarked(t *testing.T) {
	var st BookmarkStore
	t0 := time.Now()
	st.Add(`C:\bøker\viktig.pdf`, 5, t0)
	st.SetLastPage(`C:\bøker\viktig.pdf`, 5, t0.Add(-1000*time.Hour))
	for i := 0; i < maxRememberedDocs+20; i++ {
		st.SetLastPage(filepath.Join(`C:\x`, string(rune('a'+i%26))+string(rune('a'+i/26))+".pdf"), 1, t0.Add(time.Duration(i)*time.Minute))
	}
	if len(st.Docs) > maxRememberedDocs+1 {
		t.Fatalf("%d dokumenter", len(st.Docs))
	}
	if d := st.Doc(`C:\bøker\viktig.pdf`); d == nil || len(d.Marks) != 1 {
		t.Fatal("bok med bokmerke ble glemt")
	}
}

func TestBookmarksDamagedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.json")
	os.WriteFile(path, []byte(`{"docs":[{"path":"relativ.pdf"},{"path":"C:\\a.pdf","last_page":-4,"marks":[{"page":2},{"page":2},{"page":-1}]},{"path":"c:\\A.PDF"}]}`), 0o644)
	st, err := LoadBookmarks(path)
	if err != nil || len(st.Docs) != 1 || st.Docs[0].LastPage != 0 || !reflect.DeepEqual(len(st.Docs[0].Marks), 1) {
		t.Fatalf("%+v %v", st, err)
	}
	os.WriteFile(path, []byte("tull"), 0o644)
	if _, err := LoadBookmarks(path); err == nil {
		t.Fatal("skadet fil skal gi feil")
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal("skadet fil skal tas vare på")
	}
}
