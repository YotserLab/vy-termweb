//go:build linux

package main

import "fmt"

// TRA-R09: Linux tray glue — registers the pure-Go D-Bus implementation in
// the factory seam opened by tray.go.

func init() { trayImpl = runTrayLinux }

// runTrayLinux builds the menu entries from the canonical menu model and
// registers the StatusNotifierItem. Item ids follow the menu order (1-based);
// entries with a nil action render disabled (TRA-R06).
func runTrayLinux(port string, actions trayActions) error {
	return startSNI(fmt.Sprintf("vy-termweb — porta %s", port), buildSNIEntries(actions))
}

// buildSNIEntries converts the canonical menu model into dbusmenu entries.
// Item ids follow the menu order (1-based); nil actions render disabled (TRA-R06).
func buildSNIEntries(actions trayActions) []sniMenuEntry {
	byID := map[string]func(){
		trayActionOpen:    actions.OpenPanel,
		trayActionCopyURL: actions.CopyURL,
		trayActionLogs:    actions.OpenLogs,
		trayActionQuit:    actions.Quit,
	}
	items := trayMenuItems()
	entries := make([]sniMenuEntry, 0, len(items))
	for i, it := range items {
		act := byID[it.ID]
		entries = append(entries, sniMenuEntry{
			id:      int32(i + 1),
			label:   it.Label,
			enabled: act != nil,
			onClick: act,
		})
	}
	return entries
}
