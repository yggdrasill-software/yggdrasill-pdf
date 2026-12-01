//go:build windows

package main

// Lys og mørk modus. Knappene tegnes av programmet selv (owner-draw), slik at de
// ser like ut i begge modusene. Liste, tekstfelt og etiketter får farger via
// WM_CTLCOLOR*-meldingene, og tittellinjen gjøres mørk med DWM.

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	uxtheme = windows.NewLazySystemDLL("uxtheme.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")

	pSetWindowTheme   = uxtheme.NewProc("SetWindowTheme")
	pDwmSetWindowAttr = dwmapi.NewProc("DwmSetWindowAttribute")
	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pCreatePen        = gdi32.NewProc("CreatePen")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pRoundRect        = gdi32.NewProc("RoundRect")
	pSetBkColor       = gdi32.NewProc("SetBkColor")
	pRedrawWindow     = user32.NewProc("RedrawWindow")
	pGetWindowLongPtr = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	pSetWindowPos     = user32.NewProc("SetWindowPos")
	pMoveToEx         = gdi32.NewProc("MoveToEx")
	pLineTo           = gdi32.NewProc("LineTo")
)

// drawCheckBox tegner en avkrysningsboks med tekst ved siden av, i lys eller mørk modus.
func drawCheckBox(di *drawItem, checked bool) {
	hdc := di.HDC
	r := di.RcItem
	box := s(20)
	x := r.Left + s(10)
	y := r.Top + (r.Bottom-r.Top-box)/2

	border, face := pal.border, pal.field
	if di.HwndItem == hovered || di.ItemState&odsFocus != 0 {
		border = pal.accent
	}
	if checked {
		border, face = pal.accent, pal.accent
	}
	brush, _, _ := pCreateSolidBrush.Call(uintptr(face))
	pen, _, _ := pCreatePen.Call(0, uintptr(max(1, s(1))), uintptr(border))
	oldB, _, _ := pSelectObject.Call(hdc, brush)
	oldP, _, _ := pSelectObject.Call(hdc, pen)
	pRoundRect.Call(hdc, uintptr(x), uintptr(y), uintptr(x+box), uintptr(y+box), uintptr(s(5)), uintptr(s(5)))
	pSelectObject.Call(hdc, oldB)
	pSelectObject.Call(hdc, oldP)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)
	if checked {
		tick, _, _ := pCreatePen.Call(0, uintptr(s(2)), uintptr(pal.bg))
		old, _, _ := pSelectObject.Call(hdc, tick)
		pMoveToEx.Call(hdc, uintptr(x+s(5)), uintptr(y+s(10)), 0)
		pLineTo.Call(hdc, uintptr(x+s(9)), uintptr(y+s(14)))
		pLineTo.Call(hdc, uintptr(x+s(15)), uintptr(y+s(6)))
		pSelectObject.Call(hdc, old)
		pDeleteObject.Call(tick)
	}

	n, _, _ := pGetWindowTextLen.Call(uintptr(di.HwndItem))
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(di.HwndItem), uintptr(unsafe.Pointer(&buf[0])), n+1)
	font := send(di.HwndItem, wmGetFont, 0, 0)
	oldF, _, _ := pSelectObject.Call(hdc, font)
	pSetBkMode.Call(hdc, 1)
	text := pal.text
	if di.ItemState&odsDisabled != 0 {
		text = pal.textDim
	}
	pSetTextColor.Call(hdc, uintptr(text))
	tr := rect{x + box + s(10), r.Top, r.Right - s(4), r.Bottom}
	calc := tr
	flags := uintptr(dtLeft | dtWordBreak | dtNoPrefix)
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(unsafe.Pointer(&calc)), flags|dtCalcRect)
	h := calc.Bottom - calc.Top
	tr.Top = r.Top + (r.Bottom-r.Top-h)/2
	tr.Bottom = tr.Top + h
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(unsafe.Pointer(&tr)), flags)
	pSelectObject.Call(hdc, oldF)
}

const (
	bsOwnerDrawBtn = 0x000B
	gwlExStyle     = ^uintptr(19) // -20
	odtButton      = 4
	odsFocus       = 0x0010
	odsDisabled    = 0x0004

	wmEraseBkgnd      = 0x0014
	wmSetCursor       = 0x0020
	wmGetFont         = 0x0031
	wmCtlColorEdit    = 0x0133
	wmCtlColorListBox = 0x0134

	dtCenter    = 0x0001
	dtWordBreak = 0x0010
	dtCalcRect  = 0x0400
)

// palette er fargene i én modus. Fargene er i Windows' format 0x00BBGGRR.
type palette struct {
	bg, field, button, buttonHover, buttonDown, border, text, textDim, accent uint32
}

func bgr(hex uint32) uint32 { return (hex&0xFF)<<16 | hex&0xFF00 | hex>>16&0xFF }

var (
	lightPalette = palette{
		bg: bgr(0xFFFFFF), field: bgr(0xFFFFFF), button: bgr(0xF3F3F3), buttonHover: bgr(0xE8F1FB),
		buttonDown: bgr(0xD6E6F8), border: bgr(0xC4C4C4), text: bgr(0x202020), textDim: bgr(0xA0A0A0),
		accent: bgr(0x0067C0),
	}
	darkPalette = palette{
		bg: bgr(0x1F1F1F), field: bgr(0x2A2A2A), button: bgr(0x333333), buttonHover: bgr(0x3D4650),
		buttonDown: bgr(0x2B3A4A), border: bgr(0x505050), text: bgr(0xF2F2F2), textDim: bgr(0x7A7A7A),
		accent: bgr(0x4CC2FF),
	}
)

var (
	darkMode            bool
	pal                 = lightPalette
	brushBg, brushField uintptr
	hovered             windows.HWND
	hTheme              windows.HWND
	hFeedback           windows.HWND
)

// applyTheme bruker valgt modus (darkMode) og tegner hele vinduet på nytt.
func applyTheme() {
	if darkMode {
		pal = darkPalette
	} else {
		pal = lightPalette
	}
	for _, b := range []*uintptr{&brushBg, &brushField} {
		if *b != 0 {
			pDeleteObject.Call(*b)
		}
	}
	brushBg, _, _ = pCreateSolidBrush.Call(uintptr(pal.bg))
	brushField, _, _ = pCreateSolidBrush.Call(uintptr(pal.field))

	// Mørk tittellinje (Windows 10 20H1 og nyere bruker attributt 20, eldre 19).
	v := int32(0)
	if darkMode {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttr.Call(uintptr(hwndMain), 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttr.Call(uintptr(hwndMain), 19, uintptr(unsafe.Pointer(&v)), 4)
	}

	// Rullefelt og nedtrekkslister følger Windows' egne mørke stiler.
	themed := map[windows.HWND]string{hList: "DarkMode_Explorer", hPages: "DarkMode_CFD", hLang: "DarkMode_CFD", hRotate: "DarkMode_CFD"}
	for h, name := range themed {
		if darkMode {
			pSetWindowTheme.Call(uintptr(h), uintptr(unsafe.Pointer(u16(name))), 0)
		} else {
			pSetWindowTheme.Call(uintptr(h), 0, 0)
		}
	}

	// Den hvite 3D-rammen rundt liste og tekstfelt passer ikke i mørk modus: bytt den ut.
	for _, h := range []windows.HWND{hList, hPages} {
		ex, _, _ := pGetWindowLongPtr.Call(uintptr(h), gwlExStyle)
		if darkMode {
			ex &^= wsExClientEdge
		} else {
			ex |= wsExClientEdge
		}
		pSetWindowLongPtr.Call(uintptr(h), gwlExStyle, ex)
		pSetWindowPos.Call(uintptr(h), 0, 0, 0, 0, 0, 0x0001|0x0002|0x0004|0x0020) // ramme endret
	}

	setText(hTheme, themeButtonText())
	viewerApplyTheme()
	feedbackApplyTheme()
	updateApplyTheme()
	aboutApplyTheme()
	newsApplyTheme()
	settingsApplyTheme()
	pRedrawWindow.Call(uintptr(hwndMain), 0, 0, 0x0001|0x0004|0x0080|0x0400) // alt, inkl. barn og ramme
}

// themeButtonText viser hva knappen bytter TIL.
func themeButtonText() string {
	if darkMode {
		return "☼  " + T("theme.light")
	}
	return "☾  " + T("theme.dark")
}

// ctlColor gir farger til etiketter, tekstfelt og lister.
func ctlColor(msg uint32, hdc uintptr) uintptr {
	pSetTextColor.Call(hdc, uintptr(pal.text))
	if msg == wmCtlColorStatic {
		pSetBkMode.Call(hdc, 1)
		pSetBkColor.Call(hdc, uintptr(pal.bg))
		return brushBg
	}
	pSetBkColor.Call(hdc, uintptr(pal.field))
	return brushField
}

func eraseBackground(hdc uintptr) {
	var r rect
	pGetClientRect.Call(uintptr(hwndMain), uintptr(unsafe.Pointer(&r)))
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), brushBg)
}

// trackHover markerer knappen musa er over. WM_SETCURSOR sendes til hovedvinduet
// med kontrollen under musa i wParam.
func trackHover(under windows.HWND) {
	if under == hovered {
		return
	}
	old := hovered
	hovered = 0
	for _, b := range allButtons() {
		if b == under {
			hovered = under
		}
	}
	for _, h := range []windows.HWND{old, hovered} {
		if h != 0 {
			pInvalidateRect.Call(uintptr(h), 0, 0)
		}
	}
}

func allButtons() []windows.HWND {
	return append(append(append([]windows.HWND{hTheme, hFeedback, hUpdate, hAbout, hShare, hHelp}, sideBtns...), actionBtns...),
		append(append(append(append([]windows.HWND{}, viewer.btns...), fb.btns...), upd.btns...), append(append(append(about.btns, dlg.btns...), sets.btns...), news.btns...)...)...)
}

// drawButton tegner en knapp: avrundet flate, ramme og (flerlinjet) tekst i midten.
func drawButton(di *drawItem) {
	hdc := di.HDC
	r := di.RcItem
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), brushBg)
	switch di.CtlID {
	case idNoCompress:
		drawCheckBox(di, zipNoCompress)
		return
	case idUpdAuto:
		drawCheckBox(di, autoUpdate)
		return
	case idFbTech:
		drawCheckBox(di, fb.techOn)
		return
	}
	if on, ok := settingsChecked(int(di.CtlID)); ok {
		drawCheckBox(di, on)
		return
	}

	face, border, text := pal.button, pal.border, pal.text
	switch {
	case di.ItemState&odsDisabled != 0:
		text = pal.textDim
	case di.ItemState&odsSelected != 0, panelTabActive(di.HwndItem):
		face, border = pal.buttonDown, pal.accent
	case di.HwndItem == hovered:
		face, border = pal.buttonHover, pal.accent
	}
	if di.ItemState&odsFocus != 0 {
		border = pal.accent
	}
	brush, _, _ := pCreateSolidBrush.Call(uintptr(face))
	penW := uintptr(1)
	if di.ItemState&odsFocus != 0 {
		penW = uintptr(s(2))
	}
	pen, _, _ := pCreatePen.Call(0, penW, uintptr(border))
	oldB, _, _ := pSelectObject.Call(hdc, brush)
	oldP, _, _ := pSelectObject.Call(hdc, pen)
	rad := uintptr(s(10))
	pRoundRect.Call(hdc, uintptr(r.Left+1), uintptr(r.Top+1), uintptr(r.Right-1), uintptr(r.Bottom-1), rad, rad)
	pSelectObject.Call(hdc, oldB)
	pSelectObject.Call(hdc, oldP)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)

	if di.CtlID == idSetLang { // språkvalget i velkomstvinduet: flagg + navn + ▾
		drawLangButton(di, uintptr(text))
		return
	}
	// Tekst: mål høyden først, så midtstill loddrett.
	n, _, _ := pGetWindowTextLen.Call(uintptr(di.HwndItem))
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(di.HwndItem), uintptr(unsafe.Pointer(&buf[0])), n+1)
	font := send(di.HwndItem, wmGetFont, 0, 0)
	oldF, _, _ := pSelectObject.Call(hdc, font)
	pSetBkMode.Call(hdc, 1)
	pSetTextColor.Call(hdc, uintptr(text))
	pad := s(8)
	tr := rect{r.Left + pad, r.Top, r.Right - pad, r.Bottom}
	calc := tr
	flags := uintptr(dtCenter | dtWordBreak | dtNoPrefix)
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(unsafe.Pointer(&calc)), flags|dtCalcRect)
	h := calc.Bottom - calc.Top
	tr.Top = r.Top + (r.Bottom-r.Top-h)/2
	tr.Bottom = tr.Top + h
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&buf[0])), uintptr(n), uintptr(unsafe.Pointer(&tr)), flags)
	pSelectObject.Call(hdc, oldF)
}
