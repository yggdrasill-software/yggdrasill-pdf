package main

// Små flagg til språkvelgeren. Flaggene tegnes i koden (ingen bildefiler),
// forenklet slik at de er lette å kjenne igjen i liten størrelse.

import (
	"image"
	"image/color"
	"math"
)

type rgb = color.RGBA

func hx(hex uint32) rgb {
	return rgb{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 0xFF}
}

// flagFunc gir fargen i punktet (x, y), der begge går fra 0 til 1.
type flagFunc func(x, y float64) rgb

// nordic lager et nordisk korsflagg. Målene er i flaggets egne enheter (bredde w, høyde h).
// cx/cy er korsets midtlinje, outer er halv bredde av ytre kors, inner av indre (0 = ingen).
func nordic(w, h, cx, cy, outer, inner float64, bg, outerC, innerC rgb) flagFunc {
	return func(x, y float64) rgb {
		u, v := x*w, y*h
		if inner > 0 && (math.Abs(u-cx) < inner || math.Abs(v-cy) < inner) {
			return innerC
		}
		if math.Abs(u-cx) < outer || math.Abs(v-cy) < outer {
			return outerC
		}
		return bg
	}
}

func horizontal(cols ...rgb) flagFunc {
	return func(x, y float64) rgb {
		i := int(y * float64(len(cols)))
		return cols[min(i, len(cols)-1)]
	}
}

func vertical(cols ...rgb) flagFunc {
	return func(x, y float64) rgb {
		i := int(x * float64(len(cols)))
		return cols[min(i, len(cols)-1)]
	}
}

// star sjekker om (u, v) er innenfor en femtakket stjerne med sentrum (cx, cy) og radius r.
func star(u, v, cx, cy, r float64) bool {
	var pts [10][2]float64
	for i := 0; i < 10; i++ {
		rad := r
		if i%2 == 1 {
			rad = r * 0.382
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		pts[i] = [2]float64{cx + rad*math.Cos(a), cy + rad*math.Sin(a)}
	}
	in := false
	for i, j := 0, 9; i < 10; j, i = i, i+1 {
		xi, yi, xj, yj := pts[i][0], pts[i][1], pts[j][0], pts[j][1]
		if (yi > v) != (yj > v) && u < (xj-xi)*(v-yi)/(yj-yi)+xi {
			in = !in
		}
	}
	return in
}

// distLine er avstanden fra (u, v) til linjen gjennom (x1, y1) og (x2, y2).
func distLine(u, v, x1, y1, x2, y2 float64) float64 {
	return math.Abs((y2-y1)*u-(x2-x1)*v+x2*y1-y2*x1) / math.Hypot(y2-y1, x2-x1)
}

var flags = map[string]flagFunc{
	"nb": nordic(22, 16, 8, 8, 2, 1, hx(0xBA0C2F), hx(0xFFFFFF), hx(0x00205B)),
	"sv": nordic(16, 10, 6, 5, 1, 0, hx(0x006AA7), hx(0xFECC02), rgb{}),
	"da": nordic(37, 28, 14, 14, 2, 0, hx(0xC8102E), hx(0xFFFFFF), rgb{}),
	"fi": nordic(18, 11, 6.5, 5.5, 1.5, 0, hx(0xFFFFFF), hx(0x002F6C), rgb{}),
	"en": func(x, y float64) rgb { // Storbritannia
		u, v := x*60, y*30
		red, white := hx(0xC8102E), hx(0xFFFFFF)
		switch {
		case math.Abs(u-30) < 3 || math.Abs(v-15) < 3:
			return red
		case math.Abs(u-30) < 5 || math.Abs(v-15) < 5:
			return white
		}
		d := math.Min(distLine(u, v, 0, 0, 60, 30), distLine(u, v, 0, 30, 60, 0))
		switch {
		case d < 1.3:
			return red
		case d < 3.2:
			return white
		}
		return hx(0x012169)
	},
	"de": horizontal(hx(0x000000), hx(0xDD0000), hx(0xFFCE00)),
	"fr": vertical(hx(0x0055A4), hx(0xFFFFFF), hx(0xEF4135)),
	"it": vertical(hx(0x009246), hx(0xFFFFFF), hx(0xCE2B37)),
	"nl": horizontal(hx(0xAE1C28), hx(0xFFFFFF), hx(0x21468B)),
	"pl": horizontal(hx(0xFFFFFF), hx(0xDC143C)),
	"uk": horizontal(hx(0x0057B7), hx(0xFFD700)),
	"es": func(x, y float64) rgb {
		if y > 0.25 && y < 0.75 {
			return hx(0xF1BF00)
		}
		return hx(0xAA151B)
	},
	"pt": func(x, y float64) rgb { // Brasil (portugisisk som i Brasil, samme som Yggdrasill Zip)
		u, v := x*10, y*7
		if math.Hypot(u-5, v-3.5) < 1.75 {
			return hx(0x002776) // blå kule
		}
		if math.Abs(u-5)/4.15+math.Abs(v-3.5)/2.8 <= 1 {
			return hx(0xFEDF00) // gul rombe
		}
		return hx(0x009739)
	},
	"zh": func(x, y float64) rgb {
		u, v := x*30, y*20
		yellow := hx(0xFFDE00)
		if star(u, v, 5, 5, 3.2) {
			return yellow
		}
		for _, p := range [][2]float64{{10, 2}, {12, 4}, {12, 7}, {10, 9}} {
			if star(u, v, p[0], p[1], 1.2) {
				return yellow
			}
		}
		return hx(0xEE1C25)
	},
	"ru": horizontal(hx(0xFFFFFF), hx(0x0039A6), hx(0xD52B1E)),
	"tr": func(x, y float64) rgb { // Tyrkia: hvit halvmåne og stjerne på rødt
		u, v := x*30, y*20
		white := hx(0xFFFFFF)
		if math.Hypot(u-11.25, v-10) < 5 && math.Hypot(u-12.5, v-10) >= 4 {
			return white
		}
		if star(u, v, 17.5, 10, 2.5) {
			return white
		}
		return hx(0xE30A17)
	},
	"ja": func(x, y float64) rgb { // Japan: rød sirkel på hvitt
		if math.Hypot(x*3-1.5, y*2-1) < 0.6 {
			return hx(0xBC002D)
		}
		return hx(0xFFFFFF)
	},
	"ko": func(x, y float64) rgb { // Sør-Korea, forenklet: taegeuk og fire svarte streker
		u, v := x*3, y*2
		d := math.Hypot(u-1.5, v-1)
		if d < 0.5 {
			// Rød øverst, blå nederst, med S-kurve i midten.
			du, dv := u-1.5, v-1
			red := dv < 0
			if math.Hypot(du+0.25, dv) < 0.25 {
				red = true
			} else if math.Hypot(du-0.25, dv) < 0.25 {
				red = false
			}
			if red {
				return hx(0xCD2E3A)
			}
			return hx(0x0047A0)
		}
		for _, c := range [][2]float64{{0.5, 0.45}, {2.5, 0.45}, {0.5, 1.55}, {2.5, 1.55}} {
			if math.Abs(u-c[0]) < 0.28 && math.Abs(v-c[1]) < 0.18 {
				return hx(0x000000)
			}
		}
		return hx(0xFFFFFF)
	},
}

// FlagImage tegner flagget for et språk i gitt størrelse, med glatte kanter og en
// tynn grå ramme (så hvite flagg synes mot hvit bakgrunn). Ukjent språk gir et grått felt.
func FlagImage(code string, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	f, ok := flags[code]
	if !ok {
		f = func(x, y float64) rgb { return hx(0xCCCCCC) }
	}
	const ss = 4 // 4x4 punkter per piksel
	for py := 0; py < h; py++ {
		for px := 0; px < w; px++ {
			if px == 0 || py == 0 || px == w-1 || py == h-1 {
				img.SetRGBA(px, py, hx(0x9A9A9A))
				continue
			}
			var r, g, b int
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := (float64(px-1) + (float64(sx)+0.5)/ss) / float64(w-2)
					y := (float64(py-1) + (float64(sy)+0.5)/ss) / float64(h-2)
					col := f(x, y)
					r += int(col.R)
					g += int(col.G)
					b += int(col.B)
				}
			}
			n := ss * ss
			img.SetRGBA(px, py, rgb{uint8(r / n), uint8(g / n), uint8(b / n), 0xFF})
		}
	}
	return img
}
