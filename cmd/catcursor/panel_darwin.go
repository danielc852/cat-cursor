package main

import (
	"fmt"
	"image"
	"math"
	"time"

	"catcursor/internal/cat"
	"catcursor/internal/panel"
	"github.com/ebitengine/purego/objc"
)

type macPanel struct {
	window, view objc.ID
	scale, zoom  float64 // pixels per point, and points per panel unit
	before       cat.Settings
	pressed      bool
}

func (p *macPanel) create() error {
	// Shrink to fit between the menu bar and the Dock on a small display.
	p.zoom = 1
	if main := send(class("NSScreen"), "mainScreen"); main != 0 {
		room := objc.Send[nsRect](main, sel("visibleFrame"))
		p.zoom = max(.5, min(1, (room.H-32)/panel.Height))
	}
	frame := nsRect{W: math.Round(panel.Width * p.zoom), H: math.Round(panel.Height * p.zoom)}
	p.window = send(alloc("NSWindow"), "initWithContentRect:styleMask:backing:defer:", frame, 7, 2, false)
	if p.window == 0 {
		return fmt.Errorf("create settings window")
	}
	send(p.window, "setReleasedWhenClosed:", false)
	send(p.window, "setTitle:", str("Cat Cursor Settings"))
	p.view = send(alloc("NSImageView"), "initWithFrame:", frame)
	send(p.view, "setImageScaling:", 1)
	send(p.window, "setContentView:", p.view)
	send(p.view, "release")
	send(p.window, "center")
	return nil
}
func (p *macPanel) pixel(pt nsPoint) image.Point {
	return image.Pt(int(math.Round(pt.X*p.scale)), int(math.Round((math.Round(panel.Height*p.zoom)-pt.Y)*p.scale)))
}

func (p *macPanel) event(w *macOverlay, event objc.ID) bool {
	if p.window == 0 || send(event, "window") != p.window {
		return false
	}
	a := w.prefs
	kind := send(event, "type")
	if kind == 10 { // key down in the settings window only
		mods := send(event, "modifierFlags")
		code := send(event, "keyCode")
		key := map[objc.ID]panel.Key{48: panel.Next, 36: panel.Activate, 49: panel.Activate, 123: panel.Less, 125: panel.Below, 126: panel.Above, 124: panel.More, 115: panel.First, 119: panel.Last, 53: panel.Cancel}[code]
		if mods&(1<<20) != 0 {
			switch code {
			case 12:
				w.running = false
				return true // Command-Q
			case 13:
				key = panel.Cancel // Command-W
			default:
				return false
			}
		}
		if key == panel.Next && mods&(1<<17) != 0 {
			key = panel.Back
		}
		if key == 0 {
			return false
		}
		before := a.settings
		a.editor.Key(key, &a.settings)
		if before != a.settings {
			a.commit()
		}
		if !a.editor.Visible {
			send(p.window, "orderOut:", objc.ID(0))
		}
		return true
	}
	if kind != 1 && kind != 2 && kind != 6 {
		return false
	}
	point := p.pixel(objc.Send[nsPoint](event, sel("locationInWindow")))
	switch kind {
	case 1:
		if point.Y < 0 {
			return false
		} // title bar, including native close/minimize
		p.pressed = true
		p.before = a.settings
		a.editor.Down(point, &a.settings)
	case 6:
		if !p.pressed {
			return false
		}
		a.editor.Drag(point, &a.settings)
	case 2:
		if !p.pressed {
			return false
		}
		p.pressed = false
		a.editor.Up()
		if a.settings != p.before {
			a.commit()
		}
	}
	return true
}

func (p *macPanel) update(w *macOverlay, m cat.Sample, global nsPoint) (bool, error) {
	a := w.prefs
	if a.openPanel {
		a.openPanel = false
		if p.window == 0 {
			if err := p.create(); err != nil {
				return false, err
			}
		}
		a.editor.Show()
		send(w.app, "activateIgnoringOtherApps:", true)
		send(p.window, "makeKeyAndOrderFront:", objc.ID(0))
	}
	if !a.editor.Visible {
		return false, nil
	}
	if !objc.Send[bool](p.window, sel("isVisible")) {
		a.editor.Hide()
		return false, nil
	}
	if objc.Send[bool](p.window, sel("isMiniaturized")) {
		return false, nil
	}
	p.scale = objc.Send[float64](p.window, sel("backingScaleFactor"))
	size := image.Pt(int(math.Round(panel.Width*p.zoom)*p.scale), int(math.Round(panel.Height*p.zoom)*p.scale))
	top := send(class("NSWindow"), "windowNumberAtPoint:belowWindowWithWindowNumber:", global, 0)
	inside := top == send(p.window, "windowNumber") && objc.Send[bool](p.window, sel("isKeyWindow"))
	mouse := image.Pt(-1, -1)
	if inside {
		mouse = p.pixel(objc.Send[nsPoint](p.window, sel("mouseLocationOutsideOfEventStream")))
	}
	img := a.editor.Draw(a.settings, size, mouse, m.Buttons, time.Now())
	if img != nil {
		im := nativeImage(img, math.Round(panel.Width*p.zoom))
		if im == 0 {
			return false, fmt.Errorf("create settings bitmap")
		}
		send(p.view, "setImage:", im)
		send(im, "release")
	}
	return inside, nil
}
func (p *macPanel) close() {
	if p.window != 0 {
		send(p.window, "close")
		send(p.window, "release")
	}
}
