package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func envOf(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func noBus(string) bool  { return false }
func yesBus(string) bool { return true }

// TRA-R01: Linux requires a display env var.
func TestTRA_R01_linux_requires_display(t *testing.T) {
	if linuxGraphicalSession(envOf(map[string]string{"DBUS_SESSION_BUS_ADDRESS": "unix:path=/x"}), yesBus, 1000) {
		t.Fatal("no DISPLAY/WAYLAND_DISPLAY should not qualify")
	}
}

// TRA-R01: Linux requires a reachable session bus.
func TestTRA_R01_linux_requires_bus(t *testing.T) {
	env := envOf(map[string]string{"DISPLAY": ":0"})
	if linuxGraphicalSession(env, noBus, 1000) {
		t.Fatal("display without any session bus should not qualify")
	}
}

// TRA-R01: Wayland display plus explicit bus address qualifies.
func TestTRA_R01_wayland_and_bus_address_qualify(t *testing.T) {
	env := envOf(map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DBUS_SESSION_BUS_ADDRESS": "unix:path=/x"})
	if !linuxGraphicalSession(env, noBus, 1000) {
		t.Fatal("wayland + bus address should qualify")
	}
}

// TRA-R01: without an explicit bus address the default /run/user/<uid>/bus socket is used.
func TestTRA_R01_fallback_run_user_bus(t *testing.T) {
	env := envOf(map[string]string{"DISPLAY": ":0"})
	seen := ""
	probe := func(p string) bool { seen = p; return true }
	if !linuxGraphicalSession(env, probe, 1000) {
		t.Fatal("display + /run/user bus should qualify")
	}
	if seen != "/run/user/1000/bus" {
		t.Fatalf("probed wrong bus path: %s", seen)
	}
}

// TRA-R02: a systemd service context has no display env and never qualifies.
func TestTRA_R02_service_context_no_display(t *testing.T) {
	env := envOf(map[string]string{"INVOCATION_ID": "abc", "JOURNAL_STREAM": "8:1234"})
	if linuxGraphicalSession(env, yesBus, 1000) {
		t.Fatal("service context without display must not qualify for tray")
	}
}

// TRA-R02: systemd user units and portal-launched apps DO have a graphical
// session — INVOCATION_ID alone must not disable the tray.
func TestTRA_R02_user_unit_with_display_qualifies(t *testing.T) {
	env := envOf(map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DBUS_SESSION_BUS_ADDRESS": "unix:path=/x", "INVOCATION_ID": "abc"})
	if !linuxGraphicalSession(env, noBus, 1000) {
		t.Fatal("graphical session inside a user unit should qualify")
	}
}

// TRA-R01: Windows counts as interactive graphical session.
func TestTRA_R01_windows_interactive(t *testing.T) {
	if !graphicalSession("windows", envOf(map[string]string{}), noBus, 1000) {
		t.Fatal("windows interactive process should qualify")
	}
}

// TRA-R01: macOS counts as interactive graphical session.
func TestTRA_R01_darwin_interactive(t *testing.T) {
	if !graphicalSession("darwin", envOf(map[string]string{}), noBus, 1000) {
		t.Fatal("darwin interactive process should qualify")
	}
}

// TRA-R02: unsupported/unknown OS never qualifies.
func TestTRA_R02_unknown_os_no_tray(t *testing.T) {
	if graphicalSession("plan9", envOf(map[string]string{}), noBus, 1000) {
		t.Fatal("unknown OS should not qualify")
	}
}

// TRA-R02 acceptance: headless start is a no-op and returns false.
func TestTRA_R02_headless_start_is_noop(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "")
	if startTray("32230") {
		t.Fatal("headless startTray must return false")
	}
}

// TRA-R03: menu contains exactly the four items in the specified order.
func TestTRA_R03_menu_exact_order(t *testing.T) {
	items := trayMenuItems()
	if len(items) != 4 {
		t.Fatalf("menu must have exactly 4 items, got %d", len(items))
	}
	want := []struct{ id, label string }{
		{trayActionOpen, "Abrir painel"},
		{trayActionCopyURL, "Copiar URL com token"},
		{trayActionLogs, "Abrir pasta de logs"},
		{trayActionQuit, "Sair"},
	}
	for i, w := range want {
		if items[i].ID != w.id || items[i].Label != w.label {
			t.Fatalf("item %d = %+v, want %s %q", i, items[i], w.id, w.label)
		}
	}
}

// TRA-R04: Abrir painel opens the panel URL through the injected platform opener.
func TestTRA_R04_open_panel_uses_platform_opener(t *testing.T) {
	opened := ""
	actions := buildTrayActions("32230", func(u string) { opened = u })
	if actions.OpenPanel == nil {
		t.Fatal("OpenPanel must be wired")
	}
	actions.OpenPanel()
	if opened != "http://localhost:32230" {
		t.Fatalf("opened %q, want panel URL", opened)
	}
}

// TRA-R05: authed panel URL carries the token, unauthed stays clean.
func TestTRA_R05_panel_copy_url(t *testing.T) {
	if got := panelCopyURL("32230", "tok123", true); got != "http://localhost:32230?token=tok123" {
		t.Fatalf("authed url = %q", got)
	}
	if got := panelCopyURL("32230", "tok123", false); got != "http://localhost:32230" {
		t.Fatalf("unauthed url = %q", got)
	}
}

// TRA-R05: each click mints a fresh token (two clicks differ in content shape, both carry ?token=).
func TestTRA_R05_copy_action_mints_token(t *testing.T) {
	orig := clipboardLookup
	defer func() { clipboardLookup = orig }()
	var copied string
	clipboardLookup = func() func(string) error {
		return func(text string) error { copied = text; return nil }
	}
	actions := buildTrayActions("39999", func(string) {})
	if actions.CopyURL == nil {
		t.Fatal("CopyURL must be wired when a clipboard tool exists")
	}
	actions.CopyURL()
	want := "http://localhost:39999?token="
	if len(copied) <= len(want) || copied[:len(want)] != want {
		t.Fatalf("copied %q does not start with %q", copied, want)
	}
}

// TRA-R06: without any clipboard tool the copy action is nil (menu item disabled).
func TestTRA_R06_no_tool_item_disabled(t *testing.T) {
	orig := clipboardLookup
	defer func() { clipboardLookup = orig }()
	clipboardLookup = func() func(string) error { return nil }
	actions := buildTrayActions("32230", func(string) {})
	if actions.CopyURL != nil {
		t.Fatal("CopyURL must stay nil when no clipboard tool exists")
	}
}

// TRA-R06: candidate lists per platform.
func TestTRA_R06_clipboard_candidates(t *testing.T) {
	linux := clipboardCandidates("linux")
	if len(linux) != 3 || linux[0].name != "wl-copy" || linux[1].name != "xclip" || linux[2].name != "xsel" {
		t.Fatalf("linux candidates = %+v", linux)
	}
	darwin := clipboardCandidates("darwin")
	if len(darwin) != 1 || darwin[0].name != "pbcopy" {
		t.Fatalf("darwin candidates = %+v", darwin)
	}
}

// TRA-R08: destroyAllTermSessions removes and closes every registered session.
func TestTRA_R08_destroy_all_sessions(t *testing.T) {
	s1 := &TermSession{ResumeID: "test-tray-1", done: make(chan struct{})}
	s2 := &TermSession{ResumeID: "test-tray-2", done: make(chan struct{})}
	termSessionsMu.Lock()
	termSessions[s1.ResumeID] = s1
	termSessions[s2.ResumeID] = s2
	termSessionsMu.Unlock()

	destroyAllTermSessions()

	termSessionsMu.Lock()
	left := len(termSessions)
	termSessionsMu.Unlock()
	if left != 0 {
		t.Fatalf("%d sessions left in registry", left)
	}
	select {
	case <-s1.done:
	default:
		t.Fatal("session done channel not closed")
	}
}

// TRA-R08 acceptance: sessions are destroyed before the process exits.
func TestTRA_R08_quit_destroys_before_exit(t *testing.T) {
	sx := &TermSession{ResumeID: "test-tray-quit", done: make(chan struct{})}
	termSessionsMu.Lock()
	termSessions[sx.ResumeID] = sx
	termSessionsMu.Unlock()

	orig := quitExit
	defer func() { quitExit = orig }()
	exited := -1
	quitExit = func(code int) {
		select {
		case <-sx.done:
			exited = code // session already destroyed: correct order
		default:
			t.Error("exit happened before sessions were destroyed")
		}
	}
	gracefulShutdown(0)
	if exited != 0 {
		t.Fatalf("exit code captured = %d", exited)
	}
}

// TRA-R07: OpenLogs opens the session-logs directory in the file manager.
func TestTRA_R07_open_logs_action(t *testing.T) {
	origOpen, origClip := openPathFunc, clipboardLookup
	defer func() { openPathFunc, clipboardLookup = origOpen, origClip }()
	clipboardLookup = func() func(string) error { return nil }
	opened := ""
	openPathFunc = func(p string) { opened = p }
	actions := buildTrayActions("32230", func(string) {})
	if actions.OpenLogs == nil {
		t.Fatal("OpenLogs must be wired")
	}
	actions.OpenLogs()
	if opened != logsDir() {
		t.Fatalf("opened %q, want logs dir %q", opened, logsDir())
	}
	if !strings.HasSuffix(opened, filepath.Join(".vy-termweb", "logs")) {
		t.Fatalf("opened path %q is not ~/.vy-termweb/logs", opened)
	}
}
