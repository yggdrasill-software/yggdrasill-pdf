package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Innstillingene skal ligge i %APPDATA%\Yggdrasill, aldri ved siden av programmet.
func TestSettingsFileInAppData(t *testing.T) {
	got := SettingsFile(`C:\Users\x\AppData\Roaming`, `C:\Users\x\Desktop`)
	if !strings.HasSuffix(got, filepath.Join("Yggdrasill", "YggdrasillPDF.ini")) || strings.Contains(got, "Desktop") {
		t.Errorf("fikk %s", got)
	}
}

// En gammel ini ved siden av programmet flyttes over og slettes.
func TestSettingsMigrateFromExeFolder(t *testing.T) {
	dir := t.TempDir()
	appData, desk := filepath.Join(dir, "AppData"), filepath.Join(dir, "Skrivebord")
	os.MkdirAll(desk, 0o755)
	os.WriteFile(filepath.Join(desk, "YggdrasillPDF.exe"), []byte("MZ"), 0o644)
	old := filepath.Join(desk, "YggdrasillPDF.ini")
	os.WriteFile(old, []byte(FormatSettings(Settings{Language: "nb", Dark: true, ZipNoCompress: true})), 0o644)

	file := SettingsFile(appData, desk)
	st, found := ReadSettingsMigrating(file, LegacySettingsFiles(appData, desk))
	if !found || st.Language != "nb" || !st.Dark || !st.ZipNoCompress {
		t.Fatalf("valgene ble ikke med: %+v %v", st, found)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("den gamle ini-fila ligger fortsatt på skrivebordet")
	}
	if _, err := os.Stat(filepath.Join(desk, "YggdrasillPDF.exe")); err != nil {
		t.Error("programmet ble rørt")
	}
	if b, err := os.ReadFile(file); err != nil || !strings.Contains(string(b), "theme=dark") {
		t.Errorf("ny fil: %q %v", b, err)
	}
	// Neste gang leses den nye fila.
	if st, found := ReadSettingsMigrating(file, LegacySettingsFiles(appData, desk)); !found || st.Language != "nb" {
		t.Error("ny fil ble ikke lest")
	}
}

// Den gamle mappen «Yggdrasill PDF» i %APPDATA% ryddes bort, og første gang uten noe er tomt.
func TestSettingsMigrateFromOldAppDataAndFirstRun(t *testing.T) {
	dir := t.TempDir()
	appData := filepath.Join(dir, "AppData")
	file := SettingsFile(appData, dir)
	if _, found := ReadSettingsMigrating(file, LegacySettingsFiles(appData, dir)); found {
		t.Fatal("fant innstillinger første gang")
	}
	oldDir := filepath.Join(appData, "Yggdrasill PDF")
	os.MkdirAll(oldDir, 0o755)
	os.WriteFile(filepath.Join(oldDir, "YggdrasillPDF.ini"), []byte("language=de\r\n"), 0o644)
	if st, found := ReadSettingsMigrating(file, LegacySettingsFiles(appData, dir)); !found || st.Language != "de" {
		t.Fatalf("fikk %+v", st)
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Error("den gamle mappen ble ikke ryddet")
	}
}
