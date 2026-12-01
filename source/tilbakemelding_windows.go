//go:build windows

package main

// Tilbakemeldingsvinduet: melding, valgfri e-post og «Send». Meldingen sendes
// over internett først når brukeren trykker «Send» (se tilbakemelding.go).

import (
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmFeedbackDone = wmApp + 2

	esMultiline  = 0x0004
	esAutoVScr   = 0x0040
	esWantReturn = 0x1000
	wsBorder     = 0x00800000

	idFbSend     = 1 // IDOK: Enter i e-postfeltet sender
	idFbCancel   = 2 // IDCANCEL: Esc lukker
	idFbTech     = 212
	idFbTechShow = 213
)

var fb struct {
	hwnd                    windows.HWND
	hTitle, hIntro, hMsgLbl windows.HWND
	hMsg, hEmailLbl, hEmail windows.HWND
	hIncluded, hStatus      windows.HWND
	chkTech, btnTechShow    windows.HWND
	tech                    string // teknisk info (sendes bare hvis brukeren huker av)
	techOn                  bool
	btns                    []windows.HWND // Send, Avbryt
	sending                 bool
	program                 string
	result                  chan error
	classDone               bool
}

func windowsVersion() string {
	v := windows.RtlGetVersion()
	return fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

// openFeedback åpner tilbakemeldingsvinduet (eller viser det som er åpent).
func openFeedback() {
	if fb.hwnd == 0 {
		createFeedback()
	}
	pShowWindow.Call(uintptr(fb.hwnd), 9) // SW_RESTORE
	pSetForegroundWin.Call(uintptr(fb.hwnd))
	pSetFocus.Call(uintptr(fb.hMsg))
}

func createFeedback() {
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !fb.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		wc := wndClassEx{
			WndProc:   syscall.NewCallback(feedbackProc),
			Instance:  windows.Handle(inst),
			Icon:      windows.Handle(icon),
			IconSm:    windows.Handle(icon),
			Cursor:    windows.Handle(cursor),
			ClassName: u16("YggdrasillFeedback"),
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		fb.classDone = true
	}
	fb.result = make(chan error, 1)
	fb.program = ProgramInfo(windowsVersion())
	fb.tech, fb.techOn = collectTechInfo().Text(), false

	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("YggdrasillFeedback"))),
		uintptr(unsafe.Pointer(u16(""))), wsOverlappedWindow|wsClipChildren,
		0x80000000, 0x80000000, uintptr(s(680)), uintptr(s(710)), uintptr(hwndMain), 0, inst, 0)
	fb.hwnd = windows.HWND(h)

	mk := func(class string, style uintptr, id int, font uintptr) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
			wsChild|wsVisible|style, 0, 0, 10, 10, h, uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	fb.hTitle = mk("STATIC", ssLeft, 0, fontBig)
	fb.hIntro = mk("STATIC", ssLeft, 0, fontNormal)
	fb.hMsgLbl = mk("STATIC", ssLeft, 0, fontNormal)
	fb.hMsg = mk("EDIT", wsTabStop|wsBorder|wsVScroll|esMultiline|esAutoVScr|esWantReturn, 0, fontNormal)
	fb.hEmailLbl = mk("STATIC", ssLeft, 0, fontNormal)
	fb.hEmail = mk("EDIT", wsTabStop|wsBorder|esAutoHScr, 0, fontNormal)
	fb.hIncluded = mk("STATIC", ssLeft, 0, fontNormal)
	fb.hStatus = mk("STATIC", ssLeft, 0, fontNormal)
	fb.chkTech = mk("BUTTON", wsTabStop|bsOwnerDrawBtn, idFbTech, fontNormal)
	fb.btnTechShow = mk("BUTTON", wsTabStop|bsOwnerDrawBtn, idFbTechShow, fontNormal)
	fb.btns = []windows.HWND{
		mk("BUTTON", wsTabStop|bsOwnerDrawBtn, idFbSend, fontBig),
		mk("BUTTON", wsTabStop|bsOwnerDrawBtn, idFbCancel, fontNormal),
	}
	feedbackApplyLanguage()
	feedbackApplyTheme()
	feedbackLayout()
}

func feedbackApplyLanguage() {
	if fb.hwnd == 0 {
		return
	}
	setText(fb.hwnd, T("fb.title")+" – Yggdrasill PDF")
	setText(fb.hTitle, T("fb.title"))
	setText(fb.hIntro, T("fb.intro"))
	setText(fb.hMsgLbl, T("fb.message"))
	setText(fb.hEmailLbl, T("fb.email"))
	fb.program = ProgramInfo(windowsVersion())
	setText(fb.hIncluded, T("fb.included", fb.program))
	setText(fb.chkTech, T("fb.tech"))
	setText(fb.btnTechShow, T("fb.techShow"))
	setText(fb.btns[0], T("fb.send"))
	setText(fb.btns[1], T("fb.cancel"))
	if !fb.sending {
		setText(fb.hStatus, "")
	}
}

func feedbackApplyTheme() {
	if fb.hwnd == 0 {
		return
	}
	v := int32(0)
	if darkMode {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttr.Call(uintptr(fb.hwnd), 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttr.Call(uintptr(fb.hwnd), 19, uintptr(unsafe.Pointer(&v)), 4)
	}
	for _, h := range []windows.HWND{fb.hMsg, fb.hEmail} {
		if darkMode {
			pSetWindowTheme.Call(uintptr(h), uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
		} else {
			pSetWindowTheme.Call(uintptr(h), 0, 0)
		}
	}
	pRedrawWindow.Call(uintptr(fb.hwnd), 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

func feedbackLayout() {
	var r rect
	pGetClientRect.Call(uintptr(fb.hwnd), uintptr(unsafe.Pointer(&r)))
	W, H := r.Right, r.Bottom
	m := s(16)
	w := W - 2*m
	y := m
	move(fb.hTitle, m, y, w, s(30))
	y += s(36)
	move(fb.hIntro, m, y, w, s(100)) // plass til fire linjer (tysk er lengst)
	y += s(104)
	move(fb.hMsgLbl, m, y, w, s(24))
	y += s(26)

	btnH := s(44)
	bottom := H - m - btnH - s(8) - s(26) - s(54) - s(56) - s(42) - s(26) - s(10)
	move(fb.hMsg, m, y, w, max(s(60), bottom-y))
	y = max(y+s(60), bottom) + s(10)
	move(fb.hEmailLbl, m, y, w, s(24))
	y += s(26)
	move(fb.hEmail, m, y, w, s(34))
	y += s(42)
	move(fb.hIncluded, m, y, w, s(52))
	y += s(56)
	showW := s(220)
	move(fb.chkTech, m-s(10), y, w-showW, s(50))
	move(fb.btnTechShow, W-m-showW, y+s(6), showW, s(38))
	y += s(54)
	move(fb.hStatus, m, y, w, s(26))
	bw := s(150)
	move(fb.btns[1], W-m-bw, H-m-btnH, bw, btnH)
	move(fb.btns[0], W-m-2*bw-s(10), H-m-btnH, bw, btnH)
}

func feedbackText(h windows.HWND) string {
	n, _, _ := pGetWindowTextLen.Call(uintptr(h))
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), n+1)
	return windows.UTF16ToString(buf)
}

func feedbackMsgBox(t string, flags uintptr) uintptr {
	return themedBox(fb.hwnd, t, flags)
}

func feedbackSend() {
	if fb.sending {
		return
	}
	msg := strings.TrimSpace(feedbackText(fb.hMsg))
	if msg == "" {
		feedbackMsgBox(T("fb.empty"), mbOK|mbIconWarning)
		pSetFocus.Call(uintptr(fb.hMsg))
		return
	}
	email := feedbackText(fb.hEmail)
	fb.sending = true
	for _, b := range fb.btns {
		pEnableWindow.Call(uintptr(b), 0)
	}
	setText(fb.hStatus, T("fb.sending"))
	program := feedbackProgram()
	go func() {
		fb.result <- SendFeedback(context.Background(), FeedbackFormURL, msg, email, program)
		pPostMessageW.Call(uintptr(fb.hwnd), wmFeedbackDone, 0, 0)
	}()
}

func feedbackDone(err error) {
	fb.sending = false
	for _, b := range fb.btns {
		pEnableWindow.Call(uintptr(b), 1)
	}
	if err == nil {
		setText(fb.hStatus, "")
		feedbackMsgBox(T("fb.thanks"), mbOK|mbIconInfo)
		pDestroyWindow.Call(uintptr(fb.hwnd))
		status(T("fb.thanks"))
		return
	}
	// Ikke sendt (f.eks. uten nett): teksten blir stående, og brukeren kan prøve igjen
	// eller bruke e-post i stedet.
	setText(fb.hStatus, T("st.failed"))
	copyToClipboard(FeedbackAddress)
	if feedbackMsgBox(T("fb.failed", FeedbackAddress), mbYesNo|mbIconWarning) != idYes {
		return
	}
	msg, email := feedbackText(fb.hMsg), feedbackText(fb.hEmail)
	link := MailtoURL(FeedbackAddress, FeedbackSubject(), FeedbackMailBody(msg, email, feedbackProgram()))
	r, _, _ := pShellExecuteW.Call(uintptr(fb.hwnd), uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16(link))), 0, 0, swShow)
	if r <= 32 { // ikke noe e-postprogram satt opp
		feedbackMsgBox(T("fb.noMail", FeedbackAddress), mbOK|mbIconInfo)
	}
}

func feedbackProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmSize:
		feedbackLayout()
		pRedrawWindow.Call(uintptr(h), 0, 0, 0x0001|0x0004|0x0080)
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lp))
		mmi.MinTrackSize = point{s(520), s(560)}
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
		case idFbTech:
			fb.techOn = !fb.techOn
			pInvalidateRect.Call(uintptr(fb.chkTech), 0, 0)
		case idFbTechShow:
			// Viser nøyaktig det som sendes med (med teknisk info, også om den ikke er huket av ennå).
			feedbackMsgBox(T("fb.techWhat", fb.program+"\n"+fb.tech), mbOK|mbIconInfo)
		case idFbSend:
			feedbackSend()
		case idFbCancel:
			if !fb.sending {
				pDestroyWindow.Call(uintptr(h))
			}
		}
		return 0
	case wmFeedbackDone:
		select {
		case err := <-fb.result:
			feedbackDone(err)
		default:
		}
		return 0
	case wmClose:
		if !fb.sending {
			pDestroyWindow.Call(uintptr(h))
		}
		return 0
	case wmDestroy:
		fb.hwnd, fb.btns = 0, nil
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

// feedbackProgram er feltet «Program»: versjon, Windows og språk, pluss teknisk info hvis brukeren har huket av.
func feedbackProgram() string {
	if fb.techOn && fb.tech != "" {
		return fb.program + "\n" + fb.tech
	}
	return fb.program
}

// offerCrashReport spør om rapporten fra en krasj skal sendes. Svarer brukeren ja,
// åpnes tilbakemeldingsvinduet med rapporten (uten brukernavn og filstier) i
// meldingsfeltet. Ingenting sendes før brukeren selv trykker «Send».
func offerCrashReport(report string) {
	if themedBox(hwndMain, T("crash.ask", "Yggdrasill PDF"), mbYesNo|mbIconWarning) != idYes {
		return
	}
	home, _ := os.UserHomeDir()
	clean := SanitizeCrash(report, home, os.Getenv("USERNAME"))
	openFeedback()
	text := T("crash.intro") + "\n\n" + clean
	setText(fb.hMsg, strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n"))
	fb.techOn = true // teknisk info hjelper ved feil (kan fjernes før sending)
	pInvalidateRect.Call(uintptr(fb.chkTech), 0, 0)
}
