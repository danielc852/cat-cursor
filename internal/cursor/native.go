// Package cursor builds real OS cursor files. It never installs a cursor or
// changes a scheme. The small arrow has the same hotspot throughout a loop.
package cursor

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"math"

	"catcursor/internal/cat"
	"golang.org/x/image/vector"
)

const Frames = 24

var winSizes = []int{32, 48, 64, 96}
var linuxSizes = []int{24, 32, 48, 64, 96}

func Hotspot(size int) image.Point {
	return image.Pt(max(1, size/24), int(math.Round(float64(size)*.59)))
}

func Render(r *cat.Renderer, coat cat.Coat, size, frame int) *image.RGBA {
	// Orient the cat toward the tip. Only the tail, eyes and breathing move.
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	height := int(math.Round(.79 * float64(size)))
	f := r.Render(cat.Pose{Heading: 2.31, Phase: float64(frame) / Frames, Coat: coat}, height)
	origin := image.Pt(int(.53*float64(size)), int(.715*float64(size)))
	draw.Draw(img, f.Image.Bounds().Add(origin.Sub(f.Origin)), f.Image, image.Point{}, draw.Over)
	tip := Hotspot(size)
	arrow := func(pts [][2]float32, ink color.RGBA) {
		z := vector.NewRasterizer(size, size)
		k := float32(size) / 64
		for i, p := range pts {
			x, y := float32(tip.X)+k*p[0], float32(tip.Y)+k*p[1]
			if i == 0 {
				z.MoveTo(x, y)
			} else {
				z.LineTo(x, y)
			}
		}
		z.ClosePath()
		z.Draw(img, img.Bounds(), image.NewUniform(ink), image.Point{})
	}
	arrow([][2]float32{{-2, -2}, {1, -2}, {20, 14}, {12, 15}, {16, 23}, {9, 26}, {5, 18}, {-1, 24}}, color.RGBA{255, 255, 255, 255})
	arrow([][2]float32{{0, 0}, {15, 12.5}, {9, 13}, {13.5, 22}, {10, 23.5}, {5.7, 14.8}, {1, 19}}, color.RGBA{10, 10, 12, 255})
	return img
}

func words(dst []byte, values ...int) []byte {
	for _, v := range values {
		dst = binary.LittleEndian.AppendUint32(dst, uint32(v))
	}
	return dst
}

// Windows CUR uses bottom-up, straight BGRA followed by a 1-bit AND mask.
func dib(img *image.RGBA) []byte {
	n := img.Rect.Dx()
	stride := 4 * ((n + 31) / 32)
	b := words(nil, 40, n, 2*n, 1|(32<<16), 0, n*n*4, 0, 0, 0, 0)
	mask := make([]byte, n*stride)
	for y := n - 1; y >= 0; y-- {
		for x := 0; x < n; x++ {
			c := color.NRGBAModel.Convert(img.RGBAAt(x, y)).(color.NRGBA)
			b = append(b, c.B, c.G, c.R, c.A)
			if c.A == 0 {
				mask[(n-1-y)*stride+x/8] |= 1 << (7 - x%8)
			}
		}
	}
	return append(b, mask...)
}

func cur(coat cat.Coat, frame int, renderers []*cat.Renderer) []byte {
	n := len(winSizes)
	b := []byte{0, 0, 2, 0, byte(n), 0}
	var data []byte
	for i, size := range winSizes {
		tip := Hotspot(size)
		img := dib(Render(renderers[i], coat, size, frame))
		b = append(b, byte(size), byte(size), 0, 0, byte(tip.X), 0, byte(tip.Y), 0)
		b = words(b, len(img), 6+n*16+len(data))
		data = append(data, img...)
	}
	return append(b, data...)
}

func chunk(kind string, data []byte) []byte {
	b := words([]byte(kind), len(data))
	b = append(b, data...)
	if len(b)%2 != 0 {
		b = append(b, 0)
	}
	return b
}

func Windows(coat cat.Coat) (static, animated []byte) {
	r := make([]*cat.Renderer, len(winSizes))
	for i := range r {
		r[i] = new(cat.Renderer)
	}
	// The rate is in sixtieths of a second. An icon chunk contains a full
	// multi-resolution CUR, including its hotspot at every size.
	data := append([]byte("ACON"), chunk("anih", words(nil, 36, Frames, Frames, 0, 0, 0, 0, 7, 1))...)
	frames := []byte("fram")
	for i := 0; i < Frames; i++ {
		img := cur(coat, i, r)
		if i == 0 {
			static = img
		}
		frames = append(frames, chunk("icon", img)...)
	}
	return static, chunk("RIFF", append(data, chunk("LIST", frames)...))
}

func Xcursor(coat cat.Coat) []byte {
	const kind = 0xfffd0002
	count := len(linuxSizes) * Frames
	toc := words([]byte("Xcur"), 16, 1<<16, count)
	data := make([]byte, 0, 4*1024*1024)
	var r cat.Renderer
	for _, nominal := range linuxSizes {
		n := nominal + nominal/2
		hot := Hotspot(n)
		for i := 0; i < Frames; i++ {
			img := Render(&r, coat, n, i)
			toc = words(toc, kind, nominal, 16+12*count+len(data))
			data = words(data, 36, kind, nominal, 1, n, n, hot.X, hot.Y, 117)
			for j := 0; j < len(img.Pix); j += 4 {
				// Xcursor stores premultiplied AARRGGBB in little-endian order.
				data = append(data, img.Pix[j+2], img.Pix[j+1], img.Pix[j], img.Pix[j+3])
			}
		}
	}
	return append(toc, data...)
}
