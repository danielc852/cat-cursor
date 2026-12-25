package main

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"structs"
	"time"
	"unsafe"

	"catcursor/internal/cat"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Cocoa owns the original process thread, including every menu callback.
func init()        { runtime.LockOSThread() }
func alert(string) {} // startup diagnostics also go to stderr

type nsPoint struct {
	_    structs.HostLayout
	X, Y float64
}
type nsRect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}
type screen struct {
	rect  nsRect
	scale float64
}
type macOverlay struct {
	editor                           macPanel
	app, panel, view, status, target objc.ID
	items                            map[int]objc.ID
	running, shown                   bool
	scale                            float64
	screens                          []screen
	updated                          time.Time
	prefs                            *app
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

var selectors = map[string]objc.SEL{}

func sel(name string) objc.SEL {
	s, ok := selectors[name]
	if !ok {
		s = objc.RegisterName(name)
		selectors[name] = s
	}
	return s
}
func send(to objc.ID, name string, args ...any) objc.ID { return to.Send(sel(name), args...) }
func str(s string) objc.ID                              { return send(class("NSString"), "stringWithUTF8String:", s+"\x00") }
func alloc(name string) objc.ID                         { return send(class(name), "alloc") }

// NSBitmapImageRep allocates its own storage. Nothing in AppKit retains a
// pointer to the mutable Go surface when the next frame starts.
func nativeImage(img *image.RGBA, points float64) objc.ID {
	rep := send(alloc("NSBitmapImageRep"),
		"initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:",
		uintptr(0), img.Rect.Dx(), img.Rect.Dy(), 8, 4, true, false, str("NSDeviceRGBColorSpace"), img.Stride, 32)
	if rep == 0 {
		return 0
	}
	defer send(rep, "release")
	data := objc.Send[*byte](rep, sel("bitmapData"))
	if data == nil {
		return 0
	}
	copy(unsafe.Slice(data, len(img.Pix)), img.Pix)
	size := nsPoint{X: points, Y: points * float64(img.Rect.Dy()) / float64(img.Rect.Dx())}
	send(rep, "setSize:", size)
	im := send(alloc("NSImage"), "initWithSize:", size)
	send(im, "addRepresentation:", rep)
	return im
}

func (w *macOverlay) updateMenu() {
	state := func(id int, yes bool) {
		value := 0
		if yes {
			value = 1
		}
		send(w.items[id], "setState:", value)
	}
	a := w.prefs
	send(w.items[toggle], "setTitle:", str(a.pauseTitle()))
	for _, g := range a.groups() {
		for i := range g.labels {
			state(g.base+i, i == g.selected)
		}
	}
	for _, o := range a.options() {
		state(o.id, o.checked)
	}
	icon := nativeImage(cat.Icon(a.settings.Coat, 64), 19)
	if icon != 0 {
		send(send(w.status, "button"), "setImage:", icon)
		send(icon, "release")
	} else {
		send(send(w.status, "button"), "setTitle:", str(title))
	}
}

func (w *macOverlay) menu() error {
	w.items = make(map[int]objc.ID)
	action := sel("catMenuAction:")
	controller, err := objc.RegisterClass("CatCursorTrayDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: action, Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
			id := int(send(sender, "tag"))
			if w.prefs.choose(id) {
				w.running = false
				return
			}
			if id == toggle {
				w.updateMenu()
			}
		}},
	})
	if err != nil {
		return err
	}
	w.target = send(objc.ID(controller), "new")
	w.status = send(send(class("NSStatusBar"), "systemStatusBar"), "statusItemWithLength:", -1.0)
	send(w.status, "retain")
	send(send(w.status, "button"), "setToolTip:", str(title))
	menu := send(alloc("NSMenu"), "initWithTitle:", str(title))
	defer send(menu, "release")
	add := func(parent objc.ID, id int, name string) objc.ID {
		item := send(alloc("NSMenuItem"), "initWithTitle:action:keyEquivalent:", str(name), action, str(""))
		send(item, "setTarget:", w.target)
		send(item, "setTag:", id)
		send(parent, "addItem:", item)
		send(item, "release")
		if id != 0 {
			w.items[id] = item
		}
		return item
	}
	sep := func() { send(menu, "addItem:", send(class("NSMenuItem"), "separatorItem")) }
	add(menu, settingsWindow, "Settings…")
	add(menu, toggle, w.prefs.pauseTitle())
	sep()
	for _, g := range w.prefs.groups() {
		row := add(menu, 0, g.title)
		sub := send(alloc("NSMenu"), "initWithTitle:", str(g.title))
		for i, label := range g.labels {
			add(sub, g.base+i, label)
		}
		send(row, "setSubmenu:", sub)
		send(sub, "release")
	}
	for _, o := range w.prefs.options() {
		add(menu, o.id, o.label)
	}
	sep()
	add(menu, reset, "Reset preferences")
	send(add(menu, quit, "Quit "+title), "setKeyEquivalent:", str("q"))
	w.updateMenu()
	send(w.status, "setMenu:", menu)
	return nil
}

func (a *app) run() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	w := &macOverlay{app: send(class("NSApplication"), "sharedApplication"), running: true, prefs: a}
	send(w.app, "setActivationPolicy:", 1) // NSApplicationActivationPolicyAccessory
	send(w.app, "finishLaunching")
	frame := nsRect{W: 1, H: 1}
	w.panel = send(alloc("NSPanel"), "initWithContentRect:styleMask:backing:defer:", frame, 1<<7, 2, false)
	if w.panel == 0 {
		return fmt.Errorf("cannot create the non-activating panel")
	}
	defer w.close()
	send(w.panel, "setReleasedWhenClosed:", false)
	send(w.panel, "setOpaque:", false)
	send(w.panel, "setBackgroundColor:", send(class("NSColor"), "clearColor"))
	send(w.panel, "setHasShadow:", false)
	send(w.panel, "setIgnoresMouseEvents:", true)
	send(w.panel, "setHidesOnDeactivate:", false)
	send(w.panel, "setLevel:", 25)
	// All Spaces, stationary, omitted from cycling, full-screen auxiliary.
	send(w.panel, "setCollectionBehavior:", 1|16|64|256)
	w.view = send(alloc("NSImageView"), "initWithFrame:", frame)
	send(w.view, "setImageScaling:", 1)
	send(w.panel, "setContentView:", w.view)
	send(w.view, "release")
	if err := w.menu(); err != nil {
		return err
	}
	a.refresh = w.updateMenu

	// Drive AppKit on its main thread. Each frame gets a short-lived pool.
	mode := str("kCFRunLoopDefaultMode")
	for w.running {
		local := send(class("NSAutoreleasePool"), "new")
		start := time.Now()
		delay, err := a.tick(w, start)
		if err != nil {
			send(local, "drain")
			if err == end {
				return nil
			}
			return err
		}
		send(w.app, "updateWindows")
		until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", max(.001, (delay-time.Since(start)).Seconds()))
		for w.running && time.Since(start) < delay {
			ev := send(w.app, "nextEventMatchingMask:untilDate:inMode:dequeue:", ^uintptr(0), until, mode, true)
			if ev == 0 {
				break
			}
			if !w.editor.event(w, ev) {
				send(w.app, "sendEvent:", ev)
			}
		}
		send(local, "drain")
	}
	return nil
}

func (w *macOverlay) sample() (cat.Sample, bool, error) {
	if time.Since(w.updated) > time.Second {
		screens := send(class("NSScreen"), "screens")
		w.screens = w.screens[:0]
		n := int(send(screens, "count"))
		for i := 0; i < n; i++ {
			screenID := send(screens, "objectAtIndex:", i)
			rect := objc.Send[nsRect](screenID, sel("frame"))
			scale := objc.Send[float64](screenID, sel("backingScaleFactor"))
			w.screens = append(w.screens, screen{rect, scale})
		}
		w.updated = time.Now()
	}
	evt := class("NSEvent")
	p := objc.Send[nsPoint](evt, sel("mouseLocation"))
	for _, s := range w.screens {
		r := s.rect
		if p.X < r.X || p.X >= r.X+r.W || p.Y <= r.Y || p.Y > r.Y+r.H {
			continue
		}
		w.scale = s.scale
		px := func(v float64) int { return int(math.Round(v * s.scale)) }
		m := cat.Sample{
			Pointer: image.Pt(px(p.X), px(-p.Y)), Scale: s.scale,
			Screen:  image.Rect(px(r.X), px(-r.Y-r.H), px(r.X+r.W), px(-r.Y)),
			Buttons: uint8(send(evt, "pressedMouseButtons")) & 7,
		}
		inside, err := w.editor.update(w, m, p)
		return m, !inside, err
	}
	return cat.Sample{}, false, nil
}

func (w *macOverlay) paint(img *image.RGBA, top image.Point, redraw bool) error {
	n := float64(img.Rect.Dx()) / w.scale
	frame := nsRect{X: float64(top.X) / w.scale, Y: -float64(top.Y)/w.scale - n, W: n, H: n}
	if redraw {
		im := nativeImage(img, n)
		if im == 0 {
			return fmt.Errorf("cannot create a cursor bitmap")
		}
		send(w.view, "setImage:", im)
		send(im, "release")
	}
	send(w.panel, "setFrame:display:", frame, true)
	if !w.shown {
		send(w.panel, "orderFrontRegardless")
		w.shown = true
	}
	return nil
}
func (w *macOverlay) hide() { send(w.panel, "orderOut:", objc.ID(0)); w.shown = false }
func (w *macOverlay) close() {
	w.editor.close()
	w.hide()
	if w.status != 0 {
		send(send(class("NSStatusBar"), "systemStatusBar"), "removeStatusItem:", w.status)
		send(w.status, "release")
	}
	send(w.target, "release")
	send(w.panel, "close")
	send(w.panel, "release")
}
