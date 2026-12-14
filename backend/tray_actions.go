package main

import (
	"log"
	"os"
)

// trayMenuItem is one entry of the tray menu model.
type trayMenuItem struct {
	ID    string
	Label string
}

// trayMenuItems is the exact, ordered tray menu.
// TRA-R03: exactly these four items, in this order — nothing more, nothing less.
func trayMenuItems() []trayMenuItem {
	return []trayMenuItem{
		{ID: trayActionOpen, Label: "Abrir painel"},
		{ID: trayActionCopyURL, Label: "Copiar URL com token"},
		{ID: trayActionLogs, Label: "Abrir pasta de logs"},
		{ID: trayActionQuit, Label: "Sair"},
	}
}

// clipboardLookup indirection so tests can simulate a missing clipboard tool.
var clipboardLookup = platformClipboardWriter

// panelCopyURL builds the URL copied by the tray action.
// TRA-R05: with auth enabled the server mints a fresh token; without auth
// the clean URL is copied.
func panelCopyURL(port, token string, authed bool) string {
	u := "http://localhost:" + port
	if authed {
		u += "?token=" + token
	}
	return u
}

// buildTrayActions wires the menu actions for a running server on port.
// openURLFn is injected for testability; production passes openURL (TRA-R04).
// Logs/Quit are wired in T42/T43.
func buildTrayActions(port string, openURLFn func(string)) trayActions {
	a := trayActions{
		// TRA-R04: same browser-opening mechanism as the boot openBrowser.
		OpenPanel: func() { openURLFn("http://localhost:" + port) },
	}
	// TRA-R07: open the session-logs folder in the platform file manager.
	a.OpenLogs = func() {
		if err := os.MkdirAll(logsDir(), 0o700); err != nil {
			log.Printf("[tray] cannot create logs dir: %v", err)
			return
		}
		openPathFunc(logsDir())
	}
	// TRA-R08: Quit destroys every PTY/SSH session before exiting.
	a.Quit = func() { gracefulShutdown(0) }
	// TRA-R06: no clipboard tool -> CopyURL stays nil and the item renders disabled.
	if write := clipboardLookup(); write != nil {
		a.CopyURL = func() {
			// TRA-R05: freshly minted token on every click, never a stored one.
			url := panelCopyURL(port, issueToken(), !authDisabled())
			if err := write(url); err != nil {
				log.Printf("[tray] clipboard copy failed: %v", err)
			}
		}
	}
	return a
}

// openPathFunc indirection so tests can capture the opened path.
var openPathFunc = openPath

// quitExit indirection so tests can intercept the process exit.
var quitExit = os.Exit

// gracefulShutdown implements TRA-R08: sessions die before the process exits.
func gracefulShutdown(code int) {
	log.Printf("[tray] quit requested — destroying sessions before exit")
	destroyAllTermSessions()
	quitExit(code)
}

// destroyAllTermSessions destroys every registered terminal session.
// TRA-R08: covers live and parked sessions alike, since both are registered.
func destroyAllTermSessions() {
	termSessionsMu.Lock()
	all := make([]*TermSession, 0, len(termSessions))
	for _, s := range termSessions {
		all = append(all, s)
	}
	termSessionsMu.Unlock()
	for _, s := range all {
		destroyTermSession(s)
	}
}
