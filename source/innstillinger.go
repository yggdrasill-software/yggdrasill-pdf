package main

import (
	"os"
	"path/filepath"
	"strings"
)

// SettingsFile er der innstillingene lagres: %APPDATA%\Yggdrasill\YggdrasillPDF.ini,
// så det aldri havner en ekstra fil ved siden av programmet (f.eks. på skrivebordet).
// Bare hvis %APPDATA% mangler, brukes en fil ved siden av programmet.
func SettingsFile(appData, exeDir string) string {
	if appData != "" {
		return filepath.Join(appData, "Yggdrasill", "YggdrasillPDF.ini")
	}
	return filepath.Join(exeDir, "YggdrasillPDF.ini")
}

// LegacySettingsFiles er stedene eldre utgaver lagret innstillingene.
func LegacySettingsFiles(appData, exeDir string) []string {
	var out []string
	if exeDir != "" {
		out = append(out, filepath.Join(exeDir, "YggdrasillPDF.ini"), filepath.Join(exeDir, "YgdrasilPDF.ini"))
	}
	if appData != "" {
		out = append(out, filepath.Join(appData, "Yggdrasill PDF", "YggdrasillPDF.ini"),
			filepath.Join(appData, "Ygdrasil PDF", "YgdrasilPDF.ini"))
	}
	return out
}

// ReadSettingsMigrating leser innstillingene fra file. Finnes den ikke ennå, hentes
// valgene fra en gammel fil (f.eks. ved siden av programmet), lagres på det nye
// stedet, og de gamle filene slettes (tomme gamle mapper også).
// found=false betyr at ingen innstillinger finnes (første gang).
func ReadSettingsMigrating(file string, legacy []string) (st Settings, found bool) {
	if b, err := os.ReadFile(file); err == nil {
		return ParseSettings(string(b)), true
	}
	for _, p := range legacy {
		if samePathFold(p, file) {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		st = ParseSettings(string(b))
		os.MkdirAll(filepath.Dir(file), 0o755)
		if os.WriteFile(file, []byte(FormatSettings(st)), 0o644) == nil {
			for _, q := range legacy {
				if !samePathFold(q, file) && os.Remove(q) == nil {
					// Våre egne gamle mapper i %APPDATA% fjernes hvis de nå er tomme
					// (os.Remove sletter aldri en mappe som har noe i seg).
					if d := filepath.Base(filepath.Dir(q)); d == "Yggdrasill PDF" || d == "Ygdrasil PDF" {
						os.Remove(filepath.Dir(q))
					}
				}
			}
		}
		return st, true
	}
	return st, false
}

func samePathFold(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// Settings er det programmet husker mellom hver gang det åpnes (i YggdrasillPDF.ini).
type Settings struct {
	Language string // språkkode, f.eks. "nb". Tom = ikke valgt ennå (engelsk brukes).
	Dark     bool   // true = mørk modus. Standard er lys.
	ZipPath  string // hvor brukeren selv har pekt på YggdrasillZip.exe. Tom = let automatisk.
	// ZipNoCompress: «Ikke komprimer PDF først» er huket av. Standard er å komprimere.
	ZipNoCompress bool
	// AutoUpdate: se etter oppdateringer når programmet starter. Av som standard.
	AutoUpdate bool
	// Sidepanelet i leseren (1.9): skjult, og hvilken fane som vises.
	PanelHidden bool
	PanelTab    string // "outline", "pages", "bookmarks" eller "library"
	// SetupDone: velkomstvinduet (førstegangsoppsettet) er vist og lukket.
	SetupDone bool
	// SeenVersion: siste versjon brukeren har sett «Hva er nytt» for (eller startet).
	SeenVersion string
	// PwWarned: fordel/ulempe-forklaringen for «Husk passordet» er vist og godtatt.
	PwWarned bool
	// RememberList: «Husk lista til neste gang» er huket av.
	RememberList bool
}

// ParseSettings leser innholdet i ini-fila. Ukjente linjer og kommentarer hoppes over.
func ParseSettings(text string) Settings {
	var st Settings
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "language":
			st.Language = v
		case "theme":
			st.Dark = strings.EqualFold(v, "dark")
		case "zip":
			st.ZipPath = v
		case "zipcompress":
			st.ZipNoCompress = strings.EqualFold(v, "no")
		case "updatecheck":
			st.AutoUpdate = strings.EqualFold(v, "yes")
		case "panel":
			st.PanelHidden = strings.EqualFold(v, "hide")
		case "worklist":
			st.RememberList = strings.EqualFold(v, "yes")
		case "pwwarned":
			st.PwWarned = strings.EqualFold(v, "yes")
		case "seen":
			st.SeenVersion = v
		case "setup":
			st.SetupDone = strings.EqualFold(v, "done")
		case "paneltab":
			switch v {
			case "outline", "pages", "bookmarks", "library":
				st.PanelTab = v
			}
		}
	}
	return st
}

// FormatSettings lager innholdet i ini-fila.
func FormatSettings(st Settings) string {
	theme := "light"
	if st.Dark {
		theme = "dark"
	}
	out := "; Yggdrasill PDF\r\nlanguage=" + st.Language + "\r\ntheme=" + theme + "\r\n"
	if st.ZipPath != "" {
		out += "zip=" + st.ZipPath + "\r\n"
	}
	if st.ZipNoCompress {
		out += "zipcompress=no\r\n"
	}
	if st.AutoUpdate {
		out += "updatecheck=yes\r\n"
	}
	if st.PanelHidden {
		out += "panel=hide\r\n"
	}
	if st.RememberList {
		out += "worklist=yes\r\n"
	}
	if st.PwWarned {
		out += "pwwarned=yes\r\n"
	}
	if st.SeenVersion != "" {
		out += "seen=" + st.SeenVersion + "\r\n"
	}
	if st.SetupDone {
		out += "setup=done\r\n"
	}
	if st.PanelTab != "" {
		out += "paneltab=" + st.PanelTab + "\r\n"
	}
	return out
}
