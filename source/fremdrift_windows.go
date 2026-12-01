//go:build windows

package main

// Fremdrift nederst i hovedvinduet: en tynn, animert linje under statusteksten mens
// programmet jobber, og hvor lenge det har holdt på (fra 2 sekunder). PDF-biblioteket
// sier ikke hvor langt det har kommet, så linjen viser «jobber» (ikke prosent).

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idProgress    = 990
	timerProgress = 77
	odtStatic     = 5
)

var (
	hProg       windows.HWND
	progPhase   int
	progStart   time.Time
	progBase    string
	pKillTimerM = windows.NewLazySystemDLL("user32.dll").NewProc("KillTimer")
)

func createProgress(inst uintptr) {
	c, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0,
		wsChild|0x000D /* SS_OWNERDRAW */, 0, 0, 10, 10, uintptr(hwndMain), idProgress, inst, 0)
	hProg = windows.HWND(c)
}

// startProgress viser linjen og teksten om hva som skjer.
func startProgress(text string) {
	progBase, progStart, progPhase = text, time.Now(), 0
	pShowWindowP.Call(uintptr(hProg), 5) // SW_SHOW
	pSetTimer.Call(uintptr(hwndMain), timerProgress, 40, 0)
}

func stopProgress() {
	pKillTimerM.Call(uintptr(hwndMain), timerProgress)
	pShowWindowP.Call(uintptr(hProg), 0)
}

// progressTick: et steg i animasjonen, og tiden i statusteksten.
func progressTick() {
	progPhase++
	pInvalidateRect.Call(uintptr(hProg), 0, 0)
	if progPhase%25 == 0 { // omtrent hvert sekund
		if d := time.Since(progStart); d >= 2*time.Second {
			sec := int(d.Seconds())
			el := fmt.Sprintf("%d s", sec)
			if sec >= 60 {
				el = fmt.Sprintf("%d:%02d", sec/60, sec%60)
			}
			status(progBase + "   (" + el + ")")
		}
	}
}

// drawProgress tegner sporet og en blokk som glir fram og tilbake.
func drawProgress(di *drawItem) {
	r := di.RcItem
	w := r.Right - r.Left
	fill(di.HDC, r, pal.bg)
	roundBox(di.HDC, r, pal.button, pal.button)
	bw := max(w/4, s(30))
	span := max(1, w-bw)
	pos := int32(progPhase) * s(8) % (2 * span)
	if pos > span {
		pos = 2*span - pos
	}
	roundBox(di.HDC, rect{r.Left + pos, r.Top, r.Left + pos + bw, r.Bottom}, pal.accent, pal.accent)
}
