package main

// Kapitler funnet i teksten. Mange PDF-bøker har ingen innebygd innholdsliste
// (bokmerker). Da leser vi teksten på hver side og ser etter overskrifter:
// linjer som «Chapter 1 – …», «BOOK I.», «Kapittel 3» o.l., eller (hvis ingen
// slike finnes) linjer med mye større skrift enn resten øverst på en side.
// Ingen Windows-avhengigheter, så det kan testes overalt.

import (
	"bytes"
	"encoding/hex"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

const maxTextPages = 3000 // så mange sider leses (mer enn nok for en tykk bok)

// textLine er én linje tekst på en side, med skriftstørrelsen den er skrevet med.
type textLine struct {
	Text string
	Size float64
}

// FindTextChapters leser teksten i PDF-en og finner kapitlene.
func FindTextChapters(path string) (items []OutlineItem, err error) {
	defer guard(&err)
	pages, err := ReadTextLines(path)
	if err != nil {
		return nil, err
	}
	return ChaptersFromLines(pages), nil
}

// ReadTextLines gir tekstlinjene på hver side (så godt det lar seg gjøre).
func ReadTextLines(path string) (pages [][]textLine, err error) {
	defer guard(&err)
	f, err := readFile(path) // dekryptert i minnet hvis fila har passord
	if err != nil {
		return nil, err
	}
	ctx, err := api.ReadValidateAndOptimize(bg, f, newConf(), nil)
	if err != nil {
		return nil, err
	}
	fc := map[string]*pdfFont{}
	n := min(ctx.PageCount, maxTextPages)
	for p := 1; p <= n; p++ {
		pages = append(pages, pageLines(ctx, p, fc))
	}
	return pages, nil
}

func pageLines(ctx *model.Context, p int, cache map[string]*pdfFont) (lines []textLine) {
	return pageLinesSink(ctx, p, cache, nil)
}

func pageLinesSink(ctx *model.Context, p int, cache map[string]*pdfFont, sink *glyphSink) (lines []textLine) {
	defer func() {
		if recover() != nil {
			lines = nil // en rar side skal bare hoppes over
		}
	}()
	r, err := pdfcpu.ExtractPageContent(bg, ctx, p)
	if err != nil {
		return nil
	}
	content, err := io.ReadAll(io.LimitReader(r, 50<<20))
	if err != nil {
		return nil
	}
	d, _, inh, err := ctx.PageDict(bg, p, true)
	if err != nil {
		return nil
	}
	var res types.Dict
	if o, ok := d.Find("Resources"); ok {
		res, _ = ctx.DereferenceDict(o)
	}
	if res == nil && inh != nil {
		res = inh.Resources
	}
	return runContentSink(content, resFonts(ctx, res, cache), xobjResolver(ctx, res, cache), sink)
}

// resFonts gir skriftene i et Resources-oppslag (med felles hurtigbuffer).
func resFonts(ctx *model.Context, res types.Dict, cache map[string]*pdfFont) map[string]*pdfFont {
	fonts := map[string]*pdfFont{}
	if res == nil {
		return fonts
	}
	o, ok := res.Find("Font")
	if !ok {
		return fonts
	}
	fd, err := ctx.DereferenceDict(o)
	if err != nil {
		return fonts
	}
	for name, fo := range fd {
		key := name
		if ir, ok := fo.(types.IndirectRef); ok {
			key = "#" + ir.ObjectNumber.String()
		}
		if cached, ok := cache[key]; ok {
			fonts[name] = cached
			continue
		}
		f := loadFont(ctx, fo)
		cache[key] = f
		fonts[name] = f
	}
	return fonts
}

// formXObject er innholdet i et skjema-objekt (Form XObject) som en side tegner med «Do».
// Mange PDF-er (f.eks. laget med «Skriv ut til PDF») har all teksten inni slike.
type formXObject struct {
	content []byte
	fonts   map[string]*pdfFont
	resolve func(name string) (formXObject, bool)
	m       matrix
}

func xobjResolver(ctx *model.Context, res types.Dict, cache map[string]*pdfFont) func(string) (formXObject, bool) {
	if res == nil {
		return nil
	}
	o, ok := res.Find("XObject")
	if !ok {
		return nil
	}
	xd, err := ctx.DereferenceDict(o)
	if err != nil || xd == nil {
		return nil
	}
	return func(name string) (formXObject, bool) {
		xo, ok := xd.Find(name)
		if !ok {
			return formXObject{}, false
		}
		sd, _, err := ctx.DereferenceStreamDict(xo)
		if err != nil || sd == nil {
			return formXObject{}, false
		}
		if st := sd.Dict.NameEntry("Subtype"); st == nil || *st != "Form" {
			return formXObject{}, false // bilder o.l. har ingen tekst
		}
		if sd.Decode() != nil || len(sd.Content) > 50<<20 {
			return formXObject{}, false
		}
		fx := formXObject{content: sd.Content, m: identity}
		if a, ok := sd.Dict.Find("Matrix"); ok {
			if arr, err := ctx.DereferenceArray(a); err == nil && len(arr) == 6 {
				for i := range 6 {
					if v, err := ctx.DereferenceNumber(arr[i]); err == nil {
						fx.m[i] = v
					}
				}
			}
		}
		sub := res
		if r, ok := sd.Dict.Find("Resources"); ok {
			if d, err := ctx.DereferenceDict(r); err == nil && d != nil {
				sub = d
			}
		}
		fx.fonts = resFonts(ctx, sub, cache)
		fx.resolve = xobjResolver(ctx, sub, cache)
		return fx, true
	}
}

// ---------- Skrifter: fra koder i PDF-en til bokstaver ----------

type pdfFont struct {
	twoByte bool
	toUni   map[uint32]string
	enc     [256]rune
	widths  map[uint32]float64 // bredden på hvert tegn, i tusendeler av skriftstørrelsen
	dw      float64            // standardbredde
}

func loadFont(ctx *model.Context, o types.Object) *pdfFont {
	f := &pdfFont{enc: winAnsi, dw: 500}
	d, err := ctx.DereferenceDict(o)
	if err != nil || d == nil {
		return f
	}
	if st := d.NameEntry("Subtype"); st != nil && *st == "Type0" {
		f.twoByte = true
	}
	f.loadWidths(ctx, d)
	if tu, ok := d.Find("ToUnicode"); ok {
		if sd, _, err := ctx.DereferenceStreamDict(tu); err == nil && sd != nil {
			if sd.Decode() == nil {
				f.toUni = parseToUnicode(sd.Content)
			}
		}
	}
	if eo, ok := d.Find("Encoding"); ok && !f.twoByte {
		if eo, err := ctx.Dereference(eo); err == nil {
			switch e := eo.(type) {
			case types.Name:
				if e == "MacRomanEncoding" {
					f.enc = macRoman()
				}
			case types.Dict:
				if b := e.NameEntry("BaseEncoding"); b != nil && *b == "MacRomanEncoding" {
					f.enc = macRoman()
				}
				if diff, ok := e.Find("Differences"); ok {
					if arr, err := ctx.DereferenceArray(diff); err == nil {
						code := 0
						for _, it := range arr {
							switch v := it.(type) {
							case types.Integer:
								code = int(v)
							case types.Name:
								if code >= 0 && code < 256 {
									if r := glyphRune(string(v)); r != 0 {
										f.enc[code] = r
									}
								}
								code++
							}
						}
					}
				}
			}
		}
	}
	return f
}

// loadWidths leser bredden på tegnene (Widths for enkle skrifter, W for Type0).
func (f *pdfFont) loadWidths(ctx *model.Context, d types.Dict) {
	num := func(o types.Object) (float64, bool) {
		v, err := ctx.DereferenceNumber(o)
		return v, err == nil
	}
	f.widths = map[uint32]float64{}
	if !f.twoByte {
		first := 0
		if o, ok := d.Find("FirstChar"); ok {
			if v, ok := num(o); ok {
				first = int(v)
			}
		}
		if o, ok := d.Find("Widths"); ok {
			if arr, err := ctx.DereferenceArray(o); err == nil {
				for i, w := range arr {
					if v, ok := num(w); ok {
						f.widths[uint32(first+i)] = v
					}
				}
			}
		}
		return
	}
	f.dw = 1000
	o, ok := d.Find("DescendantFonts")
	if !ok {
		return
	}
	arr, err := ctx.DereferenceArray(o)
	if err != nil || len(arr) == 0 {
		return
	}
	cd, err := ctx.DereferenceDict(arr[0])
	if err != nil || cd == nil {
		return
	}
	if o, ok := cd.Find("DW"); ok {
		if v, ok := num(o); ok {
			f.dw = v
		}
	}
	wo, ok := cd.Find("W")
	if !ok {
		return
	}
	w, err := ctx.DereferenceArray(wo)
	if err != nil {
		return
	}
	for i := 0; i < len(w) && len(f.widths) < 70000; {
		c1, ok := num(w[i])
		if !ok || i+1 >= len(w) {
			break
		}
		if list, err := ctx.DereferenceArray(w[i+1]); err == nil && list != nil {
			for k, x := range list {
				if v, ok := num(x); ok {
					f.widths[uint32(int(c1)+k)] = v
				}
			}
			i += 2
			continue
		}
		if i+2 >= len(w) {
			break
		}
		c2, ok1 := num(w[i+1])
		v, ok2 := num(w[i+2])
		if ok1 && ok2 && c2 >= c1 && c2-c1 < 70000 {
			for c := int(c1); c <= int(c2); c++ {
				f.widths[uint32(c)] = v
			}
		}
		i += 3
	}
}

// decode gjør kodene om til tekst og gir også hvor bred teksten er
// (i tusendeler av skriftstørrelsen).
func (f *pdfFont) decode(b []byte) (string, float64) {
	var sb strings.Builder
	width := 0.0
	f.each(b, func(s string, w float64) {
		sb.WriteString(s)
		width += w
	})
	return sb.String(), width
}

// each går gjennom kodene ett tegn om gangen: teksten tegnet gir ("" hvis ukjent)
// og bredden (i tusendeler av skriftstørrelsen).
func (f *pdfFont) each(b []byte, fn func(s string, w float64)) {
	if f == nil {
		f = &pdfFont{enc: winAnsi, dw: 500}
	}
	step := 1
	if f.twoByte {
		step = 2
	}
	for i := 0; i+step <= len(b); i += step {
		code := uint32(b[i])
		if step == 2 {
			code = code<<8 | uint32(b[i+1])
		}
		w, ok := f.widths[code]
		if !ok {
			w = f.dw
		}
		s := ""
		if f.toUni != nil {
			s = f.toUni[code]
		}
		if s == "" && step == 1 {
			if r := f.enc[code]; r != 0 {
				s = string(r)
			}
		}
		fn(s, w)
	}
}

var hexTok = regexp.MustCompile(`<([0-9A-Fa-f\s]*)>|\[|\]`)

// parseToUnicode leser bfchar- og bfrange-delene i en ToUnicode-CMap.
func parseToUnicode(b []byte) map[uint32]string {
	m := map[uint32]string{}
	s := string(b)
	for _, sec := range []string{"bfchar", "bfrange"} {
		rest := s
		for {
			i := strings.Index(rest, "begin"+sec)
			if i < 0 {
				break
			}
			rest = rest[i+len("begin"+sec):]
			j := strings.Index(rest, "end"+sec)
			if j < 0 {
				break
			}
			block := rest[:j]
			rest = rest[j:]
			toks := hexTok.FindAllStringSubmatch(block, -1)
			if sec == "bfchar" {
				for k := 0; k+1 < len(toks); k += 2 {
					src, ok1 := hexNum(toks[k][1])
					dst, ok2 := utf16Hex(toks[k+1][1])
					if ok1 && ok2 {
						m[src] = dst
					}
				}
				continue
			}
			for k := 0; k+2 < len(toks); {
				lo, ok1 := hexNum(toks[k][1])
				hi, ok2 := hexNum(toks[k+1][1])
				if !ok1 || !ok2 || hi < lo || hi-lo > 0xFFFF {
					break
				}
				if toks[k+2][0] == "[" {
					k += 3
					for c := lo; k < len(toks) && toks[k][0] != "]"; k, c = k+1, c+1 {
						if d, ok := utf16Hex(toks[k][1]); ok {
							m[c] = d
						}
					}
					k++ // ]
					continue
				}
				start := toks[k+2][1]
				for c := lo; c <= hi; c++ {
					if d, ok := utf16Hex(start); ok {
						r := []rune(d)
						if len(r) > 0 {
							r[len(r)-1] += rune(c - lo)
							m[c] = string(r)
						}
					}
				}
				k += 3
			}
		}
	}
	return m
}

func hexNum(h string) (uint32, bool) {
	h = strings.Join(strings.Fields(h), "")
	if h == "" || len(h) > 8 {
		return 0, false
	}
	v, err := strconv.ParseUint(h, 16, 32)
	return uint32(v), err == nil
}

func utf16Hex(h string) (string, bool) {
	h = strings.Join(strings.Fields(h), "")
	b, err := hex.DecodeString(h)
	if err != nil || len(b) == 0 {
		return "", false
	}
	if len(b)%2 == 1 {
		return string(rune(b[0])), true
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
	}
	return string(utf16.Decode(u)), true
}

// ---------- Innholdet på en side ----------

type ctok struct {
	kind byte // 'n' tall, 's' streng, '/' navn, 'o' operator, '[' ']'
	num  float64
	str  []byte
	name string
}

type matrix [6]float64

func (a matrix) mul(b matrix) matrix {
	return matrix{
		a[0]*b[0] + a[1]*b[2], a[0]*b[1] + a[1]*b[3],
		a[2]*b[0] + a[3]*b[2], a[2]*b[1] + a[3]*b[3],
		a[4]*b[0] + a[5]*b[2] + b[4], a[4]*b[1] + a[5]*b[3] + b[5],
	}
}

var identity = matrix{1, 0, 0, 1, 0, 0}

// runContent går gjennom tekstoperatorene og setter sammen linjer.
func runContent(b []byte, fonts map[string]*pdfFont) []textLine { return runContentX(b, fonts, nil) }

// runContentX er som runContent, men følger også skjema-objekter («Do»).
func runContentX(b []byte, fonts map[string]*pdfFont, resolve func(string) (formXObject, bool)) []textLine {
	return runContentSink(b, fonts, resolve, nil)
}

// glyphBox er der et tegn står på siden (i PDF-ens koordinater): fra X0 til X1
// langs grunnlinjen Y, med skrifthøyde H (0 for mellomrom og linjeskift vi legger til).
type glyphBox struct{ X0, X1, Y, H float64 }

// glyphSink samler hvert tegn med plasseringen (brukes av tekstsøket).
type glyphSink struct {
	runes []rune
	boxes []glyphBox
}

func (g *glyphSink) add(s string, b glyphBox) {
	rs := []rune(s)
	w := (b.X1 - b.X0) / float64(max(1, len(rs)))
	for i, r := range rs { // flere bokstaver fra ett tegn (f.eks. «ﬁ»): del bredden
		g.runes = append(g.runes, r)
		g.boxes = append(g.boxes, glyphBox{b.X0 + float64(i)*w, b.X0 + float64(i+1)*w, b.Y, b.H})
	}
}

// runContentSink er runContentX, og legger i tillegg hvert tegn med plassering i sink (hvis ikke nil).
func runContentSink(b []byte, fonts map[string]*pdfFont, resolve func(string) (formXObject, bool), sink *glyphSink) []textLine {
	var lines []textLine
	var cur strings.Builder
	curY, curSize, endX := math.NaN(), 0.0, 0.0
	flush := func() {
		if sink != nil && cur.Len() > 0 {
			sink.add("\n", glyphBox{X0: endX, X1: endX, Y: curY})
		}
		if t := strings.Join(strings.Fields(cur.String()), " "); t != "" {
			lines = append(lines, textLine{Text: t, Size: math.Round(curSize*10) / 10})
		}
		cur.Reset()
		curSize = 0
	}
	ctm, tm, tlm := identity, identity, identity
	var stack []matrix
	var font *pdfFont
	size, leading := 0.0, 0.0
	depth := 0
	show := func(s []byte) {
		t, w := font.decode(s)
		adv := w / 1000 * size
		if t == "" {
			tm = matrix{1, 0, 0, 1, adv, 0}.mul(tm)
			return
		}
		trm := tm.mul(ctm)
		x, y := trm[4], trm[5]
		eff := size * math.Hypot(trm[2], trm[3])
		if eff <= 0 {
			eff = math.Abs(size)
		}
		if math.IsNaN(curY) || math.Abs(y-curY) > 0.5*math.Max(eff, 1) {
			flush()
			curY = y
		} else if x > endX+0.15*eff && cur.Len() > 0 {
			cur.WriteByte(' ') // et tydelig hopp bortover = mellomrom mellom ord
			if sink != nil {
				sink.add(" ", glyphBox{X0: endX, X1: x, Y: y})
			}
		}
		if sink != nil {
			m := tm
			font.each(s, func(ct string, cw float64) {
				x0 := m.mul(ctm)[4]
				m = matrix{1, 0, 0, 1, cw / 1000 * size, 0}.mul(m)
				if ct != "" {
					sink.add(ct, glyphBox{X0: x0, X1: m.mul(ctm)[4], Y: y, H: eff})
				}
			})
		}
		cur.WriteString(t)
		curSize = math.Max(curSize, eff)
		tm = matrix{1, 0, 0, 1, adv, 0}.mul(tm)
		endX = tm.mul(ctm)[4]
	}
	var run func(b []byte, fonts map[string]*pdfFont, resolve func(string) (formXObject, bool))
	run = func(b []byte, fonts map[string]*pdfFont, resolve func(string) (formXObject, bool)) {
		var ops []ctok
		lx := lexer{b: b}
		for {
			t, ok := lx.next()
			if !ok {
				break
			}
			if t.kind != 'o' {
				ops = append(ops, t)
				if len(ops) > 4096 {
					ops = ops[len(ops)-4096:]
				}
				continue
			}
			num := func(i int) float64 { // i-te operand fra slutten
				if len(ops) > i && ops[len(ops)-1-i].kind == 'n' {
					return ops[len(ops)-1-i].num
				}
				return 0
			}
			switch t.name {
			case "q":
				stack = append(stack, ctm)
			case "Q":
				if n := len(stack); n > 0 {
					ctm, stack = stack[n-1], stack[:n-1]
				}
			case "cm":
				ctm = matrix{num(5), num(4), num(3), num(2), num(1), num(0)}.mul(ctm)
			case "BT":
				tm, tlm = identity, identity
			case "Tf":
				size = num(0)
				if len(ops) >= 2 && ops[len(ops)-2].kind == '/' {
					font = fonts[ops[len(ops)-2].name]
				}
			case "TL":
				leading = num(0)
			case "Tm":
				tm = matrix{num(5), num(4), num(3), num(2), num(1), num(0)}
				tlm = tm
			case "Td", "TD":
				if t.name == "TD" {
					leading = -num(0)
				}
				tlm = matrix{1, 0, 0, 1, num(1), num(0)}.mul(tlm)
				tm = tlm
			case "T*":
				tlm = matrix{1, 0, 0, 1, 0, -leading}.mul(tlm)
				tm = tlm
			case "Tj", "'", "\"":
				if t.name != "Tj" {
					tlm = matrix{1, 0, 0, 1, 0, -leading}.mul(tlm)
					tm = tlm
				}
				if len(ops) > 0 && ops[len(ops)-1].kind == 's' {
					show(ops[len(ops)-1].str)
				}
			case "TJ":
				start := len(ops) - 1
				for start >= 0 && ops[start].kind != '[' {
					start--
				}
				if start >= 0 {
					for _, a := range ops[start+1:] {
						switch a.kind {
						case 's':
							show(a.str)
						case 'n':
							if a.num < -150 { // stor avstand = mellomrom mellom ord
								cur.WriteByte(' ')
								if sink != nil {
									sink.add(" ", glyphBox{X0: endX, X1: endX, Y: curY})
								}
							}
							tm = matrix{1, 0, 0, 1, -a.num / 1000 * size, 0}.mul(tm)
						}
					}
				}
			case "BI":
				lx.skipInlineImage()
			case "Do":
				if resolve != nil && depth < 6 && len(ops) > 0 && ops[len(ops)-1].kind == '/' {
					if fx, ok := resolve(ops[len(ops)-1].name); ok {
						saved, savedTm, savedTlm, savedFont, savedSize := ctm, tm, tlm, font, size
						ctm = fx.m.mul(ctm)
						depth++
						run(fx.content, fx.fonts, fx.resolve)
						depth--
						ctm, tm, tlm, font, size = saved, savedTm, savedTlm, savedFont, savedSize
					}
				}
			}
			ops = ops[:0]
		}
	}
	run(b, fonts, resolve)
	flush()
	return lines
}

// lexer deler et innholdsstrøm-område opp i tokens.
type lexer struct {
	b []byte
	i int
}

func isDelim(c byte) bool {
	return strings.IndexByte("()<>[]{}/%", c) >= 0 || isWhite(c)
}

func isWhite(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == '\f' || c == 0
}

func (l *lexer) next() (ctok, bool) {
	b := l.b
	for l.i < len(b) {
		c := b[l.i]
		switch {
		case isWhite(c):
			l.i++
		case c == '%':
			for l.i < len(b) && b[l.i] != '\n' && b[l.i] != '\r' {
				l.i++
			}
		case c == '(':
			return ctok{kind: 's', str: l.literal()}, true
		case c == '<':
			if l.i+1 < len(b) && b[l.i+1] == '<' {
				l.i += 2
				continue // ordbøker (f.eks. i BDC) trengs ikke
			}
			j := bytes.IndexByte(b[l.i:], '>')
			if j < 0 {
				l.i = len(b)
				return ctok{}, false
			}
			h := strings.Join(strings.Fields(string(b[l.i+1:l.i+j])), "")
			l.i += j + 1
			if len(h)%2 == 1 {
				h += "0"
			}
			s, _ := hex.DecodeString(h)
			return ctok{kind: 's', str: s}, true
		case c == '>':
			l.i++
		case c == '[' || c == ']':
			l.i++
			return ctok{kind: c}, true
		case c == '{' || c == '}':
			l.i++
		case c == '/':
			j := l.i + 1
			for j < len(b) && !isDelim(b[j]) {
				j++
			}
			t := ctok{kind: '/', name: string(b[l.i+1 : j])}
			l.i = j
			return t, true
		default:
			j := l.i
			for j < len(b) && !isDelim(b[j]) {
				j++
			}
			if j == l.i {
				l.i++
				continue
			}
			w := string(b[l.i:j])
			l.i = j
			if (w[0] >= '0' && w[0] <= '9') || w[0] == '-' || w[0] == '+' || w[0] == '.' {
				if v, err := strconv.ParseFloat(w, 64); err == nil {
					return ctok{kind: 'n', num: v}, true
				}
			}
			return ctok{kind: 'o', name: w}, true
		}
	}
	return ctok{}, false
}

func (l *lexer) literal() []byte {
	b := l.b
	l.i++ // (
	depth := 1
	var out []byte
	for l.i < len(b) {
		c := b[l.i]
		l.i++
		switch c {
		case '\\':
			if l.i >= len(b) {
				return out
			}
			e := b[l.i]
			l.i++
			switch e {
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case '\r', '\n':
				if e == '\r' && l.i < len(b) && b[l.i] == '\n' {
					l.i++
				}
			default:
				if e >= '0' && e <= '7' {
					v := int(e - '0')
					for k := 0; k < 2 && l.i < len(b) && b[l.i] >= '0' && b[l.i] <= '7'; k++ {
						v = v*8 + int(b[l.i]-'0')
						l.i++
					}
					out = append(out, byte(v))
				} else {
					out = append(out, e)
				}
			}
		case '(':
			depth++
			out = append(out, c)
		case ')':
			depth--
			if depth == 0 {
				return out
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}

func (l *lexer) skipInlineImage() {
	if k := bytes.Index(l.b[l.i:], []byte("ID")); k >= 0 {
		l.i += k + 2
	}
	for l.i+2 < len(l.b) {
		if isWhite(l.b[l.i]) && l.b[l.i+1] == 'E' && l.b[l.i+2] == 'I' && (l.i+3 >= len(l.b) || isWhite(l.b[l.i+3])) {
			l.i += 3
			return
		}
		l.i++
	}
	l.i = len(l.b)
}

// ---------- Finne kapitlene ----------

var (
	romanNum     = `(?:[0-9]{1,3}|[ivxlcdm]{1,8}|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|first|second|third)`
	chapterWords = `(chapter|chap\.|kapittel|kapitel|kap\.|chapitre|cap[ií]tulo|capitolo|hoofdstuk|rozdzia[łl]|b[öo]l[üu]m|глава|розділ)`
	reChapter    = regexp.MustCompile(`(?i)^` + chapterWords + `(\s*[0-9]{1,3}\b|\s+` + romanNum + `\b)`)
	reGlued      = regexp.MustCompile(`(?i)^` + chapterWords + `([0-9])`)
	reBareCh     = regexp.MustCompile(`(?i)^` + chapterWords + `\s*([0-9]{1,3}|[ivxlcdm]{1,8})[.:]?$`)
	reBook       = regexp.MustCompile(`(?i)^(book|part|del|bok|buch|teil|livre|partie|libro|parte|deel|cz[ęe][śs][ćc]|kitap|книга|частина|часть)\s+` + romanNum + `\b`)
	reSingle     = regexp.MustCompile(`(?i)^(prologue|epilogue|preface|foreword|introduction|afterword|conclusion|disclaimer|acknowledg(e)?ments|forord|innledning|etterord|prolog|epilog|vorwort|einleitung|nachwort|pr[ée]face|introducci[óo]n|pr[óo]logo|introduzione|prefazione|inleiding|voorwoord|wst[ęe]p|предисловие|введение|вступ|передмова)[.:]?$`)
	reTOCLine    = regexp.MustCompile(`(\.{4,}|…{2,}|\s{3,})\s*[0-9ivxlc]+\s*$|\.\s*\.\s*\.\s*\.`)
	reAsianCh    = regexp.MustCompile(`^第\s*[0-9一二三四五六七八九十百]+\s*[章部篇]`)
	reTrailNum   = regexp.MustCompile(`\s+[0-9]{1,4}$`)
)

// ChaptersFromLines finner kapitlene ut fra tekstlinjene på hver side.
func ChaptersFromLines(pages [][]textLine) []OutlineItem {
	body := bodySize(pages)
	type hit struct {
		page, level int
		title       string
	}
	var hits []hit
	hasBook := false
	for p, lines := range pages {
		var ph []hit
		toc := 0
		for _, l := range lines {
			if reTOCLine.MatchString(l.Text) {
				toc++
			}
		}
		if toc >= 3 {
			continue // innholdsfortegnelsen («Kapittel 1 ....... 6»), ikke selve kapitlene
		}
		for i, l := range lines {
			t := cleanTitle(l.Text)
			if len([]rune(t)) > 160 || reTOCLine.MatchString(l.Text) {
				continue
			}
			t = reGlued.ReplaceAllString(t, "$1 $2") // «Chapter1» → «Chapter 1»
			// Bare «Kapittel 3» på én linje og tittelen på neste: slå dem sammen.
			if reBareCh.MatchString(t) && i+1 < len(lines) {
				next := cleanTitle(lines[i+1].Text)
				if n := len([]rune(next)); n > 0 && n <= 90 && !reChapter.MatchString(next) && (body == 0 || lines[i+1].Size >= body*1.15) {
					t = strings.TrimRight(t, ".:") + " – " + next
				}
			}
			switch {
			case reBook.MatchString(t):
				ph = append(ph, hit{p, 0, t})
			case reChapter.MatchString(t), reAsianCh.MatchString(t):
				ph = append(ph, hit{p, 1, t})
			case reSingle.MatchString(t) && (i < 3 || (body > 0 && l.Size >= body*1.15)):
				ph = append(ph, hit{p, 1, t})
			}
		}
		// Mange treff på én side = innholdsfortegnelsen, ikke selve kapitlene.
		if len(ph) >= 5 {
			continue
		}
		for _, h := range ph {
			if h.level == 0 {
				hasBook = true
			}
		}
		hits = append(hits, ph...)
	}
	var out []OutlineItem
	add := func(page, level int, title string) {
		if !reBareCh.MatchString(title) { // «Kapittel 18» skal ikke bli til «Kapittel»
			title = strings.TrimSpace(reTrailNum.ReplaceAllString(title, ""))
		}
		if title == "" {
			return
		}
		// Samme overskrift øverst på side etter side (topptekst): bare første gang.
		for k := len(out) - 1; k >= 0 && k >= len(out)-3; k-- {
			if strings.EqualFold(out[k].Title, title) {
				return
			}
		}
		out = append(out, OutlineItem{Title: title, Page: page, Level: level})
	}
	for _, h := range hits {
		lvl := h.level
		if !hasBook {
			lvl = 0
		}
		add(h.page, lvl, h.title)
	}
	if len(out) < 2 {
		out = out[:0]
		// Ingen «Kapittel …»-linjer: bruk store overskrifter øverst på sidene.
		if body > 0 {
			for p, lines := range pages {
				for i, l := range lines {
					if i >= 3 {
						break
					}
					t := cleanTitle(l.Text)
					n := len([]rune(t))
					if l.Size >= body*1.6 && n >= 2 && n <= 90 && strings.IndexFunc(t, unicode.IsLetter) >= 0 && !reTOCLine.MatchString(l.Text) {
						add(p, 0, t)
						break
					}
				}
			}
			if len(out) < 2 || len(out) > len(pages)/2+1 {
				out = nil
			}
		}
	}
	// Innholdsfortegnelsen i boka har ofte de penest skrevne titlene (og mangler aldri
	// mellomrom): bruk dem der overskriften i teksten er den samme. Finnes ingen
	// overskrifter i teksten, brukes innholdsfortegnelsen alene.
	toc := tocEntries(pages)
	if len(out) == 0 && len(toc) >= 2 {
		out = tocChapters(pages, toc)
	} else {
		for i := range out {
			k := normKey(out[i].Title)
			for _, e := range toc {
				if ek := normKey(e.title); ek == k || (len(k) >= 10 && strings.HasPrefix(ek, k)) {
					out[i].Title = e.title
					break
				}
			}
		}
	}
	for i := range out {
		out[i].HasKids = i+1 < len(out) && out[i+1].Level > out[i].Level
	}
	if len(out) > maxOutlineItems {
		out = out[:maxOutlineItems]
	}
	return out
}

// bodySize er den vanligste skriftstørrelsen (vektet med antall tegn).
func bodySize(pages [][]textLine) float64 {
	count := map[float64]int{}
	for _, lines := range pages {
		for _, l := range lines {
			if l.Size > 0 {
				count[math.Round(l.Size)] += len(l.Text)
			}
		}
	}
	type kv struct {
		size float64
		n    int
	}
	var all []kv
	for s, n := range count {
		all = append(all, kv{s, n})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].n > all[j].n || (all[i].n == all[j].n && all[i].size < all[j].size) })
	if len(all) == 0 {
		return 0
	}
	return all[0].size
}

// ---------- Tegnsett for enkle skrifter ----------

var winAnsi = func() (t [256]rune) {
	for i := 0x20; i < 0x7F; i++ {
		t[i] = rune(i)
	}
	for i := 0xA0; i <= 0xFF; i++ {
		t[i] = rune(i)
	}
	extra := map[int]rune{0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…', 0x86: '†', 0x87: '‡', 0x88: 'ˆ', 0x89: '‰',
		0x8A: 'Š', 0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž', 0x91: '‘', 0x92: '’', 0x93: '“', 0x94: '”', 0x95: '•', 0x96: '–',
		0x97: '—', 0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›', 0x9C: 'œ', 0x9E: 'ž', 0x9F: 'Ÿ', 0x09: ' ', 0x0A: ' ', 0x0D: ' '}
	for k, v := range extra {
		t[k] = v
	}
	return t
}()

func macRoman() [256]rune {
	t := winAnsi
	hi := []rune("ÄÅÇÉÑÖÜáàâäãåçéèêëíìîïñóòôöõúùûü†°¢£§•¶ß®©™´¨≠ÆØ∞±≤≥¥µ∂∑∏π∫ªºΩæø¿¡¬√ƒ≈∆«»… ÀÃÕŒœ–—“”‘’÷◊ÿŸ⁄€‹›ﬁﬂ‡·‚„‰ÂÊÁËÈÍÎÏÌÓÔÒÚÛÙıˆ˜¯˘˙˚¸˝˛ˇ")
	for i, r := range hi {
		if 0x80+i < 256 {
			t[0x80+i] = r
		}
	}
	return t
}

var glyphNames = map[string]rune{
	"space": ' ', "exclam": '!', "quotedbl": '"', "numbersign": '#', "dollar": '$', "percent": '%', "ampersand": '&',
	"quotesingle": '\'', "quoteright": '’', "quoteleft": '‘', "parenleft": '(', "parenright": ')', "asterisk": '*', "plus": '+',
	"comma": ',', "hyphen": '-', "period": '.', "slash": '/', "zero": '0', "one": '1', "two": '2', "three": '3', "four": '4',
	"five": '5', "six": '6', "seven": '7', "eight": '8', "nine": '9', "colon": ':', "semicolon": ';', "less": '<',
	"equal": '=', "greater": '>', "question": '?', "at": '@', "bracketleft": '[', "backslash": '\\', "bracketright": ']',
	"underscore": '_', "endash": '–', "emdash": '—', "quotedblleft": '“', "quotedblright": '”', "bullet": '•',
	"ellipsis": '…', "aring": 'å', "Aring": 'Å', "ae": 'æ', "AE": 'Æ', "oslash": 'ø', "Oslash": 'Ø', "adieresis": 'ä',
	"Adieresis": 'Ä', "odieresis": 'ö', "Odieresis": 'Ö', "udieresis": 'ü', "Udieresis": 'Ü', "eacute": 'é', "Eacute": 'É',
	"egrave": 'è', "agrave": 'à', "aacute": 'á', "iacute": 'í', "oacute": 'ó', "uacute": 'ú', "ntilde": 'ñ', "ccedilla": 'ç',
	"germandbls": 'ß', "fi": 'ﬁ', "fl": 'ﬂ', "nbspace": ' ',
}

// glyphRune gjør et glyfnavn («A», «aring», «uni00E6») om til en bokstav.
func glyphRune(n string) rune {
	if r, ok := glyphNames[n]; ok {
		return r
	}
	if len(n) == 1 {
		return rune(n[0])
	}
	if strings.HasPrefix(n, "uni") && len(n) == 7 {
		if v, err := strconv.ParseUint(n[3:], 16, 32); err == nil {
			return rune(v)
		}
	}
	return 0
}

// ---------- Innholdsfortegnelsen i selve boka ----------

type tocEntry struct {
	title string
	num   int // sidetallet som står i boka (kan være forskjøvet fra PDF-ens sidenummer)
}

var reTOCEntry = regexp.MustCompile(`^(.*?\S)\s*(?:\.{3,}|…{2,}|\s{3,})\s*([0-9]{1,4})\s*$`)

// tocEntries leser linjene «Kapittel 2 – Tittel ........ 11» fra innholdsfortegnelsen.
func tocEntries(pages [][]textLine) []tocEntry {
	var out []tocEntry
	for _, lines := range pages {
		var pageEntries []tocEntry
		for _, l := range lines {
			m := reTOCEntry.FindStringSubmatch(l.Text)
			if m == nil {
				continue
			}
			n, _ := strconv.Atoi(m[2])
			t := strings.TrimRight(cleanTitle(m[1]), " .…")
			t = reGlued.ReplaceAllString(t, "$1 $2")
			t = strings.ReplaceAll(strings.ReplaceAll(t, " — ", " – "), " - ", " – ")
			if t != "" && t != "…" {
				pageEntries = append(pageEntries, tocEntry{t, n})
			}
		}
		if len(pageEntries) >= 3 {
			out = append(out, pageEntries...)
		}
	}
	return out
}

// normKey er titelen uten mellomrom, tegnsetting og store/små bokstaver.
func normKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var reBareNum = regexp.MustCompile(`^[0-9]{1,4}$`)

// tocChapters gjør innholdsfortegnelsen om til kapitler. Sidetallene i boka er ofte
// forskjøvet (forsiden, kolofon o.l. har ikke tall): forskyvningen finnes fra
// sidetallene som står øverst eller nederst på sidene.
func tocChapters(pages [][]textLine, toc []tocEntry) []OutlineItem {
	votes := map[int]int{}
	for p, lines := range pages {
		for i, l := range lines {
			if i > 1 && i < len(lines)-2 {
				continue
			}
			if t := strings.TrimSpace(l.Text); reBareNum.MatchString(t) {
				n, _ := strconv.Atoi(t)
				votes[p-(n-1)]++
			}
		}
	}
	offset, best := 0, 0
	for off, n := range votes {
		if n > best || (n == best && off < offset) {
			offset, best = off, n
		}
	}
	if best < 3 {
		offset = 0
	}
	var out []OutlineItem
	for _, e := range toc {
		p := e.num - 1 + offset
		if p >= 0 && p < len(pages) {
			out = append(out, OutlineItem{Title: e.title, Page: p})
		}
	}
	return out
}
