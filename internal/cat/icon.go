package cat

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"math"

	"golang.org/x/image/draw"
)

// Icon reuses the 3-D head and eye shader so the small menu and file icons
// follow the same proportions, stroke and coat as the desktop cat.
func Icon(coat Coat, size int) *image.RGBA {
	n := max(320, size*2)
	r := Renderer{
		width: n, samples: 1, k: float64(n) / 46, cx: float64(n) / 2, cy: float64(n) * .60,
		depth: make([]float32, n*n), part: make([]uint8, n*n), edge: make([]uint8, n*n),
		last: Pose{Coat: coat}, frame: Frame{Image: image.NewRGBA(image.Rect(0, 0, n, n))},
	}
	h := math.Pi * .50
	s, c := math.Sincos(h)
	q := rig{&r, vec{c, s, 0}, vec{-s, c, 0}, vec{0, 0, 1}, vec{}}
	q.face(vec{}, 14.4, -.29, 0, 0, 0)
	r.outline()
	r.composite()
	src := r.frame.Ink
	center := src.Min.Add(src.Max).Div(2)
	a := (max(src.Dx(), src.Dy()) + 6) / 2
	src = image.Rect(center.X-a, center.Y-a, center.X+a, center.Y+a)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(out, out.Bounds(), r.frame.Image, src, draw.Src, nil)
	return out
}

func PNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TrayIcon(coat Coat, windows bool) []byte {
	data := PNG(Icon(coat, 64))
	if !windows {
		return data
	}
	// A PNG-compressed 32-bit Windows icon, with one directory entry.
	header := []byte{0, 0, 1, 0, 1, 0, 64, 64, 0, 0, 1, 0, 32, 0}
	header = binary.LittleEndian.AppendUint32(header, uint32(len(data)))
	header = binary.LittleEndian.AppendUint32(header, 22)
	return append(header, data...)
}
