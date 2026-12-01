//go:build windows

// Yggdrasill PDF – et enkelt og gratis PDF-verktøy for Windows.
// Ingen reklame, ingen innlogging, ingen vannmerke. Alt skjer lokalt.
package main

import "os"

func main() {
	// Filer som dras inn på selve .exe-ikonet kommer inn som argumenter.
	runGUI(os.Args[1:])
}
