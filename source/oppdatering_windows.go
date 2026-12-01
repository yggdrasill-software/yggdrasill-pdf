//go:build windows

package main

// Oppdateringsvinduet og knappen «Se etter oppdateringer» nede til høyre.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmUpdate   = wmApp + 3
	esReadOnly = 0x0800

	idUpdClose    = 2 // IDCANCEL: Esc lukker
	idUpdCheck    = 401
	idUpdAuto     = 402
	idUpdInstall  = 403
	idUpdRollback = 404
	idUpdRollMenu = 950 // + nummer i lista over eldre versjoner
)

var (
	hUpdate    windows.HWND // knappen nede til høyre i hovedvinduet
	autoUpdate bool         // «Se etter oppdateringer automatisk når programmet starter»
	latest     *Release     // siste svar fra GitHub (nil = ikke sjekket)
	updResults = make(chan func(), 8)
	upd        struct {
		hwnd                             windows.HWND
		hTitle, hCurrent, hInfo, hStatus windows.HWND
		hNotes                           windows.HWND
		btns                             []windows.HWND // Se etter, avkrysning, Last ned, Lukk
		working                          bool
		classDone                        bool
		status                           string // tekst i statusfeltet (byttes ikke ved språkbytte)
	}
)

// updPost kjører f i GUI-tråden (fra en bakgrunnsjobb).
func updPost(f func()) {
	updResults <- f
	pPostMessageW.Call(uintptr(hwndMain), wmUpdate, 0, 0)
}

func runUpdateResults() {
	for {
		select {
		case f := <-updResults:
			f()
		default:
			return
		}
	}
}

func updateButtonText() string {
	if latest != nil && latest.IsNewer() {
		return T("btn.updateNew", latest.Version())
	}
	return T("btn.update")
}

// startupUpdate: rydd etter en tidligere oppdatering, og se etter ny versjon hvis
// brukeren har bedt om det.
func startupUpdate() {
	if exe, err := os.Executable(); err == nil {
		go CleanupOld(exe)
		go cleanStaleTemp()
	}
	if autoUpdate {
		checkForUpdates(false)
	}
}

// checkForUpdates spør GitHub. interactive = brukeren trykket selv (vis alle svar);
// ellers (ved oppstart) sies det bare fra hvis det finnes en ny versjon.
func checkForUpdates(interactive bool) {
	if upd.working {
		return
	}
	upd.working = true
	updSetStatus(T("upd.checking"))
	updEnable()
	go func() {
		rel, err := CheckLatest(context.Background(), UpdateAPI, downloadPrefix)
		updPost(func() {
			upd.working = false
			switch {
			case errors.Is(err, ErrNoReleases):
				latest = nil
				updSetStatus(T("upd.none"))
			case err != nil:
				updSetStatus(T("upd.failed"))
			default:
				latest = &rel
				if rel.IsNewer() {
					updSetStatus(T("upd.newer", rel.Version()))
					if !interactive {
						status(T("st.updateAvailable", rel.Version()))
					}
				} else {
					updSetStatus(T("upd.latest"))
				}
			}
			setText(hUpdate, updateButtonText())
			updShowNotes()
			updEnable()
		})
	}()
}

// openUpdates åpner oppdateringsvinduet.
func openUpdates() {
	if upd.hwnd == 0 {
		createUpdates()
	}
	pShowWindow.Call(uintptr(upd.hwnd), 9)
	pSetForegroundWin.Call(uintptr(upd.hwnd))
}

func createUpdates() {
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !upd.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		wc := wndClassEx{
			WndProc:   syscall.NewCallback(updateProc),
			Instance:  windows.Handle(inst),
			Icon:      windows.Handle(icon),
			IconSm:    windows.Handle(icon),
			Cursor:    windows.Handle(cursor),
			ClassName: u16("YggdrasillUpdate"),
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		upd.classDone = true
	}
	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("YggdrasillUpdate"))),
		uintptr(unsafe.Pointer(u16(""))), wsOverlappedWindow|wsClipChildren,
		0x80000000, 0x80000000, uintptr(s(680)), uintptr(s(620)), uintptr(hwndMain), 0, inst, 0)
	upd.hwnd = windows.HWND(h)
	mk := func(class string, style uintptr, id int, font uintptr) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
			wsChild|wsVisible|style, 0, 0, 10, 10, h, uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	btn := uintptr(wsTabStop | bsOwnerDrawBtn)
	upd.hTitle = mk("STATIC", ssLeft, 0, fontBig)
	upd.hCurrent = mk("STATIC", ssLeft, 0, fontNormal)
	upd.hInfo = mk("STATIC", ssLeft, 0, fontNormal)
	upd.btns = []windows.HWND{
		mk("BUTTON", btn, idUpdCheck, fontBig),
		mk("BUTTON", btn, idUpdAuto, fontNormal),
		mk("BUTTON", btn, idUpdInstall, fontBig),
		mk("BUTTON", btn, idUpdClose, fontNormal),
		mk("BUTTON", btn, idUpdRollback, fontNormal),
	}
	upd.hStatus = mk("STATIC", ssLeft, 0, fontBig)
	upd.hNotes = mk("EDIT", wsBorder|wsVScroll|esMultiline|esAutoVScr|esReadOnly, 0, fontNormal)
	updateApplyLanguage()
	updateApplyTheme()
	updShowNotes()
	updEnable()
	updLayout()
}

func updateApplyLanguage() {
	setText(hUpdate, updateButtonText())
	if upd.hwnd == 0 {
		return
	}
	setText(upd.hwnd, T("upd.title")+" – Yggdrasill PDF")
	setText(upd.hTitle, T("upd.title"))
	setText(upd.hCurrent, T("upd.current", AppVersion))
	setText(upd.hInfo, T("upd.info"))
	setText(upd.btns[0], T("upd.check"))
	setText(upd.btns[1], T("upd.auto"))
	setText(upd.btns[2], T("upd.install"))
	setText(upd.btns[3], T("upd.close"))
	setText(upd.btns[4], T("upd.rollback"))
	setText(upd.hStatus, upd.status)
}

func updateApplyTheme() {
	if upd.hwnd == 0 {
		return
	}
	v := int32(0)
	if darkMode {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttr.Call(uintptr(upd.hwnd), 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttr.Call(uintptr(upd.hwnd), 19, uintptr(unsafe.Pointer(&v)), 4)
	}
	if darkMode {
		pSetWindowTheme.Call(uintptr(upd.hNotes), uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(uintptr(upd.hNotes), 0, 0)
	}
	pRedrawWindow.Call(uintptr(upd.hwnd), 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

func updSetStatus(t string) {
	upd.status = t
	if upd.hwnd != 0 {
		setText(upd.hStatus, t)
	}
}

func updShowNotes() {
	if upd.hwnd == 0 {
		return
	}
	notes := ""
	if latest != nil && latest.IsNewer() {
		notes = strings.ReplaceAll(strings.ReplaceAll(latest.Notes, "\r\n", "\n"), "\n", "\r\n")
	}
	setText(upd.hNotes, notes)
}

func updEnable() {
	if upd.hwnd == 0 {
		return
	}
	on := func(h windows.HWND, b bool) {
		v := uintptr(0)
		if b {
			v = 1
		}
		pEnableWindow.Call(uintptr(h), v)
	}
	on(upd.btns[0], !upd.working)
	on(upd.btns[2], !upd.working && latest != nil && latest.IsNewer())
	on(upd.btns[3], !upd.working)
	on(upd.btns[4], !upd.working)
}

func updLayout() {
	var r rect
	pGetClientRect.Call(uintptr(upd.hwnd), uintptr(unsafe.Pointer(&r)))
	W, H := r.Right, r.Bottom
	m := s(16)
	w := W - 2*m
	y := m
	move(upd.hTitle, m, y, w, s(30))
	y += s(34)
	move(upd.hCurrent, m, y, w, s(26))
	y += s(32)
	move(upd.hInfo, m, y, w, s(78))
	y += s(84)
	move(upd.btns[0], m, y, s(280), s(44))
	move(upd.btns[4], m+s(290), y, w-s(290), s(44))
	y += s(52)
	move(upd.btns[1], m, y, w, s(34))
	y += s(44)
	move(upd.hStatus, m, y, w, s(30))
	y += s(36)
	btnH := s(44)
	move(upd.hNotes, m, y, w, max(s(40), H-m-btnH-s(12)-y))
	move(upd.btns[3], W-m-s(150), H-m-btnH, s(150), btnH)
	move(upd.btns[2], W-m-s(150)-s(10)-s(260), H-m-btnH, s(260), btnH)
}

// installUpdate laster ned den nye versjonen, bytter ut programfila og starter på nytt.
func installUpdate() {
	if latest == nil || !latest.IsNewer() || upd.working || busy {
		return
	}
	installRelease(*latest, false)
}

// installRelease laster ned rel, bytter ut programfila og starter på nytt.
// back = true når brukeren går tilbake til en eldre versjon.
func installRelease(rel Release, back bool) {
	exe, err := os.Executable()
	if err != nil || rel.AssetURL == "" {
		openPath(UpdatePage)
		return
	}
	upd.working = true
	updEnable()
	updSetStatus(T("upd.downloading", 0))
	newFile := exe + ".new"
	go func() {
		err := DownloadUpdate(context.Background(), rel.AssetURL, rel.AssetSize, rel.AssetSHA, newFile, func(p int) {
			updPost(func() { updSetStatus(T("upd.downloading", p)) })
		})
		if err == nil {
			if err = ReplaceSelf(exe, newFile); err != nil {
				os.Remove(newFile)
			}
		}
		updPost(func() {
			upd.working = false
			updEnable()
			if err != nil {
				updSetStatus(T("st.failed"))
				var ue *UserError
				if os.IsPermission(err) || errors.Is(err, windows.ERROR_ACCESS_DENIED) {
					msgBoxOn(upd.hwnd, T("upd.noPermission"), mbOK|mbIconWarning)
					openPath(SafePage(rel.Page))
				} else if errors.As(err, &ue) {
					msgBoxOn(upd.hwnd, err.Error(), mbOK|mbIconWarning)
				} else {
					msgBoxOn(upd.hwnd, T("upd.failed"), mbOK|mbIconWarning)
				}
				return
			}
			if back {
				msgBoxOn(upd.hwnd, T("upd.rollbackDone", rel.Version()), mbOK|mbIconInfo)
			} else {
				msgBoxOn(upd.hwnd, T("upd.done", rel.Version()), mbOK|mbIconInfo)
			}
			cmd := exec.Command(exe)
			cmd.Dir = filepath.Dir(exe)
			if cmd.Start() == nil {
				pDestroyWindow.Call(uintptr(hwndMain))
			}
		})
	}()
}

func msgBoxOn(owner windows.HWND, t string, flags uintptr) uintptr {
	return themedBox(owner, t, flags)
}

func updateProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmSize:
		updLayout()
		pRedrawWindow.Call(uintptr(h), 0, 0, 0x0001|0x0004|0x0080)
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lp))
		mmi.MinTrackSize = point{s(560), s(560)}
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
		case idUpdCheck:
			checkForUpdates(true)
		case idUpdAuto:
			autoUpdate = !autoUpdate
			pInvalidateRect.Call(uintptr(upd.btns[1]), 0, 0)
			saveSettings()
		case idUpdInstall:
			installUpdate()
		case idUpdRollback:
			rollbackFlow()
		case idUpdClose:
			if !upd.working {
				pDestroyWindow.Call(uintptr(h))
			}
		}
		return 0
	case wmClose:
		if !upd.working {
			pDestroyWindow.Call(uintptr(h))
		}
		return 0
	case wmDestroy:
		upd.hwnd, upd.btns = 0, nil
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

// rollbackFlow: «Gå tilbake til en tidligere versjon…». Henter listen over
// publiserte versjoner fra GitHub, lar brukeren velge en eldre, advarer, og
// installerer den på samme trygge måte som en oppdatering (sjekksum kontrolleres).
func rollbackFlow() {
	if upd.working || busy {
		return
	}
	upd.working = true
	updSetStatus(T("upd.checking"))
	updEnable()
	go func() {
		all, err := ListReleases(context.Background(), ReleasesAPI, downloadPrefix)
		updPost(func() {
			upd.working = false
			updEnable()
			if err != nil {
				updSetStatus(T("upd.failed"))
				return
			}
			updSetStatus("")
			// Bare versjoner som selv har tilbakerulling, SHA-256-sjekk og innstillinger i AppData.
			var older []Release
			for _, r := range OlderReleases(all, AppVersion) {
				if CompareVersions(r.Tag, minRollbackVersion) >= 0 {
					older = append(older, r)
				}
			}
			if len(older) == 0 {
				msgBoxOn(upd.hwnd, T("upd.rollbackNone"), mbOK|mbIconInfo)
				return
			}
			items := make([]menuEntry, len(older))
			for i, r := range older {
				text := "Yggdrasill PDF " + r.Version()
				if r.Date != "" {
					text += "   ·   " + FormatDate(r.Date)
				}
				items[i] = menuEntry{id: idUpdRollMenu + i, text: text}
			}
			i := popupMenu(upd.btns[4], items) - idUpdRollMenu
			if i < 0 || i >= len(older) {
				return
			}
			if msgBoxOn(upd.hwnd, T("upd.rollbackAsk", older[i].Version()), mbYesNo|mbIconWarning) != idYes {
				return
			}
			installRelease(older[i], true)
		})
	}()
}

// minRollbackVersion er den eldste versjonen man kan gå tilbake til.
const minRollbackVersion = "1.9"
