// Command demo animates scripted input using exactly the desktop follower
// and renderer. No real pointer events are read or generated.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"math"
	"os"
	"time"

	"catcursor/internal/cat"
	"catcursor/internal/panel"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func tween(x float64) float64 { x = math.Max(0, math.Min(1, x)); return x * x * (3 - 2*x) }

const frames = 218

func sample(i int, orange bool) cat.Sample {
	t := float64(i) * .04
	// One slow walk, a paw tap, a quick bound, a two-paw drag and a nap.
	x := 175. - 110*tween((t-.48)/1.15) + 205*tween((t-2.18)/.52) - 154*tween((t-3.2)/1.06) + 108*tween((t-5.28)/.47) - 49*tween((t-5.86)/.50)
	y := 160. + 12*tween((t-.48)/1.15) - 40*tween((t-2.18)/.52) + 28*tween((t-3.2)/1.06)
	buttons := uint8(0)
	if t > 1.76 && t < 1.9 {
		buttons = cat.Primary
	}
	if t > 3.11 && t < 4.33 {
		buttons = cat.Primary
	}
	if t > 4.94 && t < 5.12 {
		buttons = cat.Secondary
	}
	if i == 196 {
		x++ // wake up with one pixel of movement
	}
	if orange {
		x = 340 - x
	}
	return cat.Sample{Pointer: image.Pt(int(math.Round(x)), int(math.Round(y))), Buttons: buttons, Scale: 1, Screen: image.Rect(0, 0, 340, 244)}
}

func advance(f *cat.Follower, m cat.Sample, s cat.Settings, i int) cat.Scene {
	if i == 168 {
		// Shorten the wait for the nap without altering the desktop logic.
		for k := 0; k < 180; k++ {
			f.Advance(.04, m, s)
		}
	}
	return f.Advance(.04, m, s)
}

func palette() color.Palette {
	p := color.Palette{}
	add := func(r, g, b int) { p = append(p, color.RGBA{byte(r), byte(g), byte(b), 255}) }
	for i := 0; i < 64; i++ {
		v := 4 * i
		add(v, v, v)
	}
	for i := 0; i < 33; i++ {
		for _, c := range [][6]int{{6, 6, 8, 242, 189, 48}, {241, 139, 50, 255, 253, 246}, {241, 139, 50, 157, 64, 21}, {197, 198, 183, 242, 239, 222}, {194, 205, 193, 228, 236, 221}} {
			add(c[0]+(c[3]-c[0])*i/32, c[1]+(c[4]-c[1])*i/32, c[2]+(c[5]-c[2])*i/32)
		}
	}
	add(255, 255, 255)
	add(253, 253, 250)
	add(255, 253, 246)
	add(55, 29, 20)
	add(171, 80, 29)
	add(242, 189, 48)
	return p
}

// lineup shows either every cat or every other animal.
func lineup(cats bool, columns int) *image.RGBA {
	const side = 136
	var coats []cat.Coat
	for i := range cat.Coats {
		if c := cat.Coat(i); c.IsCat() == cats {
			coats = append(coats, c)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, columns*side, (len(coats)+columns-1)/columns*side))
	draw.Draw(img, img.Rect, image.NewUniform(color.RGBA{242, 239, 222, 255}), image.Point{}, draw.Src)
	var r cat.Renderer
	for i, c := range coats {
		f := r.Render(cat.Pose{Coat: c, Heading: math.Pi - .81}, 84)
		cell := image.Pt(i%columns*side+side/2, i/columns*side+side/2)
		at := cell.Sub(f.Ink.Min.Add(f.Ink.Max).Div(2))
		draw.Draw(img, f.Image.Rect.Add(at), f.Image, image.Point{}, draw.Over)
	}
	return img
}

func main() {
	must(os.MkdirAll("docs", 0755))
	var model panel.Model
	model.Show()
	must(os.WriteFile("docs/settings.png", cat.PNG(model.Draw(cat.Defaults(), image.Pt(2*panel.Width, 2*panel.Height), image.Pt(-1, -1), 0, time.Now())), 0644))
	must(os.WriteFile("docs/animals.png", cat.PNG(lineup(false, 10)), 0644))
	must(os.WriteFile("docs/cats.png", cat.PNG(lineup(true, 5)), 0644))
	p := palette()
	movie := gif.GIF{LoopCount: 0}
	cache := make(map[color.RGBA]byte)
	var rs [2]cat.Renderer
	var fs [2]cat.Follower
	s := cat.Defaults()
	s.Size = 104
	s.Gap = 3
	// Simulate one pass without drawing so each cat begins in the precise
	// pose that follows the final frame, including its heading and idle phase.
	for j := range fs {
		s.Coat = cat.Coat(j)
		for i := 0; i < frames; i++ {
			advance(&fs[j], sample(i, j == 1), s, i)
		}
	}
	var prior *image.Paletted
	// A series of individual stills is useful when reviewing movement.
	proof := image.NewRGBA(image.Rect(0, 0, 1360, 976))
	stills := map[int]int{0: 0, 25: 1, 47: 2, 62: 3, 78: 4, 99: 5, 129: 6, 182: 7}
	for i := 0; i < frames; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 680, 244))
		draw.Draw(img, img.Rect, image.NewUniform(color.RGBA{242, 239, 222, 255}), image.Point{}, draw.Src)
		draw.Draw(img, image.Rect(340, 0, 680, 244), image.NewUniform(color.RGBA{228, 236, 221, 255}), image.Point{}, draw.Src)
		for j := 0; j < 2; j++ {
			s.Coat = cat.Coat(j)
			m := sample(i, j == 1)
			scene := advance(&fs[j], m, s, i)
			fr := rs[j].Render(scene.Pose, scene.Height)
			offset := image.Pt(340*j, 0)
			pos := fr.Place(scene.Origin, m.Screen).Add(offset)
			target := fr.Image.Rect.Add(pos).Intersect(m.Screen.Add(offset))
			draw.Draw(img, target, fr.Image, target.Min.Sub(pos), draw.Over)
			panel.Arrow(img, m.Pointer.Add(offset), 1)
		}
		if j, ok := stills[i]; ok {
			draw.Draw(proof, img.Rect.Add(image.Pt(j%2*680, j/2*244)), img, image.Point{}, draw.Src)
		}
		// Exact changed rectangles cut the file size without dropping frames.
		current := image.NewPaletted(img.Rect, p)
		x0, y0, x1, y1 := img.Rect.Dx(), img.Rect.Dy(), 0, 0
		for y := 0; y < img.Rect.Dy(); y++ {
			for x := 0; x < img.Rect.Dx(); x++ {
				c := img.RGBAAt(x, y)
				idx, ok := cache[c]
				if !ok {
					idx = byte(p.Index(c))
					cache[c] = idx
				}
				current.SetColorIndex(x, y, idx)
				if prior == nil || prior.ColorIndexAt(x, y) != idx {
					x0 = min(x0, x)
					x1 = max(x1, x+1)
					y0 = min(y0, y)
					y1 = max(y1, y+1)
				}
			}
		}
		if x1 <= x0 {
			movie.Delay[len(movie.Delay)-1] += 4
			continue
		}
		rect := image.Rect(x0, y0, x1, y1)
		frame := image.NewPaletted(rect, p)
		draw.Draw(frame, rect, current, rect.Min, draw.Src)
		movie.Image = append(movie.Image, frame)
		movie.Disposal = append(movie.Disposal, gif.DisposalNone)
		movie.Delay = append(movie.Delay, 4)
		prior = current
	}
	movie.Config = image.Config{ColorModel: p, Width: 680, Height: 244}
	must(os.MkdirAll("out", 0755))
	must(os.WriteFile("out/frames.png", cat.PNG(proof), 0644))
	out, err := os.Create("docs/demo.gif")
	must(err)
	must(gif.EncodeAll(out, &movie))
	must(out.Close())
}
