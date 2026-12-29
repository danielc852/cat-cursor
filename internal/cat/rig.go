// Package cat draws a small orthographic cat. Coordinates are in body lengths
// subdivided into 3-D rig units, with Z up and X forward in the cat's space.
package cat

import (
	"math"

	"catcursor/internal/zoo"
)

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

type Coat uint8

// The first two coats belong to the cat in this package. Every later value is
// a companion from the zoo, in the order of zoo.Animals.
const (
	Black Coat = iota
	Ginger
	firstAnimal
)

// Coats is the number of companions to choose from.
var Coats = int(firstAnimal) + len(zoo.Animals)

func (c Coat) Name() string {
	switch c {
	case Black:
		return "Black cat"
	case Ginger:
		return "Orange tabby"
	}
	return zoo.Animals[c-firstAnimal].Name
}

// IsCat reports whether the companion is a cat of any breed.
func (c Coat) IsCat() bool { return c < firstAnimal || zoo.Animals[c-firstAnimal].Cat }

// build returns an animal's proportions. The cat's are all zero.
func (c Coat) build() zoo.Build {
	if c < firstAnimal {
		return zoo.Build{}
	}
	return zoo.Animals[c-firstAnimal].Build
}

// Phase is measured in cycles for loops and from 0 to 1 for a single gesture.
// Heading is in radians clockwise from screen right, in the ground plane.
type Pose struct {
	Action         Action
	Phase, Heading float64
	Coat           Coat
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

const (
	body uint8 = 1 + iota
	tail
	paw
	_
	_
	_
	head
	ear
	inner
	line
	accent
	paper
)

type rig struct {
	*Renderer
	forward, side, up vec
	origin            vec
}

func (r rig) pos(v vec) vec {
	return r.origin.add(r.forward.mul(v.x)).add(r.side.mul(v.y)).add(r.up.mul(v.z))
}
func (r rig) ball(v vec, radius float64, id uint8) {
	r.sphere(r.pos(v), radius, id)
}
func (r rig) limb(a, b, c vec, r0, r1 float64, id uint8) {
	// Quadratic through a bend in the wrist or hock.
	for i := 0; i <= 9; i++ {
		t := float64(i) / 9
		r.ball(a.mul((1-t)*(1-t)).add(b.mul(2*t*(1-t))).add(c.mul(t*t)), mix(r0, r1, t), id)
	}
}
func (r rig) face(center vec, radius, nod, tilt, turn, fold float64) {
	f := r.forward.mul(math.Cos(turn)).add(r.side.mul(math.Sin(turn)))
	s := r.side.mul(math.Cos(turn)).add(r.forward.mul(-math.Sin(turn)))
	f = f.mul(math.Cos(nod)).add(r.up.mul(-math.Sin(nod)))
	u := f.cross(s)
	s = s.mul(math.Cos(tilt)).add(u.mul(math.Sin(tilt)))
	u = f.cross(s)
	h := rig{r.Renderer, f, s, u, r.pos(center)}
	r.look = f.mul(.975897449).add(u.mul(.21823))
	r.right = s
	r.crown = r.look.cross(s)
	r.headPos = h.origin
	r.headRadius = radius
	// Tufts use a tapered profile. Their inner surfaces point away when
	// the cat shows its back.
	for _, d := range []float64{-1, 1} {
		for i := 0; i <= 16; i++ {
			t := float64(i) / 16
			a := vec{-.08 - .16*t, d * (.51 + (.165+.44*fold)*t), .57 + t*(1.09-.51*fold)}
			w := (.475 - .35*t + .031*math.Sin(math.Pi*t)) * radius
			h.ball(a.mul(radius), w, ear)
			if t > .11 && t < .86 {
				h.ball(a.mul(radius).add(vec{w * .575, -d * .15 * w, .02}), w*.59, inner)
			}
		}
	}
	h.ball(vec{}, radius, head)
}

func (r rig) pose(p Pose) {
	t := p.Phase * tau
	sn, cs := math.Sincos(t)
	moving := p.Action == Run || p.Action == Walk || p.Action == Grab
	sprint := p.Action == Run
	sleeping := p.Action == Sleep
	tap := p.Action == Tap || p.Action == Reach
	stretch := 0.
	if tap {
		stretch = smooth(p.Phase*3.4) * (1 - smooth((p.Phase-.48)*2))
	}
	travel, step, bounce := 0., 0., .42*sn
	if moving {
		travel, step, bounce = 7.3, 4.5, 1.25-.98*math.Cos(2*t)
		if sprint {
			travel, step, bounce = 12, 7, 2.5+2.35*math.Cos(2*t)
		}
	}
	jump := 0.
	if p.Action == Tumble {
		jump = math.Sin(math.Pi * p.Phase)
		r.origin.z = 14 + 10*jump
		r.forward = r.forward.mul(cs).add(r.up.mul(-sn))
		r.up = r.forward.cross(r.side)
		r.origin = r.origin.add(r.up.mul(-14))
		step = 8 * jump
	}
	fid := zoo.Move(zoo.Action(p.Action), p.Phase)
	gait := t
	if fid.Pace != 0 {
		travel, step, gait = fid.Travel, fid.Step, t*fid.Pace
	}
	r.origin.z += fid.Lift
	jump = math.Max(jump, fid.Tuck)
	nod, tilt, turn, fold := -.16, .035*sn, 0., .0
	if !moving {
		// During a pause, keep an eye on the person holding the mouse.
		turn = .20 * math.Cos(p.Heading)
		tilt += .065 * math.Cos(p.Heading)
	}
	if p.Action == Wake {
		nod -= .46 * math.Sin(t/2)
		tilt += .18 * sn
		bounce += 2 * math.Sin(t/2)
	}
	if p.Action == Purr {
		nod -= .12
		turn += .18 * math.Sin(3*t)
		tilt += .22 * math.Sin(3*t)
	}
	if p.Action == Grab {
		nod += .18
		fold = .27
	}
	if tap {
		nod += .15 * stretch
		fold = .17 * stretch
	}
	if sprint {
		fold = .33 + .1*sn
	}
	rump := vec{-10, 0, 14 + bounce}
	chest := vec{8, 0, 16 + bounce}
	skull := vec{13 + 1.8*stretch, 0, 29 + bounce - .9*stretch}
	if moving {
		skull.z -= 1.5
		skull.x += 1.25
		tilt += sn * .045
	}
	if sprint {
		skull.z -= 2.2
		skull.x += 2
		nod -= .075
	}
	if sleeping {
		rump = vec{-8, 0, 8}
		chest = vec{6, 0, 8 + .38*sn}
		skull = vec{15, -1, 14 + sn*.38}
		nod, tilt, turn, fold = .055, .13, .37*math.Cos(p.Heading), .42
	}
	if p.Action == Reach {
		skull.z += 3 * stretch
		nod -= .39 * stretch
	}
	nod, tilt, turn, fold = nod+fid.Nod, tilt+fid.Tilt, turn+fid.Turn, fold+fid.Fold
	rump.z += fid.Rump
	chest.z += fid.Chest
	skull = skull.add(vec{fid.SkullX, 0, fid.SkullZ})
	if fid.Rear > 0 {
		rump = rump.add(vec{4 * fid.Rear, -2.5 * fid.Sway, 0})
		chest = chest.add(vec{-9 * fid.Rear, 1.5 * fid.Sway, 11 * fid.Rear})
		skull = skull.add(vec{-10 * fid.Rear, 3 * fid.Sway, 13 * fid.Rear})
	}
	r.shadowSize = 1. - .25*jump
	r.ball(rump, 10.6, body)
	r.ball(chest, 10.2, body)
	for j := 1; j < 6; j++ {
		r.ball(blend(rump, chest, float64(j)/6), 10.15, body)
	}
	r.limb(chest, blend(chest, skull, .5), skull, 9.3, 9, body)

	// Cat gait. The hind foot on each side moves in the opposite half
	// of a walk to the forefoot. A gallop pairs the feet with a short lead.
	for pair := 0; pair < 2; pair++ {
		front := pair == 0
		for side := 0; side < 2; side++ {
			d := float64(side*2 - 1)
			hip := chest
			if !front {
				hip = rump
			}
			hip.y += d * 5.7
			phase := gait + float64(pair+side)*math.Pi
			if sprint {
				phase = t + float64(pair)*math.Pi + d*.47
			}
			// Velocity along the ground is negative in the planted half.
			foot := vec{hip.x + 1.8 + travel*math.Cos(phase), d * 6.2, 4.25 + step*math.Max(0, -math.Sin(phase))}
			if !front {
				foot.x -= 2
			}
			if sprint {
				foot.z += bounce * .66
			}
			if sleeping {
				foot.x += 4
				foot.y *= .8
			}
			if front {
				foot.x += fid.Reach + 5*fid.Tuck
				foot = blend(foot, chest.add(vec{12, d*10 + 2*fid.Sway, 1 + 5*d*fid.Sway}), fid.Rear)
				if fid.Paw > 0 && zoo.Near(d, p.Heading) {
					foot = blend(foot, vec{skull.x + 14.5, d * 10.5, skull.z - 6 + 3.5*fid.Lick}, fid.Paw)
				}
			} else {
				foot.x -= 5 * fid.Tuck
			}
			foot.z += 3 * fid.Tuck
			if tap && front && ((p.Action == Tap) == (side == 1)) {
				toe := vec{32, .5, 3.1}
				if p.Action == Reach {
					toe = vec{29, -3, 16}
				}
				foot = blend(foot, toe, stretch)
				foot.z += 3 * math.Sin(math.Pi*stretch)
				if p.Action == Tap && stretch > .86 {
					r.flash(r.pos(foot), stretch)
				}
			}
			if p.Action == Grab && front {
				foot = vec{32, d * 3.6, 3.75}
				hip.x += 1.5
			}
			if p.Action == Tumble {
				foot.z += jump * 4
				foot.x += d * 4 * jump
			}
			knee := blend(hip, foot, .57)
			if front {
				knee.x -= 3.5
			} else {
				knee.x += 3
			}
			id := paw + uint8(2*pair+side)
			r.limb(hip, knee, foot, 5.45, 3.76, id)
			r.ball(foot.add(vec{.83, 0, 0}), 4.84, id)
		}
	}
	// The tail follows a cubic arc with a delayed flick at the tip.
	a := rump.add(vec{-6, 0, 2})
	b := a.add(vec{-10, 0, 6})
	c := vec{-27, 4 + sn*7, 42}
	tip := vec{-26, -2 + 9*math.Sin(t-.9), 49 + cs*1.6}
	if moving {
		c.y = 3 * sn
		tip.y = 5 * math.Sin(t-.7)
		tip.z = 46 + 2*math.Cos(2*t-.8)
	}
	if sprint {
		c = vec{-34, 4 * sn, 29}
		tip = vec{-43, 6 * sn, 29 + cs*6}
	}
	if sleeping {
		a = rump.add(vec{-7, 0, 0})
		b = vec{-31, 6, 4}
		c = vec{-16, 23, 3}
		tip = vec{5, 16, 4 + sn*.9}
	}
	for i := 0; i <= 34; i++ {
		u := float64(i) / 34
		r.ball(curve(a, b, c, tip, u), 3.56-1.74*u, tail)
	}
	r.face(skull, 14.4, nod, tilt, turn, fold)
	if p.Action == Dance {
		r.notes(r.pos(skull), p.Phase)
	}
	if sleeping {
		r.snores(r.pos(skull), p.Phase)
	}
}
