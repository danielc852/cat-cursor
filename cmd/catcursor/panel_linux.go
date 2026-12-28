package main

import (
	"image"
	"math"
	"time"

	"catcursor/internal/cat"
	"catcursor/internal/panel"
	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
)

type xPanel struct {
	a          *app
	win        x.Window
	gc         x.Gcontext
	pix        x.Pixmap
	depth      byte
	size       image.Point
	buffer     []byte
	deleteAtom x.Atom
	before     cat.Settings
	mouse      image.Point
}

func (p *xPanel) create(w *xOverlay, m cat.Sample) error {
	c := w.conn
	screen := x.Setup(c).DefaultScreen(c)
	p.depth = screen.RootDepth
	scale := math.Min(m.Scale, math.Min(float64(m.Screen.Dx()-20)/panel.Width, float64(m.Screen.Dy()-56)/panel.Height))
	p.size = image.Pt(int(math.Round(panel.Width*scale)), int(math.Round(panel.Height*scale)))
	p.mouse = image.Pt(-1, -1)
	var err error
	p.win, err = x.NewWindowId(c)
	if err != nil {
		return err
	}
	x0, y0 := m.Screen.Min.X+(m.Screen.Dx()-p.size.X)/2, m.Screen.Min.Y+(m.Screen.Dy()-p.size.Y)/2
	width, height := uint16(p.size.X), uint16(p.size.Y)
	ev := uint32(x.EventMaskKeyPress | x.EventMaskButtonPress | x.EventMaskButtonRelease | x.EventMaskPointerMotion | x.EventMaskLeaveWindow | x.EventMaskEnterWindow)
	if err = x.CreateWindowChecked(c, p.depth, p.win, w.root, int16(x0), int16(y0), width, height, 0, x.WindowClassInputOutput, screen.RootVisual, x.CwBackPixel|x.CwEventMask, []uint32{screen.WhitePixel, ev}).Check(); err != nil {
		return err
	}
	const name = "Cat Cursor Settings"
	x.ChangeProperty(c, x.PropModeReplace, p.win, x.AtomWmName, x.AtomString, 8, uint32(len(name)), []byte(name))
	hints := make([]byte, 18*4)
	xgb.Put32(hints, (1<<4)|(1<<5)) // min and max size
	for _, offset := range []int{20, 28} {
		xgb.Put32(hints[offset:], uint32(width))
		xgb.Put32(hints[offset+4:], uint32(height))
	}
	x.ChangeProperty(c, x.PropModeReplace, p.win, x.AtomWmNormalHints, x.AtomWmSizeHints, 32, 18, hints)
	closeAtom, err := x.InternAtom(c, false, 16, "WM_DELETE_WINDOW").Reply()
	if err != nil {
		return err
	}
	protocols, err := x.InternAtom(c, false, 12, "WM_PROTOCOLS").Reply()
	if err != nil {
		return err
	}
	p.deleteAtom = closeAtom.Atom
	data := make([]byte, 4)
	xgb.Put32(data, uint32(p.deleteAtom))
	x.ChangeProperty(c, x.PropModeReplace, p.win, protocols.Atom, x.AtomAtom, 32, 1, data)
	p.gc, err = x.NewGcontextId(c)
	if err != nil {
		return err
	}
	p.pix, err = x.NewPixmapId(c)
	if err != nil {
		return err
	}
	if err = x.CreatePixmapChecked(c, p.depth, p.pix, x.Drawable(p.win), width, height).Check(); err != nil {
		return err
	}
	if err = x.CreateGCChecked(c, p.gc, x.Drawable(p.win), 0, nil).Check(); err != nil {
		return err
	}
	p.buffer = make([]byte, p.size.X*p.size.Y*4)
	x.ChangeWindowAttributes(c, p.win, x.CwBackPixmap, []uint32{uint32(p.pix)})
	return nil
}

func (p *xPanel) handle(w *xOverlay, event xgb.Event) {
	a := p.a
	if !a.editor.Visible {
		return
	}
	switch e := event.(type) {
	case x.ClientMessageEvent:
		if e.Window == p.win && e.Format == 32 && e.Data.Data32[0] == uint32(p.deleteAtom) {
			a.editor.Hide()
		}
	case x.ButtonPressEvent:
		if e.Detail == 1 && e.Event == p.win {
			p.before = a.settings
			a.editor.Down(image.Pt(int(e.EventX), int(e.EventY)), &a.settings)
		}
	case x.ButtonReleaseEvent:
		if e.Detail == 1 && e.Event == p.win {
			a.editor.Up()
			if p.before != a.settings {
				a.commit()
			}
		}
	case x.MotionNotifyEvent:
		if e.Event == p.win {
			p.mouse = image.Pt(int(e.EventX), int(e.EventY))
			a.editor.Drag(p.mouse, &a.settings)
		}
	case x.EnterNotifyEvent:
		if e.Event == p.win {
			p.mouse = image.Pt(int(e.EventX), int(e.EventY))
		}
	case x.LeaveNotifyEvent:
		if e.Event == p.win {
			p.mouse = image.Pt(-1, -1)
		}
	case x.KeyPressEvent:
		if e.Event != p.win {
			return
		}
		mapping, err := x.GetKeyboardMapping(w.conn, e.Detail, 1).Reply()
		if err != nil || len(mapping.Keysyms) == 0 {
			return
		}
		key := map[x.Keysym]panel.Key{0xff09: panel.Next, 0xff0d: panel.Activate, 32: panel.Activate, 0xff51: panel.Less, 0xff54: panel.Below, 0xff52: panel.Above, 0xff53: panel.More, 0xff50: panel.First, 0xff57: panel.Last, 0xff1b: panel.Cancel}[mapping.Keysyms[0]]
		if key == panel.Next && e.State&x.ModMaskShift != 0 {
			key = panel.Back
		}
		if key != 0 {
			before := a.settings
			a.editor.Key(key, &a.settings)
			if a.settings != before {
				a.commit()
			}
		}
	}
	if !a.editor.Visible {
		x.UnmapWindow(w.conn, p.win)
		p.mouse = image.Pt(-1, -1)
	}
}

func (p *xPanel) update(w *xOverlay, m cat.Sample) (bool, error) {
	a := p.a
	opening := a.openPanel
	if opening {
		a.openPanel = false
		if p.win == 0 {
			if err := p.create(w, m); err != nil {
				return false, err
			}
		}
		a.editor.Show()
	}
	if !a.editor.Visible {
		return false, nil
	}
	img := a.editor.Draw(a.settings, p.size, p.mouse, m.Buttons, time.Now())
	if img != nil {
		bgra(p.buffer, img.Pix)
		rows := max(1, w.maxPayload/img.Stride)
		for y := 0; y < p.size.Y; y += rows {
			h := min(rows, p.size.Y-y)
			x.PutImage(w.conn, x.ImageFormatZPixmap, x.Drawable(p.pix), p.gc, uint16(p.size.X), uint16(h), 0, int16(y), 0, p.depth, p.buffer[y*img.Stride:(y+h)*img.Stride])
		}
		x.ClearArea(w.conn, false, p.win, 0, 0, 0, 0)
	}
	if opening {
		x.MapWindow(w.conn, p.win)
		x.ConfigureWindow(w.conn, p.win, x.ConfigWindowStackMode, []uint32{x.StackModeAbove})
	}
	return p.mouse.In(image.Rectangle{Max: p.size}), nil
}
