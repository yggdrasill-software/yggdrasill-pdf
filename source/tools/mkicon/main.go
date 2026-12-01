// mkicon tegner ikonet til Yggdrasill PDF: et hvitt tre på rød, avrundet bakgrunn,
// i samme stil som Yggdrasill Zip (som er grønn). Lagrer winres/icon.png (256x256).
//
//	go run ./tools/mkicon
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const S = 256

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, S, S))
	bg := color.NRGBA{0xC6, 0x28, 0x28, 0xFF} // PDF-rød
	white := color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}

	// Supersampling 4x4 for glatte kanter.
	const ss = 4
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			var bgCov, wCov float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					fx := float64(x) + (float64(sx)+0.5)/ss
					fy := float64(y) + (float64(sy)+0.5)/ss
					if inRoundRect(fx, fy, 8, 8, S-8, S-8, 44) {
						bgCov++
						if inTree(fx, fy) {
							wCov++
						}
					}
				}
			}
			n := float64(ss * ss)
			a := bgCov / n
			if a == 0 {
				continue
			}
			t := 0.0
			if bgCov > 0 {
				t = wCov / bgCov
			}
			c := color.NRGBA{
				R: lerp(bg.R, white.R, t),
				G: lerp(bg.G, white.G, t),
				B: lerp(bg.B, white.B, t),
				A: uint8(math.Round(a * 255)),
			}
			img.SetNRGBA(x, y, c)
		}
	}

	if err := os.MkdirAll("winres", 0o755); err != nil {
		panic(err)
	}
	f, err := os.Create("winres/icon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}

func lerp(a, b uint8, t float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t))
}

func inRoundRect(x, y, x0, y0, x1, y1, r float64) bool {
	if x < x0 || x > x1 || y < y0 || y > y1 {
		return false
	}
	cx := math.Max(x0+r, math.Min(x, x1-r))
	cy := math.Max(y0+r, math.Min(y, y1-r))
	return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r
}

func inCircle(x, y, cx, cy, r float64) bool {
	return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r
}

// inTree: en løvkrone av sirkler, en stamme og røtter/greiner nederst.
func inTree(x, y float64) bool {
	// Krone
	crown := [][3]float64{
		{128, 92, 52}, {88, 112, 38}, {168, 112, 38}, {104, 72, 36}, {152, 72, 36}, {128, 128, 40},
	}
	for _, c := range crown {
		if inCircle(x, y, c[0], c[1], c[2]) {
			// Liten «hakk»-linje i kronen for stammen inn i treet (rødt gjennomslag).
			if math.Abs(x-128) < 4 && y > 110 && y < 168 {
				return false
			}
			if math.Abs((x-128)+(y-150)*0.7) < 3.5 && x < 128 && y > 120 && y < 150 {
				return false
			}
			if math.Abs((x-128)-(y-150)*0.7) < 3.5 && x > 128 && y > 120 && y < 150 {
				return false
			}
			return true
		}
	}
	// Stamme
	if x > 118 && x < 138 && y >= 160 && y < 212 {
		return true
	}
	// Bakke
	if y >= 206 && y < 218 && x > 80 && x < 176 {
		return inRoundRect(x, y, 80, 206, 176, 218, 6)
	}
	return false
}
