package main

import (
	"fmt"
	"image"
	"os"
	"strconv"
	"strings"
	"time"

	"catcursor/internal/cat"
	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shape"
	"github.com/jezek/xgb/xinerama"
	x "github.com/jezek/xgb/xproto"
)

type xOverlay struct {
	panel                   xPanel
	conn                    *xgb.Conn
	root, win               x.Window
	gc                      x.Gcontext
	pix                     x.Pixmap
	screens                 []image.Rectangle
	lastQuery               time.Time
	fallback                image.Rectangle
	alpha, mapped, xinerama bool
	depth                   byte
	maxPayload              int
	pixels                  []byte
	scale                   float64
}

func alert(string) {} // on Linux the error is printed to the launching terminal

func wayland() bool {
	session := strings.ToLower(os.Getenv("XDG_SESSION_TYPE"))
	return session == "wayland" || session != "x11" && os.Getenv("WAYLAND_DISPLAY") != ""
}

func (a *app) run() error {
	if wayland() {
		return fmt.Errorf("Wayland does not give this X11 app a global pointer. Use the included CatCursor theme, or the GNOME Shell extension on a supported GNOME desktop")
	}
	if os.Getenv("DISPLAY") == "" {
		return fmt.Errorf("Cat Cursor needs a graphical X11 session with DISPLAY set")
	}
	if !a.noTray {
		var watcher bool
		if conn, err := dbus.SessionBus(); err == nil {
			_ = conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher").Store(&watcher)
		}
		a.noTray = !watcher
	}
	return a.withTray()
}

func (a *app) open() (overlay, error) {
	c, err := xgb.NewConn()
	if err != nil {
		return nil, fmt.Errorf("open X display: %w", err)
	}
	w := &xOverlay{conn: c, scale: 1, panel: xPanel{a: a}}
	if err = w.init(); err != nil {
		c.Close()
		return nil, err
	}
	return w, nil
}

func (w *xOverlay) init() error {
	c := w.conn
	setup := x.Setup(c)
	screen := setup.DefaultScreen(c)
	w.root = screen.Root
	w.fallback = image.Rect(0, 0, int(screen.WidthInPixels), int(screen.HeightInPixels))
	w.maxPayload = int(setup.MaximumRequestLength)*4 - 32
	if err := shape.Init(c); err != nil {
		return fmt.Errorf("X Shape is required for click-through: %w", err)
	}
	v, err := shape.QueryVersion(c).Reply()
	if err != nil {
		return err
	}
	if v.MajorVersion < 1 || v.MajorVersion == 1 && v.MinorVersion < 1 {
		return fmt.Errorf("click-through requires X Shape 1.1")
	}
	w.xinerama = xinerama.Init(c) == nil
	atom := func(name string) (x.Atom, error) {
		r, err := x.InternAtom(c, false, uint16(len(name)), name).Reply()
		if err != nil {
			return 0, err
		}
		return r.Atom, nil
	}
	selection, err := atom(fmt.Sprintf("_CAT_CURSOR_DESKTOP_S%d", c.DefaultScreen))
	if err != nil {
		return err
	}
	owner, err := x.GetSelectionOwner(c, selection).Reply()
	if err != nil {
		return err
	}
	if owner.Owner != 0 {
		return fmt.Errorf("Cat Cursor is already running on this display")
	}
	cm, err := atom(fmt.Sprintf("_NET_WM_CM_S%d", c.DefaultScreen))
	if err != nil {
		return err
	}
	manager, err := x.GetSelectionOwner(c, cm).Reply()
	if err != nil {
		return err
	}
	// ARGB with a compositor, otherwise an explicit bounding shape. Never
	// map a transparent rectangle as an opaque square on bare X servers.
	depths := []byte{24, 32}
	if manager.Owner != 0 {
		depths = []byte{32, 24}
	}
	var visual x.Visualid
	for _, want := range depths {
		for _, d := range screen.AllowedDepths {
			if d.Depth != want {
				continue
			}
			for _, v := range d.Visuals {
				if v.Class == x.VisualClassTrueColor && v.RedMask == 0xff0000 && v.GreenMask == 0xff00 && v.BlueMask == 0xff {
					w.depth = want
					visual = v.VisualId
					break
				}
			}
		}
		if visual != 0 {
			break
		}
	}
	usable := false
	for _, fmt := range setup.PixmapFormats {
		if fmt.Depth == w.depth && fmt.BitsPerPixel == 32 {
			usable = true
		}
	}
	if visual == 0 || !usable || setup.ImageByteOrder != 0 {
		return fmt.Errorf("Cat Cursor requires a little-endian TrueColor X11 display")
	}
	w.alpha = w.depth == 32 && manager.Owner != 0
	cmap, err := x.NewColormapId(c)
	if err != nil {
		return err
	}
	if err = x.CreateColormapChecked(c, x.ColormapAllocNone, cmap, w.root, visual).Check(); err != nil {
		return err
	}
	w.win, err = x.NewWindowId(c)
	if err != nil {
		return err
	}
	mask := uint32(x.CwBackPixel | x.CwBorderPixel | x.CwOverrideRedirect | x.CwColormap)
	err = x.CreateWindowChecked(c, w.depth, w.win, w.root, 0, 0, 1, 1, 0, x.WindowClassInputOutput, visual, mask, []uint32{0, 0, 1, uint32(cmap)}).Check()
	if err != nil {
		return err
	}
	// Fail closed before the first map if the X server rejects empty input.
	if err = shape.RectanglesChecked(c, shape.SoSet, shape.SkInput, 0, w.win, 0, 0, nil).Check(); err != nil {
		return err
	}
	if err = x.SetSelectionOwnerChecked(c, w.win, selection, x.TimeCurrentTime).Check(); err != nil {
		return err
	}
	x.ChangeProperty(c, x.PropModeReplace, w.win, x.AtomWmName, x.AtomString, 8, uint32(len(title)), []byte(title))
	w.gc, err = x.NewGcontextId(c)
	if err != nil {
		return err
	}
	if err = x.CreateGCChecked(c, w.gc, x.Drawable(w.win), 0, nil).Check(); err != nil {
		return err
	}
	if scale, err := strconv.ParseFloat(os.Getenv("GDK_SCALE"), 64); err == nil && scale >= 1 && scale <= 4 {
		w.scale = scale
	}
	return nil
}

func (w *xOverlay) displays() {
	w.lastQuery = time.Now()
	w.screens = nil
	if w.xinerama {
		if info, err := xinerama.QueryScreens(w.conn).Reply(); err == nil {
			for _, s := range info.ScreenInfo {
				r := image.Rect(0, 0, int(s.Width), int(s.Height)).Add(image.Pt(int(s.XOrg), int(s.YOrg)))
				w.screens = append(w.screens, r)
			}
		}
	}
	if g, err := x.GetGeometry(w.conn, x.Drawable(w.root)).Reply(); err == nil {
		w.fallback = image.Rect(0, 0, int(g.Width), int(g.Height))
	}
}
func (w *xOverlay) sample() (cat.Sample, bool, error) {
	for {
		event, err := w.conn.PollForEvent()
		if err != nil {
			return cat.Sample{}, false, err
		}
		if event == nil {
			break
		}
		if _, lost := event.(x.SelectionClearEvent); lost {
			return cat.Sample{}, false, end
		}
		w.panel.handle(w, event)
	}
	if time.Since(w.lastQuery) > 2*time.Second {
		w.displays()
	}
	p, err := x.QueryPointer(w.conn, w.root).Reply()
	if err != nil {
		return cat.Sample{}, false, err
	}
	m := cat.Sample{Pointer: image.Pt(int(p.RootX), int(p.RootY)), Screen: w.fallback, Scale: w.scale}
	for _, r := range w.screens {
		if m.Pointer.In(r) {
			m.Screen = r
			break
		}
	}
	if p.Mask&x.ButtonMask1 != 0 {
		m.Buttons |= cat.Primary
	}
	if p.Mask&x.ButtonMask3 != 0 {
		m.Buttons |= cat.Secondary
	}
	if p.Mask&x.ButtonMask2 != 0 {
		m.Buttons |= cat.Middle
	}
	inside, e := w.panel.update(w, m)
	return m, p.SameScreen && !inside, e
}

// The Shape input region stays empty whether or not a compositor is active.
func silhouette(img *image.RGBA) []x.Rectangle {
	spans := make([]x.Rectangle, 0, img.Rect.Dy()*3)
	for j := 0; j < img.Rect.Dy(); j++ {
		first := -1
		for i := 0; i <= img.Rect.Dx(); i++ {
			ink := i < img.Rect.Dx() && img.Pix[j*img.Stride+i*4+3] >= 128
			if ink && first < 0 {
				first = i
			}
			if !ink && first >= 0 {
				spans = append(spans, x.Rectangle{X: int16(first), Y: int16(j), Width: uint16(i - first), Height: 1})
				first = -1
			}
		}
	}
	return spans
}

func (w *xOverlay) paint(img *image.RGBA, top image.Point, redraw bool) error {
	c := w.conn
	n := img.Rect.Dx()
	resized := len(w.pixels) != len(img.Pix)
	if resized {
		if w.pix != 0 {
			x.FreePixmap(c, w.pix)
		}
		pix, err := x.NewPixmapId(c)
		if err != nil {
			return err
		}
		if err = x.CreatePixmapChecked(c, w.depth, pix, x.Drawable(w.win), uint16(n), uint16(n)).Check(); err != nil {
			return err
		}
		w.pix = pix
		w.pixels = make([]byte, len(img.Pix))
	}
	if redraw || resized {
		bgra(w.pixels, img.Pix)
		rows := w.maxPayload / img.Stride
		if rows < 1 {
			return fmt.Errorf("X11 server image limit too small")
		}
		for y := 0; y < n; y += rows {
			h := min(rows, n-y)
			x.PutImage(c, x.ImageFormatZPixmap, x.Drawable(w.pix), w.gc, uint16(n), uint16(h), 0, int16(y), 0, w.depth, w.pixels[y*img.Stride:(y+h)*img.Stride])
		}
		if !w.alpha {
			shape.Rectangles(c, shape.SoSet, shape.SkBounding, 0, w.win, 0, 0, silhouette(img))
		}
		x.ChangeWindowAttributes(c, w.win, x.CwBackPixmap, []uint32{uint32(w.pix)})
	}
	x.ConfigureWindow(c, w.win, x.ConfigWindowX|x.ConfigWindowY|x.ConfigWindowWidth|x.ConfigWindowHeight|x.ConfigWindowStackMode,
		[]uint32{uint32(top.X), uint32(top.Y), uint32(n), uint32(n), x.StackModeAbove})
	if !w.mapped {
		x.MapWindow(c, w.win)
		w.mapped = true
	}
	if redraw || resized {
		x.ClearArea(c, false, w.win, 0, 0, 0, 0)
	}
	return nil
}
func (w *xOverlay) hide()  { x.UnmapWindow(w.conn, w.win); w.mapped = false }
func (w *xOverlay) close() { w.conn.Close() }
