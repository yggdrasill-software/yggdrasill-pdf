//go:build windows

package main

// «⚙ Innstillinger»: et lite vindu med valgene som sjelden endres, så hovedvinduet
// holdes ryddig. Første gang programmet startes, vises det samme vinduet som et
// velkomstvindu (førstegangsoppsett) med språk og lys/mørk modus øverst:
// standardprogram for PDF, snarveier, oppgavelinjen og oppdateringer.
// Skrivere velges i Windows; knappen her åpner riktig sted i Windows' innstillinger.

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idSetPrint    = 702
	idSetClose    = 703
	idSetDefault  = 704
	idSetStart    = 705
	idSetDesktop  = 706
	idSetLang     = 707
	idSetDark     = 708
	idSetLangMenu = 760 // + språknummer
	idSetForget   = 709
)

var (
	setupDone bool // velkomstvinduet er vist (setup=done i ini-fila)
	sets      struct {
		hwnd       windows.HWND
		welcome    bool // vist som velkomstvindu første gang
		rebuilding bool
		btns       []windows.HWND // alle knappene (tema og hover)
		// Rulling når vinduet er høyere enn skjermen: hele innholdet, synlig del og posisjon.
		content, view, scrollY int32
		closeBtn               windows.HWND
		classDone              bool
	}
)

// pdfIdentity er Yggdrasill PDF slik Windows ser programmet under «Standardapper».
func pdfIdentity() appIdentity {
	return appIdentity{Name: "Yggdrasill PDF", Key: "YggdrasillPDF", ProgID: "YggdrasillPDF.Document",
		TypeName: "PDF", Desc: "Yggdrasill PDF", Exts: []string{".pdf"}, OpenArgs: `"%1"`}
}

// openWelcome viser velkomstvinduet (førstegangsoppsettet).
func openWelcome() {
	if sets.hwnd != 0 {
		pDestroyWindow.Call(uintptr(sets.hwnd))
	}
	sets.welcome = true
	openSettings()
}

// measureText er høyden teksten trenger med linjeskift i bredden w.
func measureText(text string, font uintptr, w int32) int32 {
	dc, _, _ := pGetDC.Call(0)
	old, _, _ := pSelectObject.Call(dc, font)
	r := rect{0, 0, w, 0}
	t, _ := syscall.UTF16FromString(text)
	pDrawTextW.Call(dc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)-1), uintptr(unsafe.Pointer(&r)), dtWordBreak|dtNoPrefix|dtCalcRect)
	pSelectObject.Call(dc, old)
	pReleaseDC.Call(0, dc)
	return r.Bottom - r.Top
}

func openSettings() {
	if sets.hwnd != 0 {
		pShowWindow.Call(uintptr(sets.hwnd), 9)
		pSetForegroundWin.Call(uintptr(sets.hwnd))
		return
	}
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !sets.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		wc := wndClassEx{
			WndProc:   syscall.NewCallback(settingsProc),
			Instance:  windows.Handle(inst),
			Icon:      windows.Handle(icon),
			IconSm:    windows.Handle(icon),
			Cursor:    windows.Handle(cursor),
			ClassName: u16("YggdrasillSettings"),
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		sets.classDone = true
	}
	title := T("set.title")
	if sets.welcome {
		title = T("setup.welcome", "Yggdrasill PDF")
	}
	cw := s(620)
	style := uintptr(wsCaption | wsSysMenu | wsClipChildren)
	h, _, _ := pCreateWindowExW.Call(wsExDlgFram, uintptr(unsafe.Pointer(u16("YggdrasillSettings"))),
		uintptr(unsafe.Pointer(u16(title))), style, 0, 0, uintptr(cw), uintptr(s(300)), uintptr(hwndMain), 0, inst, 0)
	sets.hwnd = windows.HWND(h)
	sets.btns = nil
	mk := func(class, text string, st uintptr, id int, font uintptr, x, y, w, hh int32) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(text))),
			wsChild|wsVisible|st, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), h, uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		if class == "BUTTON" {
			sets.btns = append(sets.btns, windows.HWND(c))
		}
		return windows.HWND(c)
	}
	m := s(20)
	w := cw - 2*m
	btn := uintptr(wsTabStop | bsOwnerDrawBtn)
	y := m
	label := func(text string, font uintptr) {
		hh := measureText(text, font, w)
		mk("STATIC", text, ssLeft, 0, font, m, y, w, hh)
		y += hh + s(10)
	}
	check := func(text string, id int) windows.HWND {
		c := mk("BUTTON", text, btn, id, fontNormal, m-s(10), y, w+s(10), s(40))
		y += s(42)
		return c
	}
	if sets.welcome {
		label(T("setup.welcome", "Yggdrasill PDF"), fontBig)
		label(T("setup.intro", T("set.title")), fontNormal)
		lw := s(130)
		mk("STATIC", T("setup.language"), ssLeft, 0, fontNormal, m, y+s(9), lw, s(30))
		mk("BUTTON", languages[curLangIndex()].Name+"   ▾", btn, idSetLang, fontNormal, m+lw, y, s(280), s(42))
		y += s(48)
		check(T("setup.dark"), idSetDark)
		y += s(10)
	}
	mk("BUTTON", T("setup.default", "Yggdrasill PDF"), btn, idSetDefault, fontNormal, m, y, w, s(44))
	y += s(50)
	label(T("setup.defaultHint", "Yggdrasill PDF", ".pdf"), fontNormal)
	check(T("setup.startMenu"), idSetStart)
	if exeOnDesktop() {
		d := check(T("setup.desktop")+"  "+T("setup.onDesktop"), idSetDesktop)
		pEnableWindow.Call(uintptr(d), 0)
	} else {
		check(T("setup.desktop"), idSetDesktop)
	}
	y += s(4)
	label(T("setup.taskbar"), fontNormal)
	check(T("upd.auto"), idUpdAuto)
	label(T("setup.updRec"), fontNormal)
	if !sets.welcome {
		check(T("opt.noCompress"), idNoCompress)
		y += s(10)
		mk("BUTTON", T("set.printers"), btn, idSetPrint, fontNormal, m, y, w, s(42))
		y += s(50)
		label(T("set.hint"), fontNormal)
		// Lagrede PDF-passord (bare hvis brukeren har huket av for «Husk passordet»).
		mk("BUTTON", "🔒  "+T("set.forget"), btn, idSetForget, fontNormal, m, y, w, s(42))
		y += s(50)
	}
	closeText := T("upd.close")
	if sets.welcome {
		closeText = T("setup.done")
	}
	y += s(6)
	sets.closeBtn = mk("BUTTON", closeText, btn, idSetClose, fontNormal, cw-m-s(160), y, s(160), s(42))
	ch := y + s(42) + m

	wr := rect{0, 0, cw, ch}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), style, 0, wsExDlgFram)
	ww, wh := wr.Right-wr.Left, wr.Bottom-wr.Top
	// Lav skjerm (f.eks. 768 piksler): vinduet gjøres så høyt som det er plass til,
	// og får et rullefelt (musehjulet virker også).
	var work rect
	pSysParamsInfo.Call(0x30 /* SPI_GETWORKAREA */, 0, uintptr(unsafe.Pointer(&work)), 0)
	sets.content, sets.scrollY, sets.view = ch, 0, ch
	if maxH := work.Bottom - work.Top - s(16); work.Bottom > 0 && wh > maxH {
		sb, _, _ := pGetSystemMetrics.Call(2) // SM_CXVSCROLL
		st, _, _ := pGetWindowLongPtr.Call(h, ^uintptr(15) /* GWL_STYLE */)
		pSetWindowLongPtr.Call(h, ^uintptr(15), st|0x00200000 /* WS_VSCROLL */)
		ww += int32(sb)
		sets.view = ch - (wh - maxH)
		wh = maxH
	}
	var or rect
	pGetWindowRect.Call(uintptr(hwndMain), uintptr(unsafe.Pointer(&or)))
	x, yy := or.Left+(or.Right-or.Left-ww)/2, max(work.Top, or.Top+(or.Bottom-or.Top-wh)/2)
	if yy+wh > work.Bottom && work.Bottom > 0 {
		yy = max(work.Top, work.Bottom-wh)
	}
	pSetWindowPos.Call(h, 0, uintptr(x), uintptr(yy), uintptr(ww), uintptr(wh), 0x4|0x20 /* NOZORDER|FRAMECHANGED */)
	settingsSetScroll()

	setDarkTitle(h)
	pShowWindow.Call(h, swShow)
	pSetFocus.Call(uintptr(sets.closeBtn))
}

func curLangIndex() int {
	for i, l := range languages {
		if l.Code == CurrentLanguage() {
			return i
		}
	}
	return 0
}

func setDarkTitle(h uintptr) {
	v := int32(0)
	if darkMode {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttr.Call(h, 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttr.Call(h, 19, uintptr(unsafe.Pointer(&v)), 4)
	}
}

// settingsRebuild lager vinduet på nytt (nytt språk gir nye tekstlengder).
func settingsRebuild() {
	if sets.hwnd == 0 {
		return
	}
	sets.rebuilding = true
	pDestroyWindow.Call(uintptr(sets.hwnd))
	sets.rebuilding = false
	openSettings()
}

func settingsApplyLanguage() { settingsRebuild() }

func settingsApplyTheme() {
	if sets.hwnd == 0 {
		return
	}
	setDarkTitle(uintptr(sets.hwnd))
	pRedrawWindow.Call(uintptr(sets.hwnd), 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

// openWindowsSettings åpner en side i Windows' innstillinger (f.eks. skrivere).
func openWindowsSettings(page string) {
	pShellExecuteW.Call(uintptr(sets.hwnd), uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(page))), 0, 0, swShow)
}

// settingsChecked sier om en avkrysningsboks i vinduet er huket av (brukes av drawButton).
func settingsChecked(id int) (checked, ok bool) {
	switch id {
	case idSetStart:
		return hasShortcut(shortcutStart, "Yggdrasill PDF"), true
	case idSetDesktop:
		return hasShortcut(shortcutDesktop, "Yggdrasill PDF"), true
	case idSetDark:
		return darkMode, true
	case idInpRemember:
		return inp.remember, true
	case idRememberList:
		return rememberList, true
	}
	return false, false
}

func settingsProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmDrawItem:
		drawButton((*drawItem)(unsafe.Pointer(lp)))
		return 1
	case wmCtlColorStatic:
		return ctlColor(msg, wp)
	case wmEraseBkgnd:
		var r rect
		pGetClientRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
		pFillRect.Call(wp, uintptr(unsafe.Pointer(&r)), brushBg)
		return 1
	case wmSetCursor:
		trackHover(windows.HWND(wp))
	case wmCommand:
		id := int(wp & 0xFFFF)
		redraw := func() { pInvalidateRect.Call(lp, 0, 0) }
		switch id {
		case idNoCompress:
			zipNoCompress = !zipNoCompress
			saveSettings()
			redraw()
		case idUpdAuto:
			autoUpdate = !autoUpdate
			saveSettings()
			redraw()
			if upd.hwnd != 0 && len(upd.btns) > 1 {
				pInvalidateRect.Call(uintptr(upd.btns[1]), 0, 0)
			}
		case idSetPrint:
			openWindowsSettings("ms-settings:printers")
		case idSetForget:
			if err := forgetAllPasswords(); err != nil {
				warn(T("setup.error", err.Error()))
			} else {
				themedBox(h, T("set.forgotten"), mbOK|mbIconInfo)
			}
		case idSetDefault:
			if err := openDefaultApps(uintptr(h), pdfIdentity()); err != nil {
				warn(T("setup.error", err.Error()))
			}
		case idSetStart, idSetDesktop:
			kind := shortcutStart
			if id == idSetDesktop {
				kind = shortcutDesktop
			}
			if err := setShortcut(kind, pdfIdentity(), !hasShortcut(kind, "Yggdrasill PDF")); err != nil {
				warn(T("setup.error", err.Error()))
			}
			redraw()
		case idSetDark:
			darkMode = !darkMode
			applyTheme()
			saveSettings()
		case idSetLang:
			items := make([]menuEntry, len(languages))
			for i, l := range languages {
				items[i] = menuEntry{id: idSetLangMenu + i, text: l.Name, checked: l.Code == CurrentLanguage(), bitmap: flagBitmap(l.Code)}
			}
			if i := popupMenu(windows.HWND(lp), items) - idSetLangMenu; i >= 0 && i < len(languages) {
				SetLanguage(languages[i].Code)
				saveSettings()
				applyLanguage() // hovedvinduet, og dette vinduet lages på nytt
			}
		case idSetClose, idEscape:
			pDestroyWindow.Call(uintptr(h))
		}
		return 0
	case 0x0115: // WM_VSCROLL
		switch wp & 0xFFFF {
		case 0, 2: // linje/side opp
			settingsScrollTo(sets.scrollY - map[uintptr]int32{0: s(40), 2: sets.view}[wp&0xFFFF])
		case 1, 3: // linje/side ned
			settingsScrollTo(sets.scrollY + map[uintptr]int32{1: s(40), 3: sets.view}[wp&0xFFFF])
		case 4, 5: // dra i rullefeltet
			settingsScrollTo(int32(int16(wp >> 16)))
		}
		return 0
	case 0x020A: // WM_MOUSEWHEEL
		settingsScrollTo(sets.scrollY - int32(int16(wp>>16))*s(60)/120)
		return 0
	case wmClose:
		pDestroyWindow.Call(uintptr(h))
		return 0
	case wmDestroy:
		sets.hwnd, sets.btns, sets.closeBtn = 0, nil, 0
		if sets.rebuilding {
			return 0
		}
		if sets.welcome {
			sets.welcome = false
			setupDone = true
			saveSettings()
		}
		pSetForegroundWin.Call(uintptr(hwndMain))
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

// ---------- Flagg i språkvalget ----------

var (
	flagUser32         = windows.NewLazySystemDLL("user32.dll")
	flagGdi32          = windows.NewLazySystemDLL("gdi32.dll")
	pSetMenuItemInfoW  = flagUser32.NewProc("SetMenuItemInfoW")
	pCreateDIBSectionF = flagGdi32.NewProc("CreateDIBSection")
	flagBitmaps        = map[string]uintptr{}
)

// flagBitmap lager (og husker) flagget som et bilde til menyen.
func flagBitmap(code string) uintptr {
	if b, ok := flagBitmaps[code]; ok {
		return b
	}
	fw, fh := int(s(24)), int(s(16))
	img := FlagImage(code, fw, fh) // egen størrelse (flagPixels husker bare én størrelse per språk)
	px := make([]byte, len(img.Pix))
	for i := 0; i+3 < len(px); i += 4 {
		px[i], px[i+1], px[i+2], px[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], 0xFF
	}
	if len(px) == 0 {
		return 0
	}
	bih := bitmapInfoHeader{Width: int32(fw), Height: -int32(fh), Planes: 1, BitCount: 32}
	bih.Size = 40
	var bits uintptr
	hb, _, _ := pCreateDIBSectionF.Call(0, uintptr(unsafe.Pointer(&bih)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hb == 0 || bits == 0 {
		return 0
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(bits)), len(px)), px)
	flagBitmaps[code] = hb
	return hb
}

// setMenuBitmap setter et bilde foran et menypunkt.
func setMenuBitmap(menu uintptr, id int, bmp uintptr) {
	mi := struct {
		cbSize, fMask, fType, fState, wID                            uint32
		hSubMenu, hbmpChecked, hbmpUnchecked, dwItemData, dwTypeData uintptr
		cch                                                          uint32
		hbmpItem                                                     uintptr
	}{fMask: 0x80 /* MIIM_BITMAP */, hbmpItem: bmp}
	mi.cbSize = uint32(unsafe.Sizeof(mi))
	pSetMenuItemInfoW.Call(menu, uintptr(id), 0, uintptr(unsafe.Pointer(&mi)))
}

// drawLangButton tegner språkvalget som i Yggdrasill Zip: flagg, navn og ▾.
func drawLangButton(di *drawItem, fg uintptr) {
	l := languages[curLangIndex()]
	r := di.RcItem
	fw, fh := int(s(30)), int(s(20))
	px := flagPixels(l.Code, fw, fh)
	bih := bitmapInfoHeader{Width: int32(fw), Height: -int32(fh), Planes: 1, BitCount: 32}
	bih.Size = 40
	x := r.Left + s(14)
	y := r.Top + (r.Bottom-r.Top-int32(fh))/2
	pSetDIBitsToDevice.Call(di.HDC, uintptr(x), uintptr(y), uintptr(fw), uintptr(fh), 0, 0, 0, uintptr(fh),
		uintptr(unsafe.Pointer(&px[0])), uintptr(unsafe.Pointer(&bih)), 0)
	font := send(di.HwndItem, wmGetFont, 0, 0)
	old, _, _ := pSelectObject.Call(di.HDC, font)
	pSetBkMode.Call(di.HDC, 1)
	pSetTextColor.Call(di.HDC, fg)
	name, _ := syscall.UTF16FromString(l.Name)
	tr := rect{x + int32(fw) + s(12), r.Top, r.Right - s(34), r.Bottom}
	pDrawTextW.Call(di.HDC, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)-1), uintptr(unsafe.Pointer(&tr)),
		dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	arrow, _ := syscall.UTF16FromString("▾")
	ar := rect{r.Right - s(34), r.Top, r.Right - s(10), r.Bottom}
	pDrawTextW.Call(di.HDC, uintptr(unsafe.Pointer(&arrow[0])), 1, uintptr(unsafe.Pointer(&ar)),
		dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
	pSelectObject.Call(di.HDC, old)
}

var (
	pSysParamsInfo = windows.NewLazySystemDLL("user32.dll").NewProc("SystemParametersInfoW")
	pScrollWinEx   = windows.NewLazySystemDLL("user32.dll").NewProc("ScrollWindowEx")
)

// settingsSetScroll oppdaterer rullefeltet (gjør ingenting når alt får plass).
func settingsSetScroll() {
	if sets.hwnd == 0 || sets.view >= sets.content {
		return
	}
	si := scrollInfo{Mask: 0x1 | 0x2 | 0x4, Max: sets.content - 1, Page: uint32(sets.view), Pos: sets.scrollY}
	si.Size = uint32(unsafe.Sizeof(si))
	pSetScrollInfo.Call(uintptr(sets.hwnd), 1 /* SB_VERT */, uintptr(unsafe.Pointer(&si)), 1)
}

// settingsScrollTo ruller innholdet i Innstillinger til posisjon y.
func settingsScrollTo(y int32) {
	if sets.hwnd == 0 || sets.view >= sets.content {
		return
	}
	y = max(0, min(y, sets.content-sets.view))
	if d := sets.scrollY - y; d != 0 {
		sets.scrollY = y
		pScrollWinEx.Call(uintptr(sets.hwnd), 0, uintptr(d), 0, 0, 0, 0, 0x1|0x2|0x4 /* SCROLLCHILDREN|INVALIDATE|ERASE */)
		settingsSetScroll()
	}
}
