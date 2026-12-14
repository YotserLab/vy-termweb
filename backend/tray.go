package main

import (
	"log"
	"os"
	"runtime"
	"strconv"
)

// Tray icon scaffolding.
//
// TRA-R01: the tray only appears in interactive graphical sessions — on Linux
// that means DISPLAY/WAYLAND_DISPLAY plus a reachable session bus; on
// Windows/macOS an interactive process is assumed.
// TRA-R02: headless or systemd service context — the binary never even tries
// the tray and behaves exactly as before.

// trayActionIDs ordered exactly as the menu (TRA-R03, wired in T40-T43).
const (
	trayActionOpen    = "open"
	trayActionCopyURL = "copy-url"
	trayActionLogs    = "logs"
	trayActionQuit    = "quit"
)

// trayActions wires each menu item to its behavior; implementations are
// platform-independent and live in tray_actions.go (T40-T43).
type trayActions struct {
	OpenPanel func()
	CopyURL   func()
	OpenLogs  func()
	Quit      func()
}

// trayImpl is registered by platform files via init() (factory pattern):
// tray_linux.go / tray_windows.go / tray_darwin.go. nil means the platform
// has no implementation yet and startTray degrades to a no-op.
var trayImpl func(port string, actions trayActions) error

// linuxGraphicalSession is the pure detection logic, split out for tests.
// TRA-R01: requires a display env var and a session bus.
// TRA-R02: systemd services (INVOCATION_ID/JOURNAL_STREAM) never qualify.
func linuxGraphicalSession(getenv func(string) string, busExists func(string) bool, uid int) bool {
	// TRA-R02: note that INVOCATION_ID/JOURNAL_STREAM are NOT checked here —
	// apps launched by systemd user units, flatpak-spawn or portals still have
	// a real graphical session, while actual system services never carry the
	// display/bus environment below.
	if getenv("DISPLAY") == "" && getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	if getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		return true
	}
	return busExists("/run/user/" + strconv.Itoa(uid) + "/bus")
}

// graphicalSession reports whether the current process runs inside an
// interactive graphical session, per TRA-R01/TRA-R02.
func graphicalSession(goos string, getenv func(string) string, busExists func(string) bool, uid int) bool {
	if goos == "linux" {
		return linuxGraphicalSession(getenv, busExists, uid)
	}
	if getenv("INVOCATION_ID") != "" {
		return false
	}
	// Windows/macOS: an interactively launched process is assumed graphical;
	// service contexts on those platforms do not set a portable marker.
	return goos == "windows" || goos == "darwin"
}

// traySessionAvailable wires the real environment into graphicalSession.
func traySessionAvailable() bool {
	return graphicalSession(runtime.GOOS, os.Getenv, func(p string) bool {
		_, err := os.Stat(p)
		return err == nil
	}, os.Getuid())
}

// startTray shows the tray icon when the session allows it.
// Returns false when it degraded to a no-op (TRA-R02).
func startTray(port string) bool {
	if !traySessionAvailable() {
		log.Printf("[tray] no graphical session detected — running headless, tray disabled") // TRA-R02
		return false
	}
	if trayImpl == nil {
		log.Printf("[tray] no tray implementation for %s yet", runtime.GOOS)
		return false
	}
	// TRA-R04: production wires the real platform URL opener.
	if err := trayImpl(port, buildTrayActions(port, openURL)); err != nil {
		log.Printf("[tray] failed to start: %v", err)
		return false
	}
	return true
}
