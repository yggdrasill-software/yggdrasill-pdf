package main

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"math"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/image/draw"
)

// Innstillinger for komprimering. Bilder skaleres ned så et bilde som dekker hele
// siden får ca. targetDPI (Tor valgte 150 dpi 2026-12-02: formålet er mindre fil).
// Grensen regnes fra den største siden i dokumentet (funn P4): A4 gir 1754 piksler
// på lengste side. Alle store bilder lagres på nytt som JPEG med denne kvaliteten.
const (
	targetDPI      = 150
	defaultMaxSide = 1754 // A4 (842 pt) ved 150 dpi, brukes hvis sidestørrelsen mangler
	minMaxSide     = 1000 // også bitte små sider beholder lesbare bilder
	maxMaxSide     = 6000 // plakater o.l.
	jpegQuality    = 65
	minImgBytes    = 20 * 1024 // småbilder (logoer o.l.) er ikke verdt å røre
)

// maxSideFor gir største tillatte bildeside i piksler for en side med lengste
// side longestPt punkter (1/72 tomme).
func maxSideFor(longestPt float64) int {
	if longestPt <= 0 {
		return defaultMaxSide
	}
	px := int(math.Round(longestPt / 72 * targetDPI))
	return min(max(px, minMaxSide), maxMaxSide)
}

// docMaxSide: grensen for dokumentet, ut fra den største siden.
func docMaxSide(ctx *model.Context) int {
	dims, err := ctx.XRefTable.PageDims(bg)
	if err != nil || len(dims) == 0 {
		return defaultMaxSide
	}
	longest := 0.0
	for _, d := range dims {
		longest = max(longest, d.Width, d.Height)
	}
	return maxSideFor(longest)
}

// CompressResult forteller hvor mye fila krympet.
type CompressResult struct {
	Before, After int64
	Images        int // antall bilder som ble gjort mindre
}

// ErrNotSmaller betyr at fila allerede er så liten som vi får den.
var ErrNotSmaller = errors.New("not smaller")

// Compress lager en mindre utgave av en PDF. Teksten beholdes som den er; bildene
// skaleres ned og lagres som JPEG, og PDF-strukturen ryddes og pakkes tettere.
func Compress(in, out string) (res CompressResult, err error) {
	defer guard(&err)
	src, err := os.ReadFile(in)
	if err != nil {
		return res, err
	}
	res.Before = int64(len(src))

	conf := newConf()
	ctx, err := api.ReadValidateAndOptimize(bg, bytes.NewReader(src), conf, nil)
	if err != nil {
		return res, err
	}
	res.Images = recompressImages(ctx)

	var buf bytes.Buffer
	if err := api.WriteContext(bg, ctx, &buf); err != nil {
		return res, err
	}
	res.After = int64(buf.Len())
	if res.After >= res.Before {
		res.After = res.Before
		return res, ErrNotSmaller
	}
	return res, writeAtomic(out, func(w io.Writer) error {
		_, err := w.Write(buf.Bytes())
		return err
	})
}

// recompressImages går gjennom alle bildeobjekter og bytter ut de som blir mindre.
func recompressImages(ctx *model.Context) int {
	// Gjennomsiktighetsmasker (SMask) lar vi være: tapsfri kvalitet er viktig der.
	masks := map[int]bool{}
	for _, e := range ctx.XRefTable.Table {
		if e == nil || e.Free || e.Object == nil {
			continue
		}
		if sd, ok := e.Object.(types.StreamDict); ok {
			if ir, ok := sd.Dict["SMask"].(types.IndirectRef); ok {
				masks[ir.ObjectNumber.Value()] = true
			}
		}
	}
	n := 0
	maxSide := docMaxSide(ctx)
	for nr, e := range ctx.XRefTable.Table {
		if e == nil || e.Free || e.Object == nil || masks[nr] {
			continue
		}
		sd, ok := e.Object.(types.StreamDict)
		if !ok || !sd.Image() || len(sd.Raw) < minImgBytes {
			continue
		}
		if nsd, ok := recompressImage(ctx, sd, maxSide); ok {
			e.Object = nsd
			n++
		}
	}
	return n
}

func recompressImage(ctx *model.Context, sd types.StreamDict, maxSide int) (types.StreamDict, bool) {
	// Hold oss unna alt som er spesielt: masker, dekode-tabeller, uvanlige fargerom.
	if b := sd.BooleanEntry("ImageMask"); b != nil && *b {
		return sd, false
	}
	if sd.ArrayEntry("Decode") != nil {
		return sd, false
	}
	w, h := sd.IntEntry("Width"), sd.IntEntry("Height")
	if w == nil || h == nil || *w <= 0 || *h <= 0 || tooManyPixels(*w, *h) {
		return sd, false // enorme (eller rare) bilder lar vi være som de er
	}
	comps, csObj, ok := colorComponents(ctx, sd.Dict["ColorSpace"])
	if !ok {
		return sd, false
	}

	var img image.Image
	var err error
	switch {
	case sd.HasSoleFilterNamed("DCTDecode"):
		// Sjekk størrelsen i selve JPEG-en først: den kan si noe annet enn PDF-en.
		if c, err := jpeg.DecodeConfig(bytes.NewReader(sd.Raw)); err != nil || tooManyPixels(c.Width, c.Height) {
			return sd, false
		}
		img, err = jpeg.Decode(bytes.NewReader(sd.Raw))
		if err != nil {
			return sd, false
		}
		if _, isCMYK := img.(*image.CMYK); isCMYK {
			return sd, false
		}
	case sd.HasSoleFilterNamed("FlateDecode"):
		if bpc := sd.IntEntry("BitsPerComponent"); bpc == nil || *bpc != 8 {
			return sd, false
		}
		if err := sd.Decode(); err != nil {
			return sd, false
		}
		img = rawToImage(sd.Content, *w, *h, comps)
		if img == nil {
			return sd, false
		}
	default:
		return sd, false
	}

	b := img.Bounds()
	if b.Dx() != *w || b.Dy() != *h {
		return sd, false
	}
	nw, nh := b.Dx(), b.Dy()
	if nw > maxSide || nh > maxSide {
		if nw >= nh {
			nh = max(1, nh*maxSide/nw)
			nw = maxSide
		} else {
			nw = max(1, nw*maxSide/nh)
			nh = maxSide
		}
	}
	// Tegn alltid over i riktig bildetype, slik at JPEG-en får like mange
	// fargekanaler som fargerommet i PDF-en sier.
	var dst draw.Image
	if comps == 1 {
		dst = image.NewGray(image.Rect(0, 0, nw, nh))
	} else {
		dst = image.NewRGBA(image.Rect(0, 0, nw, nh))
	}
	if nw == b.Dx() && nh == b.Dy() {
		draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	} else {
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	}
	img = dst

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return sd, false
	}
	// Bytt bare ut hvis det faktisk sparer noe (minst 10 %).
	if int64(buf.Len()) > int64(len(sd.Raw))*9/10 {
		return sd, false
	}

	d := sd.Dict.Clone().(types.Dict)
	d.Delete("DecodeParms")
	d.Delete("Filter")
	d.Insert("Filter", types.Name("DCTDecode"))
	d.Update("Width", types.Integer(nw))
	d.Update("Height", types.Integer(nh))
	d.Update("BitsPerComponent", types.Integer(8))
	d.Update("ColorSpace", csObj)
	l := int64(buf.Len())
	d.Update("Length", types.Integer(l))

	nsd := types.StreamDict{
		Dict:           d,
		StreamLength:   &l,
		FilterPipeline: []types.PDFFilter{{Name: "DCTDecode"}},
		Raw:            buf.Bytes(),
	}
	return nsd, true
}

// colorComponents finner antall fargekanaler (1 = grå, 3 = RGB) og hvilket fargerom
// det nye bildet skal ha. Andre fargerom (CMYK, indekserte farger o.l.) hoppes over.
func colorComponents(ctx *model.Context, cs types.Object) (int, types.Object, bool) {
	o, err := ctx.Dereference(cs)
	if err != nil || o == nil {
		return 0, nil, false
	}
	switch v := o.(type) {
	case types.Name:
		switch v {
		case "DeviceRGB", "CalRGB":
			return 3, types.Name("DeviceRGB"), true
		case "DeviceGray", "CalGray":
			return 1, types.Name("DeviceGray"), true
		}
	case types.Array:
		if len(v) == 2 {
			if name, ok := v[0].(types.Name); ok && name == "ICCBased" {
				sd, _, err := ctx.DereferenceStreamDict(v[1])
				if err != nil || sd == nil {
					return 0, nil, false
				}
				if n := sd.IntEntry("N"); n != nil {
					switch *n {
					case 3:
						return 3, cs, true // behold fargeprofilen
					case 1:
						return 1, cs, true
					}
				}
			}
		}
		if len(v) >= 1 {
			if name, ok := v[0].(types.Name); ok {
				return colorComponents(ctx, name)
			}
		}
	}
	return 0, nil, false
}

// rawToImage gjør ukomprimerte 8-biters pikseldata om til et bilde.
func rawToImage(data []byte, w, h, comps int) image.Image {
	if tooManyPixels(w, h) || len(data) < w*h*comps {
		return nil
	}
	switch comps {
	case 1:
		img := image.NewGray(image.Rect(0, 0, w, h))
		copy(img.Pix, data[:w*h])
		return img
	case 3:
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for i, j := 0, 0; i < w*h*3; i, j = i+3, j+4 {
			img.Pix[j], img.Pix[j+1], img.Pix[j+2], img.Pix[j+3] = data[i], data[i+1], data[i+2], 0xFF
		}
		return img
	}
	return nil
}
