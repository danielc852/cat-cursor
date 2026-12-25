// Command sheet renders the poses and angles for a visual regression review.
package main

import (
	"catcursor/internal/cat"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

func main() {
	var r cat.Renderer
	dst := image.NewRGBA(image.Rect(0, 0, 1440, 1060))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.RGBA{233, 233, 231, 255}}, image.Point{}, draw.Src)
	for j, a := range []cat.Action{cat.Idle, cat.Walk, cat.Run, cat.Tap, cat.Grab, cat.Sleep, cat.Idle} {
		for i := 0; i < 9; i++ {
			p := cat.Pose{Action: a, Heading: math.Pi * (float64(i)/4 + .75), Phase: float64(i) / 9}
			if a == cat.Tap {
				p.Phase = .41
			}
			if j == 6 {
				p.Coat = cat.Ginger
			}
			f := r.Render(p, 128)
			center := f.Ink.Min.Add(f.Ink.Max).Div(2)
			rect := f.Image.Bounds().Add(image.Pt(80+i*160, j*150+78).Sub(center))
			draw.Draw(dst, rect, f.Image, image.Point{}, draw.Over)
		}
	}
	f, err := os.Create(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err = png.Encode(f, dst); err != nil {
		panic(err)
	}
}
