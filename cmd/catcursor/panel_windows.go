//go:build windows && (amd64 || arm64)

package main

import (
	"fmt"
	"image"
	"math"
	"time"
	"unsafe"

	"catcursor/internal/cat"
	"catcursor/internal/panel"
	"golang.org/x/sys/windows"
)

var (
	registerClass   = user32.NewProc("RegisterClassExW")
	unregisterClass = user32.NewProc("UnregisterClassW")
	defWindowProc   = user32.NewProc("DefWindowProcW")
	setWindowPos    = user32.NewProc("SetWindowPos")
	beginPaint      = user32.NewProc("BeginPaint")
	endPaint        = user32.NewProc("EndPaint")
	stretchDIBits   = gdi.NewProc("StretchDIBits")
	invalidateRect  = user32.NewProc("InvalidateRect")
	updateWindow    = user32.NewProc("UpdateWindow")
	screenToClient  = user32.NewProc("ScreenToClient")
	getClientRect   = user32.NewProc("GetClientRect")
	windowFromPoint = user32.NewProc("WindowFromPoint")
)

const panelClassName = "CatCursorPreferencesWindow"

type winClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	IconSmall                          uintptr
}
type paintState struct {
	DC                 uintptr
	Erase              int32
	Bounds             rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type winPanel struct {
	a              *app
	hwnd, instance uintptr
	buffer         []byte
	info           bitmapInfo
	before         cat.Settings
	work           image.Rectangle
}

func (p *winPanel) create(m cat.Sample) error {
	p.instance, _, _ = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cur, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := user32.NewProc("LoadIconW").Call(p.instance, 1)
	c := winClass{Instance: p.instance, Proc: windows.NewCallback(p.handle), Name: wide(panelClassName), Cursor: cur, Icon: icon, Style: 3}
	c.Size = uint32(unsafe.Sizeof(c))
	if ok, _, err := registerClass.Call(uintptr(unsafe.Pointer(&c))); ok == 0 {
		return fmt.Errorf("register settings: %w", err)
	}
	const style = 0x00ca0000 // caption, system menu, minimize
	work := p.work
	if work.Empty() {
		work = m.Screen
	}
	// Leave space for the non-client frame even on small high-DPI screens.
	r := rect{}
	adjust := user32.NewProc("AdjustWindowRectExForDpi")
	if adjust.Find() == nil {
		adjust.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0, uintptr(96*m.Scale))
	} else {
		user32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	}
	frameW, frameH := int(r.Right-r.Left), int(r.Bottom-r.Top)
	scale := max(.25, min(m.Scale, float64(work.Dx()-frameW-16)/panel.Width, float64(work.Dy()-frameH-16)/panel.Height))
	w, h := frameW+int(math.Round(panel.Width*scale)), frameH+int(math.Round(panel.Height*scale))
	x, y := work.Min.X+(work.Dx()-w)/2, work.Min.Y+(work.Dy()-h)/2
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(c.Name)), uintptr(unsafe.Pointer(wide("Cat Cursor Settings"))), style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, p.instance, 0)
	if hwnd == 0 {
		return fmt.Errorf("create settings window: %w", err)
	}
	p.hwnd = hwnd
	return nil
}

func (p *winPanel) update(m cat.Sample) (bool, error) {
	a := p.a
	opening := a.openPanel
	if opening {
		a.openPanel = false
		if p.hwnd == 0 {
			if err := p.create(m); err != nil {
				return false, err
			}
		}
		a.editor.Show()
	}
	if !a.editor.Visible {
		return false, nil
	}
	var r rect
	if opening {
		if iconic, _, _ := user32.NewProc("IsIconic").Call(p.hwnd); iconic != 0 {
			showWindow.Call(p.hwnd, 9)
		}
	}
	if ok, _, _ := getClientRect.Call(p.hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 || r.Right == 0 || r.Bottom == 0 {
		return false, nil
	}
	position := point{int32(m.Pointer.X), int32(m.Pointer.Y)}
	packed := uintptr(uint32(position.X)) | uintptr(uint32(position.Y))<<32
	top, _, _ := windowFromPoint.Call(packed)
	inside := top == p.hwnd
	mouse := image.Pt(-1, -1)
	if inside {
		screenToClient.Call(p.hwnd, uintptr(unsafe.Pointer(&position)))
		mouse = image.Pt(int(position.X), int(position.Y))
	}
	img := a.editor.Draw(a.settings, image.Pt(int(r.Right), int(r.Bottom)), mouse, m.Buttons, time.Now())
	if img != nil {
		if len(p.buffer) != len(img.Pix) {
			p.buffer = make([]byte, len(img.Pix))
		}
		p.info = bitmapInfo{Size: 40, Width: r.Right, Height: -r.Bottom, Planes: 1, Bits: 32}
		bgra(p.buffer, img.Pix)
		invalidateRect.Call(p.hwnd, 0, 0)
		updateWindow.Call(p.hwnd)
	}
	if opening {
		showWindow.Call(p.hwnd, 9) // SW_RESTORE
		user32.NewProc("SetForegroundWindow").Call(p.hwnd)
	}
	return inside, nil
}

func (p *winPanel) handle(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	a := p.a
	pt := image.Pt(int(int16(l)), int(int16(l>>16)))
	switch msg {
	case 0x10: // WM_CLOSE
		a.editor.Hide()
		showWindow.Call(hwnd, 0)
	case 0x14:
		return 1 // background is in the buffered drawing
	case 0xf:
		var state paintState
		dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&state)))
		if len(p.buffer) > 0 {
			width, height := uintptr(p.info.Width), uintptr(-p.info.Height)
			stretchDIBits.Call(dc, 0, 0, width, height, 0, 0, width, height, uintptr(unsafe.Pointer(&p.buffer[0])), uintptr(unsafe.Pointer(&p.info)), 0, 0xcc0020)
		}
		endPaint.Call(hwnd, uintptr(unsafe.Pointer(&state)))
	case 0x201:
		p.before = a.settings
		a.editor.Down(pt, &a.settings)
		user32.NewProc("SetCapture").Call(hwnd)
	case 0x200:
		if a.editor.Active() {
			a.editor.Drag(pt, &a.settings)
		}
	case 0x202, 0x215:
		a.editor.Up()
		if a.settings != p.before && p.before.Valid() {
			a.commit()
			p.before = a.settings
		}
		if msg == 0x202 {
			user32.NewProc("ReleaseCapture").Call()
		}
	case 0x100:
		key := map[uintptr]panel.Key{9: panel.Next, 13: panel.Activate, 32: panel.Activate, 37: panel.Less, 40: panel.Below, 38: panel.Above, 39: panel.More, 36: panel.First, 35: panel.Last, 27: panel.Cancel}[w]
		if key != 0 {
			if key == panel.Next {
				if shift, _, _ := user32.NewProc("GetKeyState").Call(16); shift&0x8000 != 0 {
					key = panel.Back
				}
			}
			before := a.settings
			a.editor.Key(key, &a.settings)
			if !a.editor.Visible {
				showWindow.Call(hwnd, 0)
			}
			if a.settings != before {
				a.commit()
			}
		}
	case 0x2e0: // the system provides the suggested rectangle on DPI change
		var r rect
		windows.NewLazySystemDLL("ntdll.dll").NewProc("RtlMoveMemory").Call(uintptr(unsafe.Pointer(&r)), l, unsafe.Sizeof(r))
		setWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x14)
	default:
		result, _, _ := defWindowProc.Call(hwnd, uintptr(msg), w, l)
		return result
	}
	return 0
}
func (p *winPanel) close() {
	if p.hwnd != 0 {
		destroyWindow.Call(p.hwnd)
		unregisterClass.Call(uintptr(unsafe.Pointer(wide(panelClassName))), p.instance)
	}
}
