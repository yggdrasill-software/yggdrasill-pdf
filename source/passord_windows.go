//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// bigEncryptedPDF: fra denne størrelsen sies det fra om tid og minnebruk.
const bigEncryptedPDF = 300 << 20

// errLocked: brukeren avbrøt passordspørsmålet.
var errLocked = errors.New("passordbeskyttet PDF ble ikke låst opp")

// pwWarned: brukeren har sett fordel/ulempe-forklaringen for «Husk passordet».
var pwWarned bool

// unlockPDF spør om passordet hvis PDF-en er beskyttet og ikke allerede er låst opp.
// Svarer true når fila kan brukes. Passordet ligger i minnet, og lagres bare hvis
// brukeren selv huker av for «Husk passordet på denne PC-en» (kryptert av Windows).
func unlockPDF(owner windows.HWND, path string) bool {
	if !IsPDF(path) || rememberedPassword(path) != "" || !NeedsPassword(path) {
		return true
	}
	if owner == 0 {
		owner = hwndMain
	}
	name := filepath.Base(path)
	prompt := T("pw.prompt", name)
	for {
		inp.password, inp.showRemember, inp.remember = true, true, false
		pw, ok := askText(owner, T("pw.title"), prompt, "")
		inp.password, inp.showRemember = false, false
		if !ok || pw == "" {
			return false
		}
		if CheckPassword(path, pw) {
			SetPassword(path, pw)
			if inp.remember {
				rememberPassword(path, pw)
			}
			// Svært store passordfiler må dekrypteres i minnet av verktøyene: si fra på forhånd.
			if st, err := os.Stat(path); err == nil && st.Size() > bigEncryptedPDF {
				themedBox(owner, T("pw.bigFile", size(st.Size())), mbOK|mbIconInfo)
			}
			return true
		}
		prompt = T("pw.wrong", name)
	}
}

// askNewPassword spør om et nytt passord to ganger (for «Sett passord»).
func askNewPassword(owner windows.HWND, name string) (string, bool) {
	prompt := T("pw.setPrompt", name)
	for {
		inp.password = true
		pw1, ok := askText(owner, trimDots(T("pw.menuSet")), prompt, "")
		if !ok || pw1 == "" {
			inp.password = false
			return "", false
		}
		pw2, ok := askText(owner, trimDots(T("pw.menuSet")), T("pw.repeat"), "")
		inp.password = false
		if !ok {
			return "", false
		}
		if pw1 == pw2 {
			return pw1, true
		}
		prompt = T("pw.mismatch") + "\n\n" + T("pw.setPrompt", name)
	}
}

func trimDots(s string) string { return strings.TrimRight(strings.TrimSuffix(s, "…"), ". ") }

// onRememberClicked: avkrysningen i passordvinduet. Første gang den slås på, vises
// fordeler og ulemper, og brukeren må bekrefte.
func onRememberClicked() {
	if !inp.remember && !pwWarned {
		if themedBox(inp.hwnd, T("pw.rememberWarn"), mbYesNo|mbIconWarning) != idYes {
			return
		}
		pwWarned = true
		saveSettings()
	}
	inp.remember = !inp.remember
}

// ---------- Lagrede passord (bare når brukeren ber om det) ----------
//
// Passordene ligger i %APPDATA%\Yggdrasill\YggdrasillPDF-passord.dat, kryptert med
// Windows DPAPI for den innloggede brukeren (CryptProtectData). Fila kan ikke leses
// av andre brukere eller på en annen PC. Ingenting lagres i klartekst.

var storeMu sync.Mutex

func passwordStoreFile() string {
	file, _ := settingsLocations()
	return filepath.Join(filepath.Dir(file), "YggdrasillPDF-passord.dat")
}

func loadPasswordStore() map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(passwordStoreFile())
	if err != nil || len(b) == 0 {
		return m
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return m
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plain := unsafe.Slice(out.Data, out.Size)
	json.Unmarshal(plain, &m)
	clear(plain)
	return m
}

func savePasswordStore(m map[string]string) error {
	if len(m) == 0 {
		err := os.Remove(passwordStoreFile())
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	plain, _ := json.Marshal(m)
	defer clear(plain)
	in := windows.DataBlob{Size: uint32(len(plain)), Data: &plain[0]}
	var out windows.DataBlob
	desc, _ := windows.UTF16PtrFromString("Yggdrasill PDF")
	if err := windows.CryptProtectData(&in, desc, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	f := passwordStoreFile()
	os.MkdirAll(filepath.Dir(f), 0o755)
	return os.WriteFile(f, unsafe.Slice(out.Data, out.Size), 0o600)
}

func rememberPassword(path, pw string) {
	storeMu.Lock()
	defer storeMu.Unlock()
	m := loadPasswordStore()
	m[pwKey(path)] = pw
	savePasswordStore(m)
}

// forgetAllPasswords sletter alle lagrede passord (og glemmer dem i minnet).
func forgetAllPasswords() error {
	storeMu.Lock()
	defer storeMu.Unlock()
	pwMu.Lock()
	clear(pdfPasswords)
	pwMu.Unlock()
	return savePasswordStore(nil)
}

func init() {
	storedPassword = func(path string) string {
		storeMu.Lock()
		defer storeMu.Unlock()
		return loadPasswordStore()[pwKey(path)]
	}
}

// ---------- «🔒 Passord – sett eller fjern» ----------

const (
	idPwSet    = 970
	idPwRemove = 971
)

// passwordMenu viser valgene på passordknappen og lager en kopi med eller uten
// passord av PDF-en som er valgt i listen. Originalen endres aldri.
func passwordMenu() {
	in, ok := selectedPDF()
	if !ok {
		return
	}
	btn := actionBtns[8]
	switch popupMenu(btn, []menuEntry{{id: idPwSet, text: T("pw.menuSet")}, {id: idPwRemove, text: T("pw.menuRemove")}}) {
	case idPwSet:
		if !unlockPDF(hwndMain, in) {
			return
		}
		pw, ok := askNewPassword(hwndMain, filepath.Base(in))
		if !ok {
			return
		}
		out := saveDialog(trimDots(T("pw.menuSet")), SuggestName(in, T("pw.suffixLocked")))
		if out == "" {
			return
		}
		run(T("pw.working"), func() (string, error) { return T("pw.doneSet"), EncryptPDF(in, out, pw) }, out)
	case idPwRemove:
		if !IsEncrypted(in) {
			info(T("pw.notProtected", filepath.Base(in)))
			return
		}
		if !unlockPDF(hwndMain, in) {
			return
		}
		out := saveDialog(trimDots(T("pw.menuRemove")), SuggestName(in, T("pw.suffixUnlocked")))
		if out == "" {
			return
		}
		run(T("pw.working"), func() (string, error) { return T("pw.doneRemove"), DecryptPDF(in, out) }, out)
	}
}
