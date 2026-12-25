package cursor

import (
	"catcursor/internal/cat"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestLoadWindowsCursors(t *testing.T) {
	user := windows.NewLazySystemDLL("user32.dll")
	load := user.NewProc("LoadImageW")
	inspect := user.NewProc("GetIconInfo")
	destroy := user.NewProc("DestroyCursor")
	deleteObj := windows.NewLazySystemDLL("gdi32.dll").NewProc("DeleteObject")
	type info struct {
		IsIcon, HotX, HotY uint32
		Mask, Bitmap       uintptr
	}
	for _, coat := range []cat.Coat{cat.Black, cat.Ginger} {
		cur, ani := Windows(coat)
		for name, data := range map[string][]byte{"cat.cur": cur, "cat.ani": ani} {
			path := filepath.Join(t.TempDir(), name)
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			file, err := windows.UTF16PtrFromString(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, size := range winSizes {
				h, _, e := load.Call(0, uintptr(unsafe.Pointer(file)), 2, uintptr(size), uintptr(size), 16)
				if h == 0 {
					t.Fatalf("Windows could not open %s at %d px: %v", name, size, e)
				}
				var v info
				ok, _, e := inspect.Call(h, uintptr(unsafe.Pointer(&v)))
				destroy.Call(h)
				if ok == 0 {
					t.Fatal(e)
				}
				deleteObj.Call(v.Mask)
				deleteObj.Call(v.Bitmap)
				hot := Hotspot(size)
				if v.IsIcon != 0 || int(v.HotX) != hot.X || int(v.HotY) != hot.Y {
					t.Errorf("%s at %d px loaded with unexpected hotspot (%d, %d), want %v", name, size, v.HotX, v.HotY, hot)
				}
			}
		}
	}
}
