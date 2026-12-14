//go:build windows

package main

// TRA-R06: the Win32 clipboard API implementation arrives with the Windows
// tray in T45 — until then there is no tray on Windows at all, so this seam
// is unreachable. Returning nil keeps the item disabled per the rule.
func platformClipboardWriter() func(string) error {
	return nil
}
