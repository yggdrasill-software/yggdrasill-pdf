//go:build windows

package main

// «Hva er nytt – alle versjoner»: et eget vindu med hele endringsloggen, fra første
// publiserte versjon til nå, nyeste øverst. Vises én gang etter en oppdatering og
// fra knappen i Om-vinduet.

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const idNewsClose = 2 // IDCANCEL: Esc lukker

// newsLog er alle publiserte versjoner, nyeste først. Ny versjon: legg den øverst
// (med tekst på norsk og engelsk) og flytt den forrige ned med fast versjon og dato.
var newsLog = []struct{ Version, Date, Key string }{
	{AppVersion, ReleaseDate, "news.v1102"},
	{"1.10.1", "2026-12-01", "news.v1101"},
	{"1.10", "2026-12-01", "news.pw+news.more110+news.patch1"}, // flere nøkler skilles med +
	{"1.9", "2026-12-01", "news.body"},
	{"1.8", "2026-12-01", "news.v18"},
	{"1.7", "2026-12-01", "news.v17"},
}

// NewsText er hele endringsloggen på språket som er valgt.
func NewsText() string {
	var b strings.Builder
	for i, e := range newsLog {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("Yggdrasill PDF " + e.Version + "   ·   " + FormatDate(e.Date) + "\n")
		for j, k := range strings.Split(e.Key, "+") {
			if j > 0 {
				b.WriteString("\n")
			}
			b.WriteString(T(k))
		}
	}
	return strings.ReplaceAll(b.String(), "\n", "\r\n")
}

var news struct {
	hwnd          windows.HWND
	hTitle, hText windows.HWND
	btns          []windows.HWND
	classDone     bool
}

func showNews() {
	if news.hwnd != 0 {
		pShowWindow.Call(uintptr(news.hwnd), 9)
		pSetForegroundWin.Call(uintptr(news.hwnd))
		return
	}
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !news.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		wc := wndClassEx{
			WndProc:   syscall.NewCallback(newsProc),
			Instance:  windows.Handle(inst),
			Icon:      windows.Handle(icon),
			IconSm:    windows.Handle(icon),
			Cursor:    windows.Handle(cursor),
			ClassName: u16("YggdrasillNews"),
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		news.classDone = true
	}
	w, h := s(720), s(640)
	var or rect
	pGetWindowRect.Call(uintptr(hwndMain), uintptr(unsafe.Pointer(&or)))
	x, y := or.Left+(or.Right-or.Left-w)/2, max(0, or.Top+(or.Bottom-or.Top-h)/2)
	hw, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("YggdrasillNews"))),
		uintptr(unsafe.Pointer(u16(""))), wsOverlappedWindow|wsClipChildren,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(hwndMain), 0, inst, 0)
	news.hwnd = windows.HWND(hw)
	mk := func(class string, style uintptr, id int, font uintptr) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
			wsChild|wsVisible|style, 0, 0, 10, 10, hw, uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	news.hTitle = mk("STATIC", ssLeft, 0, fontBig)
	news.hText = mk("EDIT", wsTabStop|wsVScroll|esMultiline|esAutoVScr|esReadOnly, 0, fontNormal)
	news.btns = []windows.HWND{mk("BUTTON", wsTabStop|bsOwnerDrawBtn, idNewsClose, fontNormal)}
	newsApplyLanguage()
	newsApplyTheme()
	newsLayout()
	pShowWindow.Call(hw, swShow)
	pSetFocus.Call(uintptr(news.btns[0]))
}

func newsApplyLanguage() {
	if news.hwnd == 0 {
		return
	}
	setText(news.hwnd, T("news.logTitle")+" – Yggdrasill PDF")
	setText(news.hTitle, T("news.logTitle"))
	setText(news.hText, NewsText())
	setText(news.btns[0], T("upd.close"))
}

func newsApplyTheme() {
	if news.hwnd == 0 {
		return
	}
	setDarkTitle(uintptr(news.hwnd))
	if darkMode {
		pSetWindowTheme.Call(uintptr(news.hText), uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(uintptr(news.hText), 0, 0)
	}
	pRedrawWindow.Call(uintptr(news.hwnd), 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

func newsLayout() {
	var r rect
	pGetClientRect.Call(uintptr(news.hwnd), uintptr(unsafe.Pointer(&r)))
	W, H := r.Right, r.Bottom
	m := s(20)
	move(news.hTitle, m, m, W-2*m, s(34))
	btnH := s(44)
	top := m + s(44)
	move(news.hText, m, top, W-2*m, max(s(60), H-m-btnH-s(14)-top))
	move(news.btns[0], W-m-s(150), H-m-btnH, s(150), btnH)
}

func newsProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmSize:
		newsLayout()
		pRedrawWindow.Call(uintptr(h), 0, 0, 0x0001|0x0004|0x0080)
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lp))
		mmi.MinTrackSize = point{s(480), s(400)}
		return 0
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
	case wmSetCursor:
		trackHover(windows.HWND(wp))
	case wmCommand:
		if int(wp&0xFFFF) == idNewsClose {
			pDestroyWindow.Call(uintptr(h))
		}
		return 0
	case wmClose:
		pDestroyWindow.Call(uintptr(h))
		return 0
	case wmDestroy:
		news.hwnd, news.btns = 0, nil
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}
