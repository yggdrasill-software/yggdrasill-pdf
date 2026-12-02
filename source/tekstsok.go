package main

// Tekstsøk i leseren: finner ord og uttrykk i selve teksten i PDF-en.
// Windows' PDF-motor gir ikke ut teksten, så vi bruker vår egen tekstleser
// (den samme som finner kapitlene, tekstkapitler.go). Teksten på hver side leses
// én gang i bakgrunnen og holdes som vanlig tekst, sammen med plasseringen til hvert
// tegn, så treffene kan markeres. Store/små bokstaver spiller ingen rolle.
// Ingen Windows-avhengigheter.

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"golang.org/x/text/unicode/norm"
)

// NormRect er et område på siden slik den vises, målt fra 0 til 1
// (0,0 = øverst til venstre, 1,1 = nederst til høyre).
type NormRect struct{ X0, Y0, X1, Y1 float64 }

// SearchHit er ett treff: siden (fra 0) og hvilket treff på siden (fra 0).
type SearchHit struct{ Page, N int }

// TextSearch er teksten i én PDF, klar til å søke i. Plasseringen til hvert tegn
// lagres kompakt, så selve PDF-en ikke trenger å holdes i minnet.
type TextSearch struct {
	text   []string               // tilpasset tekst per side
	boxes  [][]box32              // plasseringen til hvert tegn i text (samme rekkefølge)
	bounds []model.PageBoundaries // synlig område og vridning per side
}

// box32 er glyphBox med mindre tall (halve minnet).
type box32 struct{ X0, X1, Y, H float32 }

// OpenTextSearch leser teksten på alle sidene. progress kalles underveis
// (ferdige sider, totalt); svarer den false, avbrytes lesingen.
func OpenTextSearch(path string, progress func(done, total int) bool) (ts *TextSearch, err error) {
	defer guard(&err)
	f, err := readFile(path) // dekryptert i minnet hvis fila har passord
	if err != nil {
		return nil, err
	}
	ctx, err := api.ReadValidateAndOptimize(bg, f, newConf(), nil)
	if err != nil {
		return nil, err
	}
	ts = &TextSearch{}
	ts.bounds, _ = ctx.PageBoundaries(bg, nil)
	fonts := map[string]*pdfFont{}
	n := ctx.PageCount
	for p := 1; p <= n; p++ {
		var sink glyphSink
		pageLinesSink(ctx, p, fonts, &sink)
		rs, idx := normText(sink.runes)
		bx := make([]box32, len(idx))
		for i, j := range idx {
			g := sink.boxes[j]
			bx[i] = box32{float32(g.X0), float32(g.X1), float32(g.Y), float32(g.H)}
		}
		ts.text = append(ts.text, string(rs))
		ts.boxes = append(ts.boxes, bx)
		if progress != nil && (p%10 == 0 || p == n) && !progress(p, n) {
			return nil, errCancelled
		}
	}
	return ts, nil
}

type cancelErr struct{}

func (cancelErr) Error() string { return "avbrutt" }

var errCancelled error = cancelErr{}

// HasText sier om PDF-en har tekst å søke i (skannede sider har bare bilder).
func (ts *TextSearch) HasText() bool {
	for _, t := range ts.text {
		if strings.TrimSpace(t) != "" {
			return true
		}
	}
	return false
}

// Find gir alle treffene, side for side.
func (ts *TextSearch) Find(query string) []SearchHit {
	q := normQuery(query)
	if q == "" {
		return nil
	}
	var hits []SearchHit
	for p, t := range ts.text {
		for n := range len(occurrences(t, q)) {
			hits = append(hits, SearchHit{p, n})
		}
	}
	return hits
}

// PageRects gir områdene som skal markeres for hvert treff på siden (fra 0).
// Ett treff kan ha flere områder hvis det går over linjeskift.
func (ts *TextSearch) PageRects(page int, query string) [][]NormRect {
	q := normQuery(query)
	if q == "" || page < 0 || page >= len(ts.text) {
		return nil
	}
	s, bx := ts.text[page], ts.boxes[page]
	qn := utf8.RuneCountInString(q)
	var out [][]NormRect
	for _, off := range occurrences(s, q) {
		ro := utf8.RuneCountInString(s[:off])
		var boxes []glyphBox
		for i := ro; i < ro+qn && i < len(bx); i++ {
			if b := bx[i]; b.H > 0 {
				boxes = append(boxes, glyphBox{float64(b.X0), float64(b.X1), float64(b.Y), float64(b.H)})
			}
		}
		out = append(out, ts.toView(page, lineRects(boxes)))
	}
	return out
}

// occurrences gir hvor (byte-posisjon) q står i s, uten overlapp.
func occurrences(s, q string) []int {
	var offs []int
	if q == "" {
		return nil // tomt søk ville gitt uendelig mange treff
	}
	for start := 0; ; {
		i := strings.Index(s[start:], q)
		if i < 0 {
			return offs
		}
		offs = append(offs, start+i)
		start += i + len(q)
	}
}

// lineRects slår tegnene sammen til ett område per linje.
type pdfRect struct{ x0, y0, x1, y1 float64 } // PDF-koordinater, y oppover

func lineRects(boxes []glyphBox) []pdfRect {
	var out []pdfRect
	lastY := math.NaN()
	for _, b := range boxes {
		top, bot := b.Y+0.85*b.H, b.Y-0.25*b.H
		x0, x1 := math.Min(b.X0, b.X1), math.Max(b.X0, b.X1)
		if n := len(out); n > 0 && math.Abs(b.Y-lastY) <= 0.5*b.H {
			r := &out[n-1]
			r.x0, r.x1 = math.Min(r.x0, x0), math.Max(r.x1, x1)
			r.y0, r.y1 = math.Min(r.y0, bot), math.Max(r.y1, top)
			continue
		}
		out = append(out, pdfRect{x0, bot, x1, top})
		lastY = b.Y
	}
	return out
}

// toView regner om fra PDF-koordinater til siden slik den vises (beskåret og vridd).
func (ts *TextSearch) toView(page int, rects []pdfRect) []NormRect {
	llx, lly, urx, ury, rot := 0.0, 0.0, 612.0, 792.0, 0
	if page < len(ts.bounds) {
		pb := ts.bounds[page]
		if cb := pb.CropBox(); cb != nil && cb.Width() > 0 && cb.Height() > 0 {
			llx, lly, urx, ury = cb.LL.X, cb.LL.Y, cb.UR.X, cb.UR.Y
		}
		rot = pb.Rot
	}
	return ViewRects(rects, llx, lly, urx, ury, rot)
}

// ViewRects gjør selve omregningen (egen funksjon så den kan testes).
func ViewRects(rects []pdfRect, llx, lly, urx, ury float64, rot int) []NormRect {
	w, h := urx-llx, ury-lly
	rot = ((rot % 360) + 360) % 360
	pt := func(x, y float64) (float64, float64) {
		u, v := (x-llx)/w, (ury-y)/h // 0..1, v nedover
		switch rot {
		case 90:
			return 1 - v, u
		case 180:
			return 1 - u, 1 - v
		case 270:
			return v, 1 - u
		}
		return u, v
	}
	var out []NormRect
	for _, r := range rects {
		ax, ay := pt(r.x0, r.y0)
		bx, by := pt(r.x1, r.y1)
		out = append(out, NormRect{math.Min(ax, bx), math.Min(ay, by), math.Max(ax, bx), math.Max(ay, by)})
	}
	return out
}

// normText gjør teksten klar til å søke i: små bokstaver, ett mellomrom der det
// er flere (også linjeskift), og orddeling ved linjeslutt («for-↵klaring») fjernes.
// idx sier hvilket tegn i originalen hvert tegn i resultatet kom fra.
func normText(rs []rune) (out []rune, idx []int) {
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if r == '­' { // myk bindestrek
			continue
		}
		if (r == '-' || r == '‐') && i+1 < len(rs) && rs[i+1] == '\n' && len(out) > 0 && unicode.IsLetter(out[len(out)-1]) {
			if i+2 < len(rs) && unicode.IsLower(rs[i+2]) {
				i++ // hopp over både bindestreken og linjeskiftet
				continue
			}
		}
		// NFKC tegn for tegn (funn P2): f.eks. Kangxi-tegnet «⽇» (U+2F47), som
		// Chrome og Edge kan legge i PDF-er, blir det vanlige «日», og «ﬁ» blir «fi».
		// Ett tegn om gangen, så markeringen fortsatt peker på riktig sted.
		for _, n := range nfkcRune(r) {
			n = foldRune(n)
			if n == ' ' && (len(out) == 0 || out[len(out)-1] == ' ') {
				continue
			}
			out = append(out, n)
			idx = append(idx, i)
		}
	}
	return out, idx
}

// nfkcRune gir NFKC-formen av ett tegn (vanlige ASCII-tegn går rett gjennom).
func nfkcRune(r rune) []rune {
	if r < 0x80 {
		return []rune{r}
	}
	return []rune(norm.NFKC.String(string(r)))
}

func foldRune(r rune) rune {
	switch r {
	case '‘', '’', 'ʼ':
		return '\''
	case '“', '”', '«', '»':
		return '"'
	}
	if unicode.IsSpace(r) {
		return ' '
	}
	return unicode.ToLower(r)
}

func normQuery(q string) string {
	rs, _ := normText([]rune(q))
	return strings.TrimSpace(string(rs))
}
