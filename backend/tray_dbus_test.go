//go:build linux

package main

import "testing"

// TRA-R09: the embedded PNG decodes into a 64x64 ARGB pixmap.
func TestTRA_R09_embedded_png_decodes(t *testing.T) {
	px, err := pngToPixmaps(trayIconPNG)
	if err != nil {
		t.Fatalf("embedded icon does not decode: %v", err)
	}
	if len(px) != 1 || px[0].Width != 64 || px[0].Height != 64 {
		t.Fatalf("unexpected pixmap dims: %+v", px[0])
	}
	if len(px[0].Data) != 64*64*4 {
		t.Fatalf("pixmap bytes = %d, want %d", len(px[0].Data), 64*64*4)
	}
}

// TRA-R09: layout has root id 0 with submenu display and one child per entry.
func TestTRA_R09_layout_structure(t *testing.T) {
	entries := []sniMenuEntry{
		{id: 1, label: "Abrir painel", enabled: true},
		{id: 2, label: "Sair", enabled: false},
	}
	l := layoutEntries(entries)
	if l.ID != 0 {
		t.Fatalf("root id = %d, want 0", l.ID)
	}
	if cd := l.Props["children-display"].Value(); cd != "submenu" {
		t.Fatalf("children-display = %v", cd)
	}
	if len(l.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(l.Children))
	}
	first := l.Children[0].Value().(dbusmenuStruct)
	if first.ID != 1 || first.Props["label"].Value() != "Abrir painel" {
		t.Fatalf("first child = %+v", first)
	}
	second := l.Children[1].Value().(dbusmenuStruct)
	if second.Props["enabled"].Value() != false {
		t.Fatalf("disabled entry not propagated: %+v", second.Props)
	}
	if v := first.Props["visible"].Value(); v != true {
		t.Fatalf("visible = %v", v)
	}
}

// TRA-R09: entries follow menu order and disable nil actions (TRA-R06).
func TestTRA_R09_entries_disable_nil_actions(t *testing.T) {
	entries := buildSNIEntries(trayActions{OpenPanel: func() {}, Quit: func() {}})
	if len(entries) != 4 {
		t.Fatalf("entries = %d, want 4", len(entries))
	}
	for i, e := range entries {
		if e.id != int32(i+1) {
			t.Fatalf("entry %d has id %d", i, e.id)
		}
	}
	if !entries[0].enabled || entries[1].enabled || entries[2].enabled || !entries[3].enabled {
		t.Fatalf("enabled flags = %v %v %v %v", entries[0].enabled, entries[1].enabled, entries[2].enabled, entries[3].enabled)
	}
}

// TRA-R09: no CGO — this whole file compiles only because the D-Bus layer is
// pure Go; the CGO_ENABLED=0 cross build in the test suite proves it end to end.
