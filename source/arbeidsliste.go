package main

// «Husk lista til neste gang»: arbeidslista i hovedvinduet lagres i
// %APPDATA%\Yggdrasill\YggdrasillPDF-liste.json (bare filstiene, aldri passord), og
// hentes fram neste gang programmet starter. Av som standard.

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// WorkListFile er fila lista lagres i, ved siden av innstillingene.
func WorkListFile(settingsFile string) string {
	return filepath.Join(filepath.Dir(settingsFile), "YggdrasillPDF-liste.json")
}

// SaveWorkList lagrer filstiene i lista (tom liste = fila slettes).
func SaveWorkList(file string, paths []string) error {
	if len(paths) == 0 {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	b, err := json.MarshalIndent(struct {
		Files []string `json:"files"`
	}{paths}, "", "  ")
	if err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(file), 0o755)
	return os.WriteFile(file, b, 0o644)
}

// LoadWorkList henter lista. Filer som ikke finnes lenger, og stier som ikke er
// fullstendige, hoppes over.
func LoadWorkList(file string) []string {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var data struct {
		Files []string `json:"files"`
	}
	if json.Unmarshal(b, &data) != nil {
		return nil
	}
	var out []string
	for _, p := range data.Files {
		if filepath.IsAbs(p) && fileExists(p) && (IsPDF(p) || IsImage(p)) {
			out = append(out, p)
		}
	}
	return out
}
