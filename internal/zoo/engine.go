// Package zoo draws the other animals in the style of internal/cat: the same
// camera, eyes, gait, rim and shadow, with ellipsoids and patterned coats added.
package zoo

import (
	"image"
	"math"
)

// Action has the same values as cat.Action, so a pose converts directly.
type Action uint8

const (
	Idle Action = iota
	Walk
	Run
	Tap
	Reach
	Grab
	Sleep
	Wake
	Purr
	Tumble
	Look
	Groom
	Stretch
	Chase
	Jump
	Dance
)

type Pose struct {
	Action         Action
	Phase, Heading float64
}

const (
	UnitHeight = 66.
	Pitch      = .57
	rise       = .8216446920658588
	tau        = math.Pi * 2
)

type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec         { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) mul(k float64) vec     { return vec{a.x * k, a.y * k, a.z * k} }
func (a vec) dot(b vec) float64     { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) cross(b vec) vec       { return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x} }
func mix(a, b, t float64) float64   { return a + (b-a)*t }
func blend(a, b vec, t float64) vec { return a.mul(1 - t).add(b.mul(t)) }
func curve(a, b, c, d vec, t float64) vec {
	u := 1 - t
	return a.mul(u * u * u).add(b.mul(3 * t * u * u)).add(c.mul(3 * t * t * u)).add(d.mul(t * t * t))
}
func clamp(x, l, h float64) float64 { return math.Max(l, math.Min(x, h)) }
func smooth(x float64) float64      { x = clamp(x, 0, 1); return x * x * (3 - 2*x) }

type rgb uint32

// A part is one flat-coloured piece. Its shade sees the surface point in the
// part's own frame, so spots and stripes stay on the animal as it turns.
type part struct {
	col   rgb
	shade func(q vec) rgb
	frame rig
	k     float64
	soft  bool // no seam where this piece meets another
}

type Frame struct {
	Image  *image.RGBA
	Origin image.Point
	Ink    image.Rectangle
}

// Renderer owns its scratch storage, like the cat's. Pixels remain valid until
// its next Render.
type Renderer struct {
	canvas
	frame  Frame
	animal int
	height int
}

type canvas struct {
	n, ss      int
	k, cx, cy  float64
	depth      []float32
	at, edge   []uint8
	parts      []part
	drawn      image.Rectangle // samples touched by the figure
	shadowSize float64
	shadowLen  float64
	pose       Pose
}

type rig struct {
	c                 *canvas
	forward, side, up vec
	origin            vec
}

func (r rig) pos(v vec) vec {
	return r.origin.add(r.forward.mul(v.x)).add(r.side.mul(v.y)).add(r.up.mul(v.z))
}
func (r rig) to(v vec) rig { r.origin = r.pos(v); return r }
func (r rig) nod(a float64) rig { // positive lifts the nose
	s, c := math.Sincos(a)
	f := r.forward
	r.forward = f.mul(c).add(r.up.mul(s))
	r.up = r.up.mul(c).add(f.mul(-s))
	return r
}
func (r rig) yaw(a float64) rig {
	s, c := math.Sincos(a)
	f := r.forward
	r.forward = f.mul(c).add(r.side.mul(s))
	r.side = r.side.mul(c).add(f.mul(-s))
	return r
}
func (r rig) roll(a float64) rig { // positive lifts the +side
	s, c := math.Sincos(a)
	d := r.side
	r.side = d.mul(c).add(r.up.mul(s))
	r.up = r.up.mul(c).add(d.mul(-s))
	return r
}

func (r rig) paint(col rgb) uint8 { return r.add(part{col: col}) }
func (r rig) soft(col rgb) uint8  { return r.add(part{col: col, soft: true}) }
func (r rig) shader(k float64, f func(q vec) rgb) uint8 {
	return r.add(part{shade: f, k: k})
}
func (r rig) add(p part) uint8 {
	p.frame = r
	if p.k == 0 {
		p.k = 1
	}
	r.c.parts = append(r.c.parts, p)
	return uint8(len(r.c.parts) - 1)
}

func (r rig) ball(v vec, radius float64, id uint8) {
	r.c.sphere(r.pos(v), radius, id)
}
func (r rig) limb(a, b, c vec, r0, r1 float64, id uint8) {
	n := 14 + int(8*(math.Sqrt(c.add(a.mul(-1)).dot(c.add(a.mul(-1)))))/math.Max(.6, math.Min(r0, r1)))
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		r.ball(a.mul((1-t)*(1-t)).add(b.mul(2*t*(1-t))).add(c.mul(t*t)), mix(r0, r1, t), id)
	}
}
func (r rig) tube(a, b, c, d vec, w func(u float64) float64, id func(u float64) uint8) {
	for i := 0; i <= 200; i++ {
		u := float64(i) / 200
		r.ball(curve(a, b, c, d, u), w(u), id(u))
	}
}
func only(id uint8) func(float64) uint8 { return func(float64) uint8 { return id } }

// egg is an ellipsoid aligned with the rig, solved exactly per sample.
func (r rig) egg(v vec, rx, ry, rz float64, id uint8) {
	c := r.c
	o := r.pos(v)
	ax := [3]vec{r.forward.mul(1 / rx), r.side.mul(1 / ry), r.up.mul(1 / rz)}
	down, toward := vec{0, Pitch, -rise}, vec{0, rise, Pitch}
	hx := math.Sqrt(sq(rx*r.forward.x) + sq(ry*r.side.x) + sq(rz*r.up.x))
	hy := math.Sqrt(sq(rx*r.forward.dot(down)) + sq(ry*r.side.dot(down)) + sq(rz*r.up.dot(down)))
	sx, sy := o.x, o.dot(down)
	x0, x1 := max(0, int((sx-hx)*c.k+c.cx)), min(c.n-1, int((sx+hx)*c.k+c.cx)+1)
	y0, y1 := max(0, int((sy-hy)*c.k+c.cy)), min(c.n-1, int((sy+hy)*c.k+c.cy)+1)
	c.touch(x0, y0, x1, y1)
	var q1 [3]float64
	A := 0.
	for i := range ax {
		q1[i] = toward.dot(ax[i])
		A += q1[i] * q1[i]
	}
	for j := y0; j <= y1; j++ {
		for i := x0; i <= x1; i++ {
			p := vec{(float64(i) - c.cx) / c.k, 0, 0}.add(down.mul((float64(j) - c.cy) / c.k)).add(o.mul(-1))
			B, C := 0., -1.
			for m := range ax {
				q := p.dot(ax[m])
				B += q * q1[m]
				C += q * q
			}
			d := B*B - A*C
			if d < 0 {
				continue
			}
			c.put(j*c.n+i, float32((-B+math.Sqrt(d))/A*c.k+4096), id)
		}
	}
}
func sq(x float64) float64 { return x * x }

func (c *canvas) put(at int, z float32, id uint8) {
	if z > c.depth[at] {
		c.depth[at] = z
		c.at[at] = id
	}
}
func (c *canvas) sphere(v vec, radius float64, id uint8) {
	c.disc(v.x*c.k+c.cx, (v.y*Pitch-v.z*rise)*c.k+c.cy, (v.y*rise+v.z*Pitch)*c.k+4096, radius*c.k, id)
}
func (c *canvas) touch(x0, y0, x1, y1 int) {
	d := &c.drawn
	d.Min.X, d.Min.Y = min(d.Min.X, x0), min(d.Min.Y, y0)
	d.Max.X, d.Max.Y = max(d.Max.X, x1+1), max(d.Max.Y, y1+1)
}
func (c *canvas) disc(x, y, z, w float64, id uint8) {
	y0, y1 := max(0, int(math.Ceil(y-w))), min(c.n-1, int(y+w))
	c.touch(max(0, int(x-w)), y0, min(c.n-1, int(x+w)), y1)
	for j := y0; j <= y1; j++ {
		w2 := w*w - sq(float64(j)-y)
		if w2 < 0 {
			continue
		}
		dx := math.Sqrt(w2)
		for i := max(0, int(math.Ceil(x-dx))); i <= min(c.n-1, int(x+dx)); i++ {
			c.put(j*c.n+i, float32(z+math.Sqrt(w2-sq(float64(i)-x))), id)
		}
	}
}

func (r rig) flash(foot vec, intensity float64) {
	c, id := r.c, r.soft(0x4a4544)
	x, y := c.cx+foot.x*c.k, c.cy+(foot.y*Pitch-foot.z*rise)*c.k
	a := math.Atan2(math.Sin(c.pose.Heading)*Pitch, math.Cos(c.pose.Heading))
	for i := -2; i <= 2; i++ {
		s, cs := math.Sincos(a + float64(i)*.52)
		for d := 7.; d < 10.8; d += .3 {
			c.disc(x+cs*d*c.k, y+s*d*c.k, 7000, .64*c.k*intensity, id)
		}
	}
}
func (r rig) snores(v vec, lift float64) {
	c, id := r.c, r.soft(0x4a4544)
	x, y := c.cx+(v.x-1)*c.k, c.cy+(v.y*Pitch-v.z*rise-lift)*c.k
	for j := 0; j < 2; j++ {
		w := c.k * (1.06 - float64(j)*.22)
		dx, dy := x+float64(j)*5*c.k, y+(-10*float64(j)+1.5*math.Sin(c.pose.Phase*tau+float64(j)))*c.k
		for i := 0; i <= 40; i++ {
			t := (float64(i)/40 - .5) * 6
			c.disc(dx+w*t, dy-w*3, 7000, .88*w, id)
			c.disc(dx-w*t, dy+w*t, 7000, .88*w, id)
			c.disc(dx+w*t, dy+w*3, 7000, .88*w, id)
		}
	}
}

func (r rig) notes(v vec, lift float64) {
	c, id := r.c, r.soft(0x4a4544)
	x, y := c.cx+v.x*c.k, c.cy+(v.y*Pitch-v.z*rise-lift)*c.k
	Notes(c.pose.Phase, func(dx, dy, w float64) { c.disc(x+dx*c.k, y+dy*c.k, 7000, w*c.k, id) })
}

// Render draws one animal. As with the cat, height is the pixel height of 66
// rig units. The image is 2.6 times that so antlers and long necks fit.
func (r *Renderer) Render(animal int, p Pose, height int) Frame {
	height = min(max(height, 16), 384)
	if r.animal == animal && r.pose == p && r.height == height {
		return r.frame
	}
	ss := 2
	if height < 62 {
		ss = 3
	} else if height > 190 {
		ss = 1
	}
	w := height * 26 / 10
	if r.height != height {
		r.frame.Origin = image.Pt(w/2, w*7/10)
	}
	r.animal, r.height, r.pose = animal, height, p
	r.reset(w, ss, float64(height*ss)/UnitHeight, r.frame.Origin)
	s, c := math.Sincos(p.Heading)
	Animals[animal].draw(rig{&r.canvas, vec{c, s, 0}, vec{-s, c, 0}, vec{0, 0, 1}, vec{}})
	r.finish()
	return r.frame
}

// Portrait draws a head on its own, facing the viewer, for menus and icons.
func Portrait(animal, side int) Frame {
	var r Renderer
	r.reset(side, 1, float64(side)/92, image.Pt(side/2, side*6/10))
	h := rig{&r.canvas, vec{0, 1, 0}, vec{-1, 0, 0}, vec{0, 0, 1}, vec{}}
	Animals[animal].face(h, &motion{}, -.29, 0, 0)
	r.shadowSize = 0
	r.finish()
	return r.frame
}

func (r *Renderer) reset(w, ss int, k float64, origin image.Point) {
	c, n := &r.canvas, w*ss
	if c.n != n || c.ss != ss {
		c.n, c.ss = n, ss
		c.depth, c.at, c.edge = make([]float32, n*n), make([]uint8, n*n), make([]uint8, n*n)
		r.frame.Image = image.NewRGBA(image.Rect(0, 0, w, w))
	} else {
		clear(c.depth)
		clear(c.at)
		clear(c.edge)
		clear(r.frame.Image.Pix)
	}
	c.k, c.cx, c.cy = k, float64(origin.X*ss)-.5, float64(origin.Y*ss)-.5
	c.parts = append(c.parts[:0], part{}) // part 0 is empty space
	c.drawn = image.Rectangle{Min: image.Pt(n, n)}
	c.shadowSize, c.shadowLen = 1, 1
}

// finish adds the rim and shadow and resolves the samples, visiting only the
// area that the figure and its two shadows can reach.
func (r *Renderer) finish() {
	c := &r.canvas
	reach := int(5.6*c.k) + 2
	area := c.drawn.Inset(-reach).Intersect(image.Rect(1, 1, c.n-1, c.n-1))
	c.outline(area)
	sin, cos := math.Sincos(c.pose.Heading)
	long, wide := 1260*c.shadowLen, 300.
	x := math.Sqrt(long*cos*cos+wide*sin*sin) * c.k
	y := math.Sqrt(long*sin*sin+wide*cos*cos) * c.k * Pitch
	cx, cy := c.cx+c.k, c.cy+2*Pitch*c.k
	ground := image.Rect(int(cx-x)-1, int(cy-y)-1, int(cx+x)+2, int(cy+y)+2)
	area = area.Union(ground).Intersect(image.Rect(0, 0, c.n, c.n))
	ss := c.ss
	c.composite(&r.frame, image.Rect(area.Min.X/ss, area.Min.Y/ss, (area.Max.X+ss-1)/ss, (area.Max.Y+ss-1)/ss))
}

// outline is the cat's chamfer distance transform, limited to one area.
func (c *canvas) outline(area image.Rectangle) {
	n, e := c.n, c.edge
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for i := y*n + area.Min.X; i < y*n+area.Max.X; i++ {
			if c.at[i] != 0 {
				e[i] = 255
				continue
			}
			straight := int(max(e[i-1], e[i-n])) - 8
			diagonal := int(max(e[i-n-1], e[i-n+1])) - 11
			e[i] = uint8(max(0, straight, diagonal))
		}
	}
	for y := area.Max.Y - 1; y >= area.Min.Y; y-- {
		for i := y*n + area.Max.X - 1; i >= y*n+area.Min.X; i-- {
			if e[i] == 255 {
				continue
			}
			straight := int(max(e[i+1], e[i+n])) - 8
			diagonal := int(max(e[i+n-1], e[i+n+1])) - 11
			e[i] = uint8(max(int(e[i]), straight, diagonal))
		}
	}
}

func seam(c rgb) rgb {
	r, g, b := float64(c>>16), float64(c>>8&255), float64(c&255)
	if .3*r+.59*g+.11*b < 62 {
		return rgb(uint32(r*.8+54)<<16 | uint32(g*.8+54)<<8 | uint32(b*.8+56))
	}
	return rgb(uint32(r*.72)<<16 | uint32(g*.62)<<8 | uint32(b*.62))
}

func (c *canvas) pigment(at int, x, y float64) rgb {
	id := c.at[at]
	p := &c.parts[id]
	col := p.col
	if p.shade != nil {
		z := (float64(c.depth[at]) - 4096) / c.k
		d := vec{x, y*Pitch + z*rise, z*Pitch - y*rise}.add(p.frame.origin.mul(-1)).mul(1 / p.k)
		col = p.shade(vec{d.dot(p.frame.forward), d.dot(p.frame.side), d.dot(p.frame.up)})
	}
	if n := c.n; !p.soft && at > 2*n && at < len(c.at)-2*n-1 {
		w := max(1, int(c.k*.34+.5)) // the cat's seam, kept in proportion at any size
		for _, i := range [...]int{at - w, at + w, at - w*n, at + w*n} {
			if i < 0 || i >= len(c.at) {
				continue
			}
			o := c.at[i]
			if o != 0 && o != id && !c.parts[o].soft && c.depth[at]-c.depth[i] > float32(2*c.k) {
				return seam(col)
			}
		}
	}
	return col
}

func (c *canvas) composite(f *Frame, area image.Rectangle) {
	img, n, ss := f.Image, c.n, c.ss
	scale := 1 / c.k
	const rim = 2.16
	w, q := img.Rect.Dx(), ss*ss
	minX, minY, maxX, maxY := w, w, -1, -1
	sin, cos := math.Sincos(c.pose.Heading)
	for j := area.Min.Y; j < area.Max.Y; j++ {
		for i := area.Min.X; i < area.Max.X; i++ {
			red, green, blue, alpha := q/2, q/2, q/2, q/2
			solid := false
			for dy := 0; dy < ss; dy++ {
				y := float64(j*ss+dy) - c.cy
				for dx := 0; dx < ss; dx++ {
					x := float64(i*ss+dx) - c.cx
					at := (dy+j*ss)*n + i*ss + dx
					if c.at[at] != 0 {
						col := c.pigment(at, x*scale, y*scale)
						red += int(col >> 16)
						green += int(col >> 8 & 255)
						blue += int(col & 255)
						alpha += 255
						solid = true
					} else if c.edge[at] != 0 {
						d := float64(255-c.edge[at]) * .125 * scale
						if d <= rim {
							red, green, blue, alpha = red+253, green+253, blue+250, alpha+255
							solid = true
						} else if d < 5.6 {
							alpha += int(2.9 * (5.6 - d) * (5.6 - d))
						}
					}
				}
			}
			if solid {
				minX, minY, maxX, maxY = min(minX, i), min(minY, j), max(maxX, i), max(maxY, j)
			}
			red, green, blue, alpha = red/q, green/q, blue/q, alpha/q
			if alpha < 255 {
				x, y := (float64(i*ss)-c.cx)*scale-1, (float64(j*ss)-c.cy)*scale/Pitch-2
				a, b := x*cos+y*sin, x*sin-y*cos
				if fall := 1 - a*a/(1260*c.shadowLen) - b*b/300; fall > 0 {
					alpha += int(float64(255-alpha) * .20 * fall * fall * c.shadowSize)
				}
			}
			o := j*img.Stride + i*4
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = byte(red), byte(green), byte(blue), byte(alpha)
		}
	}
	f.Ink = image.Rect(minX, minY, maxX+1, maxY+1)
}
