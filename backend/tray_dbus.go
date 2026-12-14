//go:build linux

package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
	"os"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

// TRA-R09: Linux tray is a StatusNotifierItem implemented directly over D-Bus
// in pure Go (godbus talks to the bus socket — no CGO anywhere), with the icon
// embedded as a PNG asset.

//go:embed tray_icon.png
var trayIconPNG []byte

const (
	sniInterface   = "org.kde.StatusNotifierItem"
	sniPath        = dbus.ObjectPath("/StatusNotifierItem")
	sniMenuPath    = dbus.ObjectPath("/MenuBar")
	menuInterface  = "com.canonical.dbusmenu"
	watcherService = "org.kde.StatusNotifierWatcher"
	watcherPath    = dbus.ObjectPath("/StatusNotifierWatcher")
)

// sniPixmap is one (width, height, argb32) icon pixmap per the SNI spec.
type sniPixmap struct {
	Width  int32
	Height int32
	Data   []byte
}

// pngToPixmaps decodes the embedded PNG into the SNI pixmap wire format:
// ARGB32 in network byte order (alpha first per pixel).
func pngToPixmaps(raw []byte) ([]sniPixmap, error) {
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	w, h := int32(b.Dx()), int32(b.Dy())
	data := make([]byte, 0, w*h*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			data = append(data, byte(a>>8), byte(r>>8), byte(g>>8), byte(bl>>8))
		}
	}
	return []sniPixmap{{Width: w, Height: h, Data: data}}, nil
}

// sniMenuEntry is one clickable menu row handed to the dbusmenu layout.
type sniMenuEntry struct {
	id      int32
	label   string
	enabled bool
	onClick func()
}

// sniServer holds the exported D-Bus objects.
type sniServer struct {
	conn    *dbus.Conn
	entries []sniMenuEntry
	title   string
}

// dbusmenuStruct is the recursive (ia{sv}av) layout node.
type dbusmenuStruct struct {
	ID       int32
	Props    map[string]dbus.Variant
	Children []dbus.Variant
}

// layoutEntries converts the flat entry list into the dbusmenu layout tree:
// root id 0 with "children-display: submenu" and one child per entry.
func layoutEntries(entries []sniMenuEntry) dbusmenuStruct {
	children := make([]dbus.Variant, 0, len(entries))
	for _, e := range entries {
		node := dbusmenuStruct{
			ID: e.id,
			Props: map[string]dbus.Variant{
				"type":    dbus.MakeVariant("standard"),
				"label":   dbus.MakeVariant(e.label),
				"enabled": dbus.MakeVariant(e.enabled),
				"visible": dbus.MakeVariant(true),
			},
			Children: []dbus.Variant{},
		}
		children = append(children, dbus.MakeVariant(node))
	}
	return dbusmenuStruct{
		ID: 0,
		Props: map[string]dbus.Variant{
			"children-display": dbus.MakeVariant("submenu"),
		},
		Children: children,
	}
}

// --- com.canonical.dbusmenu implementation ---------------------------------

func (s *sniServer) GetLayout(parentID int32, recursionDepth int32, propertyNames []string) (uint32, dbusmenuStruct, *dbus.Error) {
	return 1, layoutEntries(s.entries), nil
}

func (s *sniServer) GetGroupProperties(ids []int32, propertyNames []string) ([]struct {
	ID    int32
	Props map[string]dbus.Variant
}, *dbus.Error) {
	type pair struct {
		ID    int32
		Props map[string]dbus.Variant
	}
	out := []pair{}
	for _, e := range s.entries {
		for _, id := range ids {
			if e.id == id || id == 0 {
				out = append(out, pair{e.id, layoutEntries([]sniMenuEntry{e}).Children[0].Value().(dbusmenuStruct).Props})
			}
		}
	}
	// unnamed struct type must match exactly what we return
	ret := make([]struct {
		ID    int32
		Props map[string]dbus.Variant
	}, len(out))
	for i, p := range out {
		ret[i].ID = p.ID
		ret[i].Props = p.Props
	}
	return ret, nil
}

func (s *sniServer) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	for _, e := range s.entries {
		if e.id == id {
			n := layoutEntries([]sniMenuEntry{e}).Children[0].Value().(dbusmenuStruct).Props
			if v, ok := n[name]; ok {
				return v, nil
			}
		}
	}
	return dbus.MakeVariant(""), nil
}

// Event receives host menu events — "clicked" dispatches the entry action.
func (s *sniServer) Event(id int32, eventID string, data dbus.Variant, timestamp uint32) *dbus.Error {
	if eventID != "clicked" {
		return nil
	}
	for _, e := range s.entries {
		if e.id == id && e.enabled && e.onClick != nil {
			go e.onClick()
		}
	}
	return nil
}

func (s *sniServer) EventGroup(events []struct {
	ID      int32
	EventID string
	Data    dbus.Variant
	Time    uint32
}) ([]int32, *dbus.Error) {
	for _, ev := range events {
		s.Event(ev.ID, ev.EventID, ev.Data, ev.Time)
	}
	return []int32{}, nil
}

func (s *sniServer) AboutToShow(id int32) (bool, *dbus.Error)      { return false, nil }
func (s *sniServer) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return []int32{}, []int32{}, nil
}

// --- org.kde.StatusNotifierItem activation methods (unused: ItemIsMenu) ----

type sniActivatable struct{}

func (sniActivatable) Activate(x, y int32) *dbus.Error          { return nil }
func (sniActivatable) SecondaryActivate(x, y int32) *dbus.Error { return nil }
func (sniActivatable) ContextMenu(x, y int32) *dbus.Error       { return nil }
func (sniActivatable) Scroll(delta int32, orientation string) *dbus.Error {
	return nil
}

// startSNI registers the item on the session bus and with the watcher.
func startSNI(title string, entries []sniMenuEntry) error {
	pixmaps, err := pngToPixmaps(trayIconPNG)
	if err != nil {
		return fmt.Errorf("decode embedded tray icon: %w", err)
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("session bus: %w", err)
	}
	name := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	reply, err := conn.RequestName(name, dbus.NameFlagDoNotQueue)
	if err != nil {
		return fmt.Errorf("request name %q: %w", name, err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("bus name %s not owned (reply %d)", name, reply)
	}

	srv := &sniServer{conn: conn, entries: entries, title: title}
	if err := conn.Export(srv, sniMenuPath, menuInterface); err != nil {
		return fmt.Errorf("export menu: %w", err)
	}
	if err := conn.Export(sniActivatable{}, sniPath, sniInterface); err != nil {
		return fmt.Errorf("export sni methods: %w", err)
	}

	tooltip := struct {
		Icon  string
		Pix   []sniPixmap
		Title string
		Desc  string
	}{"", []sniPixmap{}, title, ""}
	props := map[string]map[string]*prop.Prop{
		sniInterface: {
			"Category":      newProp("ApplicationStatus"),
			"Id":            newProp(name),
			"Title":         newProp(title),
			"Status":        newProp("Active"),
			"IconPixmap":    newProp(pixmaps),
			"IconName":      newProp(""),
			"ToolTip":       newProp(tooltip),
			"Menu":          newProp(sniMenuPath),
			"ItemIsMenu":    newProp(true),
			"WindowId":      newProp(uint32(0)),
		},
	}
	if _, err := prop.Export(conn, sniPath, props); err != nil {
		return fmt.Errorf("export sni properties: %w", err)
	}
	menuProps := map[string]map[string]*prop.Prop{
		menuInterface: {
			"Version":       newProp(uint32(3)),
			"Status":        newProp("normal"),
			"TextDirection": newProp("ltr"),
			"IconThemePath": newProp([]string{}),
		},
	}
	if _, err := prop.Export(conn, sniMenuPath, menuProps); err != nil {
		return fmt.Errorf("export menu properties: %w", err)
	}

	obj := conn.Object(watcherService, watcherPath)
	call := obj.Call(watcherService+".RegisterStatusNotifierItem", 0, name)
	if call.Err != nil {
		return fmt.Errorf("register with watcher: %w", call.Err)
	}
	return nil
}

func newProp(v any) *prop.Prop {
	return &prop.Prop{Value: v, Writable: false, Emit: prop.EmitFalse}
}

