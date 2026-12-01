//go:build windows

package main

// Søkelinjen i leseren (Ctrl+F eller 🔍): skriv et ord, Enter går til neste treff,
// Shift+Enter til forrige, Esc lukker. Treffene på siden markeres med gult, og
// treffet du står på med oransje. Selve søket er i tekstsok.go.

import (
	"runtime/debug"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idFindBtn = 380 + iota
	idFindEdit
	idFindPrev
	idFindNext
	idFindClose
)

var pPatBlt = gdi32.NewProc("PatBlt")

var find struct {
	btn, edit, prev, next, close, status windows.HWND
	open                                 bool // søkelinjen vises
	ts                                   *TextSearch
	loading                              bool
	loadErr, noText                      bool
	percent                              int
	query                                string
	hits                                 []SearchHit
	cur                                  int          // treffet vi står på (-1 = ingen)
	rects                                [][]NormRect // markeringene på siden rectsPage
	rectsPage                            int
	rectsQuery                           string
	wantScroll                           bool
}

var (
	findGen         atomic.Int64 // byttes når dokumentet byttes, så gammelt arbeid droppes
	findEditOnce    sync.Once
	findEditCB      uintptr
	findEditOldProc uintptr
)

func findCreate(h windows.HWND, inst uintptr) {
	mk := func(class string, ex, style uintptr, id int, font uintptr) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
			wsChild|style, 0, 0, 10, 10, uintptr(h), uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	btn := uintptr(wsTabStop | bsOwnerDrawBtn)
	find.btn = mk("BUTTON", 0, wsVisible|btn, idFindBtn, fontBig)
	find.edit = mk("EDIT", wsExClientEdge, wsTabStop|esAutoHScr, idFindEdit, fontBig)
	find.prev = mk("BUTTON", 0, btn, idFindPrev, fontBig)
	find.next = mk("BUTTON", 0, btn, idFindNext, fontBig)
	find.close = mk("BUTTON", 0, btn, idFindClose, fontNormal)
	find.status = mk("STATIC", 0, ssLeft|0x80 /* SS_NOPREFIX */, 0, fontNormal)
	findEditOnce.Do(func() { findEditCB = syscall.NewCallback(findEditProc) })
	findEditOldProc, _, _ = pSetWindowLongPtr.Call(uintptr(find.edit), ^uintptr(3) /* GWLP_WNDPROC */, findEditCB)
	viewer.btns = append(viewer.btns, find.btn, find.prev, find.next, find.close)
	find.cur, find.rectsPage = -1, -1
}

func findApplyLanguage() {
	if find.btn == 0 {
		return
	}
	setText(find.btn, "🔍")
	setText(find.prev, "▲")
	setText(find.next, "▼")
	setText(find.close, "✕")
	send(find.edit, 0x1501 /* EM_SETCUEBANNER */, 1, uintptr(unsafe.Pointer(u16(T("find.cue")))))
	findUpdateStatus()
}

// findLayout plasserer søkelinjen øverst i området under verktøylinjen og gir
// hvor resten (siden) skal begynne.
func findLayout(top, width int32) int32 {
	for _, h := range []windows.HWND{find.edit, find.prev, find.next, find.close, find.status} {
		showCtl(h, find.open)
	}
	if !find.open {
		return top
	}
	m, g, h := s(12), s(6), s(38)
	x := m
	move(find.edit, x, top, s(320), h)
	x += s(320) + g
	move(find.prev, x, top, s(46), h)
	x += s(46) + g
	move(find.next, x, top, s(46), h)
	x += s(46) + s(12)
	move(find.close, width-m-s(46), top, s(46), h)
	move(find.status, x, top+s(9), max(s(60), width-m-s(46)-g-x), s(26))
	return top + h + s(10)
}

func findEnable() {
	if find.btn == 0 {
		return
	}
	on := uintptr(0)
	if viewer.pages > 0 {
		on = 1
	}
	pEnableWindow.Call(uintptr(find.btn), on)
	has := uintptr(0)
	if len(find.hits) > 0 {
		has = 1
	}
	pEnableWindow.Call(uintptr(find.prev), has)
	pEnableWindow.Call(uintptr(find.next), has)
}

// findShow åpner søkelinjen (Ctrl+F) og begynner å lese teksten hvis det trengs.
func findShow() {
	if find.btn == 0 || viewer.pages == 0 {
		return
	}
	if !find.open {
		find.open = true
		viewerLayout()
	}
	pSetFocus.Call(uintptr(find.edit))
	send(find.edit, 0x00B1, 0, ^uintptr(0)) // EM_SETSEL: alt
	findLoad()
	findUpdateStatus()
}

func findHide() {
	if !find.open {
		return
	}
	find.open = false
	viewerLayout()
	pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
	pSetFocus.Call(uintptr(viewer.page))
}

// findLoad leser teksten i PDF-en i bakgrunnen (én gang per dokument).
func findLoad() {
	if find.ts != nil || find.loading || find.loadErr || viewer.path == "" || viewer.pages == 0 {
		return
	}
	find.loading, find.percent = true, 0
	gen := findGen.Load()
	path := viewer.path
	go func() {
		last := -1
		ts, err := OpenTextSearch(path, func(done, total int) bool {
			if findGen.Load() != gen {
				return false
			}
			if pc := done * 100 / max(1, total); pc != last {
				last = pc
				viewerPost(func() {
					if findGen.Load() == gen {
						find.percent = pc
						findUpdateStatus()
					}
				})
			}
			return true
		})
		debug.FreeOSMemory() // gi tilbake minnet lesingen brukte underveis
		viewerPost(func() {
			if findGen.Load() != gen {
				return
			}
			find.loading = false
			if err != nil || ts == nil {
				find.loadErr = true
			} else {
				find.ts = ts
				find.noText = !ts.HasText()
			}
			findRun(true)
		})
	}()
}

// findDocChanged nullstiller søket når en ny PDF åpnes.
func findDocChanged() {
	findGen.Add(1)
	find.ts, find.loading, find.loadErr, find.noText = nil, false, false, false
	find.hits, find.cur, find.rects, find.rectsPage, find.rectsQuery = nil, -1, nil, -1, ""
	findUpdateStatus()
	findEnable()
}

// findDocLoaded kalles når den nye PDF-en er åpnet: står søkelinjen åpen, leses teksten.
func findDocLoaded() {
	if find.open && viewer.pages > 0 {
		findLoad()
	}
	findEnable()
}

func findDestroyed() {
	findGen.Add(1)
	find.btn, find.edit, find.prev, find.next, find.close, find.status = 0, 0, 0, 0, 0, 0
	find.open, find.ts, find.loading, find.hits, find.rects = false, nil, false, nil, nil
}

// findRun søker på nytt etter det som står i feltet.
func findRun(keepPlace bool) {
	find.query = windowText(find.edit)
	find.hits, find.cur = nil, -1
	find.rects, find.rectsPage, find.rectsQuery = nil, -1, ""
	if find.ts != nil {
		find.hits = find.ts.Find(find.query)
	}
	if len(find.hits) > 0 {
		// Første treff på denne siden eller senere (ellers fra begynnelsen).
		start := 0
		for i, h := range find.hits {
			if h.Page >= viewer.cur {
				start = i
				break
			}
		}
		findGo(start)
	} else {
		pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
	}
	_ = keepPlace
	findUpdateStatus()
	findEnable()
}

// findStep går til neste (dir=1) eller forrige (dir=-1) treff, rundt i ring.
func findStep(dir int) {
	if find.ts == nil {
		findShow()
		return
	}
	if q := windowText(find.edit); q != find.query {
		findRun(false)
		return
	}
	n := len(find.hits)
	if n == 0 {
		return
	}
	i := find.cur
	if i < 0 {
		i = 0
	} else {
		i = ((i+dir)%n + n) % n
	}
	findGo(i)
	findUpdateStatus()
}

func findGo(i int) {
	find.cur = i
	h := find.hits[i]
	find.wantScroll = true
	if h.Page != viewer.cur {
		viewerShowPage(h.Page)
	}
	if find.rectsPage == h.Page && find.rectsQuery == find.query {
		findScrollToHit()
		pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
		return
	}
	gen, ts, page, q := findGen.Load(), find.ts, h.Page, find.query
	go func() {
		var rects [][]NormRect
		func() {
			defer func() { recover() }()
			rects = ts.PageRects(page, q)
		}()
		viewerPost(func() {
			if findGen.Load() != gen || q != find.query {
				return
			}
			find.rects, find.rectsPage, find.rectsQuery = rects, page, q
			if !viewer.loading {
				findScrollToHit()
			}
			pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
		})
	}()
}

// findPageRendered kalles når en side er ferdig tegnet.
func findPageRendered() {
	if find.wantScroll && find.rectsPage == viewer.cur {
		findScrollToHit()
	}
}

// curRects er markeringene til treffet vi står på (nil hvis de ikke er klare).
func curRects() []NormRect {
	if find.cur < 0 || find.cur >= len(find.hits) {
		return nil
	}
	h := find.hits[find.cur]
	if h.Page != find.rectsPage || h.Page != viewer.cur || h.N >= len(find.rects) {
		return nil
	}
	return find.rects[h.N]
}

// findScrollToHit ruller så treffet synes (når siden er større enn vinduet).
func findScrollToHit() {
	rs := curRects()
	if len(rs) == 0 || viewer.img == nil {
		return
	}
	find.wantScroll = false
	var cr rect
	pGetClientRect.Call(uintptr(viewer.page), uintptr(unsafe.Pointer(&cr)))
	pad := int(s(16))
	r := rs[0]
	top, bot := pad+int(r.Y0*float64(viewer.imgH)), pad+int(r.Y1*float64(viewer.imgH))
	left, right := pad+int(r.X0*float64(viewer.imgW)), pad+int(r.X1*float64(viewer.imgW))
	vw, vh := int(cr.Right), int(cr.Bottom)
	if top < viewer.scrollY || bot > viewer.scrollY+vh {
		viewer.scrollY = top - vh/3
	}
	if left < viewer.scrollX || right > viewer.scrollX+vw {
		viewer.scrollX = left - vw/4
	}
	viewerUpdateScroll()
	pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
}

// findPaint markerer treffene på siden. x, y er der sidebildet er tegnet.
func findPaint(dc uintptr, x, y int) {
	if !find.open || find.rectsPage != viewer.cur || viewer.img == nil || find.rectsQuery != find.query {
		return
	}
	cur := -1
	if find.cur >= 0 && find.cur < len(find.hits) && find.hits[find.cur].Page == viewer.cur {
		cur = find.hits[find.cur].N
	}
	yellow, _, _ := pCreateSolidBrush.Call(uintptr(bgr(0xFFEB3B)))
	orange, _, _ := pCreateSolidBrush.Call(uintptr(bgr(0xFF9800)))
	old, _, _ := pSelectObject.Call(dc, yellow)
	for i, rr := range find.rects {
		if i == cur {
			pSelectObject.Call(dc, orange)
		} else {
			pSelectObject.Call(dc, yellow)
		}
		for _, r := range rr {
			x0, y0 := x+int(r.X0*float64(viewer.imgW)), y+int(r.Y0*float64(viewer.imgH))
			x1, y1 := x+int(r.X1*float64(viewer.imgW)+0.999), y+int(r.Y1*float64(viewer.imgH)+0.999)
			// PATAND: hvitt papir blir gult, svart tekst forblir svart (som en tusj).
			pPatBlt.Call(dc, uintptr(x0), uintptr(y0), uintptr(max(1, x1-x0)), uintptr(max(1, y1-y0)), 0x00A000C9)
		}
	}
	pSelectObject.Call(dc, old)
	pDeleteObject.Call(yellow)
	pDeleteObject.Call(orange)
}

func findUpdateStatus() {
	if find.status == 0 {
		return
	}
	txt := ""
	switch {
	case find.loading:
		txt = T("find.reading", find.percent)
	case find.loadErr:
		txt = T("find.error")
	case find.ts != nil && find.noText:
		txt = T("find.noText")
	case find.ts == nil || normQuery(windowText(find.edit)) == "":
		txt = ""
	case len(find.hits) == 0:
		txt = T("find.none")
	default:
		txt = T("find.count", max(1, find.cur+1), len(find.hits))
		if find.cur >= 0 {
			txt += "   ·   " + T("find.page", find.hits[find.cur].Page+1)
		}
	}
	setText(find.status, txt)
}

// findCommand tar seg av knappene og feltet i søkelinjen. true = håndtert.
func findCommand(id, code int) bool {
	switch id {
	case idFindBtn:
		if find.open {
			findHide()
		} else {
			findShow()
		}
	case idFindEdit:
		if code == 0x0300 && find.ts != nil { // EN_CHANGE: søk mens du skriver
			findRun(false)
		}
	case idFindPrev:
		findStep(-1)
	case idFindNext:
		findStep(1)
	case idFindClose:
		findHide()
	default:
		return false
	}
	return true
}

// findKey tar Ctrl+F og F3 fra sideflaten. true = håndtert.
func findKey(wp uintptr, ctrl, shift bool) bool {
	switch {
	case wp == 0x46 && ctrl: // Ctrl+F
		findShow()
	case wp == 0x72: // F3 / Shift+F3
		if shift {
			findStep(-1)
		} else {
			findStep(1)
		}
	case wp == 0x1B && find.open: // Esc
		findHide()
	default:
		return false
	}
	return true
}

func findEditProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	shift := func() bool { r, _, _ := pGetKeyState.Call(0x10); return int16(r) < 0 }
	ctrl := func() bool { r, _, _ := pGetKeyState.Call(0x11); return int16(r) < 0 }
	switch msg {
	case wmKeyDown:
		switch {
		case wp == 0x0D: // Enter / Shift+Enter
			if shift() {
				findStep(-1)
			} else {
				findStep(1)
			}
			return 0
		case wp == 0x72:
			if shift() {
				findStep(-1)
			} else {
				findStep(1)
			}
			return 0
		case wp == 0x1B:
			findHide()
			return 0
		case wp == 0x41 && ctrl(): // Ctrl+A: merk alt
			send(find.edit, 0x00B1, 0, ^uintptr(0))
			return 0
		case wp == 0x46 && ctrl():
			send(find.edit, 0x00B1, 0, ^uintptr(0))
			return 0
		}
	case wmChar:
		if wp == 0x0D || wp == 0x1B || wp == 0x01 || wp == 0x06 {
			return 0 // ingen pipelyd
		}
	}
	r, _, _ := pCallWindowProcW.Call(findEditOldProc, uintptr(h), uintptr(msg), wp, lp)
	return r
}
