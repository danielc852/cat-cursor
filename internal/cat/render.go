package cat

import (
	"image"
	"math"

	"catcursor/internal/zoo"
)

// Renderer owns its scratch storage. Rendered pixels remain valid until its next Render.
// A frame is premultiplied RGBA. Origin is the projection of the point between the feet.
type Frame struct {
	Image  *image.RGBA
	Origin image.Point
	Ink    image.Rectangle
}

type Renderer struct {
	frame                       Frame
	samples, width              int
	k, cx, cy                   float64
	depth                       []float32
	part                        []uint8
	edge                        []uint8
	look, right, crown, headPos vec
	headRadius, shadowSize      float64
	last                        Pose
	valid                       bool
	animals                     zoo.Renderer
}

func (r *Renderer) Render(p Pose, height int) Frame {
	if p.Coat >= firstAnimal {
		pose := zoo.Pose{Action: zoo.Action(p.Action), Phase: p.Phase, Heading: p.Heading}
		return Frame(r.animals.Render(int(p.Coat-firstAnimal), pose, height))
	}
	height = min(max(height, 16), 384)
	if r.valid && r.last == p && r.frame.Image.Rect.Dx() == height*2 {
		return r.frame
	}
	ss := 2
	if height < 62 {
		ss = 3
	} else if height > 190 {
		ss = 1
	}
	n := height * 2 * ss
	if r.width != n || r.samples != ss {
		r.width = n
		r.samples = ss
		r.depth = make([]float32, n*n)
		r.part = make([]uint8, n*n)
		r.edge = make([]uint8, n*n)
		r.frame.Image = image.NewRGBA(image.Rect(0, 0, height*2, height*2))
		r.frame.Origin = image.Pt(height, height*5/4)
		r.cx = float64(r.frame.Origin.X*ss) - .5
		r.cy = float64(r.frame.Origin.Y*ss) - .5
		r.k = float64(height*ss) / UnitHeight
	} else {
		clear(r.depth)
		clear(r.part)
		clear(r.edge)
	}
	r.last = p
	r.valid = true
	s, c := math.Sincos(p.Heading)
	rig{r, vec{c, s, 0}, vec{-s, c, 0}, vec{0, 0, 1}, vec{}}.pose(p)
	r.outline()
	r.composite()
	return r.frame
}

// For an orthographic camera a sphere projects to a disc. Recover its exact
// front surface per sample. Adjacent primitives fuse without sorting limbs.
func (r *Renderer) sphere(v vec, radius float64, id uint8) {
	x, y := v.x*r.k+r.cx, (v.y*Pitch-v.z*rise)*r.k+r.cy
	r.disc(x, y, (v.y*rise+v.z*Pitch)*r.k+1024, radius*r.k, id)
}
func (r *Renderer) disc(x, y, z, w float64, id uint8) {
	n := r.width
	y0, y1 := max(0, int(math.Ceil(y-w))), min(n-1, int(y+w))
	for j := y0; j <= y1; j++ {
		dy := float64(j) - y
		w2 := w*w - dy*dy
		if w2 < 0 {
			continue
		}
		dx := math.Sqrt(w2)
		left, right := max(0, int(math.Ceil(x-dx))), min(n-1, int(x+dx))
		for i := left; i <= right; i++ {
			dx := float64(i) - x
			front := float32(z + math.Sqrt(w2-dx*dx))
			at := n*j + i
			if front > r.depth[at] {
				r.depth[at] = front
				r.part[at] = id
			}
		}
	}
}

func (r *Renderer) flash(foot vec, intensity float64) {
	x, y := r.cx+foot.x*r.k, r.cy+(foot.y*Pitch-foot.z*rise)*r.k
	angle := math.Atan2(math.Sin(r.last.Heading)*Pitch, math.Cos(r.last.Heading))
	for i := -2; i <= 2; i++ {
		s, c := math.Sincos(angle + float64(i)*.52)
		for d := 7.; d < 10.8; d += .45 {
			r.disc(x+c*d*r.k, y+s*d*r.k, 1800, .64*r.k*intensity, line)
		}
	}
}

func (r *Renderer) notes(v vec, phase float64) {
	x, y := r.cx+v.x*r.k, r.cy+(v.y*Pitch-v.z*rise-24.5)*r.k
	zoo.Notes(phase, func(dx, dy, w float64) { r.disc(x+dx*r.k, y+dy*r.k, 1800, w*r.k, line) })
}

func (r *Renderer) snores(v vec, phase float64) {
	x, y := r.cx+(v.x-1)*r.k, r.cy+(v.y*Pitch-v.z*rise-26)*r.k
	for j := 0; j < 2; j++ {
		w := r.k * (1.06 - float64(j)*.22)
		dx, dy := x+float64(j)*5*r.k, y+(-10*float64(j)+1.5*math.Sin(phase*tau+float64(j)))*r.k
		for i := 0; i <= 15; i++ {
			t := (float64(i)/15 - .5) * 6
			r.disc(dx+w*t, dy-w*3, 1800, .88*w, line)
			r.disc(dx-w*t, dy+w*t, 1800, .88*w, line)
			r.disc(dx+w*t, dy+w*3, 1800, .88*w, line)
		}
	}
}

// A chamfer distance transform supplies a uniform edge even where multiple
// legs, the head and the tail overlap. Zero is outside the soft shadow.
func (r *Renderer) outline() {
	n, e := r.width, r.edge
	for i := n + 1; i < len(e)-n-1; i++ {
		if r.part[i] != 0 {
			e[i] = 255
			continue
		}
		straight := int(max(e[i-1], e[i-n])) - 8
		diagonal := int(max(e[i-n-1], e[i-n+1])) - 11
		e[i] = uint8(max(0, straight, diagonal))
	}
	for i := len(e) - n - 2; i > n; i-- {
		if e[i] == 255 {
			continue
		}
		straight := int(max(e[i+1], e[i+n])) - 8
		diagonal := int(max(e[i+n-1], e[i+n+1])) - 11
		e[i] = uint8(max(int(e[i]), straight, diagonal))
	}
}

type rgb uint32

const (
	coal   rgb = 0x060608
	gold   rgb = 0xf2bd30
	cream  rgb = 0xfffdf6
	orange rgb = 0xf18b32
)

func (r *Renderer) yawning() bool { return zoo.Yawning(zoo.Action(r.last.Action), r.last.Phase) }
func inMouth(s, u float64) bool {
	return math.Abs(s) < .18 && u < -.21 && s*s*1.24+(u+.37)*(u+.37) < .026
}

func (r *Renderer) faceColor(x, y, z float64) rgb {
	delta := vec{x, y*Pitch + z*rise, z*Pitch - y*rise}.add(r.headPos.mul(-1)).mul(1 / r.headRadius)
	f, s, u := delta.dot(r.look), delta.dot(r.right), delta.dot(r.crown)
	fur, ring, pupil := coal, gold, coal
	if r.last.Coat == Ginger {
		fur, ring, pupil = orange, cream, 0x371d14
		if f > .29 && u > .34 && u < .79 && math.Abs(s) < .44 {
			d := math.Abs(s)
			if (s*s*226+(u-.57)*(u-.57)*20 < 1) || ((d-.24)*(d-.24)*238+(u-.57)*(u-.57)*34 < 1) {
				return 0xb34b17
			}
		}
		if math.Abs(s) > .82 && f > .14 && ((u > -.21 && u < -.12) || (u < .04 && u > -.03)) {
			return 0xc65d1d
		}
	}
	if f < .32 {
		return fur
	}
	// Tangent-plane coordinates curve both eyes around the head.
	a, b := math.Abs(s)*.893-f*.45, u+.012
	if zoo.Lids(zoo.Action(r.last.Action), r.last.Phase) && !(r.yawning() && inMouth(s, u)) {
		if zoo.Smiling(zoo.Action(r.last.Action)) {
			b = -b
		}
		if math.Abs(a) < .202 && math.Abs(b+.058-2.8*a*a) < .042 {
			return ring
		}
		return fur
	}
	if r.yawning() && inMouth(s, u) {
		if u < -.4 {
			return 0xff8390
		}
		return 0xa12d43
	}
	if a*a+b*b > .068 {
		return fur
	}
	if a*a+b*b > .035 {
		return ring
	}
	return pupil
}

func (r *Renderer) pigment(at int, x, y float64) rgb {
	id := r.part[at]
	n := r.width
	ginger := r.last.Coat == Ginger
	col := coal
	if ginger {
		col = orange
	}
	switch id {
	case line:
		return 0x4a4544
	case accent:
		return gold
	case paper:
		return cream
	case head:
		col = r.faceColor(x, y, (float64(r.depth[at])-1024)/r.k)
	case inner:
		if ginger {
			return 0xe77e30
		}
		return 0x0d0d10
	case tail:
		if ginger && y < -30 && math.Mod(math.Abs(y), 9) < 4 {
			col = 0xc35817
		}
	}
	// Only draw seams on a change of depth. The torso and leg roots blend.
	if at > n && at < len(r.part)-n-1 {
		for _, i := range [...]int{at - 1, at + 1, at - n, at + n} {
			other := r.part[i]
			if other != 0 && other != id && other != ear && id != ear && r.depth[at]-r.depth[i] > float32(2*r.k) {
				if ginger {
					return 0xab501d
				}
				return 0x414044
			}
		}
	}
	return col
}

// Resolve samples in premultiplied space. The faint ground shadow rotates
// with the feet separately from the crisp white rim and its drop shadow.
func (r *Renderer) composite() {
	img := r.frame.Image
	n, ss := r.width, r.samples
	scale := 1 / r.k
	const rim = 2.16
	half := ss * ss / 2
	w := img.Rect.Dx()
	minX, minY, maxX, maxY := w, w, -1, -1
	sin, cos := math.Sincos(r.last.Heading)
	for j := 0; j < w; j++ {
		for i := 0; i < w; i++ {
			red, green, blue, alpha := half, half, half, half
			solid := false
			for dy := 0; dy < ss; dy++ {
				y := float64(j*ss+dy) - r.cy
				for dx := 0; dx < ss; dx++ {
					x := float64(i*ss+dx) - r.cx
					at := (dy+j*ss)*n + i*ss + dx
					if r.part[at] != 0 {
						col := r.pigment(at, x*scale, y*scale)
						red += int(col >> 16)
						green += int(col >> 8 & 255)
						blue += int(col & 255)
						alpha += 255
						solid = true
					} else if r.edge[at] != 0 {
						d := float64(255-r.edge[at]) * .125 * scale
						if d <= rim {
							red += 253
							green += 253
							blue += 250
							alpha += 255
							solid = true
						} else if d < 5.6 {
							v := 5.6 - d
							alpha += int(2.9 * v * v)
						}
					}
				}
			}
			if solid {
				minX = min(minX, i)
				minY = min(minY, j)
				maxX = max(maxX, i)
				maxY = max(maxY, j)
			}
			q := ss * ss
			red /= q
			green /= q
			blue /= q
			alpha /= q
			if alpha < 255 {
				x, y := (float64(i*ss)-r.cx)*scale-1, (float64(j*ss)-r.cy)*scale/Pitch-2
				a, b := x*cos+y*sin, x*sin-y*cos
				falloff := 1 - a*a/1260 - b*b/300
				if falloff > 0 {
					alpha += int(float64(255-alpha) * .20 * falloff * falloff * r.shadowSize)
				}
			}
			off := j*img.Stride + i*4
			img.Pix[off+0], img.Pix[off+1], img.Pix[off+2], img.Pix[off+3] = byte(red), byte(green), byte(blue), byte(alpha)
		}
	}
	r.frame.Ink = image.Rect(minX, minY, maxX+1, maxY+1)
}
