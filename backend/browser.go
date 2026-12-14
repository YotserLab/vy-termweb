package main

import (
	"log"
	"os/exec"
	"runtime"
	"time"
)

// openBrowser opens the app URL in the default browser after a short delay
// so the listener is up first.
func openBrowser(url string) {
	time.Sleep(500 * time.Millisecond)
	openURL(url)
}

// openURL opens an URL in the default browser of the platform.
// TRA-R04: the tray "Abrir painel" action reuses exactly this mechanism,
// including the flatpak-spawn --host wrapping in hostCommand.
func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = hostCommand("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("could not open browser: %v — visit %s manually", err, url)
		return
	}
	log.Printf("opened %s in the default browser", url)
}

// openPath opens a filesystem path in the platform file manager.
// TRA-R07: explorer on Windows, open on macOS, xdg-open on Linux (through
// hostCommand so it reaches the host inside Flatpak).
func openPath(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = hostCommand("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("could not open path %s: %v", path, err)
	}
}
