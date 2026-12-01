//go:build windows

package main

// «Om»-vinduet: navn og versjon, om Yggdrasill, hva programmet kan, og lenker
// til GitHub-siden og tilbakemeldingsvinduet.

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// RepoURL er GitHub-siden til Yggdrasill PDF.
const RepoURL = "https://github.com/yggdrasill-software/yggdrasill-pdf"

const (
	idAboutClose    = 2 // IDCANCEL: Esc lukker
	idAboutGitHub   = 501
	idAboutFeedback = 502
	idAboutNews     = 503
)

var (
	hAbout windows.HWND // «Om»-knappen nede til høyre i hovedvinduet
	about  struct {
		hwnd                    windows.HWND
		hTitle, hVersion, hText windows.HWND
		btns                    []windows.HWND // GitHub, Tilbakemelding, Lukk
		classDone               bool
	}
)

// AboutText er hele teksten i Om-vinduet (med Windows-linjeskift).
func AboutText() string {
	t := T("about.text") + "\n\n" + T("about.privacy", "Yggdrasill PDF") + "\n" + T("about.privacyTech") + "\n" + T("about.privacyCrash") + "\n" + T("about.privacyPw") + "\n" + T("about.privacyUpd") + "\n\n" + T("about.features") + "\n" + T("about.featLib") + "\n" + T("about.featMarks") + "\n\n" + T("about.limits")
	return strings.ReplaceAll(t, "\n", "\r\n")
}

func openAbout() {
	if about.hwnd == 0 {
		createAbout()
	}
	pShowWindow.Call(uintptr(about.hwnd), 9)
	pSetForegroundWin.Call(uintptr(about.hwnd))
}

func createAbout() {
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !about.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		wc := wndClassEx{
			WndProc:   syscall.NewCallback(aboutProc),
			Instance:  windows.Handle(inst),
			Icon:      windows.Handle(icon),
			IconSm:    windows.Handle(icon),
			Cursor:    windows.Handle(cursor),
			ClassName: u16("YggdrasillAbout"),
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		about.classDone = true
	}
	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("YggdrasillAbout"))),
		uintptr(unsafe.Pointer(u16(""))), wsOverlappedWindow|wsClipChildren,
		0x80000000, 0x80000000, uintptr(s(780)), uintptr(s(720)), uintptr(hwndMain), 0, inst, 0)
	about.hwnd = windows.HWND(h)
	mk := func(class string, style uintptr, id int, font uintptr) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
			wsChild|wsVisible|style, 0, 0, 10, 10, h, uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	btn := uintptr(wsTabStop | bsOwnerDrawBtn)
	about.hTitle = mk("STATIC", ssLeft, 0, fontTitle)
	about.hVersion = mk("STATIC", ssLeft, 0, fontNormal)
	about.hText = mk("EDIT", wsTabStop|wsVScroll|esMultiline|esAutoVScr|esReadOnly, 0, fontNormal)
	about.btns = []windows.HWND{
		mk("BUTTON", btn, idAboutGitHub, fontNormal),
		mk("BUTTON", btn, idAboutFeedback, fontNormal),
		mk("BUTTON", btn, idAboutClose, fontNormal),
		mk("BUTTON", btn, idAboutNews, fontNormal),
	}
	aboutApplyLanguage()
	aboutApplyTheme()
	aboutLayout()
	pSetFocus.Call(uintptr(about.btns[2]))
}

func aboutApplyLanguage() {
	setText(hAbout, T("about.btn"))
	if about.hwnd == 0 {
		return
	}
	setText(about.hwnd, T("about.title"))
	setText(about.hTitle, "Yggdrasill PDF")
	setText(about.hVersion, T("about.version", AppVersion)+"  ·  "+FormatDate(ReleaseDate))
	setText(about.hText, AboutText())
	setText(about.btns[0], "GitHub ↗")
	setText(about.btns[1], T("about.feedback"))
	setText(about.btns[2], T("upd.close"))
	setText(about.btns[3], T("news.btn"))
}

func aboutApplyTheme() {
	if about.hwnd == 0 {
		return
	}
	v := int32(0)
	if darkMode {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttr.Call(uintptr(about.hwnd), 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttr.Call(uintptr(about.hwnd), 19, uintptr(unsafe.Pointer(&v)), 4)
	}
	if darkMode {
		pSetWindowTheme.Call(uintptr(about.hText), uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(uintptr(about.hText), 0, 0)
	}
	pRedrawWindow.Call(uintptr(about.hwnd), 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

func aboutLayout() {
	var r rect
	pGetClientRect.Call(uintptr(about.hwnd), uintptr(unsafe.Pointer(&r)))
	W, H := r.Right, r.Bottom
	m := s(20)
	w := W - 2*m
	y := m
	move(about.hTitle, m, y, w, s(44))
	y += s(46)
	move(about.hVersion, m, y, w, s(26))
	y += s(36)
	btnH := s(44)
	move(about.hText, m, y, w, max(s(60), H-m-btnH-s(16)-y))
	bw := s(200)
	by := H - m - btnH
	move(about.btns[0], m, by, s(130), btnH)
	move(about.btns[1], m+s(140), by, bw, btnH)
	move(about.btns[3], m+s(150)+bw, by, s(180), btnH)
	move(about.btns[2], W-m-s(140), by, s(140), btnH)
}

func aboutProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmSize:
		aboutLayout()
		pRedrawWindow.Call(uintptr(h), 0, 0, 0x0001|0x0004|0x0080)
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lp))
		mmi.MinTrackSize = point{s(740), s(480)}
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
		switch int(wp & 0xFFFF) {
		case idAboutGitHub:
			openPath(RepoURL)
		case idAboutFeedback:
			openFeedback()
		case idAboutNews:
			showNews()
		case idAboutClose:
			pDestroyWindow.Call(uintptr(h))
		}
		return 0
	case wmClose:
		pDestroyWindow.Call(uintptr(h))
		return 0
	case wmDestroy:
		about.hwnd, about.btns = 0, nil
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

// ---------- Hva er nytt ----------

var (
	settingsFound bool   // innstillingene fantes allerede (ikke aller første start)
	seenVersion   string // siste versjon «Hva er nytt» er vist for
)

// newsAtStartup viser «Hva er nytt» én gang etter en oppdatering. Ved aller første
// start (ingen innstillinger fra før) vises velkomstvinduet i stedet.
func newsAtStartup() {
	if seenVersion == AppVersion {
		return
	}
	seenVersion = AppVersion
	saveSettings()
	if settingsFound {
		showNews()
	}
}
