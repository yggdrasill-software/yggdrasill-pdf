//go:build windows

package main

var (
	rememberList  bool // «Husk lista til neste gang»
	restoringList bool // lista hentes fram ved oppstart (da spørres det ikke om passord)
	listReady     bool // lista er hentet fram; før det lagres ingenting (så den ikke slettes)
)

func workListFile() string {
	file, _ := settingsLocations()
	return WorkListFile(file)
}

// saveWorkList lagrer lista hvis brukeren har bedt om det, ellers slettes den lagrede.
func saveWorkList() {
	if !listReady {
		return
	}
	var paths []string
	if rememberList {
		for _, it := range items {
			paths = append(paths, it.path)
		}
	}
	SaveWorkList(workListFile(), paths)
}

// restoreWorkList henter fram lista fra sist (uten å spørre om passord).
func restoreWorkList() {
	restoringList = true
	defer func() { restoringList = false }()
	for _, p := range LoadWorkList(workListFile()) {
		addOne(p)
	}
	refreshList(len(items) - 1)
}
