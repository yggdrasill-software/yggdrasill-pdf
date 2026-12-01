//go:build windows

package main

// Sidepanelet i leseren: «Kapitler» (innholdslisten i PDF-en), «Sider»
// (små bilder av sidene) og «Bibliotek» (egne samlinger av PDF-er).
// I tillegg: sidefeltet i verktøylinjen der man skriver inn et sidenummer.

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idPanToggle = 320 + iota
	idPanTabOutline
	idPanTabPages
	idPanTabLibrary
	idPanTree
	idPanThumbs
	idPanPageEdit
	idLibPick
	idLibList
	idLibOpen
	idLibRemove
	idLibAddCur
	idLibAddFiles
	idInpEdit
	idInpRemember
	idPanTabMarks
	idMarkAdd
	idMarkList
	idMarkRemove
	idPanSearch
)

const (
	tabOutline = iota
	tabPages
	tabMarks
	tabLibrary
)

var tabNames = []string{"outline", "pages", "bookmarks", "library"}

const (
	wmNotify  = 0x004E
	wmChar    = 0x0102
	odtList   = 2
	lbsNoData = 0x2000
	lbsODFix  = 0x0010

	lbSetCount    = 0x01A7
	lbGetItemRect = 0x0198
	lbnSelChange  = 1

	tvmInsertItem = 0x1132
	tvmDeleteItem = 0x1101
	tvmSelectItem = 0x110B
	tvmGetNext    = 0x110A
	tvmGetItem    = 0x113E
	tvmHitTest    = 0x1111
	tvmEnsureVis  = 0x1114
	tvmSetItemH   = 0x111B
	tvmSetBk      = 0x111D
	tvmSetText    = 0x111E
	tvmSetExStyle = 0x112C
	tvnSelChanged = -451
	nmClick       = -2
	nmReturn      = -4
)

var (
	pCreatePopupMenu = user32.NewProc("CreatePopupMenu")
	pAppendMenuW     = user32.NewProc("AppendMenuW")
	pTrackPopupMenu  = user32.NewProc("TrackPopupMenu")
	pDestroyMenu     = user32.NewProc("DestroyMenu")
	pCallWindowProcW = user32.NewProc("CallWindowProcW")
	pGetCursorPos    = user32.NewProc("GetCursorPos")
	pScreenToClient  = user32.NewProc("ScreenToClient")
	pShowWindowP     = user32.NewProc("ShowWindow")
	pGetAncestor     = user32.NewProc("GetAncestor")
)

type tvItem struct {
	mask                             uint32
	hItem                            uintptr
	state, stateMask                 uint32
	text                             *uint16
	textMax, image, selImage, childs int32
	lParam                           uintptr
}

type tvInsert struct {
	parent, after uintptr
	item          tvItem
	_             [24]byte // resten av TVITEMEX
}

type nmHdr struct {
	hwndFrom, idFrom uintptr
	code             int32
}

type nmTreeView struct {
	hdr              nmHdr
	action           uint32
	itemOld, itemNew tvItem
	pt               point
}

type thumbImg struct {
	px   []byte
	w, h int
}

var panel struct {
	toggle, pageEdit, print, share             windows.HWND
	tabs                                       [4]windows.HWND
	markAdd, markList, markHint, markRemove    windows.HWND
	search                                     windows.HWND // søk i bokmerker og bibliotek
	filter                                     string
	marks                                      BookmarkStore
	marksLoaded, marksDirty                    bool
	markEntries                                []MarkEntry
	tree, thumbs, noDoc                        windows.HWND
	libPick, libList, libHint                  windows.HWND
	libOpen, libRemove, libAddCur, libAddFiles windows.HWND
	tab                                        int
	outline                                    []OutlineItem
	treeItems                                  []uintptr
	docGen                                     int
	thumbCache                                 map[int]thumbImg
	thumbQueue                                 []int
	thumbWanted                                map[int]bool
	thumbBusy                                  bool
	store                                      LibraryStore
	storeLoaded                                bool
	entries                                    []LibraryEntry
	syncing                                    bool
}

var (
	panelHidden bool
	panelTab    string // det brukeren sist valgte («outline», «pages», «library»)

	editProcOnce sync.Once
	editProcCB   uintptr
	editOldProc  uintptr
)

func thumbBox() (int32, int32) { return s(132), s(186) }

// createPanel lager sidepanelet og sidefeltet. Kalles fra createViewer.
func createPanel(h windows.HWND, inst uintptr) {
	mk := func(class string, ex, style uintptr, id int, font uintptr) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
			wsChild|style, 0, 0, 10, 10, uintptr(h), uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	btn := uintptr(wsVisible | wsTabStop | bsOwnerDrawBtn)
	panel.toggle = mk("BUTTON", 0, btn, idPanToggle, fontNormal)
	// Sidefeltet: bare tall, midtstilt.
	panel.pageEdit = mk("EDIT", 0, wsVisible|wsTabStop|wsBorder|0x1|0x2000|esAutoHScr, idPanPageEdit, fontBig)
	editProcOnce.Do(func() { editProcCB = syscall.NewCallback(pageEditProc) })
	editOldProc, _, _ = pSetWindowLongPtr.Call(uintptr(panel.pageEdit), ^uintptr(3) /* GWLP_WNDPROC */, editProcCB)

	for i, id := range []int{idPanTabOutline, idPanTabPages, idPanTabMarks, idPanTabLibrary} {
		panel.tabs[i] = mk("BUTTON", 0, btn, id, fontNormal)
	}
	// TVS_HASBUTTONS|TVS_LINESATROOT|TVS_SHOWSELALWAYS|TVS_TRACKSELECT|TVS_FULLROWSELECT
	panel.tree = mk("SysTreeView32", 0, wsTabStop|wsVScroll|0x1|0x4|0x20|0x200|0x1000, idPanTree, fontNormal)
	send(panel.tree, tvmSetExStyle, 0x4, 0x4) // TVS_EX_DOUBLEBUFFER
	send(panel.tree, tvmSetItemH, uintptr(s(30)), 0)
	panel.thumbs = mk("LISTBOX", 0, wsTabStop|wsVScroll|lbsNotify|lbsNoIntH|lbsODFix|lbsNoData, idPanThumbs, fontNormal)
	panel.noDoc = mk("STATIC", 0, ssLeft, 0, fontNormal)

	panel.markAdd = mk("BUTTON", 0, wsTabStop|bsOwnerDrawBtn, idMarkAdd, fontBig)
	panel.markList = mk("LISTBOX", 0, wsTabStop|wsVScroll|lbsNotify|lbsNoIntH|lbsODFix|lbsNoData, idMarkList, fontNormal)
	panel.markHint = mk("STATIC", 0, ssLeft, 0, fontNormal)
	panel.search = mk("EDIT", wsExClientEdge, wsTabStop|esAutoHScr, idPanSearch, fontNormal)
	panel.markRemove = mk("BUTTON", 0, wsTabStop|bsOwnerDrawBtn, idMarkRemove, fontNormal)
	panel.libPick = mk("BUTTON", 0, wsTabStop|bsOwnerDrawBtn, idLibPick, fontBig)
	panel.libList = mk("LISTBOX", 0, wsTabStop|wsVScroll|lbsNotify|lbsNoIntH|lbsODFix|lbsNoData, idLibList, fontNormal)
	panel.libHint = mk("STATIC", 0, ssLeft, 0, fontNormal)
	panel.libOpen = mk("BUTTON", 0, wsTabStop|bsOwnerDrawBtn, idLibOpen, fontNormal)
	panel.libRemove = mk("BUTTON", 0, wsTabStop|bsOwnerDrawBtn, idLibRemove, fontNormal)
	panel.libAddCur = mk("BUTTON", 0, wsTabStop|bsOwnerDrawBtn, idLibAddCur, fontNormal)
	panel.libAddFiles = mk("BUTTON", 0, wsTabStop|bsOwnerDrawBtn, idLibAddFiles, fontNormal)

	// Med i viewer.btns, så de får musepeker-markering som de andre knappene.
	viewer.btns = append(viewer.btns, panel.toggle, panel.tabs[0], panel.tabs[1], panel.tabs[2], panel.tabs[3],
		panel.markAdd, panel.markRemove, panel.libPick, panel.libOpen, panel.libRemove, panel.libAddCur, panel.libAddFiles)

	createPrintShare(mk)
	panel.thumbCache = map[int]thumbImg{}
	panel.thumbWanted = map[int]bool{}
	panel.tab = tabFromName(panelTab)
	libLoad()
	marksLoad()
}

func tabFromName(n string) int {
	for i, t := range tabNames {
		if t == n {
			return i
		}
	}
	return tabOutline
}

// panelTabActive brukes av drawButton: den valgte fanen tegnes som trykket inn.
func panelTabActive(h windows.HWND) bool {
	return h != 0 && !panelHidden && viewer.hwnd != 0 && h == panel.tabs[panel.tab]
}

func panelApplyLanguage() {
	if panel.toggle == 0 {
		return
	}
	setText(panel.toggle, T("pan.toggle"))
	for i, k := range []string{"pan.outline", "pan.pages", "pan.marks", "pan.library"} {
		setText(panel.tabs[i], T(k))
	}
	setText(panel.noDoc, T("pan.noDoc"))
	setText(panel.libOpen, T("lib.open"))
	setText(panel.libRemove, T("lib.remove"))
	setText(panel.libAddCur, T("lib.addCurrent"))
	setText(panel.libAddFiles, T("lib.addFiles"))
	setText(panel.markRemove, T("mark.remove"))
	setText(panel.markHint, T("mark.hint"))
	send(panel.search, 0x1501 /* EM_SETCUEBANNER */, 1, uintptr(unsafe.Pointer(u16(T("search.cue")))))
	printShareApplyLanguage()
	libRefresh()
	marksRefresh()
	pInvalidateRect.Call(uintptr(panel.thumbs), 0, 0)
}

func panelApplyTheme() {
	if panel.tree == 0 {
		return
	}
	name := "Explorer"
	if darkMode {
		name = "DarkMode_Explorer"
	}
	for _, h := range []windows.HWND{panel.tree, panel.thumbs, panel.libList, panel.markList} {
		pSetWindowTheme.Call(uintptr(h), uintptr(unsafe.Pointer(u16(name))), 0)
	}
	if darkMode {
		pSetWindowTheme.Call(uintptr(panel.pageEdit), uintptr(unsafe.Pointer(u16("DarkMode_CFD"))), 0)
	} else {
		pSetWindowTheme.Call(uintptr(panel.pageEdit), 0, 0)
	}
	send(panel.tree, tvmSetBk, 0, uintptr(pal.bg))
	send(panel.tree, tvmSetText, 0, uintptr(pal.text))
}

func showCtl(h windows.HWND, on bool) {
	v := uintptr(0)
	if on {
		v = 5
	}
	pShowWindowP.Call(uintptr(h), v)
}

// panelLayout plasserer panelet til venstre under verktøylinjen og gir bredden det tar.
func panelLayout(top, bottom int32) int32 {
	all := []windows.HWND{panel.tabs[0], panel.tabs[1], panel.tabs[2], panel.tabs[3], panel.tree, panel.thumbs, panel.noDoc,
		panel.libPick, panel.libList, panel.libHint, panel.libOpen, panel.libRemove, panel.libAddCur, panel.libAddFiles,
		panel.markAdd, panel.markList, panel.markHint, panel.markRemove, panel.search}
	if panelHidden {
		for _, h := range all {
			showCtl(h, false)
		}
		return 0
	}
	W, m, g := s(296), s(10), s(6)
	x, y := m, top
	cw := W - 2*m
	// Fire faner i to rader, så tekstene får plass på alle språk.
	tw := (cw - g) / 2
	for i, t := range panel.tabs {
		move(t, x+int32(i%2)*(tw+g), y+int32(i/2)*(s(34)+g), tw, s(34))
		showCtl(t, true)
	}
	y += 2*s(34) + g + s(10)
	h := bottom - y - m
	vis := map[windows.HWND]bool{}
	switch panel.tab {
	case tabOutline:
		move(panel.tree, x, y, cw, h)
		vis[panel.tree] = true
	case tabPages:
		if viewer.pages > 0 {
			move(panel.thumbs, x, y, cw, h)
			vis[panel.thumbs] = true
		} else {
			move(panel.noDoc, x+s(4), y+s(4), cw-s(8), s(120))
			vis[panel.noDoc] = true
		}
	case tabMarks:
		move(panel.markAdd, x, y, cw, s(46))
		y += s(46) + s(8)
		move(panel.search, x, y, cw, s(34)) // søk
		vis[panel.search] = true
		y += s(34) + s(8)
		listH := bottom - m - s(42) - s(8) - y
		move(panel.markList, x, y, cw, listH)
		move(panel.markHint, x+s(4), y+s(4), cw-s(8), listH-s(8))
		empty := len(panel.markEntries) == 0
		vis[panel.markList], vis[panel.markHint] = !empty, empty
		move(panel.markRemove, x, y+listH+s(8), cw, s(42))
		vis[panel.markAdd], vis[panel.markRemove] = true, true
	case tabLibrary:
		move(panel.libPick, x, y, cw, s(42))
		y += s(42) + s(8)
		move(panel.search, x, y, cw, s(34)) // søk
		vis[panel.search] = true
		y += s(34) + s(8)
		bh, half := s(46), (cw-g)/2
		listH := bottom - m - 2*bh - g - s(8) - y
		move(panel.libList, x, y, cw, listH)
		move(panel.libHint, x+s(4), y+s(4), cw-s(8), listH-s(8))
		empty := len(panel.entries) == 0
		vis[panel.libList], vis[panel.libHint] = !empty, empty
		by := y + listH + s(8)
		move(panel.libOpen, x, by, half, bh)
		move(panel.libRemove, x+half+g, by, half, bh)
		move(panel.libAddCur, x, by+bh+g, half, bh)
		move(panel.libAddFiles, x+half+g, by+bh+g, half, bh)
		for _, b := range []windows.HWND{panel.libPick, panel.libOpen, panel.libRemove, panel.libAddCur, panel.libAddFiles} {
			vis[b] = true
		}
	}
	for _, c := range all[4:] {
		showCtl(c, vis[c])
	}
	return W
}

// panelShowTab bytter fane (og viser panelet hvis det var skjult).
func panelShowTab(t int) {
	if panel.toggle == 0 {
		return
	}
	panel.tab = t
	panelTab = tabNames[t]
	panelHidden = false
	saveSettings()
	viewerLayout()
	for _, b := range panel.tabs {
		pInvalidateRect.Call(uintptr(b), 0, 0)
	}
	panelSyncPage()
}

func panelToggle() {
	panelHidden = !panelHidden
	saveSettings()
	viewerLayout()
	pRedrawWindow.Call(uintptr(viewer.hwnd), 0, 0, 0x0001|0x0004|0x0080)
	if viewer.mode != Custom {
		viewerRender() // siden får ny bredde
	}
}

// ---------- Når en PDF lastes og sider byttes ----------

// panelDocLoaded kalles når leseren har åpnet en ny PDF (pages = 0 hvis det feilet).
func panelDocLoaded(path string, pages int) {
	if panel.toggle == 0 {
		return
	}
	panel.docGen++
	gen := panel.docGen
	panel.thumbCache = map[int]thumbImg{}
	panel.thumbWanted = map[int]bool{}
	panel.thumbQueue = nil
	send(panel.thumbs, lbSetCount, uintptr(pages), 0)
	panelSetOutline(nil)
	marksRefresh()
	if pages > 0 {
		// Innholdslisten leses i bakgrunnen (store PDF-er kan ta litt tid).
		go func() {
			items, _ := ReadOutline(path)
			if len(items) == 0 {
				// Ingen innebygd innholdsliste: finn kapitlene i teksten i stedet.
				items, _ = FindTextChapters(path)
			}
			debug.FreeOSMemory() // gi tilbake minnet lesingen brukte underveis
			viewerPost(func() {
				if gen != panel.docGen {
					return
				}
				panelSetOutline(items)
				// Ingen kapitler: vis sidene i stedet (uten å glemme hva brukeren valgte).
				if len(items) == 0 && panel.tab == tabOutline {
					panel.tab = tabPages
				} else if len(items) > 0 && panelTab == "outline" {
					panel.tab = tabOutline
				}
				viewerLayout()
				for _, b := range panel.tabs {
					pInvalidateRect.Call(uintptr(b), 0, 0)
				}
				panelSyncPage()
			})
		}()
	}
	if panel.tab == tabOutline && panelTab != "outline" {
		panel.tab = tabFromName(panelTab)
	}
	viewerLayout()
	panelSyncPage()
}

func panelSetOutline(items []OutlineItem) {
	panel.outline = items
	panel.treeItems = nil
	panel.syncing = true
	send(panel.tree, tvmDeleteItem, 0, 0) // 0 = alt
	var stack []uintptr
	for i, it := range items {
		lvl := min(it.Level, len(stack))
		parent := uintptr(0)
		if lvl > 0 {
			parent = stack[lvl-1]
		}
		txt := u16(it.Title)
		ins := tvInsert{parent: parent, after: ^uintptr(0xFFFD) /* TVI_LAST */}
		ins.item = tvItem{mask: 0x1 | 0x4 | 0x8 /* TEXT|PARAM|STATE */, text: txt, lParam: uintptr(i)}
		if it.Level == 0 && it.HasKids {
			ins.item.state, ins.item.stateMask = 0x20, 0x20 // TVIS_EXPANDED
		}
		h := send(panel.tree, tvmInsertItem, 0, uintptr(unsafe.Pointer(&ins)))
		panel.treeItems = append(panel.treeItems, h)
		stack = append(stack[:lvl], h)
	}
	panel.syncing = false
	en := uintptr(0)
	if len(items) > 0 {
		en = 1
	}
	pEnableWindow.Call(uintptr(panel.tabs[tabOutline]), en)
	viewerUpdateLabels() // kapitlet i tittelen
}

// currentChapter er kapitlet siden som vises, hører til (tom hvis ingen kapitler).
func currentChapter() string {
	if viewer.pages == 0 {
		return ""
	}
	if i := OutlineIndexForPage(panel.outline, viewer.cur); i >= 0 {
		return panel.outline[i].Title
	}
	return ""
}

// panelSyncPage markerer siden (og kapitlet) som vises.
func panelSyncPage() {
	if panel.toggle == 0 || viewer.pages == 0 {
		return
	}
	panel.syncing = true
	defer func() { panel.syncing = false }()
	if panel.tab == tabPages {
		send(panel.thumbs, lbSetCurSel, uintptr(viewer.cur), 0)
	}
	marksUpdateButton()
	if panel.tab == tabOutline {
		if i := OutlineIndexForPage(panel.outline, viewer.cur); i >= 0 && i < len(panel.treeItems) {
			send(panel.tree, tvmSelectItem, 9 /* TVGN_CARET */, panel.treeItems[i])
			send(panel.tree, tvmEnsureVis, 0, panel.treeItems[i])
		}
	}
}

func panelGoTo(p int) {
	if p >= 0 && p < viewer.pages && p != viewer.cur {
		viewerShowPage(p)
	}
}

// ---------- Sidefeltet («gå til side») ----------

func pageEditProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmKeyDown:
		switch wp {
		case 0x0D: // Enter: gå til siden
			if p, ok := ParsePageInput(windowText(panel.pageEdit), viewer.pages); ok {
				viewerShowPage(p)
			}
			viewerUpdateLabels()
			pSetFocus.Call(uintptr(viewer.page))
			return 0
		case 0x1B: // Esc: avbryt
			pSetFocus.Call(uintptr(viewer.page))
			viewerUpdateLabels()
			return 0
		}
	case wmChar:
		if wp == 0x0D || wp == 0x1B {
			return 0 // ingen pipelyd
		}
	}
	r, _, _ := pCallWindowProcW.Call(editOldProc, uintptr(h), uintptr(msg), wp, lp)
	return r
}

func focusPageEdit() {
	if panel.pageEdit != 0 && viewer.pages > 0 {
		pSetFocus.Call(uintptr(panel.pageEdit))
		send(panel.pageEdit, 0x00B1, 0, ^uintptr(0)) // EM_SETSEL: alt
	}
}

func windowText(h windows.HWND) string {
	n, _, _ := pGetWindowTextLen.Call(uintptr(h))
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), n+1)
	return windows.UTF16ToString(buf)
}

// updatePageEdit viser sidenummeret, men ikke mens brukeren skriver i feltet.
func updatePageEdit() {
	if panel.pageEdit == 0 {
		return
	}
	if f, _, _ := pGetFocus.Call(); windows.HWND(f) == panel.pageEdit {
		return
	}
	txt := ""
	if viewer.pages > 0 {
		txt = itoa(viewer.cur + 1)
	}
	setText(panel.pageEdit, txt)
	en := uintptr(0)
	if viewer.pages > 0 {
		en = 1
	}
	pEnableWindow.Call(uintptr(panel.pageEdit), en)
	printShareEnable()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// ---------- Små bilder av sidene ----------

func drawThumb(di *drawItem) {
	r := di.RcItem
	i := int(int32(di.ItemID))
	fill(di.HDC, r, pal.field)
	if i < 0 || i >= viewer.pages {
		return
	}
	sel := di.ItemState&odsSelected != 0
	if sel {
		roundBox(di.HDC, rect{r.Left + s(4), r.Top + s(2), r.Right - s(4), r.Bottom - s(2)}, pal.buttonDown, pal.accent)
	}
	bw, bh := thumbBox()
	bx := r.Left + (r.Right-r.Left-bw)/2
	by := r.Top + s(8)
	if t, ok := panel.thumbCache[i]; ok && len(t.px) > 0 {
		x := bx + (bw-int32(t.w))/2
		y := by + (bh-int32(t.h))/2
		fill(di.HDC, rect{x - 1, y - 1, x + int32(t.w) + 1, y + int32(t.h) + 1}, pal.border)
		bih := bitmapInfoHeader{Width: int32(t.w), Height: -int32(t.h), Planes: 1, BitCount: 32}
		bih.Size = 40
		pSetDIBitsToDevice.Call(di.HDC, uintptr(x), uintptr(y), uintptr(t.w), uintptr(t.h), 0, 0, 0, uintptr(t.h),
			uintptr(unsafe.Pointer(&t.px[0])), uintptr(unsafe.Pointer(&bih)), 0)
	} else {
		fill(di.HDC, rect{bx + s(14), by, bx + bw - s(14), by + bh}, pal.border)
		fill(di.HDC, rect{bx + s(14) + 1, by + 1, bx + bw - s(14) - 1, by + bh - 1}, pal.field)
		requestThumb(i)
	}
	drawTextIn(di.HDC, T("pan.pageN", i+1), rect{r.Left, by + bh + s(4), r.Right, r.Bottom - s(4)}, pal.text, fontNormal, dtCenter|dtSingleLine|dtVCenter)
}

func requestThumb(i int) {
	if panel.thumbWanted[i] {
		return
	}
	panel.thumbWanted[i] = true
	panel.thumbQueue = append(panel.thumbQueue, i)
	if len(panel.thumbQueue) > 40 { // de eldste ønskene er rullet forbi
		for _, old := range panel.thumbQueue[:len(panel.thumbQueue)-40] {
			delete(panel.thumbWanted, old)
		}
		panel.thumbQueue = panel.thumbQueue[len(panel.thumbQueue)-40:]
	}
	pumpThumbs()
}

// pumpThumbs tegner ett lite bilde om gangen på motortråden, de sist ønskede
// (= de som er synlige nå) først, så sidevisningen aldri må vente lenge.
func pumpThumbs() {
	if panel.thumbBusy || len(panel.thumbQueue) == 0 || viewer.pages == 0 {
		return
	}
	n := len(panel.thumbQueue)
	i := panel.thumbQueue[n-1]
	panel.thumbQueue = panel.thumbQueue[:n-1]
	panel.thumbBusy = true
	gen := panel.docGen
	bw, bh := thumbBox()
	onEngine(func() {
		var t thumbImg
		if viewer.doc != nil && i < viewer.doc.Pages {
			if pw, ph, err := viewer.doc.PageSize(i); err == nil && pw > 0 && ph > 0 {
				w := float64(bw)
				if pw/ph < float64(bw)/float64(bh) {
					w = float64(bh) * pw / ph
				}
				if img, err := viewer.doc.Render(i, max(8, int(w))); err == nil {
					t.w, t.h = img.Bounds().Dx(), img.Bounds().Dy()
					if t.w > int(bw)+4 || t.h > int(bh)+4 { // motoren ga noe annet enn vi ba om
						t.w, t.h = min(t.w, int(bw)), min(t.h, int(bh))
					}
					t.px = make([]byte, t.w*t.h*4)
					stride := img.Stride
					for y := 0; y < t.h; y++ {
						for x := 0; x < t.w; x++ {
							o, q := y*stride+x*4, (y*t.w+x)*4
							t.px[q], t.px[q+1], t.px[q+2], t.px[q+3] = img.Pix[o+2], img.Pix[o+1], img.Pix[o], 0xFF
						}
					}
				}
			}
		}
		viewerPost(func() {
			panel.thumbBusy = false
			if gen != panel.docGen || panel.thumbs == 0 {
				return
			}
			if len(panel.thumbCache) > 300 {
				panel.thumbCache = map[int]thumbImg{}
				panel.thumbWanted = map[int]bool{}
			}
			panel.thumbCache[i] = t
			var ir rect
			if send(panel.thumbs, lbGetItemRect, uintptr(i), uintptr(unsafe.Pointer(&ir))) != ^uintptr(0) {
				pInvalidateRect.Call(uintptr(panel.thumbs), uintptr(unsafe.Pointer(&ir)), 0)
			}
			pumpThumbs()
		})
	})
}

// ---------- Tegnehjelpere ----------

func fill(hdc uintptr, r rect, color uint32) {
	b, _, _ := pCreateSolidBrush.Call(uintptr(color))
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), b)
	pDeleteObject.Call(b)
}

func roundBox(hdc uintptr, r rect, face, border uint32) {
	brush, _, _ := pCreateSolidBrush.Call(uintptr(face))
	pen, _, _ := pCreatePen.Call(0, 1, uintptr(border))
	ob, _, _ := pSelectObject.Call(hdc, brush)
	op, _, _ := pSelectObject.Call(hdc, pen)
	pRoundRect.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(s(8)), uintptr(s(8)))
	pSelectObject.Call(hdc, ob)
	pSelectObject.Call(hdc, op)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)
}

func drawTextIn(hdc uintptr, txt string, r rect, color uint32, font uintptr, flags uintptr) {
	if txt == "" {
		return
	}
	pSetBkMode.Call(hdc, 1)
	pSetTextColor.Call(hdc, uintptr(color))
	of, _, _ := pSelectObject.Call(hdc, font)
	t := utf16From(txt)
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)), uintptr(unsafe.Pointer(&r)), flags|dtNoPrefix)
	pSelectObject.Call(hdc, of)
}

// panelDrawItem tegner linjene i listene i panelet. true = håndtert.
func panelDrawItem(di *drawItem) bool {
	switch di.HwndItem {
	case panel.thumbs:
		if panel.thumbs != 0 {
			drawThumb(di)
			return true
		}
	case panel.libList:
		if panel.libList != 0 {
			drawLibItem(di)
			return true
		}
	case panel.markList:
		if panel.markList != 0 {
			drawMarkItem(di)
			return true
		}
	}
	return false
}

func panelMeasureItem(mi *measureItem) bool {
	switch mi.CtlID {
	case idPanThumbs:
		_, bh := thumbBox()
		mi.ItemHeight = uint32(bh + s(8) + s(30))
		return true
	case idLibList, idMarkList:
		mi.ItemHeight = uint32(s(60))
		return true
	}
	return false
}

// ---------- Meldinger fra panelet ----------

// panelCommand tar seg av knapper og lister i panelet. true = håndtert.
func panelCommand(id, code int) bool {
	if id == idPanSearch {
		if code == 0x0300 { // EN_CHANGE: filtrer listene mens du skriver
			panel.filter = windowText(panel.search)
			libRefresh()
			marksRefresh()
		}
		return true
	}
	switch id {
	case idPanToggle:
		panelToggle()
	case idPanTabOutline:
		panelShowTab(tabOutline)
	case idPanTabPages:
		panelShowTab(tabPages)
	case idPanTabLibrary:
		panelShowTab(tabLibrary)
	case idVPrint:
		printDoc()
	case idVShare:
		shareMenu()
	case idPanTabMarks:
		panelShowTab(tabMarks)
	case idMarkAdd:
		markToggle()
	case idMarkRemove:
		markRemoveSelected()
	case idMarkList:
		if code == lbnDblClk || (code == lbnSelChange && !panel.syncing) {
			markOpenSelected()
		}
	case idPanPageEdit:
		// varsler fra sidefeltet (fokus o.l.): ingenting å gjøre
	case idPanThumbs:
		if code == lbnSelChange && !panel.syncing {
			panelGoTo(int(int32(send(panel.thumbs, lbGetCurSel, 0, 0))))
		}
	case idLibList:
		if code == lbnDblClk {
			libOpenSelected()
		}
	case idLibPick:
		libMenu()
	case idLibOpen:
		libOpenSelected()
	case idLibRemove:
		libRemoveSelected()
	case idLibAddCur:
		libAddCurrent()
	case idLibAddFiles:
		libAddFiles()
	default:
		return false
	}
	return true
}

// panelNotify tar seg av innholdslisten (trevisningen).
func panelNotify(lp uintptr) {
	hdr := (*nmHdr)(unsafe.Pointer(lp))
	if panel.tree == 0 || hdr.hwndFrom != uintptr(panel.tree) {
		return
	}
	switch hdr.code {
	case tvnSelChanged:
		nm := (*nmTreeView)(unsafe.Pointer(lp))
		if !panel.syncing && (nm.action == 1 || nm.action == 2) { // med mus eller tastatur
			outlineGo(int(nm.itemNew.lParam))
		}
	case nmClick:
		// Klikk på kapitlet som allerede er valgt: gå dit likevel (men ikke på +/-).
		var pt point
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		pScreenToClient.Call(uintptr(panel.tree), uintptr(unsafe.Pointer(&pt)))
		ht := struct {
			pt    point
			flags uint32
			item  uintptr
		}{pt: pt}
		send(panel.tree, tvmHitTest, 0, uintptr(unsafe.Pointer(&ht)))
		if ht.item != 0 && ht.flags&0x10 == 0 /* ikke på knappen */ {
			it := tvItem{mask: 0x4, hItem: ht.item}
			send(panel.tree, tvmGetItem, 0, uintptr(unsafe.Pointer(&it)))
			outlineGo(int(it.lParam))
		}
	case nmReturn:
		if h := send(panel.tree, tvmGetNext, 9, 0); h != 0 {
			it := tvItem{mask: 0x4, hItem: h}
			send(panel.tree, tvmGetItem, 0, uintptr(unsafe.Pointer(&it)))
			outlineGo(int(it.lParam))
		}
	}
}

func outlineGo(i int) {
	if i >= 0 && i < len(panel.outline) {
		panelGoTo(panel.outline[i].Page)
	}
}

func panelDestroyed() {
	panel.toggle, panel.pageEdit, panel.tree, panel.thumbs, panel.noDoc = 0, 0, 0, 0, 0
	panel.print, panel.share = 0, 0
	panel.tabs = [4]windows.HWND{}
	panel.markAdd, panel.markList, panel.markHint, panel.markRemove = 0, 0, 0, 0
	panel.libPick, panel.libList, panel.libHint = 0, 0, 0
	panel.libOpen, panel.libRemove, panel.libAddCur, panel.libAddFiles = 0, 0, 0, 0
	panel.docGen++
	panel.thumbBusy = false
}

// ---------- Hurtigmenyer ----------

type menuEntry struct {
	id      int
	text    string
	checked bool
	sep     bool
	bitmap  uintptr // bilde foran teksten (valgfritt)
}

func popupMenu(anchor windows.HWND, items []menuEntry) int {
	setDarkMenus(darkMode)
	m, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(m)
	for _, it := range items {
		if it.sep {
			pAppendMenuW.Call(m, 0x800, 0, 0) // MF_SEPARATOR
			continue
		}
		flags := uintptr(0)
		if it.checked {
			flags |= 0x8 // MF_CHECKED
		}
		pAppendMenuW.Call(m, flags, uintptr(it.id), uintptr(unsafe.Pointer(u16(it.text))))
		if it.bitmap != 0 { // f.eks. flagget i språkvalget
			setMenuBitmap(m, it.id, it.bitmap)
		}
	}
	var r rect
	pGetWindowRect.Call(uintptr(anchor), uintptr(unsafe.Pointer(&r)))
	// Menyen eies av vinduet knappen sitter i (leseren eller hovedvinduet).
	owner, _, _ := pGetAncestor.Call(uintptr(anchor), 2) // GA_ROOT
	cmd, _, _ := pTrackPopupMenu.Call(m, 0x100|0x2 /* RETURNCMD|RIGHTBUTTON */, uintptr(r.Left), uintptr(r.Bottom+2), 0, owner, 0)
	return int(cmd)
}

// setDarkMenus gjør hurtigmenyene mørke/lyse (samme udokumenterte funksjon som
// Utforsker bruker; bare på Windows 10 1903 og nyere, ellers skjer ingenting).
func setDarkMenus(dark bool) {
	if uxtheme.Load() != nil {
		return
	}
	setMode, _, _ := pGetProcAddressK.Call(uxtheme.Handle(), 135)
	flush, _, _ := pGetProcAddressK.Call(uxtheme.Handle(), 136)
	if setMode == 0 || flush == 0 {
		return
	}
	mode := uintptr(3) // ForceLight
	if dark {
		mode = 2 // ForceDark
	}
	syscall.SyscallN(setMode, mode)
	syscall.SyscallN(flush)
}

var pGetProcAddressK = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcAddress")

// ---------- Bibliotekene ----------

func libPath() string {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	return LibraryFilePath(os.Getenv("APPDATA"), exeDir)
}

func libLoad() {
	if panel.storeLoaded {
		return
	}
	st, err := LoadLibraries(libPath())
	panel.store, panel.storeLoaded = st, true
	if err != nil && !os.IsNotExist(err) {
		themedBox(viewer.hwnd, T("lib.loadError"), mbOK|mbIconWarning)
	}
}

func libSave() {
	if err := panel.store.Save(libPath()); err != nil {
		themedBox(viewer.hwnd, T("lib.saveError", err.Error()), mbOK|mbIconWarning)
	}
}

func libCurrent() *Library {
	if l := panel.store.Find(panel.store.Current); l != nil {
		return l
	}
	if names := panel.store.Names(); len(names) > 0 {
		panel.store.Current = names[0]
		return panel.store.Find(names[0])
	}
	return nil
}

// libRefresh fyller listen med filene i valgt bibliotek.
func libRefresh() {
	if panel.libList == 0 {
		return
	}
	prev := libSelected()
	lib := libCurrent()
	panel.entries = nil
	if lib != nil {
		var changed bool
		panel.entries, changed = lib.Entries()
		if changed {
			libSave() // filer som var flyttet, er funnet igjen
		}
		if panel.filter != "" { // søkefeltet: filnavn eller mappe
			var f []LibraryEntry
			for _, e := range panel.entries {
				if MatchFilter(panel.filter, filepath.Base(e.Path), filepath.Dir(e.Path)) {
					f = append(f, e)
				}
			}
			panel.entries = f
		}
		setText(panel.libPick, "📚  "+lib.Name+"   ▾")
		setText(panel.libHint, T("lib.hintEmpty"))
	} else {
		setText(panel.libPick, "＋  "+T("lib.menuNew"))
		setText(panel.libHint, T("lib.hintNone"))
	}
	send(panel.libList, lbSetCount, uintptr(len(panel.entries)), 0)
	sel := 0
	for i, e := range panel.entries {
		if prev != "" && samePathFold(e.Path, prev) {
			sel = i
		}
	}
	if len(panel.entries) > 0 {
		send(panel.libList, lbSetCurSel, uintptr(sel), 0)
	}
	has := lib != nil
	for _, b := range []windows.HWND{panel.libOpen, panel.libRemove} {
		en := uintptr(0)
		if len(panel.entries) > 0 {
			en = 1
		}
		pEnableWindow.Call(uintptr(b), en)
	}
	_ = has
	if panel.tab == tabLibrary && viewer.hwnd != 0 {
		viewerLayout()
	}
	pInvalidateRect.Call(uintptr(panel.libList), 0, 1)
	pInvalidateRect.Call(uintptr(panel.libPick), 0, 0)
}

func libSelected() string {
	if panel.libList == 0 || len(panel.entries) == 0 {
		return ""
	}
	i := int(int32(send(panel.libList, lbGetCurSel, 0, 0)))
	if i < 0 || i >= len(panel.entries) {
		return ""
	}
	return panel.entries[i].Path
}

func drawLibItem(di *drawItem) {
	r := di.RcItem
	fill(di.HDC, r, pal.field)
	i := int(int32(di.ItemID))
	if i < 0 || i >= len(panel.entries) {
		return
	}
	e := panel.entries[i]
	if di.ItemState&odsSelected != 0 {
		roundBox(di.HDC, rect{r.Left + s(2), r.Top + s(2), r.Right - s(2), r.Bottom - s(2)}, pal.buttonDown, pal.accent)
	}
	name, sub := filepath.Base(e.Path), filepath.Dir(e.Path)
	col := pal.text
	if e.Missing {
		col, sub = pal.textDim, T("lib.missing")
	}
	l, rr := r.Left+s(12), r.Right-s(8)
	drawTextIn(di.HDC, name, rect{l, r.Top + s(7), rr, r.Top + s(31)}, col, fontNormal, dtLeft|dtSingleLine|0x8000 /* END_ELLIPSIS */)
	drawTextIn(di.HDC, sub, rect{l, r.Top + s(31), rr, r.Bottom - s(5)}, pal.textDim, fontNormal, dtLeft|dtSingleLine|0x4000 /* PATH_ELLIPSIS */)
}

const (
	menuLibBase   = 7000
	menuLibNew    = 7900
	menuLibRename = 7901
	menuLibDelete = 7902
)

func libMenu() {
	names := panel.store.Names()
	if len(names) == 0 {
		libCreate()
		return
	}
	cur := libCurrent()
	var items []menuEntry
	for i, n := range names {
		items = append(items, menuEntry{id: menuLibBase + i, text: n, checked: cur != nil && n == cur.Name})
	}
	items = append(items, menuEntry{sep: true}, menuEntry{id: menuLibNew, text: T("lib.menuNew")})
	if cur != nil {
		items = append(items, menuEntry{id: menuLibRename, text: T("lib.menuRename")}, menuEntry{id: menuLibDelete, text: T("lib.menuDelete")})
	}
	switch cmd := popupMenu(panel.libPick, items); {
	case cmd >= menuLibBase && cmd < menuLibBase+len(names):
		panel.store.Current = names[cmd-menuLibBase]
		libSave()
		libRefresh()
	case cmd == menuLibNew:
		libCreate()
	case cmd == menuLibRename && cur != nil:
		old := cur.Name
		for {
			name, ok := askText(viewer.hwnd, T("lib.menuRename"), T("lib.renamePrompt", old), old)
			if !ok {
				return
			}
			if _, err := panel.store.Rename(old, name); err != nil {
				themedBox(viewer.hwnd, err.Error(), mbOK|mbIconWarning)
				continue
			}
			break
		}
		libSave()
		libRefresh()
	case cmd == menuLibDelete && cur != nil:
		if themedBox(viewer.hwnd, T("lib.confirmDelete", cur.Name), mbYesNo|mbIconWarning) == idYes {
			panel.store.Delete(cur.Name)
			libSave()
			libRefresh()
		}
	}
}

// libCreate spør om navn og lager et nytt bibliotek. false = avbrutt.
func libCreate() bool {
	name := ""
	for {
		var ok bool
		name, ok = askText(viewer.hwnd, T("lib.newTitle"), T("lib.newPrompt"), name)
		if !ok {
			return false
		}
		if _, err := panel.store.Create(name); err != nil {
			themedBox(viewer.hwnd, err.Error(), mbOK|mbIconWarning)
			continue
		}
		libSave()
		libRefresh()
		return true
	}
}

func libEnsure() *Library {
	if l := libCurrent(); l != nil {
		return l
	}
	if !libCreate() {
		return nil
	}
	return libCurrent()
}

func libAddPaths(paths []string) {
	lib := libEnsure()
	if lib == nil || len(paths) == 0 {
		return
	}
	lib.AddFiles(paths, time.Now())
	libSave()
	libRefresh()
	// Marker den (første) som ble lagt til.
	for i, e := range panel.entries {
		if samePathFold(e.Path, paths[0]) {
			send(panel.libList, lbSetCurSel, uintptr(i), 0)
		}
	}
}

func libAddCurrent() {
	if viewer.path == "" || viewer.pages == 0 {
		themedBox(viewer.hwnd, T("lib.noOpenPdf"), mbOK|mbIconInfo)
		return
	}
	libAddPaths([]string{viewer.path})
}

func libAddFiles() {
	if libEnsure() == nil {
		return
	}
	libAddPaths(openPDFs(viewer.hwnd))
}

func libOpenSelected() {
	p := libSelected()
	if p == "" {
		return
	}
	if !fileExists(p) {
		if themedBox(viewer.hwnd, T("lib.askLocate", filepath.Base(p)), mbYesNo|mbIconQuest) != idYes {
			return
		}
		files := openDialogFor(viewer.hwnd, true)
		if len(files) == 0 {
			return
		}
		if lib := libCurrent(); lib != nil {
			lib.Relocate(p, files[0])
			libSave()
			libRefresh()
		}
		p = files[0]
	}
	viewerLoad(p)
}

func libRemoveSelected() {
	p := libSelected()
	lib := libCurrent()
	if p == "" || lib == nil {
		return
	}
	if themedBox(viewer.hwnd, T("lib.confirmRemove", filepath.Base(p)), mbYesNo|mbIconQuest) == idYes {
		lib.Remove(p)
		libSave()
		libRefresh()
	}
}

// ---------- Lite vindu som spør om en tekst (navn på bibliotek) ----------

var inp struct {
	hwnd, edit windows.HWND
	btns       []windows.HWND
	done, ok   bool
	text       string
	classDone  bool
	password   bool // passordfelt (prikker i stedet for tegn)
	// showRemember: vis «Husk passordet på denne PC-en» (remember = huket av).
	showRemember, remember bool
	chk                    windows.HWND
}

func askText(owner windows.HWND, title, prompt, initial string) (string, bool) {
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !inp.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		wc := wndClassEx{
			WndProc:   syscall.NewCallback(inputProc),
			Instance:  windows.Handle(inst),
			Icon:      windows.Handle(icon),
			IconSm:    windows.Handle(icon),
			Cursor:    windows.Handle(cursor),
			ClassName: u16("YggdrasillInput"),
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		inp.classDone = true
	}
	inp.done, inp.ok, inp.text = false, false, ""
	m := s(20)
	cw, ch := s(460), s(190)
	style := uintptr(wsCaption | wsSysMenu | wsClipChildren)
	wr := rect{0, 0, cw, ch}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), style, 0, wsExDlgFram)
	ww, wh := wr.Right-wr.Left, wr.Bottom-wr.Top
	var or rect
	pGetWindowRect.Call(uintptr(owner), uintptr(unsafe.Pointer(&or)))
	x, y := or.Left+(or.Right-or.Left-ww)/2, max(0, or.Top+(or.Bottom-or.Top-wh)/2)
	h, _, _ := pCreateWindowExW.Call(wsExDlgFram, uintptr(unsafe.Pointer(u16("YggdrasillInput"))),
		uintptr(unsafe.Pointer(u16(title))), style, uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), uintptr(owner), 0, inst, 0)
	inp.hwnd = windows.HWND(h)
	v := int32(0)
	if darkMode {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttr.Call(h, 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttr.Call(h, 19, uintptr(unsafe.Pointer(&v)), 4)
	}
	mk := func(class, txt string, st uintptr, id int, font uintptr, x, y, w, hh int32) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(txt))),
			wsChild|wsVisible|st, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), h, uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	promptH, editStyle := s(48), uintptr(wsTabStop|wsBorder|esAutoHScr)
	if inp.password { // passordfelt: tegnene vises som prikker, og forklaringen er lengre
		promptH = measureText(prompt, fontNormal, cw-2*m) + s(4)
		editStyle |= 0x20 // ES_PASSWORD
		ch = promptH + s(160)
		if inp.showRemember {
			ch += s(48)
		}
		wr = rect{0, 0, cw, ch}
		pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), style, 0, wsExDlgFram)
		pSetWindowPos.Call(h, 0, 0, 0, uintptr(wr.Right-wr.Left), uintptr(wr.Bottom-wr.Top), 0x2|0x4) // NOMOVE|NOZORDER
	}
	mk("STATIC", prompt, ssLeft, 0, fontNormal, m, m, cw-2*m, promptH)
	inp.edit = mk("EDIT", initial, editStyle, idInpEdit, fontBig, m, m+promptH+s(6), cw-2*m, s(36))
	if inp.password && inp.showRemember {
		inp.chk = mk("BUTTON", T("pw.remember"), wsTabStop|bsOwnerDrawBtn, idInpRemember, fontNormal, m-s(10), m+promptH+s(52), cw-2*m+s(10), s(40))
	}
	if darkMode {
		pSetWindowTheme.Call(uintptr(inp.edit), uintptr(unsafe.Pointer(u16("DarkMode_CFD"))), 0)
	}
	limit := uintptr(maxLibraryName)
	if inp.password {
		limit = 256
	}
	send(inp.edit, 0x00C5, limit, 0) // EM_LIMITTEXT
	btnW, btnH := s(120), s(38)
	btn := uintptr(wsTabStop | bsOwnerDrawBtn)
	inp.btns = []windows.HWND{
		mk("BUTTON", "OK", btn, idDlgOK, fontNormal, cw-m-2*btnW-s(10), ch-m-btnH, btnW, btnH),
		mk("BUTTON", T("fb.cancel"), btn, idEscape, fontNormal, cw-m-btnW, ch-m-btnH, btnW, btnH),
	}
	pEnableWindow.Call(uintptr(owner), 0)
	pShowWindow.Call(h, swShow)
	pSetFocus.Call(uintptr(inp.edit))
	send(inp.edit, 0x00B1, 0, ^uintptr(0)) // marker alt

	var msg msgT
	for !inp.done {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			pPostQuitMessage.Call(msg.WParam)
			break
		}
		if d, _, _ := pIsDialogMessageW.Call(h, uintptr(unsafe.Pointer(&msg))); d != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	pEnableWindow.Call(uintptr(owner), 1)
	if inp.hwnd != 0 {
		pDestroyWindow.Call(uintptr(inp.hwnd))
	}
	pSetForegroundWin.Call(uintptr(owner))
	return inp.text, inp.ok
}

func inputProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmDrawItem:
		drawButton((*drawItem)(unsafe.Pointer(lp)))
		return 1
	case wmCtlColorStatic, wmCtlColorEdit:
		return ctlColor(msg, wp)
	case wmEraseBkgnd:
		var r rect
		pGetClientRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
		pFillRect.Call(wp, uintptr(unsafe.Pointer(&r)), brushBg)
		return 1
	case wmCommand:
		switch int(wp & 0xFFFF) {
		case idDlgOK:
			inp.text, inp.ok, inp.done = windowText(inp.edit), true, true
		case idInpRemember:
			onRememberClicked()
			pInvalidateRect.Call(uintptr(inp.chk), 0, 0)
		case idEscape:
			inp.done = true
		}
		return 0
	case wmClose:
		inp.done = true
		return 0
	case wmDestroy:
		inp.hwnd, inp.edit, inp.btns, inp.chk = 0, 0, nil, 0
		inp.done = true
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

// ---------- «📚 Legg i bibliotek ▾» i hovedvinduet ----------

const menuAddLibBase = 7500

// addListToLibrary legger alle PDF-ene i arbeidslisten til et bibliotek brukeren
// velger, eller til et nytt. Filene kopieres ikke; biblioteket husker hvor de ligger.
func addListToLibrary() {
	var pdfs []string
	for _, it := range items {
		if IsPDF(it.path) {
			pdfs = append(pdfs, it.path)
		}
	}
	if len(pdfs) == 0 {
		info(T("lib.noPdfsInList"))
		return
	}
	libLoad()
	names := panel.store.Names()
	var menu []menuEntry
	for i, n := range names {
		menu = append(menu, menuEntry{id: menuAddLibBase + i, text: "📚  " + n})
	}
	if len(menu) > 0 {
		menu = append(menu, menuEntry{sep: true})
	}
	menu = append(menu, menuEntry{id: menuLibNew, text: "＋  " + T("lib.menuNew")})
	var lib *Library
	switch cmd := popupMenu(sideBtns[len(sideBtns)-1], menu); {
	case cmd >= menuAddLibBase && cmd < menuAddLibBase+len(names):
		lib = panel.store.Find(names[cmd-menuAddLibBase])
	case cmd == menuLibNew:
		name := ""
		for lib == nil {
			var ok bool
			if name, ok = askText(hwndMain, T("lib.newTitle"), T("lib.newPrompt"), name); !ok {
				return
			}
			created, err := panel.store.Create(name)
			if err != nil {
				themedBox(hwndMain, err.Error(), mbOK|mbIconWarning)
				continue
			}
			lib = panel.store.Find(created)
		}
	}
	if lib == nil {
		return
	}
	added := lib.AddFiles(pdfs, time.Now())
	panel.store.Current = lib.Name
	if err := panel.store.Save(libPath()); err != nil {
		warn(T("lib.saveError", err.Error()))
		return
	}
	libRefresh()
	if added == 0 {
		status(T("lib.alreadyAll", lib.Name))
		return
	}
	status(T("lib.addedFromList", N("count.files", added), lib.Name))
}
