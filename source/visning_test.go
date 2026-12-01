package main

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestViewScale(t *testing.T) {
	// A4 stående (595 x 842) i et vindu på 800 x 600.
	if got := ViewScale(FitPage, 0, 595, 842, 800, 600); !near(got, 600.0/842) {
		t.Errorf("hele siden: %v", got)
	}
	if got := ViewScale(FitWidth, 0, 595, 842, 800, 600); !near(got, 800.0/595) {
		t.Errorf("full bredde: %v", got)
	}
	if got := ViewScale(Custom, 2, 595, 842, 800, 600); !near(got, 2) {
		t.Errorf("egendefinert: %v", got)
	}
	// Grenser: aldri over maxScale, aldri over maxPixel piksler, aldri under minScale.
	if got := ViewScale(Custom, 100, 10, 10, 800, 600); got != maxScale {
		t.Errorf("maks: %v", got)
	}
	if got := ViewScale(FitWidth, 0, 595, 842, 100000, 600); got*842 > maxPixel+0.001 {
		t.Errorf("for stort bilde: %v", got*842)
	}
	if got := ViewScale(FitPage, 0, 595, 842, 1, 1); got != minScale {
		t.Errorf("min: %v", got)
	}
	if got := ViewScale(FitPage, 0, 0, 0, 800, 600); got != 1 {
		t.Errorf("tom side: %v", got)
	}
}

func TestZoom(t *testing.T) {
	if got := ZoomIn(1); !near(got, 1.25) {
		t.Errorf("inn: %v", got)
	}
	if got := ZoomOut(1.25); !near(got, 1) {
		t.Errorf("ut: %v", got)
	}
	if ZoomIn(maxScale) != maxScale || ZoomOut(minScale) != minScale {
		t.Error("zoom skal stoppe ved grensene")
	}
	if got := ZoomPercent(96.0/72, 96); got != 100 {
		t.Errorf("100 %%: fikk %d", got)
	}
	if got := ZoomPercent(120.0/72, 120); got != 100 {
		t.Errorf("100 %% på 125 %% skjerm: fikk %d", got)
	}
}

func TestClamp(t *testing.T) {
	if ClampPage(-1, 5) != 0 || ClampPage(9, 5) != 4 || ClampPage(2, 5) != 2 || ClampPage(0, 0) != 0 {
		t.Error("ClampPage")
	}
	if ClampScroll(-5, 100, 50) != 0 || ClampScroll(80, 100, 50) != 50 || ClampScroll(10, 40, 50) != 0 {
		t.Error("ClampScroll")
	}
}
