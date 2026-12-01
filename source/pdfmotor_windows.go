//go:build windows

package main

// Visning av PDF-sider med Windows' innebygde PDF-motor (Windows.Data.Pdf, finnes i
// Windows 10 og 11). Den er gratis, krever ingen ekstra filer og gjør ikke programmet
// større. Motoren brukes via WinRT/COM direkte, uten tredjepartsbiblioteker.
//
// All bruk av motoren skjer på én egen tråd («motortråden»), se onEngine.

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	combase = windows.NewLazySystemDLL("combase.dll")
	shcore  = windows.NewLazySystemDLL("shcore.dll")

	pRoInitialize           = combase.NewProc("RoInitialize")
	pRoGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	pRoActivateInstance     = combase.NewProc("RoActivateInstance")
	pWindowsCreateString    = combase.NewProc("WindowsCreateString")
	pWindowsDeleteString    = combase.NewProc("WindowsDeleteString")
	pCreateRAStreamOnFile   = shcore.NewProc("CreateRandomAccessStreamOnFile")
	pCreateStreamOverRAS    = shcore.NewProc("CreateStreamOverRandomAccessStream")
	pCreateRASOverStream    = shcore.NewProc("CreateRandomAccessStreamOverStream")
	pCreateStreamOnHGlobal  = windows.NewLazySystemDLL("ole32.dll").NewProc("CreateStreamOnHGlobal")
)

var (
	iidPdfDocumentStatics   = guid("{433A0B5F-C007-4788-90F2-08143D922599}")
	iidPdfPageRenderOptions = guid("{3C98056F-B7CF-4C29-9A04-52D90267F425}")
	iidRandomAccessStream   = guid("{905A0FE1-BC53-11DF-8C49-001E4FC686DA}")
	iidAsyncInfo            = guid("{00000036-0000-0000-C000-000000000046}")
	iidStream               = guid("{0000000C-0000-0000-C000-000000000046}")
)

func guid(s string) windows.GUID {
	g, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return g
}

// ---------- Motortråden ----------

var engineQueue chan func()

// onEngine kjører f på motortråden (startes ved første bruk). Returnerer straks.
func onEngine(f func()) {
	if engineQueue == nil {
		engineQueue = make(chan func(), 16)
		ready := make(chan struct{})
		go func() {
			runtime.LockOSThread()
			pRoInitialize.Call(1) // flertrådet (MTA): asynkrone kall fullføres uten meldingsløkke
			// (var tråden allerede STA, pumper await meldinger, så det virker likevel)
			close(ready)
			for f := range engineQueue {
				// En feil i én tegning skal ikke stoppe motortråden eller krasje programmet.
				func() {
					defer func() { recover() }()
					f()
				}()
			}
		}()
		<-ready
	}
	engineQueue <- f
}

// onEngineWait kjører f på motortråden og venter til den er ferdig.
func onEngineWait(f func()) {
	done := make(chan struct{})
	onEngine(func() { defer close(done); f() })
	<-done
}

// ---------- Små COM-hjelpere ----------

// vcall kaller metode nummer idx i objektets vtabell.
func vcall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func release(obj uintptr) {
	if obj != 0 {
		vcall(obj, 2)
	}
}

func queryInterface(obj uintptr, iid *windows.GUID) (uintptr, error) {
	var out uintptr
	if hr := vcall(obj, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out))); hr != 0 {
		return 0, fmt.Errorf("QueryInterface: 0x%08X", uint32(hr))
	}
	return out, nil
}

func hstring(s string) uintptr {
	u, _ := windows.UTF16FromString(s)
	var h uintptr
	pWindowsCreateString.Call(uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&h)))
	return h
}

func activate(class string) (uintptr, error) {
	h := hstring(class)
	defer pWindowsDeleteString.Call(h)
	var obj uintptr
	if hr, _, _ := pRoActivateInstance.Call(h, uintptr(unsafe.Pointer(&obj))); hr != 0 {
		return 0, fmt.Errorf("RoActivateInstance(%s): 0x%08X", class, uint32(hr))
	}
	return obj, nil
}

var (
	pPeekMsg     = windows.NewLazySystemDLL("user32.dll").NewProc("PeekMessageW")
	pTranslate   = windows.NewLazySystemDLL("user32.dll").NewProc("TranslateMessage")
	pDispatchMsg = windows.NewLazySystemDLL("user32.dll").NewProc("DispatchMessageW")
)

// pumpMessages behandler ventende meldinger for denne tråden.
func pumpMessages() {
	var m [48]byte // MSG
	for i := 0; i < 50; i++ {
		if r, _, _ := pPeekMsg.Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0, 1 /* PM_REMOVE */); r == 0 {
			return
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m[0])))
		pDispatchMsg.Call(uintptr(unsafe.Pointer(&m[0])))
	}
}

// await venter til en asynkron WinRT-operasjon er ferdig.
func await(op uintptr) error {
	info, err := queryInterface(op, &iidAsyncInfo)
	if err != nil {
		return err
	}
	defer release(info)
	deadline := time.Now().Add(60 * time.Second)
	for {
		var status int32
		vcall(info, 7, uintptr(unsafe.Pointer(&status))) // get_Status
		switch status {
		case 1: // fullført
			return nil
		case 2:
			return errors.New("avbrutt")
		case 3:
			var hr int32
			vcall(info, 8, uintptr(unsafe.Pointer(&hr))) // get_ErrorCode
			return fmt.Errorf("PDF-motoren: 0x%08X", uint32(hr))
		}
		if time.Now().After(deadline) {
			vcall(info, 9) // Cancel
			return errors.New("tidsavbrudd")
		}
		// Er tråden (mot formodning) en STA-tråd, må meldinger behandles for at det
		// asynkrone kallet skal bli ferdig. På en MTA-tråd gjør dette ingenting.
		pumpMessages()
		time.Sleep(2 * time.Millisecond)
	}
}

// ---------- PDF-dokument ----------

// PdfView er et åpent dokument i PDF-motoren. Brukes bare fra motortråden.
type PdfView struct {
	doc, stream uintptr
	Pages       int
}

// OpenPdfView åpner en PDF for visning. Må kalles på motortråden.
//
// Passordbeskyttet PDF: først får Windows passordet og leser fila selv (bruker lite
// minne, også for store filer). Klarer ikke Windows fila (noen AES-256-filer), dekrypteres
// den i minnet med samme kode som verktøyene. Ingen ukryptert kopi havner på disken.
func OpenPdfView(path, password string) (*PdfView, error) {
	// Først direkte fra fila (Windows dekrypterer selv, uten ekstra minne).
	fileView := func() (*PdfView, error) {
		p, _ := windows.UTF16PtrFromString(path)
		var stream uintptr
		if hr, _, _ := pCreateRAStreamOnFile.Call(uintptr(unsafe.Pointer(p)), 0,
			uintptr(unsafe.Pointer(&iidRandomAccessStream)), uintptr(unsafe.Pointer(&stream))); hr != 0 {
			return nil, fmt.Errorf("åpne fil: 0x%08X", uint32(hr))
		}
		return openPdfStream(stream, password)
	}
	v, err := fileView()
	if err == nil || password == "" {
		return v, err
	}
	// Windows klarte ikke passordfila (noen AES-256-filer): dekrypter i minnet.
	raw, rerr := os.ReadFile(path)
	if rerr != nil {
		return nil, err
	}
	data, derr := decryptBytes(path, raw)
	if derr != nil {
		return nil, err
	}
	raw = nil // bare den dekrypterte kopien trengs videre
	ms := memoryStream(data)
	data = nil
	runtime.GC() // store filer: gi minnet tilbake med en gang
	return openPdfStream(ms, "")
}

// errPartialImage: bildet fra PDF-motoren var ikke helt.
var errPartialImage = errors.New("ufullstendig sidebilde")

// memoryStream lager en IRandomAccessStream av bytes i minnet (0 hvis det ikke går).
func memoryStream(data []byte) uintptr {
	if len(data) == 0 {
		return 0
	}
	// En HGLOBAL-strøm (trådsikker), fylt med bytene og spolt tilbake til start.
	var ist uintptr
	if hr, _, _ := pCreateStreamOnHGlobal.Call(0, 1, uintptr(unsafe.Pointer(&ist))); hr != 0 || ist == 0 {
		return 0
	}
	defer release(ist)
	var written uint32
	if hr := vcall(ist, 4, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&written))); hr != 0 || int(written) != len(data) { // Write
		return 0
	}
	vcall(ist, 5, 0, 0, 0) // Seek(0, STREAM_SEEK_SET)
	var ras uintptr
	if hr, _, _ := pCreateRASOverStream.Call(ist, 0 /* BSOS_DEFAULT */, uintptr(unsafe.Pointer(&iidRandomAccessStream)),
		uintptr(unsafe.Pointer(&ras))); hr != 0 {
		return 0
	}
	return ras
}

// openPdfStream laster en PDF fra en strøm (som eies av PdfView etterpå).
func openPdfStream(stream uintptr, password string) (*PdfView, error) {
	if stream == 0 {
		return nil, errors.New("ingen strøm")
	}

	cls := hstring("Windows.Data.Pdf.PdfDocument")
	defer pWindowsDeleteString.Call(cls)
	var statics uintptr
	if hr, _, _ := pRoGetActivationFactory.Call(cls, uintptr(unsafe.Pointer(&iidPdfDocumentStatics)), uintptr(unsafe.Pointer(&statics))); hr != 0 {
		release(stream)
		return nil, fmt.Errorf("PDF-motoren finnes ikke: 0x%08X", uint32(hr))
	}
	defer release(statics)

	var op uintptr
	var hr uintptr
	if password != "" { // passordbeskyttet PDF: passordet sendes bare til PDF-motoren i Windows
		pw := hstring(password)
		hr = vcall(statics, 9, stream, pw, uintptr(unsafe.Pointer(&op))) // LoadFromStreamWithPasswordAsync
		pWindowsDeleteString.Call(pw)
	} else {
		hr = vcall(statics, 8, stream, uintptr(unsafe.Pointer(&op))) // LoadFromStreamAsync
	}
	if hr != 0 {
		release(stream)
		return nil, fmt.Errorf("LoadFromStreamAsync: 0x%08X", uint32(hr))
	}
	defer release(op)
	if err := await(op); err != nil {
		release(stream)
		return nil, err
	}
	var doc uintptr
	if hr := vcall(op, 8, uintptr(unsafe.Pointer(&doc))); hr != 0 || doc == 0 { // GetResults
		release(stream)
		return nil, fmt.Errorf("GetResults: 0x%08X", uint32(hr))
	}
	var n uint32
	vcall(doc, 7, uintptr(unsafe.Pointer(&n))) // get_PageCount
	return &PdfView{doc: doc, stream: stream, Pages: int(n)}, nil
}

func (v *PdfView) Close() {
	if v == nil {
		return
	}
	release(v.doc)
	release(v.stream)
	v.doc, v.stream = 0, 0
}

func (v *PdfView) page(i int) (uintptr, error) {
	if i < 0 || i >= v.Pages {
		return 0, fmt.Errorf("side %d finnes ikke", i+1)
	}
	var pg uintptr
	if hr := vcall(v.doc, 6, uintptr(i), uintptr(unsafe.Pointer(&pg))); hr != 0 || pg == 0 { // GetPage
		return 0, fmt.Errorf("GetPage: 0x%08X", uint32(hr))
	}
	return pg, nil
}

// PageSize gir sidens størrelse (i punkter, 1/72 tomme), med rotering tatt med.
func (v *PdfView) PageSize(i int) (float64, float64, error) {
	pg, err := v.page(i)
	if err != nil {
		return 0, 0, err
	}
	defer release(pg)
	var sz struct{ W, H float32 }
	vcall(pg, 10, uintptr(unsafe.Pointer(&sz))) // get_Size, oppgis i 1/96 tomme
	return float64(sz.W) * 72 / 96, float64(sz.H) * 72 / 96, nil
}

// engineFactor: PDF-motoren skalerer bildet etter skjermens skalering (f.eks. 125 %).
// Faktoren læres ved første tegning, slik at vi får nøyaktig den bredden vi ber om.
var engineFactor = 1.0

// Render tegner side i med gitt bredde i piksler.
func (v *PdfView) Render(i, width int) (*image.RGBA, error) {
	req := max(1, int(math.Round(float64(width)/engineFactor)))
	img, err := v.render(i, req)
	// PDF-motoren i Windows leverer en sjelden gang et ufullstendig bilde (oftest ved
	// små størrelser, f.eks. sidebildene). Da tegnes siden bare på nytt.
	for try := 0; err != nil && errors.Is(err, errPartialImage) && try < 6; try++ {
		time.Sleep(time.Duration(10*(try+1)) * time.Millisecond)
		img, err = v.render(i, req)
	}
	if err != nil {
		return nil, err
	}
	got := img.Bounds().Dx()
	if f := float64(got) / float64(req); math.Abs(f-engineFactor) > 0.01 {
		engineFactor = f
		if abs(got-width) > 2 {
			req = max(1, int(math.Round(float64(width)/engineFactor)))
			return v.render(i, req)
		}
	}
	return img, nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func (v *PdfView) render(i, width int) (*image.RGBA, error) {
	pg, err := v.page(i)
	if err != nil {
		return nil, err
	}
	defer release(pg)
	var sz struct{ W, H float32 }
	vcall(pg, 10, uintptr(unsafe.Pointer(&sz)))
	height := 1
	if sz.W > 0 {
		height = max(1, int(math.Round(float64(width)*float64(sz.H)/float64(sz.W))))
	}
	// En side kan være laget absurd lang og smal. Da begrenses bildet, så
	// tegningen ikke bruker opp minnet (siden blir da bare litt sammenpresset).
	const maxRenderPixels = 60_000_000
	if width > 20000 {
		width = 20000
	}
	if int64(width)*int64(height) > maxRenderPixels {
		height = max(1, maxRenderPixels/width)
	}

	optObj, err := activate("Windows.Data.Pdf.PdfPageRenderOptions")
	if err != nil {
		return nil, err
	}
	defer release(optObj)
	opts, err := queryInterface(optObj, &iidPdfPageRenderOptions)
	if err != nil {
		return nil, err
	}
	defer release(opts)
	vcall(opts, 9, uintptr(width))   // put_DestinationWidth
	vcall(opts, 11, uintptr(height)) // put_DestinationHeight

	memObj, err := activate("Windows.Storage.Streams.InMemoryRandomAccessStream")
	if err != nil {
		return nil, err
	}
	defer release(memObj)
	mem, err := queryInterface(memObj, &iidRandomAccessStream)
	if err != nil {
		return nil, err
	}
	defer release(mem)

	var action uintptr
	if hr := vcall(pg, 7, mem, opts, uintptr(unsafe.Pointer(&action))); hr != 0 { // RenderWithOptionsToStreamAsync
		return nil, fmt.Errorf("RenderToStream: 0x%08X", uint32(hr))
	}
	defer release(action)
	if err := await(action); err != nil {
		return nil, err
	}

	// Les PNG-bildet ut av minnestrømmen.
	var ist uintptr
	if hr, _, _ := pCreateStreamOverRAS.Call(mem, uintptr(unsafe.Pointer(&iidStream)), uintptr(unsafe.Pointer(&ist))); hr != 0 {
		return nil, fmt.Errorf("CreateStreamOverRandomAccessStream: 0x%08X", uint32(hr))
	}
	defer release(ist)
	vcall(ist, 5, 0, 0, 0) // Seek(0, STREAM_SEEK_SET)
	// Hvor stort bildet er. Strømmen kan av og til svare «0 byte» før alt er lest,
	// så vi leser til hele størrelsen er hentet (med noen nye forsøk), ikke bare til
	// første tomme svar. Ellers kunne en side en sjelden gang bli stående blank.
	var size uint64
	vcall(mem, 6, uintptr(unsafe.Pointer(&size))) // IRandomAccessStream.get_Size
	var data bytes.Buffer
	buf := make([]byte, 256*1024)
	for empty := 0; ; {
		var n uint32
		vcall(ist, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n))) // Read
		if n > 0 {
			data.Write(buf[:n])
			empty = 0
			continue
		}
		if size == 0 || uint64(data.Len()) >= size || empty >= 20 {
			break
		}
		empty++
		time.Sleep(time.Millisecond)
	}
	img, err := png.Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("les sidebilde: %w (%w)", err, errPartialImage)
	}
	rgba, ok := img.(*image.RGBA)
	if !ok {
		rgba = image.NewRGBA(img.Bounds())
		draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	}
	return rgba, nil
}
