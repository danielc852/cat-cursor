package zoo

import "math"

// More cats. They keep the proportions of the two in internal/cat unless the
// breed is known for its shape, and add a nose so that pale coats have a face.

// ears are the cat's own, scaled by k.
func (h head) ears(k float64, outer, inner uint8) {
	h.pair(k, func(float64) uint8 { return outer }, inner)
}

// pair gives each ear its own colour.
func (h head) pair(k float64, colour func(d float64) uint8, inner uint8) {
	h.points(vec{-.08, .51, .57}, vec{-.16 * k, .165 * k, .52 * k}, .475, colour, 0)
	both(func(d float64) {
		// The inside sits proud of the front so that it shows at small sizes.
		for i := 0; i <= 20; i++ {
			t := .22 + .60*float64(i)/20
			fold := h.fold * t
			w := .475 * (1 - .76*t)
			h.b(-.08-.16*k*t-.18*fold+w*.86, d*(.51+.165*k*t+.40*fold-.02), .57+.52*k*t-.46*fold+.04, w*.60, inner)
		}
	})
}

func nose(f, s, u float64) bool {
	return f > .5 && u > -.36 && u < -.25 && math.Abs(s) < .10+.9*(u+.25)
}

// smile is the pair of curves below the nose.
func smile(f, s, u float64) bool {
	d := math.Abs(s)
	return f > .5 && d < .20 && math.Abs(u+.46-3.2*sq(d-.10)) < .021
}

// brow is the tabby's M and the lines behind its eyes.
func brow(f, s, u float64) bool {
	d := math.Abs(s)
	if f > .2 && u > .36 && u < .84 && (d < .05 || math.Abs(d-.17-.22*(u-.36)) < .05) {
		return true
	}
	return d > .74 && u < .16 && stripe(u-.04-.25*(d-.74), .24, .042)
}

func plainTail(w float64, col rgb) func(rig, *motion) {
	return func(b rig, m *motion) {
		b.catTail(m, 1, func(u float64) float64 { return w * (1 - .49*u) }, only(b.paint(col)))
	}
}

func siamese() *Animal {
	fur, point, ear := rgb(0xf6e6cd), rgb(0x4a322b), rgb(0x7a564b)
	return &Animal{Name: "Siamese cat", Cat: true, Fur: fur, Build: Build{Fat: .93, LegW: .90, Above: 2}, Eyes: Eyes{Ring: 0x62bdf2, Pupil: 0x14202e},
		Leg: func(front bool, z float64) rgb {
			if z < 5 {
				return point
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			if nose(f, s, u) {
				return 0x1f1412
			}
			// The mask covers the eyes and muzzle and narrows up the forehead.
			if f > .1 && sq(s/.76)+sq((u+.12)/.50) < 1 {
				return point
			}
			return fur
		},
		Head: func(h head) { h.ears(1.12, h.paint(point), h.paint(ear)) },
		Tail: plainTail(3.3, point)}
}

func calico() *Animal {
	white, orange, black := rgb(0xfffaf0), rgb(0xf0913a), rgb(0x2b2422)
	return &Animal{Name: "Calico cat", Cat: true, Fur: white, Eyes: Eyes{Ring: 0x9ccb4a, Pupil: 0x1c1a12},
		Coat: func(q vec) rgb {
			switch {
			case q.z < -4:
				return white
			case sq(q.x+13)+sq(q.y-3)+sq(q.z-5) < 92 || sq(q.x-7)+sq(q.y+9)+sq(q.z-3) < 48:
				return orange
			case sq(q.x+3)+sq(q.y+5)+sq(q.z-7) < 66 || sq(q.x-5)+sq(q.y-9)+sq(q.z-4) < 52:
				return black
			}
			return white
		},
		Face: func(f, s, u float64) rgb {
			switch {
			case nose(f, s, u):
				return 0xee8f95
			case smile(f, s, u):
				return 0x8a6a5e
			case u > -.16+.10*math.Sin(7*s) && s > .13:
				return orange
			case u > .02+.10*math.Sin(6*s) && s < -.13:
				return black
			}
			return white
		},
		Head: func(h head) {
			in, o, k := h.paint(0xf5b3ae), h.paint(orange), h.paint(black)
			// One ear takes each patch's colour.
			h.pair(1, func(d float64) uint8 {
				if d > 0 {
					return o
				}
				return k
			}, in)
		},
		Tail: func(b rig, m *motion) {
			w, o, k := b.paint(white), b.paint(orange), b.paint(black)
			b.catTail(m, 1, func(u float64) float64 { return 3.6 - 1.7*u }, func(u float64) uint8 {
				switch {
				case u > .72:
					return k
				case u > .36:
					return o
				}
				return w
			})
		}}
}

func tuxedo() *Animal {
	black, white := rgb(0x17161b), rgb(0xfffdf6)
	return &Animal{Name: "Tuxedo cat", Cat: true, Fur: black, Eyes: Eyes{Ring: 0xa6dd55, Pupil: 0x0b0b0d},
		Coat: func(q vec) rgb {
			if q.x > 9 && math.Abs(q.y) < 7.5 || q.z < -6 {
				return white
			}
			return black
		},
		Leg: func(front bool, z float64) rgb {
			if z < 2.5 || !front && z < 5 {
				return white
			}
			return black
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			switch {
			case nose(f, s, u):
				return 0xee8f95
			case smile(f, s, u):
				return 0x55505a
			case f > .1 && (u < -.22 && d < .20-.85*(u+.22) || u >= -.22 && u < .62 && d < .20*(.62-u)/.84):
				return white
			}
			return black
		},
		Head: func(h head) { h.ears(1, h.paint(black), h.paint(0xc98088)) },
		Tail: func(b rig, m *motion) {
			k, w := b.paint(black), b.paint(white)
			b.catTail(m, 1, func(u float64) float64 { return 3.56 - 1.6*u }, func(u float64) uint8 {
				if u > .86 {
					return w
				}
				return k
			})
		}}
}

func silverTabby() *Animal {
	fur, dark, pale := rgb(0xb4bbc3), rgb(0x4b525d), rgb(0xf3f4f3)
	return &Animal{Name: "Silver tabby", Cat: true, Fur: fur, Eyes: Eyes{Ring: 0xa9d94f, Pupil: 0x181c1c},
		Coat: func(q vec) rgb {
			if q.z < -5 || q.x > 12 && q.z < 3 {
				return pale
			}
			if q.z > 7.5 && math.Abs(q.y) < 1.5 || stripe(q.x+1.6*math.Sin(q.z*.45), 6.2, .75+.07*(q.z+5)) {
				return dark
			}
			return fur
		},
		Leg: func(front bool, z float64) rgb {
			if z < 1 {
				return pale
			}
			if stripe(z-4.6, 4.4, .75) {
				return dark
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			switch {
			case nose(f, s, u):
				return 0xd9787c
			case smile(f, s, u):
				return dark
			case f > .4 && sq(s/.42)+sq((u+.46)/.24) < 1:
				return pale
			case brow(f, s, u):
				return dark
			}
			return fur
		},
		Head: func(h head) { h.ears(1, h.paint(fur), h.paint(0xe5b1ae)) },
		Tail: func(b rig, m *motion) {
			g, k := b.paint(fur), b.paint(dark)
			b.catTail(m, 1, func(u float64) float64 { return 3.8 - 1.5*u }, func(u float64) uint8 {
				if u > .88 || u > .15 && stripe(u, .17, .036) {
					return k
				}
				return g
			})
		}}
}

func persian() *Animal {
	fur, shade, pink := rgb(0xfff8ea), rgb(0xecdcc2), rgb(0xf3b5ac)
	return &Animal{Name: "Persian cat", Cat: true, Fur: fur, Build: Build{Fat: 1.12, Len: .92, LegW: 1.15, Leg: -2, HeadR: 1.04}, Eyes: Eyes{Ring: 0xe8892b, Pupil: 0x2a160c, Up: -.02, Gap: 1.06, Size: 1.06},
		Face: func(f, s, u float64) rgb {
			// A flat face carries its nose between the eyes.
			switch {
			case nose(f, s, u-.12):
				return 0xe58a88
			case smile(f, s, u-.10):
				return 0xa88d78
			}
			return fur
		},
		Head: func(h head) {
			w, p := h.paint(fur), h.paint(pink)
			h.point(vec{-.04, .60, .62}, vec{-.08, .24, .50}, .36, w, p)
			// Cheek tufts and a ruff widen the head below the eyes.
			ruff := h.soft(shade)
			both(func(d float64) {
				// Pointed tufts, sweeping out and down.
				for i := 0; i < 3; i++ {
					s, c := math.Sincos(-.12 - .36*float64(i))
					for j := 0; j <= 12; j++ {
						t := float64(j) / 12
						h.b(-.12-.10*t, d*c*(.80+.40*t), s*(.80+.40*t)-.10*t, .26*(1-.72*t), w)
					}
				}
				h.b(-.50, d*.62, -.52, .42, ruff)
			})
		},
		Torso: func(b rig, m *motion) {
			// Long fur hangs in locks along each side.
			w := b.soft(fur)
			both(func(d float64) {
				for i := 0; i < 6; i++ {
					u := float64(i) / 5
					p := blend(m.rump, m.chest, u)
					b.ball(p.add(vec{0, d * 8.4, -5.2 + .5*math.Sin(m.t+u*5)}), 5.4, w)
				}
			})
		},
		Tail: func(b rig, m *motion) {
			w, e := b.paint(fur), b.paint(shade)
			b.brush(m, 7.2, 15, func(u float64) uint8 {
				if u > .84 {
					return e
				}
				return w
			})
		}}
}

func scottishFold() *Animal {
	fur, light, in := rgb(0x8d9bad), rgb(0xa9b5c4), rgb(0x74829a)
	return &Animal{Name: "Scottish Fold", Cat: true, Fur: fur, Build: Build{Fat: 1.06, LegW: 1.08, HeadR: 1.08}, Eyes: Eyes{Ring: 0xf6b13c, Pupil: 0x1d1712, Size: 1.14, Gap: 1.04},
		Coat: func(q vec) rgb {
			if q.x > 11 && q.z < 5 {
				return light
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			switch {
			case nose(f, s, u):
				return 0x4d5666
			case smile(f, s, u):
				return 0x4d5666
			case f > .4 && sq(s/.40)+sq((u+.46)/.22) < 1:
				return light
			}
			return fur
		},
		Head: func(h head) {
			o, i := h.paint(fur), h.paint(in)
			// Each ear rises a little, then its tip folds down over the front.
			both(func(d float64) {
				h.b(-.06, d*.58, .74, .27, o)
				for j := 0; j <= 30; j++ {
					t := float64(j) / 30
					h.b(.02+.50*t, d*(.56+.10*t), .90-.06*t-.30*t*t, .25*(1-.66*t), i)
				}
			})
		},
		Tail: plainTail(4.3, fur)}
}

func sphynx() *Animal {
	skin, fold, in := rgb(0xf0bda6), rgb(0xd1937e), rgb(0xe48f8b)
	return &Animal{Name: "Sphynx cat", Cat: true, Fur: skin, Build: Build{Fat: .86, LegW: .76, HeadR: .95, NeckW: .74, HeadZ: 1.5, Above: 6}, Eyes: Eyes{Ring: 0x8fd6e0, Pupil: 0x27222a, Size: 1.12, Up: -.02},
		Coat: func(q vec) rgb {
			// Wrinkles gather at the shoulders.
			if q.x > 3 && q.x < 12 && q.z > -2 && stripe(q.x+.10*q.z, 3.2, .34) {
				return fold
			}
			return skin
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			switch {
			case nose(f, s, u):
				return 0xc9696c
			case smile(f, s, u):
				return 0xa8675a
			case f > .2 && d < .34-.4*(u-.40) && u > .38 && u < .80 && stripe(u-.44+.35*d*d, .14, .020):
				return fold
			}
			return skin
		},
		Head: func(h head) {
			h.point(vec{-.08, .56, .50}, vec{-.12, .46, .66}, .54, h.paint(skin), h.paint(in))
		},
		Tail: plainTail(2.2, skin)}
}

func bengal() *Animal {
	fur, spot, gold, pale := rgb(0xe3a455), rgb(0x4a2a19), rgb(0xb8702f), rgb(0xfff0d6)
	return &Animal{Name: "Bengal cat", Cat: true, Fur: fur, Build: Build{Len: 1.05, LegW: 1.03}, Eyes: Eyes{Ring: 0x8ed36a, Pupil: 0x1a140d},
		Coat: func(q vec) rgb {
			if q.z < -6 || q.x > 13 && q.z < 3 {
				return pale
			}
			// Rosettes: a dark broken ring around a warmer middle. Unrolling
			// the flank keeps them round from the side and from above.
			x, y := q.x/7.2, math.Atan2(q.y, q.z+3)*10/7.2
			row := math.Floor(y)
			x += .5 * math.Mod(math.Abs(row), 2)
			a, b := x-math.Floor(x)-.5, y-row-.5
			r := math.Hypot(a, b)
			if r < .19 {
				return gold
			}
			if r < .37 && math.Abs(math.Remainder(math.Atan2(b, a)-row*1.3-math.Floor(x), tau)) > .55 {
				return spot
			}
			return fur
		},
		Leg: func(front bool, z float64) rgb {
			if z > 1 && stripe(z-4.4, 4.2, .85) {
				return spot
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			switch {
			case nose(f, s, u):
				return 0xc4655a
			case smile(f, s, u):
				return spot
			case f > .4 && sq(s/.42)+sq((u+.46)/.24) < 1:
				return pale
			case brow(f, s, u):
				return spot
			}
			return fur
		},
		Head: func(h head) { h.ears(.90, h.paint(fur), h.paint(0xf3c4a0)) },
		Tail: func(b rig, m *motion) {
			o, k := b.paint(fur), b.paint(spot)
			b.catTail(m, .96, func(u float64) float64 { return 3.7 - 1.4*u }, func(u float64) uint8 {
				if u > .84 || u > .15 && stripe(u, .19, .042) {
					return k
				}
				return o
			})
		}}
}
