package main

import "math"

// Utregninger for PDF-leseren (uten Windows-avhengigheter, så de kan testes).

// Visningsmoduser for zoom.
const (
	FitPage  = iota // hele siden synlig
	FitWidth        // siden fyller bredden
	Custom          // brukeren har zoomet selv
)

const (
	minScale = 0.15 // piksler per punkt
	maxScale = 8.0
	zoomStep = 1.25
	maxPixel = 6000 // største bildebredde/-høyde vi tegner (sparer minne)
)

// ViewScale regner ut hvor mange piksler per PDF-punkt siden skal tegnes med,
// gitt sidestørrelse (punkter) og plassen i vinduet (piksler, minus marg).
func ViewScale(mode int, custom, pageW, pageH, viewW, viewH float64) float64 {
	if pageW <= 0 || pageH <= 0 {
		return 1
	}
	var sc float64
	switch mode {
	case FitPage:
		sc = math.Min(viewW/pageW, viewH/pageH)
	case FitWidth:
		sc = viewW / pageW
	default:
		sc = custom
	}
	// Ikke større enn maxPixel i noen retning.
	sc = math.Min(sc, maxPixel/math.Max(pageW, pageH))
	return math.Max(minScale, math.Min(maxScale, sc))
}

// ZoomIn og ZoomOut gir neste zoomnivå.
func ZoomIn(sc float64) float64  { return math.Min(maxScale, sc*zoomStep) }
func ZoomOut(sc float64) float64 { return math.Max(minScale, sc/zoomStep) }

// ZoomPercent viser skalaen som prosent, der 100 % er «virkelig størrelse» på skjermen.
func ZoomPercent(sc float64, dpi int) int {
	return int(math.Round(sc / (float64(dpi) / 72) * 100))
}

// ClampPage holder sidetallet (0-basert) innenfor dokumentet.
func ClampPage(p, pages int) int {
	if p >= pages {
		p = pages - 1
	}
	if p < 0 {
		p = 0
	}
	return p
}

// ClampScroll holder rulleposisjonen innenfor det som finnes å rulle.
func ClampScroll(pos, content, view int) int {
	if m := content - view; pos > m {
		pos = m
	}
	if pos < 0 {
		pos = 0
	}
	return pos
}
