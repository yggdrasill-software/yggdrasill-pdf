//go:build windows

package main

// Vinduet til Yggdrasill PDF, skrevet direkte mot Windows-API-et (ingen GUI-biblioteker).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pRegisterClassExW  = user32.NewProc("RegisterClassExW")
	pCreateWindowExW   = user32.NewProc("CreateWindowExW")
	pDefWindowProcW    = user32.NewProc("DefWindowProcW")
	pGetMessageW       = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessageW  = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW  = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage   = user32.NewProc("PostQuitMessage")
	pPostMessageW      = user32.NewProc("PostMessageW")
	pSendMessageW      = user32.NewProc("SendMessageW")
	pShowWindow        = user32.NewProc("ShowWindow")
	pUpdateWindow      = user32.NewProc("UpdateWindow")
	pMoveWindow        = user32.NewProc("MoveWindow")
	pGetClientRect     = user32.NewProc("GetClientRect")
	pEnableWindow      = user32.NewProc("EnableWindow")
	pSetWindowTextW    = user32.NewProc("SetWindowTextW")
	pGetWindowTextW    = user32.NewProc("GetWindowTextW")
	pGetWindowTextLen  = user32.NewProc("GetWindowTextLengthW")
	pMessageBoxW       = user32.NewProc("MessageBoxW")
	pLoadCursorW       = user32.NewProc("LoadCursorW")
	pSetCursor         = user32.NewProc("SetCursor")
	pLoadIconW         = user32.NewProc("LoadIconW")
	pGetSysColorBrush  = user32.NewProc("GetSysColorBrush")
	pGetDpiForSystem   = user32.NewProc("GetDpiForSystem")
	pSetFocus          = user32.NewProc("SetFocus")
	pSetForegroundWin  = user32.NewProc("SetForegroundWindow")
	pInvalidateRect    = user32.NewProc("InvalidateRect")
	pCreateFontW       = gdi32.NewProc("CreateFontW")
	pSetBkMode         = gdi32.NewProc("SetBkMode")
	pSetTextColor      = gdi32.NewProc("SetTextColor")
	pDragAcceptFiles   = shell32.NewProc("DragAcceptFiles")
	pDragQueryFileW    = shell32.NewProc("DragQueryFileW")
	pDragFinish        = shell32.NewProc("DragFinish")
	pShellExecuteW     = shell32.NewProc("ShellExecuteW")
	pGetOpenFileNameW  = comdlg32.NewProc("GetOpenFileNameW")
	pGetSaveFileNameW  = comdlg32.NewProc("GetSaveFileNameW")
	pGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
	pFillRect          = user32.NewProc("FillRect")
	pDrawTextW         = user32.NewProc("DrawTextW")
	pGetSysColor       = user32.NewProc("GetSysColor")
	pSelectObject      = gdi32.NewProc("SelectObject")
	pSetDIBitsToDevice = gdi32.NewProc("SetDIBitsToDevice")
	pOpenClipboard     = user32.NewProc("OpenClipboard")
	pCloseClipboard    = user32.NewProc("CloseClipboard")
	pEmptyClipboard    = user32.NewProc("EmptyClipboard")
	pSetClipboardData  = user32.NewProc("SetClipboardData")
	pGlobalAlloc       = kernel32.NewProc("GlobalAlloc")
	pGlobalLock        = kernel32.NewProc("GlobalLock")
	pGlobalUnlock      = kernel32.NewProc("GlobalUnlock")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x00010000
	wsVScroll          = 0x00200000
	wsClipChildren     = 0x02000000
	wsExClientEdge     = 0x00000200
	wsExAcceptFiles    = 0x00000010

	bsMultiline = 0x00002000
	bsPushBtn   = 0x00000000
	esAutoHScr  = 0x0080
	lbsNotify   = 0x0001
	lbsNoIntH   = 0x0100
	cbsDropList = 0x0003
	ssLeft      = 0x0000
	ssRight     = 0x0002

	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmSetFont        = 0x0030
	wmGetMinMaxInfo  = 0x0024
	wmCommand        = 0x0111
	wmCtlColorStatic = 0x0138
	wmDropFiles      = 0x0233
	wmApp            = 0x8000

	lbAddString    = 0x0180
	lbResetContent = 0x0184
	lbSetCurSel    = 0x0186
	lbGetCurSel    = 0x0188
	lbSetItemH     = 0x01A0
	lbnDblClk      = 2

	cbAddString    = 0x0143
	cbGetCurSel    = 0x0147
	cbResetContent = 0x014B
	cbSetCurSel    = 0x014E
	cbnSelChange   = 1

	swShow = 5

	mbOK          = 0x0
	mbYesNo       = 0x4
	mbIconInfo    = 0x40
	mbIconWarning = 0x30
	mbIconQuest   = 0x20
	idYes         = 6

	ofnAllowMulti    = 0x00000200
	ofnExplorer      = 0x00080000
	ofnFileMustExist = 0x00001000
	ofnPathMustExist = 0x00000800
	ofnOverwrite     = 0x00000002
	ofnNoChangeDir   = 0x00000008

	cbsOwnerDraw  = 0x0010
	cbsHasStrings = 0x0200
	wmMeasureItem = 0x002C
	wmDrawItem    = 0x002B
	odsSelected   = 0x0001

	dtLeft       = 0x0000
	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtNoPrefix   = 0x0800

	colorWindow        = 5
	colorWindowText    = 8
	colorHighlight     = 13
	colorHighlightText = 14
	idcArrow           = 32512
	idcWait            = 32514
)

// Kontroll-ID-er
const (
	idList = 100 + iota
	idAdd
	idUp
	idDown
	idRemove
	idClear
	idPages
	idRotate
	idMerge
	idImages
	idCompress
	idSplit
	idExtract
	idDelete
	idRotateBtn
	idHelp
	idLang
	idTheme
	idRead
	idZip
	idNoCompress
	idFeedback
	idUpdate
	idAbout
	idLibraries
	idSettings
	idShare
	idPassword
	idAddToLib
	idRememberList
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type point struct{ X, Y int32 }

type msgT struct {
	Hwnd    windows.HWND
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type rect struct{ Left, Top, Right, Bottom int32 }

type minMaxInfo struct {
	Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize point
}

type openFileName struct {
	StructSize    uint32
	Owner         windows.HWND
	Instance      windows.Handle
	Filter        *uint16
	CustomFilter  *uint16
	MaxCustFilter uint32
	FilterIndex   uint32
	File          *uint16
	MaxFile       uint32
	FileTitle     *uint16
	MaxFileTitle  uint32
	InitialDir    *uint16
	Title         *uint16
	Flags         uint32
	FileOffset    uint16
	FileExtension uint16
	DefExt        *uint16
	CustData      uintptr
	FnHook        uintptr
	TemplateName  *uint16
	PvReserved    uintptr
	DwReserved    uint32
	FlagsEx       uint32
}

// ---------- Tilstand ----------

type item struct {
	path  string
	pages int    // 0 for bilder
	note  string // tekstnøkkel, f.eks. "note.password"
}

// translated er en kontroll med tekst som må byttes når språket endres.
type translated struct {
	h   windows.HWND
	key string
}

var (
	hwndMain                       windows.HWND
	hList, hPages, hRotate, hStat  windows.HWND
	hTitle, hHint, hPagesLbl       windows.HWND
	hShare, hHelp, hRememberList   windows.HWND
	hPagesHelp, hRotLbl            windows.HWND
	hLangLbl, hLang                windows.HWND
	sideBtns, actionBtns           []windows.HWND
	texts                          []translated
	fontTitle, fontBig, fontNormal uintptr
	dpi                            = 96
	items                          []item
	busy                           bool
	lastMade                       string                 // fila (eller mappen) som sist ble laget, til «Zip-fil»
	zipPath                        string                 // YggdrasillZip.exe valgt av brukeren (lagres i ini-fila)
	zipNoCompress                  bool                   // «Ikke komprimer PDF først» er huket av
	doneCh                         = make(chan func(), 1) // kjøres i GUI-tråden når en jobb er ferdig
)

func s(v int) int32 { return int32(v * dpi / 96) }

func u16(str string) *uint16 {
	p, _ := windows.UTF16PtrFromString(str)
	return p
}

func send(h windows.HWND, msg uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(uintptr(h), uintptr(msg), w, l)
	return r
}

func runGUI(initial []string) {
	runtime.LockOSThread()
	loadSettings()
	// Krasjer programmet, skriver Go feilen hit (bare lokalt). Neste gang tilbys den sendt.
	settingsFile, _ := settingsLocations()
	prevCrash := startCrashCapture(crashFile(filepath.Dir(settingsFile), "YggdrasillPDF"))

	if r, _, _ := pGetDpiForSystem.Call(); r != 0 {
		dpi = int(r)
	}

	inst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP")))) // fra winres
	if icon == 0 {
		icon, _, _ = pLoadIconW.Call(inst, 1)
	}
	bgBrush, _, _ := pGetSysColorBrush.Call(colorWindow)

	cls := u16("YggdrasillPDF")
	wc := wndClassEx{
		WndProc:    syscall.NewCallback(wndProc),
		Instance:   windows.Handle(inst),
		Icon:       windows.Handle(icon),
		IconSm:     windows.Handle(icon),
		Cursor:     windows.Handle(cursor),
		Background: windows.Handle(bgBrush),
		ClassName:  cls,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	fontTitle = mkFont(30, 700)
	fontBig = mkFont(19, 600)
	fontNormal = mkFont(17, 400)

	h, _, _ := pCreateWindowExW.Call(wsExAcceptFiles, uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16("Yggdrasill PDF"))), wsOverlappedWindow|wsClipChildren,
		0x80000000, 0x80000000, uintptr(s(1180)), uintptr(s(760)), 0, 0, inst, 0)
	hwndMain = windows.HWND(h)
	createControls(inst)
	applyLanguage()
	applyTheme()
	pDragAcceptFiles.Call(h, 1)

	if rememberList { // «Husk lista til neste gang»
		restoreWorkList()
	}
	listReady = true
	addFiles(initial)
	layout()
	pShowWindow.Call(h, swShow)
	pUpdateWindow.Call(h)
	// Startet med én PDF (f.eks. «Åpne med» eller dobbeltklikk på en PDF): vis den med en gang.
	if len(initial) == 1 && IsPDF(initial[0]) {
		openViewer(initial[0])
	}
	startupUpdate()
	if prevCrash != "" {
		offerCrashReport(prevCrash)
	}
	// Er programmet flyttet, pekes standardprogram-registreringen og snarveiene hit.
	refreshAppSetup(pdfIdentity())
	// Oppdatert siden sist: «Hva er nytt» én gang (ikke ved aller første start).
	newsAtStartup()
	// Første gang (og ikke startet med en fil): velkomstvinduet med de viktigste valgene.
	if !setupDone && len(initial) == 0 {
		if !settingsFound { // helt ny bruker: anbefalt valg er på (kan slås av i vinduet)
			autoUpdate = true
			saveSettings()
		}
		openWelcome()
	}

	var m msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if d, _, _ := pIsDialogMessageW.Call(h, uintptr(unsafe.Pointer(&m))); d != 0 {
			continue
		}
		if fb.hwnd != 0 { // Tab, Enter og Esc i tilbakemeldingsvinduet
			if d, _, _ := pIsDialogMessageW.Call(uintptr(fb.hwnd), uintptr(unsafe.Pointer(&m))); d != 0 {
				continue
			}
		}
		if upd.hwnd != 0 { // og i oppdateringsvinduet
			if d, _, _ := pIsDialogMessageW.Call(uintptr(upd.hwnd), uintptr(unsafe.Pointer(&m))); d != 0 {
				continue
			}
		}
		if sets.hwnd != 0 { // og i Innstillinger
			if d, _, _ := pIsDialogMessageW.Call(uintptr(sets.hwnd), uintptr(unsafe.Pointer(&m))); d != 0 {
				continue
			}
		}
		if about.hwnd != 0 { // og i Om-vinduet
			if d, _, _ := pIsDialogMessageW.Call(uintptr(about.hwnd), uintptr(unsafe.Pointer(&m))); d != 0 {
				continue
			}
		}
		if news.hwnd != 0 { // og i «Hva er nytt»
			if d, _, _ := pIsDialogMessageW.Call(uintptr(news.hwnd), uintptr(unsafe.Pointer(&m))); d != 0 {
				continue
			}
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func mkFont(px int, weight int) uintptr {
	f, _, _ := pCreateFontW.Call(uintptr(-s(px)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(u16("Segoe UI"))))
	return f
}

// ctl lager en kontroll. Er key ikke tom, hentes teksten fra oversettelsene og
// byttes automatisk når språket endres.
func ctl(inst uintptr, class, key string, style uintptr, id int, font uintptr) windows.HWND {
	ex := uintptr(0)
	if class == "LISTBOX" || class == "EDIT" {
		ex = wsExClientEdge
	}
	h, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
		wsChild|wsVisible|style, 0, 0, 10, 10, uintptr(hwndMain), uintptr(id), inst, 0)
	hw := windows.HWND(h)
	send(hw, wmSetFont, font, 1)
	if key != "" {
		texts = append(texts, translated{hw, key})
	}
	return hw
}

func createControls(inst uintptr) {
	hTitle = ctl(inst, "STATIC", "", ssLeft, 0, fontTitle)
	setText(hTitle, "Yggdrasill PDF")
	hTheme = ctl(inst, "BUTTON", "", wsTabStop|bsOwnerDrawBtn, idTheme, fontNormal)
	hFeedback = ctl(inst, "BUTTON", "btn.feedback", wsTabStop|bsOwnerDrawBtn, idFeedback, fontNormal)
	hLangLbl = ctl(inst, "STATIC", "ui.language", ssRight, 0, fontNormal)
	// Språkvelgeren tegnes av oss selv (owner-draw) for å kunne vise flagg.
	hLang = ctl(inst, "COMBOBOX", "", wsTabStop|cbsDropList|wsVScroll|cbsOwnerDraw|cbsHasStrings, idLang, fontNormal)
	for _, l := range languages {
		send(hLang, cbAddString, 0, uintptr(unsafe.Pointer(u16(l.Name))))
	}
	hHint = ctl(inst, "STATIC", "ui.hint", ssLeft, 0, fontNormal)
	hList = ctl(inst, "LISTBOX", "", wsTabStop|wsVScroll|lbsNotify|lbsNoIntH, idList, fontNormal)
	send(hList, lbSetItemH, 0, uintptr(s(28)))

	sideBtns = []windows.HWND{
		ctl(inst, "BUTTON", "btn.add", wsTabStop|bsOwnerDrawBtn, idAdd, fontBig),
		ctl(inst, "BUTTON", "btn.read", wsTabStop|bsOwnerDrawBtn, idRead, fontBig),
		ctl(inst, "BUTTON", "btn.libraries", wsTabStop|bsOwnerDrawBtn, idLibraries, fontBig),
		ctl(inst, "BUTTON", "btn.up", wsTabStop|bsOwnerDrawBtn, idUp, fontNormal),
		ctl(inst, "BUTTON", "btn.down", wsTabStop|bsOwnerDrawBtn, idDown, fontNormal),
		ctl(inst, "BUTTON", "btn.remove", wsTabStop|bsOwnerDrawBtn, idRemove, fontNormal),
		ctl(inst, "BUTTON", "btn.clear", wsTabStop|bsOwnerDrawBtn, idClear, fontNormal),
		// «📚 Legg i bibliotek ▾»: PDF-ene i listen til et bibliotek (eller et nytt).
		ctl(inst, "BUTTON", "btn.addToLib", wsTabStop|bsOwnerDrawBtn, idAddToLib, fontNormal),
	}

	hPagesLbl = ctl(inst, "STATIC", "ui.pages", ssRight, 0, fontBig)
	hPages = ctl(inst, "EDIT", "", wsTabStop|esAutoHScr, idPages, fontBig)
	hPagesHelp = ctl(inst, "STATIC", "ui.pagesHelp", ssLeft, 0, fontNormal)
	hRotLbl = ctl(inst, "STATIC", "ui.rotate", ssRight, 0, fontBig)
	hRotate = ctl(inst, "COMBOBOX", "", wsTabStop|cbsDropList|wsVScroll|cbsOwnerDraw|cbsHasStrings, idRotate, fontNormal)

	big := uintptr(wsTabStop | bsOwnerDrawBtn)
	actionBtns = []windows.HWND{
		ctl(inst, "BUTTON", "act.merge", big, idMerge, fontBig),
		ctl(inst, "BUTTON", "act.images", big, idImages, fontBig),
		ctl(inst, "BUTTON", "act.compress", big, idCompress, fontBig),
		ctl(inst, "BUTTON", "act.split", big, idSplit, fontBig),
		ctl(inst, "BUTTON", "act.zip", big, idZip, fontBig),
		ctl(inst, "BUTTON", "act.extract", big, idExtract, fontBig),
		ctl(inst, "BUTTON", "act.delete", big, idDelete, fontBig),
		ctl(inst, "BUTTON", "act.rotate", big, idRotateBtn, fontBig),
		// «🔒 Passord – sett eller fjern» (Hjelp ligger nå nede ved «Del» og «Om»).
		ctl(inst, "BUTTON", "act.password", big, idPassword, fontBig),
		// «⚙ Innstillinger» på den ledige plassen (der ligger bl.a. «Ikke komprimer PDF først»).
		ctl(inst, "BUTTON", "btn.settings", big, idSettings, fontBig),
	}
	hStat = ctl(inst, "STATIC", "", ssLeft, 0, fontNormal)
	// Teksten settes av updateButtonText (den viser ny versjon når det finnes en).
	hUpdate = ctl(inst, "BUTTON", "", wsTabStop|bsOwnerDrawBtn, idUpdate, fontNormal)
	hAbout = ctl(inst, "BUTTON", "about.btn", wsTabStop|bsOwnerDrawBtn, idAbout, fontNormal)
	// «Del ▾»: fila som er valgt i listen, ellers den som nettopp ble laget.
	hShare = ctl(inst, "BUTTON", "view.share", wsTabStop|bsOwnerDrawBtn, idShare, fontNormal)
	hHelp = ctl(inst, "BUTTON", "", wsTabStop|bsOwnerDrawBtn, idHelp, fontNormal)
	createProgress(inst)
	hRememberList = ctl(inst, "BUTTON", "list.remember", wsTabStop|bsOwnerDrawBtn, idRememberList, fontNormal)
}

// applyLanguage setter alle tekster i vinduet på nytt etter valgt språk.
func applyLanguage() {
	for _, t := range texts {
		setText(t.h, T(t.key))
	}
	send(hLang, cbSetCurSel, uintptr(curLang), 0)

	rot := int(int32(send(hRotate, cbGetCurSel, 0, 0)))
	if rot < 0 {
		rot = 0
	}
	send(hRotate, cbResetContent, 0, 0)
	for _, k := range []string{"rot.cw", "rot.180", "rot.ccw"} {
		send(hRotate, cbAddString, 0, uintptr(unsafe.Pointer(u16(T(k)))))
	}
	send(hRotate, cbSetCurSel, uintptr(rot), 0)

	refreshList(curSel())
	status(T("st.ready"))
	setText(hTheme, themeButtonText())
	// «? Hjelp»: første linje av hjelpeknappens tekst (samme ord på alle språk).
	setText(hHelp, "?  "+strings.SplitN(T("act.help"), "\n", 2)[0])
	viewerApplyLanguage()
	feedbackApplyLanguage()
	updateApplyLanguage()
	aboutApplyLanguage()
	newsApplyLanguage()
	settingsApplyLanguage()
	pInvalidateRect.Call(uintptr(hwndMain), 0, 1)
}

func move(h windows.HWND, x, y, w, hh int32) {
	pMoveWindow.Call(uintptr(h), uintptr(x), uintptr(y), uintptr(w), uintptr(hh), 1)
}

func layout() {
	var r rect
	pGetClientRect.Call(uintptr(hwndMain), uintptr(unsafe.Pointer(&r)))
	W, H := r.Right, r.Bottom
	m := s(16)
	y := s(10)
	langW := s(200)
	move(hLang, W-m-langW, y+s(8), langW, s(600)) // plass til alle 18 språkene uten mye rulling
	move(hLangLbl, W-m-langW-s(130), y+s(12), s(122), s(28))
	themeW := s(190)
	move(hTheme, W-m-langW-s(140)-themeW, y+s(6), themeW, s(40))
	fbW := s(190)
	move(hFeedback, W-m-langW-s(150)-themeW-fbW, y+s(6), fbW, s(40))
	move(hTitle, m, y, W-2*m-langW-s(160)-themeW-fbW, s(44))
	y += s(46)
	move(hHint, m, y, W-2*m, s(50))
	y += s(54)

	statusH := s(50)
	btnH := s(78)
	optH := s(38)
	gap := s(10)
	bottom := H - m - statusH - s(8) - 2*btnH - gap - s(12) - optH - s(12)

	sideW := s(230)
	listW := W - 3*m - sideW
	listH := bottom - y - s(40) // plass til «Husk lista til neste gang» under lista
	move(hList, m, y, listW, listH)
	move(hRememberList, m-s(10), y+listH+s(2), listW+s(10), s(36))
	sy := y
	// Små vinduer: krymp de små knappene så de ikke går ned i «Roter»-feltet.
	// «Flytt opp» og «Flytt ned» står ved siden av hverandre, så det blir plass til
	// «Legg i bibliotek ▾» nederst.
	rows := int32(len(sideBtns) - 1)
	smallH := min(s(42), max(s(30), (bottom-y-3*s(48)-(rows-1)*s(8))/(rows-3)))
	for i, b := range sideBtns {
		bh := smallH
		if i <= 2 { // Legg til, Les og Biblioteker er store
			bh = s(48)
		}
		switch i {
		case 3: // Flytt opp (venstre halvdel)
			move(b, W-m-sideW, sy, (sideW-s(8))/2, bh)
			continue
		case 4: // Flytt ned (høyre halvdel)
			move(b, W-m-sideW+(sideW+s(8))/2, sy, (sideW-s(8))/2, bh)
		default:
			move(b, W-m-sideW, sy, sideW, bh)
		}
		sy += bh + s(8)
	}

	y = bottom + s(12)
	lblW := s(120)
	move(hPagesLbl, m, y+s(5), lblW, s(30))
	move(hPages, m+lblW+s(8), y, s(200), optH)
	helpX := m + lblW + s(218)
	rotX := W - m - s(330)
	move(hPagesHelp, helpX, y+s(8), rotX-helpX-s(8), s(26))
	move(hRotLbl, rotX, y+s(5), lblW, s(30))
	move(hRotate, rotX+lblW+s(8), y+s(2), s(202), s(300))

	y += optH + s(12)
	// To rader med fem knapper (den siste plassen står tom).
	const cols = 5
	bw := (W - 2*m - (cols-1)*gap) / cols
	for i, b := range actionBtns {
		row, col := int32(i/cols), int32(i%cols)
		move(b, m+col*(bw+gap), y+row*(btnH+gap), bw, btnH)
	}
	y += 2*btnH + gap + s(8)
	updW := s(300)
	aboutW := s(180)
	shareW := s(140)
	helpW := s(130)
	move(hStat, m, y, W-2*m-updW-aboutW-shareW-helpW-s(40), statusH)
	move(hProg, m, y+statusH-s(8), W-2*m-updW-aboutW-shareW-helpW-s(40), s(6)) // fremdrift under statusteksten
	move(hHelp, W-m-updW-s(30)-aboutW-shareW-helpW, y+s(2), helpW, s(40))
	move(hShare, W-m-updW-s(20)-aboutW-shareW, y+s(2), shareW, s(40))
	move(hAbout, W-m-updW-s(10)-aboutW, y+s(2), aboutW, s(40))
	move(hUpdate, W-m-updW, y+s(2), updW, s(40))
}

func wndProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmSize:
		layout()
		// Tegn alt på nytt, så det ikke blir liggende rester av knapper som har flyttet seg.
		pRedrawWindow.Call(uintptr(h), 0, 0, 0x0001|0x0004|0x0080) // INVALIDATE|ERASE|ALLCHILDREN
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lp))
		mmi.MinTrackSize = point{s(1080), s(720)}
		return 0
	case wmMeasureItem:
		mi := (*measureItem)(unsafe.Pointer(lp))
		if mi.CtlID == idLang || mi.CtlID == idRotate {
			mi.ItemHeight = uint32(s(30))
			return 1
		}
	case wmDrawItem:
		di := (*drawItem)(unsafe.Pointer(lp))
		switch {
		case di.CtlType == odtButton:
			drawButton(di)
			return 1
		case di.CtlID == idLang || di.CtlID == idRotate:
			drawComboItem(di)
			return 1
		case di.CtlID == idProgress:
			drawProgress(di)
			return 1
		}
	case wmTimer:
		if wp == timerProgress {
			progressTick()
			return 0
		}
	case wmCtlColorStatic, wmCtlColorEdit, wmCtlColorListBox:
		return ctlColor(msg, wp)
	case wmEraseBkgnd:
		eraseBackground(wp)
		return 1
	case wmSetCursor:
		trackHover(windows.HWND(wp))
	case wmDropFiles:
		paths := droppedFiles(wp)
		pSetForegroundWin.Call(uintptr(h))
		if !busy {
			addFiles(paths)
		}
		return 0
	case wmCommand:
		id := int(wp & 0xFFFF)
		code := int(wp >> 16 & 0xFFFF)
		if busy {
			return 0
		}
		onCommand(id, code)
		return 0
	case wmUpdate:
		runUpdateResults()
		return 0
	case wmApp:
		busy = false
		enableAll(true)
		select {
		case f := <-doneCh:
			f()
		default:
		}
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

// droppedFiles henter filnavnene fra en dra-og-slipp-melding.
func droppedFiles(drop uintptr) []string {
	var paths []string
	n, _, _ := pDragQueryFileW.Call(drop, 0xFFFFFFFF, 0, 0)
	for i := uintptr(0); i < n; i++ {
		l, _, _ := pDragQueryFileW.Call(drop, i, 0, 0)
		buf := make([]uint16, l+1)
		pDragQueryFileW.Call(drop, i, uintptr(unsafe.Pointer(&buf[0])), l+1)
		paths = append(paths, windows.UTF16ToString(buf))
	}
	pDragFinish.Call(drop)
	return paths
}

// ---------- Språkvalg ----------

type measureItem struct {
	CtlType, CtlID, ItemID, ItemWidth, ItemHeight uint32
	ItemData                                      uintptr
}

type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	HwndItem                                      windows.HWND
	HDC                                           uintptr
	RcItem                                        rect
	ItemData                                      uintptr
}

type bitmapInfoHeader struct {
	Size                         uint32
	Width, Height                int32
	Planes, BitCount             uint16
	Compression, SizeImage       uint32
	XPelsPerMeter, YPelsPerMeter int32
	ClrUsed, ClrImportant        uint32
	_                            [4]byte // plass til én (ubrukt) fargetabell-oppføring
}

// flagCache holder ferdig tegnede flagg i Windows' pikselformat (BGRA).
var flagCache = map[string][]byte{}

func flagPixels(code string, w, h int) []byte {
	if b, ok := flagCache[code]; ok {
		return b
	}
	img := FlagImage(code, w, h)
	b := make([]byte, len(img.Pix))
	for i := 0; i < len(b); i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], 0xFF
	}
	flagCache[code] = b
	return b
}

// drawLangItem tegner én linje i språkvelgeren: flagg + navnet på språket.
func drawComboItem(di *drawItem) {
	i := int(int32(di.ItemID))
	if i < 0 {
		i = int(int32(send(di.HwndItem, cbGetCurSel, 0, 0)))
	}
	r := di.RcItem
	brush, fg := brushField, uintptr(pal.text)
	if di.ItemState&odsSelected != 0 {
		brush, _, _ = pGetSysColorBrush.Call(colorHighlight)
		fg, _, _ = pGetSysColor.Call(colorHighlightText)
	}
	pFillRect.Call(di.HDC, uintptr(unsafe.Pointer(&r)), brush)
	pSetTextColor.Call(di.HDC, fg)
	pSetBkMode.Call(di.HDC, 1)
	old, _, _ := pSelectObject.Call(di.HDC, fontNormal)
	defer pSelectObject.Call(di.HDC, old)

	if di.HwndItem == hRotate {
		if i < 0 {
			return
		}
		n := int(int32(send(hRotate, 0x0149, uintptr(i), 0))) // CB_GETLBTEXTLEN
		if n <= 0 {
			return
		}
		buf := make([]uint16, n+1)
		send(hRotate, 0x0148, uintptr(i), uintptr(unsafe.Pointer(&buf[0]))) // CB_GETLBTEXT
		tr := rect{r.Left + s(6), r.Top, r.Right, r.Bottom}
		pDrawTextW.Call(di.HDC, uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(unsafe.Pointer(&tr)),
			dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
		return
	}
	if i < 0 || i >= len(languages) {
		return
	}

	fw, fh := int(s(30)), int(s(20))
	px := flagPixels(languages[i].Code, fw, fh)
	bih := bitmapInfoHeader{Width: int32(fw), Height: -int32(fh), Planes: 1, BitCount: 32}
	bih.Size = 40
	x := r.Left + s(6)
	y := r.Top + (r.Bottom-r.Top-int32(fh))/2
	pSetDIBitsToDevice.Call(di.HDC, uintptr(x), uintptr(y), uintptr(fw), uintptr(fh), 0, 0, 0, uintptr(fh),
		uintptr(unsafe.Pointer(&px[0])), uintptr(unsafe.Pointer(&bih)), 0)

	tr := rect{x + int32(fw) + s(10), r.Top, r.Right, r.Bottom}
	name := utf16.Encode([]rune(languages[i].Name))
	pDrawTextW.Call(di.HDC, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), uintptr(unsafe.Pointer(&tr)),
		dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
}

// settingsLocations gir fila innstillingene lagres i (%APPDATA%\Yggdrasill\YggdrasillPDF.ini)
// og stedene eldre utgaver brukte (bl.a. ved siden av programmet).
func settingsLocations() (string, []string) {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	ad := os.Getenv("APPDATA")
	return SettingsFile(ad, exeDir), LegacySettingsFiles(ad, exeDir)
}

// loadSettings leser lagrede valg (språk og lys/mørk modus). Første gang finnes
// ingen fil: da blir det engelsk og lys modus, og brukeren velger selv.
// Ligger det en gammel ini-fil ved siden av programmet, flyttes valgene til
// %APPDATA%\Yggdrasill og den gamle fila slettes.
func loadSettings() {
	file, legacy := settingsLocations()
	st, found := ReadSettingsMigrating(file, legacy)
	settingsFound = found
	if !found || !SetLanguage(st.Language) {
		SetLanguage(DefaultLanguage)
	}
	if !found {
		return
	}
	seenVersion = st.SeenVersion
	pwWarned = st.PwWarned
	rememberList = st.RememberList
	darkMode = st.Dark
	zipPath = st.ZipPath
	zipNoCompress = st.ZipNoCompress
	autoUpdate = st.AutoUpdate
	panelHidden, panelTab = st.PanelHidden, st.PanelTab
	setupDone = st.SetupDone
}

func saveSettings() {
	content := []byte(FormatSettings(Settings{Language: CurrentLanguage(), Dark: darkMode, ZipPath: zipPath, ZipNoCompress: zipNoCompress, AutoUpdate: autoUpdate,
		PanelHidden: panelHidden, PanelTab: panelTab, SetupDone: setupDone, SeenVersion: seenVersion, PwWarned: pwWarned, RememberList: rememberList}))
	file, _ := settingsLocations()
	os.MkdirAll(filepath.Dir(file), 0o755)
	os.WriteFile(file, content, 0o644)
}

// ---------- Listen ----------

func addFiles(paths []string) {
	added, skipped := 0, 0
	setCursor(idcWait)
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			// En mappe: ta med PDF-er og bilder som ligger rett i den.
			entries, _ := os.ReadDir(p)
			for _, e := range entries {
				fp := filepath.Join(p, e.Name())
				if !e.IsDir() && (IsPDF(fp) || IsImage(fp)) {
					addOne(fp)
					added++
				}
			}
			continue
		}
		if IsPDF(p) || IsImage(p) {
			addOne(p)
			added++
		} else if p != "" {
			skipped++
		}
	}
	setCursor(idcArrow)
	refreshList(len(items) - 1)
	switch {
	case skipped > 0 && added == 0:
		status(T("st.onlySupported"))
	case skipped > 0:
		status(T("st.addedSkipped", N("count.files", added), N("count.files", skipped)))
	case added > 0:
		status(T("st.added", N("count.files", added), len(items)))
	}
}

func addOne(p string) {
	it := item{path: p}
	if IsPDF(p) {
		if !restoringList { // fra «Husk lista»: ikke spør om passord ved oppstart
			unlockPDF(hwndMain, p) // passordbeskyttet: spør om passordet
		} else {
			rememberedPassword(p) // et lagret passord brukes hvis brukeren har bedt om det
		}
		n, err := PageCount(p)
		if err != nil {
			if FriendlyError(err) == T("err.passwordNeeded") {
				it.note = "note.password"
			} else {
				it.note = "note.unreadable"
			}
		}
		it.pages = n
	}
	items = append(items, it)
}

func label(i int, it item) string {
	name := filepath.Base(it.path)
	kind := T("kind.pdf")
	info := ""
	switch {
	case IsImage(it.path):
		kind = T("kind.image")
	case it.note != "":
		info = "  –  " + T(it.note)
	default:
		info = "  –  " + N("count.pages", it.pages)
	}
	return fmt.Sprintf("%d.  [%s]  %s%s      (%s)", i+1, kind, name, info, filepath.Dir(it.path))
}

func refreshList(sel int) {
	saveWorkList()
	send(hList, lbResetContent, 0, 0)
	for i, it := range items {
		send(hList, lbAddString, 0, uintptr(unsafe.Pointer(u16(label(i, it)))))
	}
	if sel >= 0 && sel < len(items) {
		send(hList, lbSetCurSel, uintptr(sel), 0)
	}
}

func curSel() int {
	r := int(int32(send(hList, lbGetCurSel, 0, 0)))
	if r < 0 || r >= len(items) {
		return -1
	}
	return r
}

// selectedPDF finner PDF-en brukeren vil jobbe med: den som er valgt, eller den
// eneste PDF-en i listen.
func selectedPDF() (string, bool) {
	if i := curSel(); i >= 0 {
		if IsPDF(items[i].path) {
			return items[i].path, true
		}
		warn(T("sel.isImage"))
		return "", false
	}
	var pdfs []string
	for _, it := range items {
		if IsPDF(it.path) {
			pdfs = append(pdfs, it.path)
		}
	}
	switch len(pdfs) {
	case 0:
		warn(T("sel.none"))
	case 1:
		return pdfs[0], true
	default:
		warn(T("sel.many"))
	}
	return "", false
}

func pagesText() string {
	n, _, _ := pGetWindowTextLen.Call(uintptr(hPages))
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(hPages), uintptr(unsafe.Pointer(&buf[0])), n+1)
	return strings.TrimSpace(windows.UTF16ToString(buf))
}

func needPages(key string) (string, bool) {
	p := pagesText()
	if p == "" {
		warn(T(key))
		pSetFocus.Call(uintptr(hPages))
		return "", false
	}
	return p, true
}

// ---------- Knapper ----------

func onCommand(id, code int) {
	switch id {
	case idLang:
		if code == cbnSelChange {
			if i := int(int32(send(hLang, cbGetCurSel, 0, 0))); i >= 0 && i < len(languages) {
				SetLanguage(languages[i].Code)
				applyLanguage()
				saveSettings()
			}
		}
	case idAdd:
		addFiles(openDialogFor(hwndMain, false))
	case idUp, idDown:
		i := curSel()
		j := i - 1
		if id == idDown {
			j = i + 1
		}
		if i < 0 || j < 0 || j >= len(items) {
			return
		}
		items[i], items[j] = items[j], items[i]
		refreshList(j)
	case idRemove:
		if i := curSel(); i >= 0 {
			items = append(items[:i], items[i+1:]...)
			if i >= len(items) {
				i = len(items) - 1
			}
			refreshList(i)
		}
	case idClear:
		items = nil
		refreshList(-1)
		status(T("st.cleared"))
	case idList:
		if code == lbnDblClk {
			if i := curSel(); i >= 0 {
				if IsPDF(items[i].path) {
					openViewer(items[i].path)
				} else {
					openPath(items[i].path)
				}
			}
		}
	case idRead:
		if p, ok := selectedPDF(); ok {
			openViewer(p)
		} else if len(items) == 0 {
			openViewer("")
		}
	case idSettings:
		openSettings()
	case idShare:
		shareMainMenu()
	case idPassword:
		passwordMenu()
	case idAddToLib:
		addListToLibrary()
	case idRememberList:
		rememberList = !rememberList
		saveSettings()
		saveWorkList()
		pInvalidateRect.Call(uintptr(hRememberList), 0, 0)
	case idLibraries:
		openViewer("")
		panelShowTab(tabLibrary)
	case idMerge:
		doMerge()
	case idImages:
		doImages()
	case idCompress:
		doCompress()
	case idSplit:
		doSplit()
	case idExtract:
		doExtract()
	case idDelete:
		doDelete()
	case idRotateBtn:
		doRotate()
	case idZip:
		doZip()
	case idFeedback:
		openFeedback()
	case idAbout:
		openAbout()
	case idUpdate:
		openUpdates()
		// Brukeren ba selv om å se etter: spør GitHub (med mindre vi allerede vet om en ny versjon).
		if latest == nil || !latest.IsNewer() {
			checkForUpdates(true)
		}
	case idNoCompress:
		zipNoCompress = !zipNoCompress
		pInvalidateRect.Call(uintptr(actionBtns[len(actionBtns)-1]), 0, 0)
		saveSettings()
	case idTheme:
		darkMode = !darkMode
		applyTheme()
		saveSettings()
	case idHelp:
		info(T("help") + "\n\n" + T("help.read") + "\n\n" + T("help.zip"))
	}
}

func doMerge() {
	if len(items) < 2 {
		warn(T("merge.needTwoLong"))
		return
	}
	var in []string
	for _, it := range items {
		in = append(in, it.path)
	}
	out := saveDialog(T("dlg.merge"), UniquePath(filepath.Dir(in[0]), T("name.merged"), ".pdf"))
	if out == "" {
		return
	}
	files := N("count.files", len(in))
	run(T("work.merge", files), func() (string, error) {
		return T("done.merge", files), Merge(in, out)
	}, out)
}

func doImages() {
	var imgs []string
	for _, it := range items {
		if IsImage(it.path) {
			imgs = append(imgs, it.path)
		}
	}
	if len(imgs) == 0 {
		warn(T("images.noneLong"))
		return
	}
	base := T("name.images")
	if len(imgs) == 1 {
		base = strings.TrimSuffix(filepath.Base(imgs[0]), filepath.Ext(imgs[0]))
	}
	out := saveDialog(T("dlg.images"), UniquePath(filepath.Dir(imgs[0]), base, ".pdf"))
	if out == "" {
		return
	}
	run(T("work.images", N("count.images", len(imgs))), func() (string, error) {
		return T("done.images", N("count.pages", len(imgs))), ImagesToPDF(imgs, out)
	}, out)
}

func doCompress() {
	in, ok := selectedPDF()
	if !ok {
		return
	}
	out := saveDialog(T("dlg.compress"), SuggestName(in, T("suffix.compressed")))
	if out == "" {
		return
	}
	run(T("work.compress"), func() (string, error) {
		res, err := Compress(in, out)
		if err != nil {
			return "", err
		}
		saved := 100 - res.After*100/res.Before
		return T("done.compress", saved, size(res.Before), size(res.After)), nil
	}, out)
}

func size(b int64) string {
	switch {
	case b >= 1<<20:
		return strings.Replace(fmt.Sprintf("%.1f MB", float64(b)/(1<<20)), ".", T("decimal"), 1)
	case b >= 1<<10:
		return fmt.Sprintf("%d kB", b>>10)
	}
	return fmt.Sprintf("%d B", b)
}

func doSplit() {
	in, ok := selectedPDF()
	if !ok {
		return
	}
	base := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
	outDir := UniquePath(filepath.Dir(in), base+" ("+T("suffix.pagesFolder")+")", "")
	run(T("work.split"), func() (string, error) {
		files, err := SplitPages(in, outDir)
		if err != nil {
			os.RemoveAll(outDir)
			return "", err
		}
		return T("done.split", N("count.files", len(files)), filepath.Base(outDir)), nil
	}, outDir)
}

func doExtract() {
	in, ok := selectedPDF()
	if !ok {
		return
	}
	spec, ok := needPages("need.extract")
	if !ok {
		return
	}
	if !checkPages(in, spec) {
		return
	}
	out := saveDialog(T("dlg.extract"), SuggestName(in, T("suffix.extract", safeName(spec))))
	if out == "" {
		return
	}
	run(T("work.extract"), func() (string, error) {
		return T("done.extract", spec), ExtractPages(in, out, spec)
	}, out)
}

func doDelete() {
	in, ok := selectedPDF()
	if !ok {
		return
	}
	spec, ok := needPages("need.delete")
	if !ok {
		return
	}
	if !checkPages(in, spec) {
		return
	}
	out := saveDialog(T("dlg.delete"), SuggestName(in, T("suffix.delete", safeName(spec))))
	if out == "" {
		return
	}
	run(T("work.delete"), func() (string, error) {
		return T("done.delete", spec), DeletePages(in, out, spec)
	}, out)
}

func doRotate() {
	in, ok := selectedPDF()
	if !ok {
		return
	}
	spec := pagesText()
	if spec != "" && !checkPages(in, spec) {
		return
	}
	deg := []int{90, 180, 270}[max(0, int(int32(send(hRotate, cbGetCurSel, 0, 0))))]
	out := saveDialog(T("dlg.rotate"), SuggestName(in, T("suffix.rotated")))
	if out == "" {
		return
	}
	done := T("done.rotateAll")
	if spec != "" {
		done = T("done.rotateSome", spec)
	}
	run(T("work.rotate"), func() (string, error) {
		return done, RotatePages(in, out, spec, deg)
	}, out)
}

// copyToClipboard legger tekst på utklippstavla.
func copyToClipboard(text string) {
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return
	}
	if r, _, _ := pOpenClipboard.Call(uintptr(hwndMain)); r == 0 {
		return
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	n := uintptr(len(u) * 2)
	h, _, _ := pGlobalAlloc.Call(0x0002, n) // GMEM_MOVEABLE
	if h == 0 {
		return
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	pGlobalUnlock.Call(h)
	pSetClipboardData.Call(13, h) // CF_UNICODETEXT
}

// zipTarget finner det som skal pakkes: fila som er valgt i listen, ellers den
// som nettopp ble laget, ellers den eneste PDF-en i listen.
func zipTarget() (string, bool) {
	if i := curSel(); i >= 0 {
		return items[i].path, true
	}
	if lastMade != "" {
		if _, err := os.Stat(lastMade); err == nil {
			return lastMade, true
		}
	}
	return selectedPDF()
}

// doZip sender fila til Yggdrasill Zip. Finnes ikke programmet, kan brukeren peke
// på det selv, eller la Yggdrasill PDF lage en vanlig zip-fil.
func doZip() {
	src, ok := zipTarget()
	if !ok {
		return
	}
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	zipExe := FindZip(exeDir, zipPath)
	if zipExe == "" {
		if ask(T("zip.notFound")) {
			f := filter("Yggdrasill Zip ("+ZipExeName+")", ZipExeName, T("filter.programs")+" (*.exe)", "*.exe")
			zipExe = openOne(T("dlg.findZip"), f)
			if zipExe == "" {
				return
			}
			zipPath = zipExe
			saveSettings()
		} else {
			if ask(T("zip.askBuiltin")) {
				zipBuiltin(src)
			}
			return
		}
	}
	if !compressFirst(src) {
		// Uten komprimering: Yggdrasill Zip lager zip-fila rett ved siden av originalen.
		if _, err := startZip(zipExe, src); err != nil {
			warn(FriendlyError(err))
			return
		}
		status(T("st.zipSent", filepath.Base(src)))
		return
	}
	// Med komprimering: lag en komprimert kopi i en midlertidig mappe, la Yggdrasill Zip
	// pakke den der, og flytt zip-fila ved siden av originalen når den er ferdig.
	final := UniquePath(filepath.Dir(src), ZipBaseName(src), ".zip")
	run(T("work.zipCompress"), func() (string, error) {
		tmp, err := os.MkdirTemp("", "Yggdrasill PDF ")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(tmp)
		small, err := CompressedCopy(src, tmp)
		if err != nil {
			return "", err
		}
		exited, err := startZip(zipExe, small)
		if err != nil {
			return "", err
		}
		made := filepath.Join(tmp, ZipBaseName(small)+".zip")
		if err := WaitForZip(made, exited, 30*time.Minute); err != nil {
			return "", err
		}
		if err := MoveFile(made, final); err != nil {
			return "", err
		}
		return zipDoneText(src, final), nil
	}, final)
}

// compressFirst: PDF-er komprimeres før de pakkes, med mindre brukeren har huket av
// «Ikke komprimer PDF først». Bilder og mapper pakkes som de er.
func compressFirst(src string) bool {
	if zipNoCompress || !IsPDF(src) {
		return false
	}
	st, err := os.Stat(src)
	return err == nil && !st.IsDir()
}

// startZip starter Yggdrasill Zip med fila. Kanalen lukkes når programmet avsluttes.
func startZip(zipExe, file string) (<-chan struct{}, error) {
	// Full sti, så et filnavn aldri kan forveksles med et valg (f.eks. «--updated»).
	// Go setter selv anførselstegn riktig rundt argumentet; Windows-filnavn kan ikke
	// inneholde «"», så ingenting kan «bryte ut» av argumentet.
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	cmd := exec.Command(zipExe, file)
	cmd.Dir = filepath.Dir(zipExe)
	if err := cmd.Start(); err != nil {
		return nil, uerr("zip.startFailed", err.Error())
	}
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	return exited, nil
}

func zipDoneText(src, zipFile string) string {
	var before, after int64
	if st, err := os.Stat(src); err == nil {
		before = st.Size()
	}
	if st, err := os.Stat(zipFile); err == nil {
		after = st.Size()
	}
	return T("done.zipFile", filepath.Base(zipFile), size(after), size(before))
}

// zipBuiltin lager en vanlig zip-fil uten Yggdrasill Zip.
func zipBuiltin(src string) {
	out := saveDialogAs(T("dlg.zip"), UniquePath(filepath.Dir(src), ZipBaseName(src), ".zip"),
		filter("Zip (*.zip)", "*.zip"), "zip")
	if out == "" {
		return
	}
	if !compressFirst(src) {
		run(T("work.zip"), func() (string, error) {
			before, after, err := ZipFile(src, out)
			return T("done.zip", size(before), size(after)), err
		}, out)
		return
	}
	run(T("work.zipCompress"), func() (string, error) {
		tmp, err := os.MkdirTemp("", "Yggdrasill PDF ")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(tmp)
		small, err := CompressedCopy(src, tmp)
		if err != nil {
			return "", err
		}
		if _, _, err := ZipFile(small, out); err != nil {
			return "", err
		}
		return zipDoneText(src, out), nil
	}, out)
}

// checkPages sjekker sidevalget før lagringsdialogen vises, så feil oppdages tidlig.
func checkPages(in, spec string) bool {
	n, err := PageCount(in)
	if err != nil {
		warn(FriendlyError(err))
		return false
	}
	if _, err := ParsePages(spec, n); err != nil {
		warn(FriendlyError(err))
		pSetFocus.Call(uintptr(hPages))
		return false
	}
	return true
}

func safeName(s string) string {
	r := strings.NewReplacer(",", " ", ";", " ", "/", "", "\\", "", ":", "", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "")
	return strings.Join(strings.Fields(r.Replace(s)), " ")
}

// run kjører en jobb i bakgrunnen så vinduet ikke henger, og viser resultatet etterpå.
func run(working string, job func() (string, error), result string) {
	busy = true
	enableAll(false)
	status(working)
	startProgress(working)
	setCursor(idcWait)
	go func() {
		var msg string
		var err error
		func() {
			defer guard(&err) // en feil i et bibliotek gir en feilmelding, ikke krasj
			msg, err = job()
		}()
		doneCh <- func() {
			stopProgress()
			setCursor(idcArrow)
			if err != nil {
				if err == ErrNotSmaller {
					status(FriendlyError(err))
					info(FriendlyError(err))
					return
				}
				status(T("st.failed"))
				warn(FriendlyError(err))
				return
			}
			if !strings.EqualFold(filepath.Ext(result), ".zip") {
				lastMade = result
			}
			status(T("st.done", msg))
			if ask(T("ask.done", msg, result)) {
				showInFolder(result)
			}
		}
		pPostMessageW.Call(uintptr(hwndMain), wmApp, 0, 0)
	}()
}

func enableAll(on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	for _, b := range append([]windows.HWND{hLang}, allButtons()...) {
		pEnableWindow.Call(uintptr(b), v)
	}
}

// ---------- Små hjelpere ----------

func setText(h windows.HWND, t string) {
	pSetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(u16(t))))
}

func status(t string) { setText(hStat, t) }

func setCursor(id uintptr) {
	c, _, _ := pLoadCursorW.Call(0, id)
	pSetCursor.Call(c)
}

func msgBox(t string, flags uintptr) uintptr {
	return themedBox(hwndMain, t, flags)
}

func warn(t string) { msgBox(t, mbOK|mbIconWarning) }
func info(t string) { msgBox(t, mbOK|mbIconInfo) }
func ask(t string) bool {
	return msgBox(t, mbYesNo|mbIconQuest) == idYes
}

func openPath(p string) {
	pShellExecuteW.Call(uintptr(hwndMain), uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16(p))), 0, 0, swShow)
}

// showInFolder åpner Utforsker med fila markert (eller mappen åpnet).
func showInFolder(p string) {
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		openPath(p)
		return
	}
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + p + `"`}
	cmd.Start()
}

// filter lager en filterliste for fildialogene: par av (beskrivelse, mønster).
func filter(pairs ...string) []uint16 {
	return utf16.Encode([]rune(strings.Join(pairs, "\x00") + "\x00\x00"))
}

// openDialogFor viser «Åpne fil»-dialogen. pdfOnly = bare én PDF (til leseren).
func openDialogFor(owner windows.HWND, pdfOnly bool) []string {
	return openDialogMode(owner, pdfOnly, !pdfOnly)
}

// openPDFs lar brukeren velge én eller flere PDF-er (til bibliotekene).
func openPDFs(owner windows.HWND) []string { return openDialogMode(owner, true, true) }

func openDialogMode(owner windows.HWND, pdfOnly, multi bool) []string {
	buf := make([]uint16, 64*1024)
	f := filter(
		T("filter.all")+" (*.pdf, *.jpg, *.jpeg, *.png)", "*.pdf;*.jpg;*.jpeg;*.png",
		"PDF (*.pdf)", "*.pdf",
		T("filter.images")+" (*.jpg, *.jpeg, *.png)", "*.jpg;*.jpeg;*.png",
	)
	flags := uint32(ofnAllowMulti | ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir)
	if pdfOnly {
		f = filter("PDF (*.pdf)", "*.pdf")
	}
	if !multi {
		flags &^= ofnAllowMulti
	}
	ofn := openFileName{
		Owner:   owner,
		Filter:  &f[0],
		File:    &buf[0],
		MaxFile: uint32(len(buf)),
		Title:   u16(T("dlg.open")),
		Flags:   flags,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r == 0 {
		return nil
	}
	// Bufferet er «mappe\0fil1\0fil2\0\0», eller bare «full sti\0\0» for én fil.
	var parts []string
	start := 0
	for i, c := range buf {
		if c == 0 {
			if i == start {
				break
			}
			parts = append(parts, windows.UTF16ToString(buf[start:i]))
			start = i + 1
		}
	}
	if len(parts) == 1 {
		return parts
	}
	var out []string
	for _, f := range parts[1:] {
		out = append(out, filepath.Join(parts[0], f))
	}
	return out
}

// openOne viser «Åpne fil»-dialogen for én fil med gitt filter.
func openOne(title string, f []uint16) string {
	buf := make([]uint16, 4096)
	ofn := openFileName{
		Owner:   hwndMain,
		Filter:  &f[0],
		File:    &buf[0],
		MaxFile: uint32(len(buf)),
		Title:   u16(title),
		Flags:   ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

func saveDialog(title, suggested string) string {
	return saveDialogAs(title, suggested, filter("PDF (*.pdf)", "*.pdf"), "pdf")
}

func saveDialogAs(title, suggested string, f []uint16, ext string) string {
	buf := make([]uint16, 4096)
	name, _ := windows.UTF16FromString(filepath.Base(suggested))
	copy(buf, name)
	ofn := openFileName{
		Owner:      hwndMain,
		Filter:     &f[0],
		File:       &buf[0],
		MaxFile:    uint32(len(buf)),
		InitialDir: u16(filepath.Dir(suggested)),
		Title:      u16(title),
		DefExt:     u16(ext),
		Flags:      ofnExplorer | ofnPathMustExist | ofnOverwrite | ofnNoChangeDir,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}
