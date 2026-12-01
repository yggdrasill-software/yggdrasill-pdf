//go:build windows

package main

// Meldingsvinduer (info, advarsel, ja/nei, hjelp) som følger lys og mørk modus.
// Windows' egen MessageBox er alltid lys, og den er vanskelig å lese når resten
// av programmet er mørkt. Dette vinduet bruker de samme fargene og knappene
// som resten av programmet, og har rullefelt hvis teksten er lang.

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idDlgOK  = 1 // IDOK: Enter
	idDlgYes = 6 // IDYES
	idDlgNo  = 7 // IDNO
	idEscape = 2 // IDCANCEL: Esc

	wsCaption   = 0x00C00000
	wsSysMenu   = 0x00080000
	wsExDlgFram = 0x00000001
)

var (
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	pIsIconic           = user32.NewProc("IsIconic")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
)

var dlg struct {
	hwnd      windows.HWND
	btns      []windows.HWND
	yesNo     bool
	result    uintptr
	done      bool
	classDone bool
}

// themedBox viser en melding og venter til brukeren svarer (som MessageBox).
// flags er MessageBox-flaggene vi bruker (mbOK/mbYesNo og ikon).
// Svarer idYes, idDlgNo eller idDlgOK.
func themedBox(owner windows.HWND, text string, flags uintptr) uintptr {
	if dlg.hwnd != 0 || brushBg == 0 || fontNormal == 0 {
		// Et meldingsvindu er allerede åpent (eller programmet er ikke klart ennå).
		r, _, _ := pMessageBoxW.Call(uintptr(owner), uintptr(unsafe.Pointer(u16(text))),
			uintptr(unsafe.Pointer(u16("Yggdrasill PDF"))), flags)
		return r
	}
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !dlg.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		wc := wndClassEx{
			WndProc:   syscall.NewCallback(dialogProc),
			Instance:  windows.Handle(inst),
			Icon:      windows.Handle(icon),
			IconSm:    windows.Handle(icon),
			Cursor:    windows.Handle(cursor),
			ClassName: u16("YggdrasillDialog"),
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		dlg.classDone = true
	}
	if owner != 0 {
		if v, _, _ := pIsWindowVisible.Call(uintptr(owner)); v == 0 {
			owner = hwndMain
		}
	}
	dlg.yesNo = flags&0xF == mbYesNo
	dlg.done = false
	dlg.result = idDlgOK
	if dlg.yesNo {
		dlg.result = idDlgNo
	}

	// Mål teksten for å finne passe størrelse.
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	m, glyphW, gap := s(22), s(40), s(14)
	textW := s(500)
	if len(text) > 600 {
		textW = s(640) // lang tekst (f.eks. hjelpen): litt bredere
	}
	tu := utf16From(text)
	hdc, _, _ := pGetDC.Call(0)
	old, _, _ := pSelectObject.Call(hdc, fontNormal)
	calc := rect{0, 0, textW, 0}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&tu[0])), uintptr(len(tu)), uintptr(unsafe.Pointer(&calc)),
		dtLeft|dtWordBreak|dtNoPrefix|dtCalcRect|0x2000 /* DT_EDITCONTROL */)
	pSelectObject.Call(hdc, old)
	pReleaseDC.Call(0, hdc)
	maxH := s(520)
	if sh, _, _ := pGetSystemMetrics.Call(1); sh > 0 { // SM_CYSCREEN
		maxH = min(maxH, int32(sh)*6/10)
	}
	textH := calc.Bottom - calc.Top + s(6)
	scroll := textH > maxH
	if scroll {
		textH = maxH
		textW += s(20) // plass til rullefeltet
	}
	textH = max(textH, s(40))
	btnW, btnH := s(110), s(38)
	cw := m + glyphW + gap + textW + m
	ch := m + textH + s(18) + btnH + m

	style := uintptr(wsCaption | wsSysMenu | wsClipChildren)
	wr := rect{0, 0, cw, ch}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), style, 0, wsExDlgFram)
	ww, wh := wr.Right-wr.Left, wr.Bottom-wr.Top
	// Midt over eieren, ellers midt på skjermen.
	var or rect
	if ic, _, _ := pIsIconic.Call(uintptr(owner)); owner != 0 && ic == 0 {
		pGetWindowRect.Call(uintptr(owner), uintptr(unsafe.Pointer(&or)))
	} else {
		sw, _, _ := pGetSystemMetrics.Call(0)
		sh, _, _ := pGetSystemMetrics.Call(1)
		or = rect{0, 0, int32(sw), int32(sh)}
	}
	x, y := or.Left+(or.Right-or.Left-ww)/2, max(0, or.Top+(or.Bottom-or.Top-wh)/2)

	h, _, _ := pCreateWindowExW.Call(wsExDlgFram, uintptr(unsafe.Pointer(u16("YggdrasillDialog"))),
		uintptr(unsafe.Pointer(u16("Yggdrasill PDF"))), style,
		uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), uintptr(owner), 0, inst, 0)
	dlg.hwnd = windows.HWND(h)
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
	glyph := "ⓘ"
	switch flags & 0xF0 {
	case mbIconWarning:
		glyph = "⚠"
	case mbIconQuest:
		glyph = "?"
	}
	mk("STATIC", glyph, 0x1 /* SS_CENTER */, 0, fontTitle, m, m-s(4), glyphW, s(44))
	est := uintptr(esMultiline | esReadOnly)
	if scroll {
		est |= wsVScroll
	}
	hText := mk("EDIT", text, est, 0, fontNormal, m+glyphW+gap, m, textW, textH)
	if darkMode {
		pSetWindowTheme.Call(uintptr(hText), uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	}
	send(hText, 0x00B1, 0, 0) // EM_SETSEL: ingen markering
	send(hText, 0x0115, 6, 0) // WM_VSCROLL SB_TOP: start øverst
	by := m + textH + s(18)
	btn := uintptr(wsTabStop | bsOwnerDrawBtn)
	if dlg.yesNo {
		dlg.btns = []windows.HWND{
			mk("BUTTON", T("dlg.yes"), btn, idDlgYes, fontNormal, cw-m-2*btnW-s(10), by, btnW, btnH),
			mk("BUTTON", T("dlg.no"), btn, idDlgNo, fontNormal, cw-m-btnW, by, btnW, btnH),
		}
	} else {
		dlg.btns = []windows.HWND{mk("BUTTON", "OK", btn, idDlgOK, fontNormal, cw-m-btnW, by, btnW, btnH)}
	}

	if owner != 0 {
		pEnableWindow.Call(uintptr(owner), 0)
	}
	pShowWindow.Call(h, swShow)
	pSetFocus.Call(uintptr(dlg.btns[0]))
	pMessageBeep.Call(flags & 0xF0)

	var msg msgT
	for !dlg.done {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			pPostQuitMessage.Call(msg.WParam) // programmet avsluttes: gi beskjeden videre
			break
		}
		if d, _, _ := pIsDialogMessageW.Call(h, uintptr(unsafe.Pointer(&msg))); d != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	if owner != 0 {
		pEnableWindow.Call(uintptr(owner), 1)
	}
	if dlg.hwnd != 0 {
		pDestroyWindow.Call(uintptr(dlg.hwnd))
	}
	if owner != 0 {
		pSetForegroundWin.Call(uintptr(owner))
	}
	if dlg.result == idDlgYes {
		return idYes
	}
	return dlg.result
}

var (
	pMessageBeep = user32.NewProc("MessageBeep")
	pGetFocus    = user32.NewProc("GetFocus")
)

func utf16From(s string) []uint16 {
	u, _ := windows.UTF16FromString(s)
	if len(u) > 1 {
		return u[:len(u)-1]
	}
	return []uint16{' '}
}

func dialogFinish(result uintptr) {
	dlg.result = result
	dlg.done = true
}

func dialogProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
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
	case wmSetCursor:
		trackHover(windows.HWND(wp))
	case wmCommand:
		switch int(wp & 0xFFFF) {
		case idDlgYes:
			dialogFinish(idDlgYes)
		case idDlgNo:
			dialogFinish(idDlgNo)
		case idDlgOK: // OK, eller Enter
			if f, _, _ := pGetFocus.Call(); dlg.yesNo && len(dlg.btns) == 2 && windows.HWND(f) == dlg.btns[1] {
				dialogFinish(idDlgNo)
			} else if dlg.yesNo {
				dialogFinish(idDlgYes)
			} else {
				dialogFinish(idDlgOK)
			}
		case idEscape: // Esc
			if dlg.yesNo {
				dialogFinish(idDlgNo)
			} else {
				dialogFinish(idDlgOK)
			}
		}
		return 0
	case wmClose:
		if dlg.yesNo {
			dialogFinish(idDlgNo)
		} else {
			dialogFinish(idDlgOK)
		}
		return 0
	case wmDestroy:
		dlg.hwnd, dlg.btns = 0, nil
		dlg.done = true
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}
