//go:build windows

package main

// Bokmerke-fanen i leserens sidepanel, og «fortsett der du slapp»:
// siden hver PDF sist var på huskes og åpnes neste gang.

import (
	"os"
	"path/filepath"
	"time"
)

const timerMarksSave = 77

// openAtPage: side neste PDF skal åpnes på (fra et bokmerke). -1 = der den sist var.
var openAtPage = -1

var (
	pSetTimerV  = user32.NewProc("SetTimer")
	pKillTimerV = user32.NewProc("KillTimer")
)

func marksPath() string {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	return BookmarkFilePath(os.Getenv("APPDATA"), exeDir)
}

func marksLoad() {
	if panel.marksLoaded {
		return
	}
	st, _ := LoadBookmarks(marksPath()) // skadet fil: tas vare på som .bak, og vi starter på nytt
	panel.marks, panel.marksLoaded = st, true
}

func marksSave() {
	panel.marksDirty = false
	panel.marks.Save(marksPath())
}

// marksFlush lagrer hvis noe er endret (kalles av tidsuret og når leseren lukkes).
func marksFlush() {
	if panel.marksDirty {
		marksSave()
	}
}

// startPage er siden en PDF skal åpnes på: bokmerket som ble valgt, ellers der den sist var.
func startPage(path string, pages int) int {
	p := openAtPage
	openAtPage = -1
	if p < 0 {
		p = panel.marks.LastPage(path)
	}
	if p < 0 || p >= pages {
		p = 0
	}
	return p
}

// marksPageShown husker siden som vises (lagres litt etterpå, så bla ikke skriver til disken hele tiden).
func marksPageShown() {
	if viewer.path == "" || viewer.pages == 0 || !panel.marksLoaded {
		return
	}
	panel.marks.SetLastPage(viewer.path, viewer.cur, time.Now())
	panel.marksDirty = true
	pSetTimerV.Call(uintptr(viewer.hwnd), timerMarksSave, 1500, 0)
}

func marksTimer() {
	pKillTimerV.Call(uintptr(viewer.hwnd), timerMarksSave)
	marksFlush()
}

func marksUpdateButton() {
	if panel.markAdd == 0 {
		return
	}
	txt := T("mark.addNone")
	if viewer.pages > 0 {
		txt = T("mark.add", viewer.cur+1)
		if d := panel.marks.Doc(viewer.path); d != nil && hasMark(d.Marks, viewer.cur) {
			txt = T("mark.added", viewer.cur+1)
		}
	}
	setText(panel.markAdd, txt)
	en := uintptr(0)
	if viewer.pages > 0 {
		en = 1
	}
	pEnableWindow.Call(uintptr(panel.markAdd), en)
	pInvalidateRect.Call(uintptr(panel.markAdd), 0, 0)
}

func marksRefresh() {
	if panel.markList == 0 {
		return
	}
	panel.markEntries = panel.marks.Entries(viewer.path)
	if panel.filter != "" { // søkefeltet: filnavn eller sidetall
		var f []MarkEntry
		for _, e := range panel.markEntries {
			if MatchFilter(panel.filter, filepath.Base(e.Path), itoa(e.Page+1)) {
				f = append(f, e)
			}
		}
		panel.markEntries = f
	}
	panel.syncing = true
	send(panel.markList, lbSetCount, uintptr(len(panel.markEntries)), 0)
	for i, e := range panel.markEntries {
		if e.Current && e.Page == viewer.cur {
			send(panel.markList, lbSetCurSel, uintptr(i), 0)
		}
	}
	panel.syncing = false
	en := uintptr(0)
	if len(panel.markEntries) > 0 {
		en = 1
	}
	pEnableWindow.Call(uintptr(panel.markRemove), en)
	marksUpdateButton()
	if panel.tab == tabMarks && viewer.hwnd != 0 {
		viewerLayout()
	}
	pInvalidateRect.Call(uintptr(panel.markList), 0, 1)
}

// markToggle bokmerker siden som vises, eller fjerner bokmerket hvis den alt har ett.
func markToggle() {
	if viewer.pages == 0 || viewer.path == "" {
		return
	}
	if !panel.marks.Add(viewer.path, viewer.cur, time.Now()) {
		panel.marks.Remove(viewer.path, viewer.cur)
	}
	marksSave()
	marksRefresh()
}

func markSelected() (MarkEntry, bool) {
	i := int(int32(send(panel.markList, lbGetCurSel, 0, 0)))
	if i < 0 || i >= len(panel.markEntries) {
		return MarkEntry{}, false
	}
	return panel.markEntries[i], true
}

func markOpenSelected() {
	e, ok := markSelected()
	if !ok {
		return
	}
	if viewer.path != "" && samePathFold(e.Path, viewer.path) {
		panelGoTo(e.Page)
		return
	}
	if !fileExists(e.Path) {
		themedBox(viewer.hwnd, T("mark.missing", filepath.Base(e.Path)), mbOK|mbIconWarning)
		return
	}
	marksFlush()
	openAtPage = e.Page
	viewerLoad(e.Path)
}

func markRemoveSelected() {
	e, ok := markSelected()
	if !ok {
		return
	}
	panel.marks.Remove(e.Path, e.Page)
	marksSave()
	marksRefresh()
}

func drawMarkItem(di *drawItem) {
	r := di.RcItem
	fill(di.HDC, r, pal.field)
	i := int(int32(di.ItemID))
	if i < 0 || i >= len(panel.markEntries) {
		return
	}
	e := panel.markEntries[i]
	if di.ItemState&odsSelected != 0 {
		roundBox(di.HDC, rect{r.Left + s(2), r.Top + s(2), r.Right - s(2), r.Bottom - s(2)}, pal.buttonDown, pal.accent)
	}
	if e.Current { // bokmerker i boka som er åpen, får en farget strek
		fill(di.HDC, rect{r.Left + s(4), r.Top + s(10), r.Left + s(7), r.Bottom - s(10)}, pal.accent)
	}
	col, sub := pal.text, T("mark.line", e.Page+1, FormatDate(e.Added.Local().Format("2006-01-02")))
	if !e.Current && !fileExists(e.Path) {
		col, sub = pal.textDim, T("lib.missing")
	}
	title := filepath.Base(e.Path)
	if e.Current { // i boka som er åpen: bare «Side 137» og datoen
		title, sub = T("pan.pageN", e.Page+1), FormatDate(e.Added.Local().Format("2006-01-02"))
	}
	l, rr := r.Left+s(14), r.Right-s(8)
	drawTextIn(di.HDC, title, rect{l, r.Top + s(7), rr, r.Top + s(31)}, col, fontNormal, dtLeft|dtSingleLine|0x8000)
	drawTextIn(di.HDC, sub, rect{l, r.Top + s(31), rr, r.Bottom - s(5)}, pal.textDim, fontNormal, dtLeft|dtSingleLine|0x8000)
}
