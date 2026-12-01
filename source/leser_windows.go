//go:build windows

package main

// PDF-leseren: et eget vindu som viser én side om gangen, med knapper for å bla og zoome.
// Selve tegningen av sidene gjøres av Windows' PDF-motor (pdfmotor_windows.go) på en
// egen tråd, så vinduet aldri henger.

import (
	"errors"
	"fmt"
	"image"
	"path/filepath"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	pBeginPaint      = user32.NewProc("BeginPaint")
	pEndPaint        = user32.NewProc("EndPaint")
	pSetScrollInfo   = user32.NewProc("SetScrollInfo")
	pGetScrollInfo   = user32.NewProc("GetScrollInfo")
	pSetTimer        = user32.NewProc("SetTimer")
	pKillTimer       = user32.NewProc("KillTimer")
	pGetKeyState     = user32.NewProc("GetKeyState")
	pDestroyWindow   = user32.NewProc("DestroyWindow")
	pCreateCompatDC  = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt          = gdi32.NewProc("BitBlt")
	pDeleteDC        = gdi32.NewProc("DeleteDC")
)

const (
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmKeyDown     = 0x0100
	wmTimer       = 0x0113
	wmHScroll     = 0x0114
	wmVScroll     = 0x0115
	wmMouseWheel  = 0x020A
	wmLButtonDown = 0x0201
	wsHScroll     = 0x00100000
	ssCenter      = 0x0001
	sbHorz        = 0
	sbVert        = 1
	wmViewer      = wmApp + 1
)

// Knapper i leseren
const (
	idVOpen = 300 + iota
	idVPrev
	idVNext
	idVZoomOut
	idVZoomIn
	idVFitPage
	idVFitWidth
)

type scrollInfo struct {
	Size, Mask    uint32
	Min, Max      int32
	Page          uint32
	Pos, TrackPos int32
}

type paintStruct struct {
	HDC       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

// viewer er tilstanden til leservinduet (det finnes høyst ett).
var viewer struct {
	hwnd, page         windows.HWND // hovedvindu og sideflate
	btns               []windows.HWND
	hPageLbl, hZoomLbl windows.HWND
	doc                *PdfView // brukes bare på motortråden
	path               string
	pages, cur         int
	pageW, pageH       float64
	mode               int
	scale              float64
	img                []byte // BGRA
	imgW, imgH         int
	scrollX, scrollY   int
	loading            bool
	errMsg             string
	gen                int
	results            chan func()
	scrollToEnd        bool
}

var viewerClassDone bool

// openViewer åpner leseren (eller bruker den som er åpen) og viser fila.
func openViewer(path string) {
	if viewer.hwnd == 0 {
		createViewer()
	}
	pShowWindow.Call(uintptr(viewer.hwnd), 9) // SW_RESTORE
	pSetForegroundWin.Call(uintptr(viewer.hwnd))
	if path != "" {
		viewerLoad(path)
	}
	pSetFocus.Call(uintptr(viewer.page))
}

func createViewer() {
	inst, _, _ := pGetModuleHandleW.Call(0)
	if !viewerClassDone {
		cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
		icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))))
		for _, c := range []struct {
			name string
			proc func(windows.HWND, uint32, uintptr, uintptr) uintptr
		}{{"YggdrasillReader", viewerProc}, {"YggdrasillPage", pageProc}} {
			wc := wndClassEx{
				WndProc:   syscall.NewCallback(c.proc),
				Instance:  windows.Handle(inst),
				Icon:      windows.Handle(icon),
				IconSm:    windows.Handle(icon),
				Cursor:    windows.Handle(cursor),
				ClassName: u16(c.name),
			}
			wc.Size = uint32(unsafe.Sizeof(wc))
			pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		}
		viewerClassDone = true
	}
	viewer.results = make(chan func(), 8)
	viewer.mode = FitPage

	h, _, _ := pCreateWindowExW.Call(wsExAcceptFiles, uintptr(unsafe.Pointer(u16("YggdrasillReader"))),
		uintptr(unsafe.Pointer(u16("Yggdrasill PDF"))), wsOverlappedWindow|wsClipChildren,
		0x80000000, 0x80000000, uintptr(s(1300)), uintptr(s(950)), 0, 0, inst, 0)
	viewer.hwnd = windows.HWND(h)

	mk := func(class string, style uintptr, id int, font uintptr) windows.HWND {
		c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(""))),
			wsChild|wsVisible|style, 0, 0, 10, 10, h, uintptr(id), inst, 0)
		send(windows.HWND(c), wmSetFont, font, 1)
		return windows.HWND(c)
	}
	btn := uintptr(wsTabStop | bsOwnerDrawBtn)
	viewer.btns = []windows.HWND{
		mk("BUTTON", btn, idVOpen, fontBig),
		mk("BUTTON", btn, idVPrev, fontBig),
		mk("BUTTON", btn, idVNext, fontBig),
		mk("BUTTON", btn, idVZoomOut, fontBig),
		mk("BUTTON", btn, idVZoomIn, fontBig),
		mk("BUTTON", btn, idVFitPage, fontNormal),
		mk("BUTTON", btn, idVFitWidth, fontNormal),
	}
	viewer.hPageLbl = mk("STATIC", ssCenter, 0, fontBig)
	viewer.hZoomLbl = mk("STATIC", ssCenter, 0, fontNormal)
	pg, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("YggdrasillPage"))), 0,
		wsChild|wsVisible|wsVScroll|wsHScroll|wsTabStop, 0, 0, 10, 10, h, 0, inst, 0)
	viewer.page = windows.HWND(pg)

	createPanel(viewer.hwnd, inst)
	findCreate(viewer.hwnd, inst)
	pDragAcceptFiles.Call(h, 1)
	viewerApplyLanguage()
	viewerApplyTheme()
	viewerLayout()
}

// viewerApplyLanguage setter tekstene i leseren på nytt (kalles også når språket byttes).
func viewerApplyLanguage() {
	if viewer.hwnd == 0 {
		return
	}
	for i, key := range []string{"view.open", "view.prev", "view.next", "", "", "view.fitPage", "view.fitWidth"} {
		if key != "" {
			setText(viewer.btns[i], T(key))
		}
	}
	setText(viewer.btns[1], "◀")
	setText(viewer.btns[2], "▶")
	setText(viewer.btns[3], "−")
	setText(viewer.btns[4], "+")
	setText(viewer.btns[5], fitLabel())
	panelApplyLanguage()
	findApplyLanguage()
	viewerUpdateLabels()
	viewerLayout() // knappebreddene følger teksten på det nye språket
	pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
}

func viewerApplyTheme() {
	if viewer.hwnd == 0 {
		return
	}
	v := int32(0)
	if darkMode {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttr.Call(uintptr(viewer.hwnd), 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttr.Call(uintptr(viewer.hwnd), 19, uintptr(unsafe.Pointer(&v)), 4)
	}
	if darkMode {
		pSetWindowTheme.Call(uintptr(viewer.page), uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(uintptr(viewer.page), 0, 0)
	}
	panelApplyTheme()
	pRedrawWindow.Call(uintptr(viewer.hwnd), 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

func viewerUpdateLabels() {
	title := "Yggdrasill PDF"
	if viewer.path != "" {
		title = filepath.Base(viewer.path) + " – Yggdrasill PDF"
		// Kapitlet du leser i, står først i tittelen, så du alltid vet hvor du er i boka.
		if ch := currentChapter(); ch != "" {
			title = ch + "   ·   " + title
		}
	}
	setText(viewer.hwnd, title)
	if viewer.pages > 0 {
		setText(viewer.hPageLbl, T("view.of", viewer.pages))
		setText(viewer.btns[5], fitLabel())
		setText(viewer.hZoomLbl, fmt.Sprintf("%d %%", ZoomPercent(viewer.scale, dpi)))
	} else {
		setText(viewer.hPageLbl, "")
		setText(viewer.hZoomLbl, "")
	}
	has := viewer.pages > 0
	enable := map[int]bool{
		1: has && viewer.cur > 0, 2: has && viewer.cur < viewer.pages-1,
		3: has, 4: has, 5: has, 6: has,
	}
	for i, on := range enable {
		v := uintptr(0)
		if on {
			v = 1
		}
		pEnableWindow.Call(uintptr(viewer.btns[i]), v)
	}
	updatePageEdit()
	findEnable()
}

func viewerLayout() {
	var r rect
	pGetClientRect.Call(uintptr(viewer.hwnd), uintptr(unsafe.Pointer(&r)))
	m, g, bh := s(12), s(8), s(44)
	x, y := m, m
	place := func(h windows.HWND, w int32) {
		move(h, x, y, w, bh)
		x += w + g
	}
	// Breddene følger teksten, så lange språk (russisk, tysk …) ikke brytes i to linjer.
	place(panel.toggle, fitBtn(panel.toggle, s(110)))     // ☰ Innhold
	place(viewer.btns[0], fitBtn(viewer.btns[0], s(104))) // Åpne
	place(panel.print, fitBtn(panel.print, s(122)))       // 🖨 Skriv ut
	place(panel.share, fitBtn(panel.share, s(92)))        // Del ▾
	x += s(8)
	place(viewer.btns[1], s(56)) // ◀
	// Sidefeltet: skriv et sidetall og trykk Enter.
	move(panel.pageEdit, x, y+s(6), s(64), s(32))
	x += s(64) + s(6)
	move(viewer.hPageLbl, x, y+s(11), s(82), s(28))
	x += s(82) + g
	place(viewer.btns[2], s(56)) // ▶
	x += s(8)
	place(viewer.btns[3], s(46)) // −
	move(viewer.hZoomLbl, x, y+s(11), s(66), s(26))
	x += s(66) + g
	place(viewer.btns[4], s(46))                          // +
	place(viewer.btns[5], fitBtn(viewer.btns[5], s(170))) // Tilpass ▾ (hele siden / full bredde)
	place(find.btn, s(52))                                // 🔍 søk i teksten
	top := findLayout(y+bh+m, r.Right)
	pw := panelLayout(top, r.Bottom)
	move(viewer.page, pw, top, r.Right-pw, r.Bottom-top)
}

// fitBtn gir knappen minst bredden min, men bredere hvis teksten (på én linje,
// med luft til kantene) trenger det.
func fitBtn(h windows.HWND, min int32) int32 {
	if h == 0 {
		return min
	}
	n, _, _ := pGetWindowTextLen.Call(uintptr(h))
	if n == 0 {
		return min
	}
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), n+1)
	dc, _, _ := pGetDC.Call(uintptr(h))
	if dc == 0 {
		return min
	}
	font := send(h, wmGetFont, 0, 0)
	old, _, _ := pSelectObject.Call(dc, font)
	calc := rect{}
	pDrawTextW.Call(dc, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&calc)), dtSingleLine|dtNoPrefix|dtCalcRect)
	pSelectObject.Call(dc, old)
	pReleaseDC.Call(uintptr(h), dc)
	return max(min, calc.Right-calc.Left+s(28))
}

// ---------- Lasting og tegning ----------

func viewerLoad(path string) {
	marksFlush()
	viewer.gen++
	gen := viewer.gen
	viewer.loading, viewer.errMsg = true, ""
	viewer.img, viewer.pages, viewer.cur = nil, 0, 0
	viewer.path = path
	viewer.mode = FitPage
	findDocChanged()
	viewerUpdateLabels()
	pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
	// Passordbeskyttet? Spør først (passordet ligger bare i minnet).
	unlocked := unlockPDF(viewer.hwnd, path)
	password := PasswordFor(path)
	onEngine(func() {
		viewer.doc.Close()
		viewer.doc = nil
		var doc *PdfView
		err := errLocked
		if unlocked {
			doc, err = OpenPdfView(path, password)
		}
		pages := 0
		if err == nil {
			viewer.doc = doc
			pages = doc.Pages
		}
		viewerPost(func() {
			if gen != viewer.gen {
				return
			}
			if err != nil || pages == 0 {
				viewer.loading = false
				viewer.errMsg = T("view.error")
				if errors.Is(err, errLocked) {
					viewer.errMsg = T("pw.locked")
				}
				viewerUpdateLabels()
				panelDocLoaded(path, 0)
				pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
				return
			}
			viewer.pages = pages
			panelDocLoaded(path, pages)
			findDocLoaded()
			viewerShowPage(startPage(path, pages)) // der du slapp sist (eller bokmerket du valgte)
		})
	})
}

// viewerPost sender et resultat fra motortråden til leservinduet.
func viewerPost(f func()) {
	select {
	case viewer.results <- f:
		pPostMessageW.Call(uintptr(viewer.hwnd), wmViewer, 0, 0)
	default: // vinduet er lukket eller henger etter: dropp gamle resultater
	}
}

func viewerShowPage(p int) {
	if viewer.pages == 0 {
		return
	}
	p = ClampPage(p, viewer.pages)
	if p != viewer.cur {
		viewer.scrollY = 0
		viewer.scrollX = 0
	}
	viewer.cur = p
	viewerRender()
	panelSyncPage()
	marksPageShown()
}

// viewerRender ber motoren tegne gjeldende side i riktig størrelse.
func viewerRender() {
	if viewer.pages == 0 {
		return
	}
	viewer.gen++
	gen, page, mode, custom := viewer.gen, viewer.cur, viewer.mode, viewer.scale
	var r rect
	pGetClientRect.Call(uintptr(viewer.page), uintptr(unsafe.Pointer(&r)))
	pad := float64(s(16))
	vw, vh := float64(r.Right)-2*pad, float64(r.Bottom)-2*pad
	viewer.loading = true
	viewerUpdateLabels()
	onEngine(func() {
		if viewer.doc == nil {
			return
		}
		pw, ph, err := viewer.doc.PageSize(page)
		var img *image.RGBA
		sc := 1.0
		if err == nil {
			sc = ViewScale(mode, custom, pw, ph, vw, vh)
			img, err = viewer.doc.Render(page, max(1, int(pw*sc+0.5)))
		}
		var px []byte
		if img != nil {
			px = make([]byte, len(img.Pix))
			for i := 0; i < len(px); i += 4 {
				px[i], px[i+1], px[i+2], px[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], 0xFF
			}
		}
		viewerPost(func() {
			if gen != viewer.gen {
				return
			}
			viewer.loading = false
			if err != nil {
				viewer.errMsg = T("view.error")
				if errors.Is(err, errLocked) {
					viewer.errMsg = T("pw.locked")
				}
				viewer.img = nil
			} else {
				viewer.errMsg = ""
				viewer.img, viewer.imgW, viewer.imgH = px, img.Bounds().Dx(), img.Bounds().Dy()
				viewer.pageW, viewer.pageH, viewer.scale = pw, ph, sc
			}
			if viewer.scrollToEnd {
				viewer.scrollY = 1 << 30
				viewer.scrollToEnd = false
			}
			viewerUpdateScroll()
			findPageRendered()
			viewerUpdateLabels()
			pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
		})
	})
}

func contentSize() (int, int) {
	pad := int(s(16))
	return viewer.imgW + 2*pad, viewer.imgH + 2*pad
}

func viewerUpdateScroll() {
	var r rect
	pGetClientRect.Call(uintptr(viewer.page), uintptr(unsafe.Pointer(&r)))
	cw, ch := contentSize()
	viewer.scrollX = ClampScroll(viewer.scrollX, cw, int(r.Right))
	viewer.scrollY = ClampScroll(viewer.scrollY, ch, int(r.Bottom))
	for _, b := range []struct {
		bar, content, view, pos int
	}{{sbHorz, cw, int(r.Right), viewer.scrollX}, {sbVert, ch, int(r.Bottom), viewer.scrollY}} {
		si := scrollInfo{Mask: 0x1 | 0x2 | 0x4, Max: int32(b.content - 1), Page: uint32(b.view), Pos: int32(b.pos)}
		si.Size = uint32(unsafe.Sizeof(si))
		pSetScrollInfo.Call(uintptr(viewer.page), uintptr(b.bar), uintptr(unsafe.Pointer(&si)), 1)
	}
}

func viewerScroll(dx, dy int) {
	viewer.scrollX += dx
	viewer.scrollY += dy
	viewerUpdateScroll()
	pInvalidateRect.Call(uintptr(viewer.page), 0, 0)
}

func viewerZoom(in bool) {
	if viewer.pages == 0 {
		return
	}
	if in {
		viewer.scale = ZoomIn(viewer.scale)
	} else {
		viewer.scale = ZoomOut(viewer.scale)
	}
	viewer.mode = Custom
	viewerRender()
}

func viewerSetMode(mode int) {
	viewer.mode = mode
	viewer.scrollX, viewer.scrollY = 0, 0
	viewerRender()
}

// ---------- Vindusprosedyrer ----------

func viewerProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmSize:
		viewerLayout()
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lp))
		mmi.MinTrackSize = point{s(1210), s(520)}
		return 0
	case wmDrawItem:
		di := (*drawItem)(unsafe.Pointer(lp))
		if di.CtlType == odtList && panelDrawItem(di) {
			return 1
		}
		drawButton(di)
		return 1
	case wmMeasureItem:
		if panelMeasureItem((*measureItem)(unsafe.Pointer(lp))) {
			return 1
		}
	case wmNotify:
		panelNotify(lp)
	case wmTimer:
		if wp == timerMarksSave {
			marksTimer()
			return 0
		}
	case wmCtlColorStatic, wmCtlColorEdit, wmCtlColorListBox:
		return ctlColor(msg, wp)
	case wmEraseBkgnd:
		var r rect
		pGetClientRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
		pFillRect.Call(wp, uintptr(unsafe.Pointer(&r)), brushBg)
		return 1
	case wmSetCursor:
		trackHover(windows.HWND(wp))
	case wmCommand:
		if findCommand(int(wp&0xFFFF), int(wp>>16&0xFFFF)) {
			return 0
		}
		if panelCommand(int(wp&0xFFFF), int(wp>>16&0xFFFF)) {
			return 0
		}
		switch int(wp & 0xFFFF) {
		case idVOpen:
			if files := openDialogFor(viewer.hwnd, true); len(files) > 0 {
				viewerLoad(files[0])
			}
		case idVPrev:
			viewerShowPage(viewer.cur - 1)
		case idVNext:
			viewerShowPage(viewer.cur + 1)
		case idVZoomOut:
			viewerZoom(false)
		case idVZoomIn:
			viewerZoom(true)
		case idVFitPage:
			fitMenu()
		case idVFitWidth:
			viewerSetMode(FitWidth)
		}
		pSetFocus.Call(uintptr(viewer.page))
		return 0
	case wmDropFiles:
		paths := droppedFiles(wp)
		for _, p := range paths {
			if IsPDF(p) {
				viewerLoad(p)
				break
			}
		}
		pSetForegroundWin.Call(uintptr(h))
		return 0
	case wmViewer:
		for {
			select {
			case f := <-viewer.results:
				f()
			default:
				return 0
			}
		}
	case wmClose:
		pDestroyWindow.Call(uintptr(h))
		return 0
	case wmDestroy:
		marksFlush()
		viewer.hwnd, viewer.page, viewer.btns = 0, 0, nil
		panelDestroyed()
		findDestroyed()
		viewer.gen++
		viewer.img, viewer.pages, viewer.path = nil, 0, ""
		onEngine(func() { viewer.doc.Close(); viewer.doc = nil })
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

func pageProc(h windows.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintPage(h)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmSize:
		viewerUpdateScroll()
		if viewer.mode != Custom && viewer.pages > 0 {
			pSetTimer.Call(uintptr(h), 1, 150, 0) // tegn på nytt når størrelsen har roet seg
		}
		pInvalidateRect.Call(uintptr(h), 0, 0)
		return 0
	case wmTimer:
		pKillTimer.Call(uintptr(h), 1)
		viewerRender()
		return 0
	case wmVScroll, wmHScroll:
		bar := sbVert
		if msg == wmHScroll {
			bar = sbHorz
		}
		si := scrollInfo{Mask: 0x17} // SIF_ALL
		si.Size = uint32(unsafe.Sizeof(si))
		pGetScrollInfo.Call(uintptr(h), uintptr(bar), uintptr(unsafe.Pointer(&si)))
		pos := int(si.Pos)
		line, pageSz := int(s(60)), int(si.Page)*9/10
		switch wp & 0xFFFF {
		case 0:
			pos -= line
		case 1:
			pos += line
		case 2:
			pos -= pageSz
		case 3:
			pos += pageSz
		case 4, 5:
			pos = int(si.TrackPos)
		case 6:
			pos = 0
		case 7:
			pos = int(si.Max)
		}
		if bar == sbVert {
			viewerScroll(0, pos-viewer.scrollY)
		} else {
			viewerScroll(pos-viewer.scrollX, 0)
		}
		return 0
	case wmMouseWheel:
		delta := int(int16(wp >> 16))
		if wp&0x0008 != 0 { // Ctrl holdt nede: zoom
			viewerZoom(delta > 0)
			return 0
		}
		var r rect
		pGetClientRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
		_, ch := contentSize()
		atTop := viewer.scrollY <= 0
		atBottom := viewer.scrollY >= ch-int(r.Bottom)
		switch {
		case delta < 0 && atBottom && viewer.cur < viewer.pages-1:
			viewerShowPage(viewer.cur + 1)
		case delta > 0 && atTop && viewer.cur > 0:
			viewer.scrollToEnd = true
			viewerShowPage(viewer.cur - 1)
		default:
			viewerScroll(0, -delta*int(s(100))/120)
		}
		return 0
	case wmKeyDown:
		ctrl := func() bool { r, _, _ := pGetKeyState.Call(0x11); return int16(r) < 0 }
		shift := func() bool { r, _, _ := pGetKeyState.Call(0x10); return int16(r) < 0 }
		if findKey(wp, ctrl(), shift()) {
			return 0
		}
		switch wp {
		case 0x22, 0x27, 0x20: // Page Down, høyre pil, mellomrom
			viewerShowPage(viewer.cur + 1)
		case 0x21, 0x25: // Page Up, venstre pil
			viewerShowPage(viewer.cur - 1)
		case 0x24: // Home
			viewerShowPage(0)
		case 0x23: // End
			viewerShowPage(viewer.pages - 1)
		case 0x28:
			viewerScroll(0, int(s(60)))
		case 0x26:
			viewerScroll(0, -int(s(60)))
		case 0x6B, 0xBB: // +
			viewerZoom(true)
		case 0x6D, 0xBD: // −
			viewerZoom(false)
		case 0x30, 0x60: // Ctrl+0: hele siden
			if ctrl() {
				viewerSetMode(FitPage)
			}
		case 0x50: // Ctrl+P: skriv ut
			if ctrl() {
				printDoc()
			}
		case 0x44: // Ctrl+D: bokmerk siden
			if ctrl() {
				markToggle()
			}
		case 0x47: // Ctrl+G: gå til side
			if ctrl() {
				focusPageEdit()
			}
		case 0x4F: // Ctrl+O
			if ctrl() {
				if files := openDialogFor(viewer.hwnd, true); len(files) > 0 {
					viewerLoad(files[0])
				}
			}
		}
		return 0
	case wmLButtonDown:
		pSetFocus.Call(uintptr(h))
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(msg), wp, lp)
	return r
}

// paintPage tegner sideflaten via et bilde i minnet (dobbel buffring = ingen flimring).
func paintPage(h windows.HWND) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(uintptr(h), uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(uintptr(h), uintptr(unsafe.Pointer(&ps)))
	var r rect
	pGetClientRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
	if r.Right <= 0 || r.Bottom <= 0 {
		return
	}
	mdc, _, _ := pCreateCompatDC.Call(hdc)
	bmp, _, _ := pCreateCompatBmp.Call(hdc, uintptr(r.Right), uintptr(r.Bottom))
	old, _, _ := pSelectObject.Call(mdc, bmp)

	back := bgr(0xE2E2E2)
	if darkMode {
		back = bgr(0x141414)
	}
	brush, _, _ := pCreateSolidBrush.Call(uintptr(back))
	pFillRect.Call(mdc, uintptr(unsafe.Pointer(&r)), brush)
	pDeleteObject.Call(brush)

	if viewer.img != nil {
		pad := int(s(16))
		x := pad - viewer.scrollX
		if viewer.imgW+2*pad <= int(r.Right) {
			x = (int(r.Right) - viewer.imgW) / 2
		}
		y := pad - viewer.scrollY
		if viewer.imgH+2*pad <= int(r.Bottom) {
			y = (int(r.Bottom) - viewer.imgH) / 2
		}
		bih := bitmapInfoHeader{Width: int32(viewer.imgW), Height: -int32(viewer.imgH), Planes: 1, BitCount: 32}
		bih.Size = 40
		pSetDIBitsToDevice.Call(mdc, uintptr(x), uintptr(y), uintptr(viewer.imgW), uintptr(viewer.imgH),
			0, 0, 0, uintptr(viewer.imgH), uintptr(unsafe.Pointer(&viewer.img[0])), uintptr(unsafe.Pointer(&bih)), 0)
		findPaint(mdc, x, y)
	}

	msg := ""
	switch {
	case viewer.errMsg != "":
		msg = viewer.errMsg
	case viewer.img == nil && viewer.loading:
		msg = T("view.loading")
	case viewer.img == nil:
		msg = T("view.empty")
	}
	if msg != "" {
		pSetBkMode.Call(mdc, 1)
		pSetTextColor.Call(mdc, uintptr(pal.text))
		of, _, _ := pSelectObject.Call(mdc, fontBig)
		t := utf16.Encode([]rune(msg))
		tr := r
		pDrawTextW.Call(mdc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)), uintptr(unsafe.Pointer(&tr)),
			dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
		pSelectObject.Call(mdc, of)
	}

	pBitBlt.Call(hdc, 0, 0, uintptr(r.Right), uintptr(r.Bottom), mdc, 0, 0, 0x00CC0020) // SRCCOPY
	pSelectObject.Call(mdc, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mdc)
}
