//go:build windows && (amd64 || arm64)

package main

import (
	"fmt"
	"image"
	"unsafe"

	"catcursor/internal/cat"
	"golang.org/x/sys/windows"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	gdi                 = windows.NewLazySystemDLL("gdi32.dll")
	createWindow        = user32.NewProc("CreateWindowExW")
	destroyWindow       = user32.NewProc("DestroyWindow")
	showWindow          = user32.NewProc("ShowWindow")
	updateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	getCursorInfo       = user32.NewProc("GetCursorInfo")
	getMouseButton      = user32.NewProc("GetAsyncKeyState")
	peekMessage         = user32.NewProc("PeekMessageW")
	dispatchMessage     = user32.NewProc("DispatchMessageW")
	registerHotKey      = user32.NewProc("RegisterHotKey")
	unregisterHotKey    = user32.NewProc("UnregisterHotKey")
	monitorFromPoint    = user32.NewProc("MonitorFromPoint")
	getMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	getDpi              = windows.NewLazySystemDLL("shcore.dll").NewProc("GetDpiForMonitor")
	createDC            = gdi.NewProc("CreateCompatibleDC")
	createDIB           = gdi.NewProc("CreateDIBSection")
	deleteDC            = gdi.NewProc("DeleteDC")
	selectObject        = gdi.NewProc("SelectObject")
	deleteObject        = gdi.NewProc("DeleteObject")
)

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func alert(s string) {
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide(title))), 0x10)
}

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}
type mouseInfo struct {
	Size, Flags uint32
	Cursor      uintptr
	Position    point
}
type message struct {
	Window         uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Position       point
	Private        uint32
}
type bitmapInfo struct {
	Size               uint32
	Width, Height      int32
	Planes, Bits       uint16
	Compression, Bytes uint32
	XRes, YRes         int32
	Used, Important    uint32
}

type winOverlay struct {
	panel                   winPanel
	hwnd, dc, bmp, original uintptr
	buffer                  []byte
	edge                    int
	shown, hotkey           bool
	monitor                 uintptr
	sampleData              cat.Sample
	actions                 chan int
}

func (a *app) run() error {
	// An embedded per-monitor-v2 manifest handles release builds. The call
	// covers a plain go run too, before any window has been created.
	dpi := user32.NewProc("SetProcessDpiAwarenessContext")
	if dpi.Find() == nil {
		dpi.Call(^uintptr(3))
	}
	mutex, err := windows.CreateMutex(nil, false, wide("Local\\CatCursorDesktop.v1"))
	if mutex != 0 {
		defer windows.CloseHandle(mutex)
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		return fmt.Errorf("Cat Cursor is already running. Use the cat icon next to the clock to change settings or quit")
	}
	if err != nil {
		return err
	}
	return a.withTray()
}
func (a *app) open() (overlay, error) {
	// WS_EX_LAYERED | TRANSPARENT | NOACTIVATE | TOOLWINDOW | TOPMOST.
	// Transparent layered windows pass even their opaque pixels to the app below.
	const flags = 0x80000 | 0x20 | 0x8000000 | 0x80 | 0x8
	h, _, err := createWindow.Call(flags, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("Cat Cursor overlay"))), 0x80000000, 0, 0, 1, 1, 0, 0, 0, 0)
	if h == 0 {
		return nil, fmt.Errorf("create overlay: %w", err)
	}
	w := &winOverlay{hwnd: h, actions: a.actions, panel: winPanel{a: a}}
	w.dc, _, err = createDC.Call(0)
	if w.dc == 0 {
		w.close()
		return nil, fmt.Errorf("create drawing context: %w", err)
	}
	// Register one shortcut, never a system-wide keyboard hook.
	if !a.smoke {
		ok, _, _ := registerHotKey.Call(0, 1, 0x4007, 'C') // Ctrl+Alt+Shift+C, no repeat
		w.hotkey = ok != 0
	}
	return w, nil
}

func (w *winOverlay) sample() (cat.Sample, bool, error) {
	var msg message
	for {
		available, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1)
		if available == 0 {
			break
		}
		switch msg.Message {
		case 0x12:
			return cat.Sample{}, false, end // WM_QUIT
		case 0x312:
			select {
			case w.actions <- toggle:
			default:
			} // WM_HOTKEY
		case 0x7e, 0x2e0, 0x1a:
			w.monitor = 0
			fallthrough // display, DPI, preferences
		default:
			dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
	var ci mouseInfo
	ci.Size = uint32(unsafe.Sizeof(ci))
	ok, _, _ := getCursorInfo.Call(uintptr(unsafe.Pointer(&ci)))
	if ok == 0 || ci.Flags&1 == 0 {
		return cat.Sample{}, false, nil
	}
	p := ci.Position
	// A 64-bit Win32 POINT is passed by value, with signed XY coordinates.
	packed := uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32
	mon, _, _ := monitorFromPoint.Call(packed, 2)
	if mon != w.monitor || mon == 0 {
		var info monitorInfo
		info.Size = uint32(unsafe.Sizeof(info))
		if ok, _, _ := getMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&info))); ok == 0 {
			return cat.Sample{}, false, nil
		}
		r := info.Monitor
		w.sampleData.Screen = image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
		r = info.Work
		w.panel.work = image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
		w.sampleData.Scale = 1
		var x, y uint32
		if getDpi.Find() == nil {
			if code, _, _ := getDpi.Call(mon, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))); code == 0 {
				w.sampleData.Scale = float64(x) / 96
			}
		}
		w.monitor = mon
	}
	m := w.sampleData
	m.Pointer = image.Pt(int(p.X), int(p.Y))
	for i, key := range [...]uintptr{1, 2, 4} {
		if v, _, _ := getMouseButton.Call(key); v&0x8000 != 0 {
			m.Buttons |= 1 << i
		}
	}
	inside, err := w.panel.update(m)
	return m, !inside, err
}

func (w *winOverlay) releaseBuffer() {
	if w.bmp != 0 {
		selectObject.Call(w.dc, w.original)
		deleteObject.Call(w.bmp)
		w.bmp = 0
		w.buffer = nil
		w.edge = 0
	}
}
func (w *winOverlay) resize(n int) error {
	w.releaseBuffer()
	h := bitmapInfo{Width: int32(n), Height: -int32(n), Planes: 1, Bits: 32}
	h.Size = uint32(unsafe.Sizeof(h))
	var pixels *byte
	bmp, _, err := createDIB.Call(w.dc, uintptr(unsafe.Pointer(&h)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bmp == 0 {
		return fmt.Errorf("create bitmap: %w", err)
	}
	old, _, err := selectObject.Call(w.dc, bmp)
	if old == 0 || old == ^uintptr(0) {
		deleteObject.Call(bmp)
		return fmt.Errorf("select bitmap: %w", err)
	}
	w.bmp, w.original, w.edge = bmp, old, n
	w.buffer = unsafe.Slice(pixels, 4*n*n)
	return nil
}
func (w *winOverlay) paint(img *image.RGBA, top image.Point, redraw bool) error {
	n := img.Rect.Dx()
	if w.edge != n {
		if err := w.resize(n); err != nil {
			return err
		}
		redraw = true
	}
	if redraw {
		bgra(w.buffer, img.Pix)
	}
	dst, src, size := point{int32(top.X), int32(top.Y)}, point{}, point{int32(n), int32(n)}
	blend := [4]byte{0, 0, 255, 1} // AC_SRC_OVER, AC_SRC_ALPHA
	ok, _, err := updateLayeredWindow.Call(w.hwnd, 0, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&size)), w.dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	if ok == 0 {
		return fmt.Errorf("update overlay: %w", err)
	}
	if !w.shown {
		showWindow.Call(w.hwnd, 4)
		w.shown = true
	}
	return nil
}
func (w *winOverlay) hide() { showWindow.Call(w.hwnd, 0); w.shown = false }
func (w *winOverlay) close() {
	w.panel.close()
	if w.hotkey {
		unregisterHotKey.Call(0, 1)
	}
	w.releaseBuffer()
	if w.dc != 0 {
		deleteDC.Call(w.dc)
	}
	destroyWindow.Call(w.hwnd)
}
