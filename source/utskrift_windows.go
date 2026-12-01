//go:build windows

package main

// «🖨 Skriv ut» og «Del» i leseren, og knappen «Tilpass ▾» (hele siden / full bredde).
// Utskrift: Windows' vanlige utskriftsvindu; sidene tegnes av den samme
// PDF-motoren som viser dem, og sendes til skriveren én og én.
// Del: send som e-postvedlegg, kopier fila (lim inn hvor som helst) eller vis i Utforsker.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idVPrint = 360 + iota
	idVShare
)

const (
	menuFitPage = 8001 + iota
	menuFitWidth
	menuShareMail
	menuShareCopy
	menuShareExplorer
)

var (
	comdlg32x       = windows.NewLazySystemDLL("comdlg32.dll")
	pPrintDlgW      = comdlg32x.NewProc("PrintDlgW")
	pStartDocW      = gdi32.NewProc("StartDocW")
	pStartPage      = gdi32.NewProc("StartPage")
	pEndPage        = gdi32.NewProc("EndPage")
	pEndDoc         = gdi32.NewProc("EndDoc")
	pAbortDoc       = gdi32.NewProc("AbortDoc")
	pStretchDIB     = gdi32.NewProc("StretchDIBits")
	pSetStretchMode = gdi32.NewProc("SetStretchBltMode")
	pGetDevCapsP    = gdi32.NewProc("GetDeviceCaps")
	pDeleteDCP      = gdi32.NewProc("DeleteDC")
	pGlobalFreeP    = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalFree")
	mapi32          = windows.NewLazySystemDLL("mapi32.dll")
	pMAPISend       = mapi32.NewProc("MAPISendMailW")

	printing    bool
	printOutput string // bare for testene: skriv til fil i stedet for skriver
)

type printDlg struct {
	size                                    uint32
	owner, devMode, devNames, hdc           uintptr
	flags                                   uint32
	fromPage, toPage, minPage, maxPage, nCp uint16
	inst, custData, printHook, setupHook    uintptr
	printTpl, setupTpl                      *uint16
	hPrintTpl, hSetupTpl                    uintptr
}

type docInfo struct {
	size     int32
	docName  *uint16
	output   *uint16
	datatype *uint16
	fwType   uint32
}

// createPrintShare lager knappene (kalles fra createPanel).
func createPrintShare(mk func(class string, ex, style uintptr, id int, font uintptr) windows.HWND) {
	btn := uintptr(wsVisible | wsTabStop | bsOwnerDrawBtn)
	panel.print = mk("BUTTON", 0, btn, idVPrint, fontNormal)
	panel.share = mk("BUTTON", 0, btn, idVShare, fontNormal)
	viewer.btns = append(viewer.btns, panel.print, panel.share)
	pShowWindowP.Call(uintptr(viewer.btns[6]), 0) // «Full bredde» ligger nå i «Tilpass ▾»
}

func printShareApplyLanguage() {
	if panel.print == 0 {
		return
	}
	if !printing {
		setText(panel.print, T("view.print"))
	}
	setText(panel.share, T("view.share"))
}

func printShareEnable() {
	if panel.print == 0 {
		return
	}
	on := uintptr(0)
	if viewer.pages > 0 && !printing {
		on = 1
	}
	pEnableWindow.Call(uintptr(panel.print), on)
	on = 0
	if viewer.pages > 0 {
		on = 1
	}
	pEnableWindow.Call(uintptr(panel.share), on)
}

// fitLabel er teksten på «Tilpass ▾»-knappen: det som er valgt nå.
func fitLabel() string {
	switch viewer.mode {
	case FitPage:
		return T("view.fitPage") + "  ▾"
	case FitWidth:
		return T("view.fitWidth") + "  ▾"
	}
	return T("view.fit") + "  ▾"
}

func fitMenu() {
	items := []menuEntry{
		{id: menuFitPage, text: T("view.fitPage") + "\tCtrl+0", checked: viewer.mode == FitPage},
		{id: menuFitWidth, text: T("view.fitWidth"), checked: viewer.mode == FitWidth},
	}
	switch popupMenu(viewer.btns[5], items) {
	case menuFitPage:
		viewerSetMode(FitPage)
	case menuFitWidth:
		viewerSetMode(FitWidth)
	}
}

// ---------- Del ----------

// shareMenu er «Del ▾» i leseren: PDF-en som er åpen.
func shareMenu() {
	if viewer.path != "" {
		shareMenuFor(viewer.hwnd, panel.share, viewer.path)
	}
}

// shareMainMenu er «Del ▾» i hovedvinduet: fila som er valgt i listen, ellers den
// som nettopp ble laget (sammenslått, komprimert, mappen fra «Del opp» …).
func shareMainMenu() {
	if p, ok := zipTarget(); ok {
		shareMenuFor(hwndMain, hShare, p)
	}
}

func shareMenuFor(owner, anchor windows.HWND, path string) {
	files := []string{path}
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		// En mappe (f.eks. fra «Del opp»): del PDF-ene i den.
		files = nil
		entries, _ := os.ReadDir(path)
		for _, e := range entries {
			if !e.IsDir() && IsPDF(e.Name()) {
				files = append(files, filepath.Join(path, e.Name()))
			}
		}
		if len(files) == 0 {
			files = []string{path}
		}
	}
	items := []menuEntry{
		{id: menuShareMail, text: T("share.mail")},
		{id: menuShareCopy, text: T("share.copy")},
		{sep: true},
		{id: menuShareExplorer, text: T("share.explorer")},
	}
	switch popupMenu(anchor, items) {
	case menuShareMail:
		// Windows' eget Del-vindu (e-post i nye Outlook/Mail, Teams, Deling i nærheten …).
		// Finnes det ikke (eldre Windows), prøves klassisk e-post (MAPI), ellers kopieres fila.
		if showShareSheet(uintptr(owner), filepath.Base(path), files) == nil {
			return
		}
		if !sendAsMail(owner, files[0]) {
			copyFilesToClipboard(owner, files)
			themedBox(owner, T("share.noMail"), mbOK|mbIconInfo)
		}
	case menuShareCopy:
		if copyFilesToClipboard(owner, files) {
			themedBox(owner, T("share.copied"), mbOK|mbIconInfo)
		}
	case menuShareExplorer:
		showInFolder(path)
	}
}

// sendAsMail åpner e-postprogrammet med fila som vedlegg (Simple MAPI).
// false = det finnes ikke noe e-postprogram som kan det.
func sendAsMail(owner windows.HWND, path string) bool {
	if mapi32.Load() != nil || pMAPISend.Find() != nil {
		return false
	}
	type mapiFile struct {
		reserved, flags, position uint32
		pathName, fileName        *uint16
		fileType                  uintptr
	}
	type mapiMessage struct {
		reserved                                         uint32
		subject, noteText, messageType, dateRecv, convID *uint16
		flags                                            uint32
		originator                                       uintptr
		recipCount                                       uint32
		recips                                           uintptr
		fileCount                                        uint32
		files                                            *mapiFile
	}
	file := mapiFile{position: 0xFFFFFFFF, pathName: u16(path), fileName: u16(filepath.Base(path))}
	msg := mapiMessage{subject: u16(filepath.Base(path)), fileCount: 1, files: &file}
	// Første gang etter oppstart svarer noen e-postprogrammer (f.eks. Outlook) med en
	// feil mens de selv starter opp. Da prøves det igjen et par ganger.
	setCursor(idcWait)
	defer setCursor(idcArrow)
	for try := 0; ; try++ {
		r, _, _ := pMAPISend.Call(0, uintptr(owner), uintptr(unsafe.Pointer(&msg)), 0x1|0x8, 0) // LOGON_UI|DIALOG
		if r == 0 || r == 1 {                                                                   // 1 = brukeren avbrøt selv
			return true
		}
		if try == 3 {
			return false
		}
		time.Sleep(1500 * time.Millisecond)
	}
}

// copyFilesToClipboard legger selve filene på utklippstavla (som «Kopier» i Utforsker).
func copyFilesToClipboard(owner windows.HWND, files []string) bool {
	var u []uint16
	for _, f := range files {
		w, err := windows.UTF16FromString(f)
		if err != nil {
			return false
		}
		u = append(u, w...) // med null etter hver fil
	}
	if r, _, _ := pOpenClipboard.Call(uintptr(owner)); r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	const hdr = 20 // DROPFILES: pFiles, pt.x, pt.y, fNC, fWide
	n := uintptr(hdr + (len(u)+1)*2)
	h, _, _ := pGlobalAlloc.Call(0x0002|0x0040, n) // GMEM_MOVEABLE|GMEM_ZEROINIT
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFreeP.Call(h)
		return false
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(p)), n)
	b[0] = hdr // pFiles
	b[16] = 1  // fWide
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p+hdr)), len(u)), u)
	pGlobalUnlock.Call(h)
	if r, _, _ := pSetClipboardData.Call(15, h); r == 0 { // CF_HDROP
		pGlobalFreeP.Call(h)
		return false
	}
	return true
}

// ---------- Skriv ut ----------

func printDoc() {
	if viewer.pages == 0 || viewer.path == "" || printing {
		return
	}
	pd := printDlg{owner: uintptr(viewer.hwnd), flags: 0x100 | 0x4 | 0x40000, // RETURNDC|NOSELECTION|USEDEVMODECOPIESANDCOLLATE
		fromPage: 1, toPage: uint16(min(viewer.pages, 0xFFFF)), minPage: 1, maxPage: uint16(min(viewer.pages, 0xFFFF)), nCp: 1}
	pd.size = uint32(unsafe.Sizeof(pd))
	if r, _, _ := pPrintDlgW.Call(uintptr(unsafe.Pointer(&pd))); r == 0 || pd.hdc == 0 {
		freePrintGlobals(&pd)
		return
	}
	freePrintGlobals(&pd)
	first, last := 0, viewer.pages-1
	if pd.flags&0x2 != 0 { // PD_PAGENUMS: bare noen sider
		first, last = ClampPage(int(pd.fromPage)-1, viewer.pages), ClampPage(int(pd.toPage)-1, viewer.pages)
	}
	hdc, path, title := pd.hdc, viewer.path, filepath.Base(viewer.path)
	gen := panel.docGen
	printing = true
	printShareEnable()
	total := last - first + 1
	go func() {
		err := printPages(hdc, title, gen, first, last, func(done int) {
			viewerPost(func() { setText(panel.print, T("print.busy", done, total)) })
		})
		viewerPost(func() {
			printing = false
			printShareApplyLanguage()
			printShareEnable()
			if err != nil {
				themedBox(viewer.hwnd, T("print.error", err.Error()), mbOK|mbIconWarning)
			}
		})
		_ = path
	}()
}

func freePrintGlobals(pd *printDlg) {
	for _, h := range []uintptr{pd.devMode, pd.devNames} {
		if h != 0 {
			pGlobalFreeP.Call(h)
		}
	}
}

// printPages kjører på en egen tråd: tegner hver side og sender den til skriveren.
func printPages(hdc uintptr, title string, gen, first, last int, progress func(int)) (err error) {
	defer pDeleteDCP.Call(hdc)
	defer guard(&err)
	pw, _, _ := pGetDevCapsP.Call(hdc, 8)  // HORZRES
	ph, _, _ := pGetDevCapsP.Call(hdc, 10) // VERTRES
	dpiX, _, _ := pGetDevCapsP.Call(hdc, 88)
	if pw == 0 || ph == 0 {
		return fmt.Errorf("skriveren svarer ikke")
	}
	di := docInfo{docName: u16(title)}
	if printOutput != "" {
		di.output = u16(printOutput) // bare i testene
	}
	di.size = int32(unsafe.Sizeof(di))
	if r, _, _ := pStartDocW.Call(hdc, uintptr(unsafe.Pointer(&di))); int32(r) <= 0 {
		return fmt.Errorf("kunne ikke starte utskriften")
	}
	ok := false
	defer func() {
		if ok {
			pEndDoc.Call(hdc)
		} else {
			pAbortDoc.Call(hdc)
		}
	}()
	for p := first; p <= last; p++ {
		progress(p - first + 1)
		var img []byte
		var iw, ih int
		var perr error
		var pageW, pageH float64
		onEngineWait(func() {
			if viewer.doc == nil || gen != panel.docGen {
				perr = fmt.Errorf("PDF-en ble lukket")
				return
			}
			pageW, pageH, perr = viewer.doc.PageSize(p)
			if perr != nil {
				return
			}
			sc := math.Min(float64(pw)/pageW, float64(ph)/pageH)
			// Høyst 300 punkter per tomme: skarpt på papir, uten å bruke for mye minne.
			if d := float64(dpiX); d > 300 {
				sc = math.Min(sc, 300.0/72)
			}
			r, err := viewer.doc.Render(p, max(1, int(pageW*sc)))
			if err != nil {
				perr = err
				return
			}
			iw, ih = r.Bounds().Dx(), r.Bounds().Dy()
			img = make([]byte, len(r.Pix))
			for i := 0; i < len(img); i += 4 {
				img[i], img[i+1], img[i+2], img[i+3] = r.Pix[i+2], r.Pix[i+1], r.Pix[i], 0xFF
			}
		})
		if perr != nil {
			return perr
		}
		// Størst mulig på arket, med samme form som siden, midt på.
		sc := math.Min(float64(pw)/pageW, float64(ph)/pageH)
		dw, dh := int(pageW*sc), int(pageH*sc)
		dx, dy := (int(pw)-dw)/2, (int(ph)-dh)/2
		pStartPage.Call(hdc)
		pSetStretchMode.Call(hdc, 4) // HALFTONE: penere når bildet skaleres
		bih := bitmapInfoHeader{Width: int32(iw), Height: -int32(ih), Planes: 1, BitCount: 32}
		bih.Size = 40
		pStretchDIB.Call(hdc, uintptr(dx), uintptr(dy), uintptr(dw), uintptr(dh), 0, 0, uintptr(iw), uintptr(ih),
			uintptr(unsafe.Pointer(&img[0])), uintptr(unsafe.Pointer(&bih)), 0, 0x00CC0020)
		if r, _, _ := pEndPage.Call(hdc); int32(r) <= 0 {
			return fmt.Errorf("skriveren stoppet")
		}
	}
	ok = true
	return nil
}
