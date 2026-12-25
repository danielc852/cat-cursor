package cursor

import (
	"catcursor/internal/cat"
	"encoding/binary"
	"testing"
)

func TestNativeFiles(t *testing.T) {
	u32 := func(b []byte) int { return int(binary.LittleEndian.Uint32(b)) }
	for _, coat := range []cat.Coat{cat.Black, cat.Ginger} {
		cur, ani := Windows(coat)
		if string(ani[:4]) != "RIFF" || string(ani[8:12]) != "ACON" || u32(ani[4:]) != len(ani)-8 || u32(ani[24:]) != Frames {
			t.Fatalf("bad RIFF animation %d", coat)
		}
		if u32(ani[28:]) != Frames || string(ani[64:68]) != "fram" {
			t.Fatal("invalid frame list")
		}
		b := ani[68:]
		for i := 0; i < Frames; i++ {
			if string(b[:4]) != "icon" || u32(b[4:]) != len(cur) {
				t.Fatalf("invalid icon %d", i)
			}
			frame := b[8 : 8+len(cur)]
			for k, n := range winSizes {
				entry := frame[6+k*16:]
				hot := Hotspot(n)
				if int(entry[0]) != n || int(entry[4]) != hot.X || int(entry[6]) != hot.Y || u32(entry[12:])+u32(entry[8:]) > len(cur) {
					t.Fatalf("invalid cursor frame %d", i)
				}
			}
			b = b[8+len(cur):]
		}
		if len(b) != 0 {
			t.Fatal("trailing data in animation")
		}
		theme := Xcursor(coat)
		if string(theme[:4]) != "Xcur" || u32(theme[12:]) != len(linuxSizes)*Frames {
			t.Fatal("invalid Xcursor header")
		}
		for i := 0; i < u32(theme[12:]); i++ {
			toc := theme[16+i*12:]
			if u32(toc) != 0xfffd0002 {
				t.Fatal("wrong chunk type")
			}
			ch := theme[u32(toc[8:]):]
			n := u32(ch[16:])
			hot := Hotspot(n)
			if u32(ch[8:]) != linuxSizes[i/Frames] || u32(ch[20:]) != n || u32(ch[24:]) != hot.X || u32(ch[28:]) != hot.Y || u32(ch[32:]) != 117 {
				t.Fatalf("incorrect Xcursor entry %d", i)
			}
		}
	}
}
