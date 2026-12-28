package panel

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"time"

	"catcursor/internal/cat"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

var regular = func() *opentype.Font {
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic(err)
	}
	return f
}()

func px(n float64) int { return int(math.Round(n)) }
func (m *Model) at(x, y int) image.Point {
	return image.Pt(px(float64(x)*m.scale), px(float64(y)*m.scale))
}
func rgb(hex uint32) color.RGBA { return color.RGBA{byte(hex >> 16), byte(hex >> 8), byte(hex), 255} }
func (m *Model) round(x, y, w, h, r float64, hex uint32) {
	// Use the signed distance to antialias the rounded rectangle.
	k := m.scale
	cx, cy := (x+w/2)*k, (y+h/2)*k
	a, b, rad := (w/2-r)*k, (h/2-r)*k, r*k
	col := rgb(hex)
	for j := max(0, int(y*k)-1); j < min(m.base.Rect.Dy(), px((y+h)*k)+1); j++ {
		dy := math.Max(0, math.Abs(float64(j)+.5-cy)-b)
		for i := max(0, int(x*k)-1); i < min(m.base.Rect.Dx(), px((x+w)*k)+1); i++ {
			dx := math.Max(0, math.Abs(float64(i)+.5-cx)-a)
			coverage := math.Min(1, rad+.5-math.Sqrt(dx*dx+dy*dy))
			if coverage <= 0 {
				continue
			}
			c := col
			if coverage < 1 {
				old := m.base.RGBAAt(i, j)
				c.R = uint8(float64(c.R)*coverage + float64(old.R)*(1-coverage))
				c.G = uint8(float64(c.G)*coverage + float64(old.G)*(1-coverage))
				c.B = uint8(float64(c.B)*coverage + float64(old.B)*(1-coverage))
			}
			m.base.SetRGBA(i, j, c)
		}
	}
}

func (m *Model) typeAt(text string, x, y int, face font.Face, col uint32, right bool) {
	pt := m.at(x, y)
	d := font.Drawer{Dst: m.base, Src: image.NewUniform(rgb(col)), Face: face, Dot: fixed.P(pt.X, pt.Y)}
	if right {
		d.Dot.X -= d.MeasureString(text)
	}
	d.DrawString(text)
}
func (m *Model) rebuild(s cat.Settings, size image.Point) {
	if m.base == nil || m.base.Rect.Size() != size {
		m.scale = float64(size.X) / Width
		m.base = image.NewRGBA(image.Rectangle{Max: size})
		m.front = image.NewRGBA(m.base.Bounds())
		makeFont := func(pt float64) font.Face {
			f, err := opentype.NewFace(regular, &opentype.FaceOptions{Size: pt * m.scale, DPI: 72, Hinting: font.HintingFull})
			if err != nil {
				panic(err)
			}
			return f
		}
		if m.text != nil {
			m.text.Close()
			m.label.Close()
		}
		m.text = makeFont(15.5)
		m.label = makeFont(13.5)
		m.icons = make([]*image.RGBA, cat.Coats)
		for i := range m.icons {
			m.icons[i] = cat.Icon(cat.Coat(i), px(m.scale*31))
		}
	}
	m.dirty = false
	m.cached = s
	draw.Draw(m.base, m.base.Rect, image.NewUniform(rgb(0xfaf9f7)), image.Point{}, draw.Src)
	m.round(22, 18, 396, 190, 18, 0xebeadd)
	// The soft preview background is painted once per settings change.
	area := image.Rectangle{Min: m.at(22, 18), Max: m.at(418, 208)}
	for j := area.Min.Y; j < area.Max.Y; j++ {
		for i := area.Min.X; i < area.Max.X; i++ {
			if m.base.RGBAAt(i, j) != rgb(0xebeadd) {
				continue
			}
			u := float64(i-area.Min.X) / float64(area.Dx())
			v := float64(j-area.Min.Y) / float64(area.Dy())
			m.base.SetRGBA(i, j, color.RGBA{uint8(248 - 24*u - 3*v), uint8(240 - 5*u - 4*v), uint8(223 + 3*u - 5*v), 255})
		}
	}
	const ink = 0x292b2c
	const gold = 0xe79a25
	m.typeAt("Animal", 23, 233, m.text, ink, false)
	m.typeAt(s.Coat.Name(), 417, 233, m.label, 0x666865, true)
	for i, icon := range m.icons {
		x, y := portrait(i)
		edge := uint32(0xfaf9f7)
		selected := cat.Coat(i) == s.Coat
		if selected {
			edge = gold
		}
		if selected && m.keyboard && m.focus == 0 {
			m.round(float64(x-23), float64(y-23), 46, 46, 23, ink)
		}
		m.round(float64(x-21), float64(y-21), 42, 42, 21, edge)
		m.round(float64(x-19), float64(y-19), 38, 38, 19, 0xf1f0e7)
		dest := icon.Rect.Add(m.at(x, y).Sub(icon.Rect.Size().Div(2)))
		draw.Draw(m.base, dest, icon, image.Point{}, draw.Over)
	}
	captions := [3]string{"Size", "Pointer gap", "Max follow speed"}
	values := [3]string{fmt.Sprintf("%d px", s.Size), fmt.Sprintf("%d px", s.Gap), fmt.Sprintf("%d%%", s.Speed)}
	if s.Speed == 100 {
		values[2] = "Instant"
	}
	for i, label := range captions {
		y := firstY + spacing*i
		m.typeAt(label, 23, y-17, m.text, ink, false)
		m.typeAt(values[i], 417, y-17, m.label, 0x666865, true)
		p, lo, hi := value(&s, i+1)
		x := float64(sliderStart) + float64(sliderEnd-sliderStart)*float64(*p-lo)/float64(hi-lo)
		m.round(24, float64(y-3), 392, 6, 3, 0xe4e3df)
		m.round(24, float64(y-3), x-23, 6, 3, 0x9a9c96)
		if m.keyboard && m.focus == i+1 || m.drag == i+1 {
			m.round(x-13, float64(y-13), 26, 26, 13, gold)
		}
		m.round(x-10.5, float64(y)-9.5, 21, 21, 10.5, 0xc5c5bf)
		m.round(x-10.5, float64(y)-10.5, 21, 21, 10.5, 0xd6d6d2)
		m.round(x-9.5, float64(y)-9.5, 19, 19, 9.5, 0xffffff)
	}
	m.round(23, Height-60, 394, 1, 0, 0xe4e3df)
	m.typeAt("Sleep when idle", 23, Height-23, m.text, ink, false)
	if m.keyboard && m.focus == 4 {
		m.round(367, Height-45, 52, 31, 15.5, gold)
	}
	x, col := 392., uint32(0x32796b)
	if s.NoSleep {
		x = 372
		col = 0xc9cbc5
	}
	m.round(369, Height-43, 48, 27, 13.5, col)
	m.round(x, Height-41, 23, 23, 11.5, 0xffffff)
}

func Arrow(dst *image.RGBA, p image.Point, scale float64) {
	shape := func(coords []float64, hex uint32) {
		side := int(math.Ceil(33 * scale))
		z := vector.NewRasterizer(side, side)
		for i := 0; i < len(coords); i += 2 {
			x, y := float32(scale*(coords[i]+3)), float32(scale*(coords[i+1]+3))
			if i == 0 {
				z.MoveTo(x, y)
			} else {
				z.LineTo(x, y)
			}
		}
		z.ClosePath()
		dest := image.Rect(0, 0, side, side).Add(p.Sub(image.Pt(px(3*scale), px(3*scale))))
		z.Draw(dst, dest, image.NewUniform(rgb(hex)), image.Point{})
	}
	shape([]float64{-1.5, -2, 0, -2, 19, 15, 11, 15, 16, 25, 9, 28, 4, 18, -1.5, 24}, 0xffffff)
	shape([]float64{0, 0, 15, 13.5, 8.5, 13.5, 14, 24, 10, 26, 5, 15.5, .5, 20.5}, 0x141419)
}

// Draw returns nil when the displayed frame can be reused. Mouse coordinates
// are in physical pixels relative to the client area, never the desktop.
func (m *Model) Draw(s cat.Settings, size, mouse image.Point, buttons uint8, now time.Time) *image.RGBA {
	if !m.Visible || size.X <= 0 || size.Y <= 0 {
		return nil
	}
	rebuild := m.base == nil || m.cached != s || m.base.Rect.Size() != size || m.dirty
	dt := now.Sub(m.last).Seconds()
	if !rebuild && mouse == m.lastPointer && buttons == 0 && dt < 1./30 {
		return nil
	}
	if rebuild {
		m.rebuild(s, size)
	}
	m.lastPointer = mouse
	m.last = now
	preview := image.Rectangle{Min: m.at(24, 20), Max: m.at(416, 206)}
	tracking := mouse.In(preview)
	if !tracking {
		mouse = m.at(192, 160)
		buttons = 0
	}
	sc := m.follower.Advance(dt, cat.Sample{Pointer: mouse, Screen: preview.Inset(px(3 * m.scale)), Scale: m.scale * 1.4, Buttons: buttons}, s)
	f := m.renderer.Render(sc.Pose, sc.Height)
	pos := f.Place(sc.Origin, preview.Inset(px(3*m.scale)))
	draw.Draw(m.front, m.front.Rect, m.base, image.Point{}, draw.Src)
	dest := f.Image.Rect.Add(pos).Intersect(preview)
	draw.Draw(m.front, dest, f.Image, dest.Min.Sub(pos), draw.Over)
	if !tracking {
		Arrow(m.front, mouse, m.scale*1.04)
	}
	return m.front
}
