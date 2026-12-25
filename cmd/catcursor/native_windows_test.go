//go:build windows && (amd64 || arm64)

package main

import (
	"catcursor/internal/cat"
	"image"
	"os"
	"runtime"
	"testing"
	"unsafe"
)

func TestWinPanel(t *testing.T) {
	if os.Getenv("CAT_CURSOR_NATIVE_TEST") != "1" {
		t.Skip("requires a Windows desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := app{settings: cat.Defaults(), smoke: true}
	m := cat.Sample{Pointer: image.Pt(48, 48), Screen: image.Rect(0, 0, 1200, 800), Scale: 1}
	p := winPanel{a: &a}
	if err := p.create(m); err != nil {
		t.Fatal(err)
	}
	defer p.close()
	a.editor.Show()
	if _, err := p.update(m); err != nil {
		t.Fatal(err)
	}
	if len(p.buffer) == 0 {
		t.Fatal("empty settings bitmap")
	}
	// Send only to the private, hidden test window. Never move the mouse.
	send := user32.NewProc("SendMessageW")
	packed := uintptr(383 | 56<<16)
	send.Call(p.hwnd, 0x201, 1, packed)
	send.Call(p.hwnd, 0x202, 0, packed)
	if a.settings.Coat != cat.Ginger {
		t.Fatal("coat selection failed")
	}
	send.Call(p.hwnd, 0x100, 9, 0)
	send.Call(p.hwnd, 0x100, 39, 0)
	if a.settings.Size != 57 {
		t.Fatal("keyboard adjustment failed")
	}
	send.Call(p.hwnd, 0x100, 27, 0)
	if a.editor.Visible {
		t.Fatal("Escape did not dismiss editor")
	}
}

// This test never generates user input. A solid pixel of a real window must
// not become a mouse target or take foreground focus.
func TestWindowHitTesting(t *testing.T) {
	if os.Getenv("CAT_CURSOR_NATIVE_TEST") != "1" {
		t.Skip("requires an interactive Windows desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := app{smoke: true}
	o, err := a.open()
	if err != nil {
		t.Fatal(err)
	}
	defer o.close()
	w := o.(*winOverlay)
	m, visible, err := o.sample()
	if err != nil || !visible {
		t.Fatalf("cannot sample visible pointer: %v", err)
	}
	var r cat.Renderer
	getStyle := user32.NewProc("GetWindowLongPtrW")
	visibility := user32.NewProc("IsWindowVisible")
	focus := user32.NewProc("GetForegroundWindow")
	hit := user32.NewProc("WindowFromPoint")
	rectOf := user32.NewProc("GetWindowRect")
	for _, height := range []int{38, 56, 78, 104, 208, 56} {
		f := r.Render(cat.Pose{Action: cat.Walk, Phase: .32, Heading: 2.31}, height)
		top := m.Screen.Min.Add(m.Screen.Size().Div(2)).Sub(f.Origin)
		at := f.Ink.Min.Add(f.Ink.Max).Div(2)
		if f.Image.RGBAAt(at.X, at.Y).A != 255 {
			t.Fatal("probe is not on opaque artwork")
		}
		p := top.Add(at)
		xy := uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32
		previous, _, _ := hit.Call(xy)
		active, _, _ := focus.Call()
		if err = o.paint(f.Image, top, true); err != nil {
			t.Fatal(err)
		}
		if ok, _, _ := visibility.Call(w.hwnd); ok == 0 {
			t.Fatal("overlay not mapped")
		}
		style, _, _ := getStyle.Call(w.hwnd, ^uintptr(19))
		const want = 0x80000 | 0x20 | 0x8000000 | 0x80 | 0x8
		if style&want != want {
			t.Fatalf("style bits missing in %x", style)
		}
		var bounds rect
		ok, _, _ := rectOf.Call(w.hwnd, uintptr(unsafe.Pointer(&bounds)))
		if ok == 0 || image.Pt(int(bounds.Left), int(bounds.Top)) != top || int(bounds.Right-bounds.Left) != height*2 {
			t.Fatalf("window rectangle mismatch %v", bounds)
		}
		if next, _, _ := hit.Call(xy); next == w.hwnd || next != previous {
			t.Fatalf("mouse target changed at %v", p)
		}
		if next, _, _ := focus.Call(); next == w.hwnd || next != active {
			t.Error("overlay changed active window")
		}
		o.hide()
		if ok, _, _ := visibility.Call(w.hwnd); ok != 0 {
			t.Error("pause left the cat visible")
		}
	}
}
