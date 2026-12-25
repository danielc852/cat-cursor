package main

import (
	"catcursor/internal/cat"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shape"
	x "github.com/jezek/xgb/xproto"
	"image"
	"os"
	"testing"
)

func TestDisplayDetection(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	if !wayland() {
		t.Fatal("native Wayland was mistaken for X11")
	}
	t.Setenv("XDG_SESSION_TYPE", "x11")
	if wayland() {
		t.Fatal("X11 was mistaken for Wayland")
	}
}

func TestXWindow(t *testing.T) {
	if os.Getenv("CAT_CURSOR_NATIVE_TEST") != "1" {
		t.Skip("requires a private X display")
	}
	a := app{smoke: true}
	for _, alpha := range []bool{false, true} {
		if alpha {
			// Owning the compositor selection forces the ARGB code path on a
			// disposable server. This never runs on a normal desktop.
			if os.Getenv("DISPLAY") != ":73" || os.Getenv("CAT_CURSOR_TEST_XVFB") != "1" {
				continue
			}
			c, err := xgb.NewConn()
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			name := "_NET_WM_CM_S0"
			sel, err := x.InternAtom(c, false, uint16(len(name)), name).Reply()
			if err != nil {
				t.Fatal(err)
			}
			if previous, e := x.GetSelectionOwner(c, sel.Atom).Reply(); e != nil || previous.Owner != 0 {
				t.Fatal("test needs a bare virtual X server")
			}
			if err = x.SetSelectionOwnerChecked(c, x.Setup(c).DefaultScreen(c).Root, sel.Atom, x.TimeCurrentTime).Check(); err != nil {
				t.Fatal(err)
			}
		}
		o, err := a.open()
		if err != nil {
			t.Fatal(err)
		}
		w := o.(*xOverlay)
		if w.alpha != alpha {
			t.Errorf("did not exercise expected compositor path %v", alpha)
		}
		m, visible, err := o.sample()
		if err != nil || !visible {
			t.Fatalf("pointer sample: %v", err)
		}
		var r cat.Renderer
		for _, h := range []int{38, 56, 208, 384, 56} {
			f := r.Render(cat.Pose{Action: cat.Walk, Phase: .5, Heading: 2.31}, h)
			p := f.Ink.Min.Add(f.Ink.Max).Div(2)
			top := m.Pointer.Sub(p)
			if err = o.paint(f.Image, top, true); err != nil {
				t.Fatal(err)
			}
			input, err := shape.GetRectangles(w.conn, w.win, shape.SkInput).Reply()
			if err != nil || len(input.Rectangles) > 0 {
				t.Fatalf("input region not empty: %v", err)
			}
			pointer, err := x.QueryPointer(w.conn, w.root).Reply()
			if err != nil || pointer.Child == w.win {
				t.Fatalf("overlay intercepts input: %v", err)
			}
			g, err := x.GetGeometry(w.conn, x.Drawable(w.win)).Reply()
			if err != nil || int(g.Width) != 2*h || image.Pt(int(g.X), int(g.Y)) != top {
				t.Fatalf("window dimensions incorrect at %d: %v", h, err)
			}
			if _, _, err := o.sample(); err != nil {
				t.Fatal(err)
			}
			o.hide()
			attr, err := x.GetWindowAttributes(w.conn, w.win).Reply()
			if err != nil || attr.MapState != x.MapStateUnmapped {
				t.Fatal("pause did not unmap overlay")
			}
		}
		o.close()
	}
}
