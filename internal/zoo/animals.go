package zoo

import "math"

var gold, cream, dark = rgb(0xf2bd30), rgb(0xfffdf6), rgb(0x0a090b)

func stripe(x, period, width float64) bool {
	return math.Abs(math.Remainder(x, period)) < width
}

// Animals lists every companion in display order. Preferences store the
// position, so add new ones at the end.
var Animals = []*Animal{
	dog(), fox(), rabbit(), bear(), panda(), koala(),
	tiger(), lion(), monkey(), raccoon(), redPanda(), squirrel(),
	mouse(), hamster(), hedgehog(), pig(), cow(), sheep(),
	deer(), giraffe(), zebra(), elephant(), capybara(), axolotl(),
	penguin(), duck(), hen(), owl(), frog(), turtle(),
	siamese(), calico(), tuxedo(), silverTabby(), persian(), scottishFold(), sphynx(), bengal(),
}

func dog() *Animal { // beagle
	tan, white, saddle, ear := rgb(0xd9924a), rgb(0xfff3e0), rgb(0x3a2a26), rgb(0x9a5a2c)
	return &Animal{Name: "Dog", Fur: tan, Eyes: Eyes{Ring: cream, Pupil: 0x2a1812, Up: .05},
		Coat: func(q vec) rgb {
			if q.x > 9 && q.z < 9 || q.z < -5 {
				return white
			}
			if q.x < 6 && q.z > 1.5+.25*q.x {
				return saddle
			}
			return tan
		},
		Leg: func(front bool, z float64) rgb {
			if z < 5 || front {
				return white
			}
			return tan
		},
		Face: func(f, s, u float64) rgb {
			if math.Abs(s) < .13+.10*math.Max(0, u-.3) && u > -.2 {
				return white
			}
			return tan
		},
		Head: func(h head) {
			h.snout(.80, -.30, .44, .42, .33, h.paint(white), 1.20, -.14, .17, .12, h.paint(dark))
			h.flop(.80, .56, .92, .34, h.paint(ear))
		},
		Tail: func(b rig, m *motion) {
			t, w := b.paint(tan), b.paint(white)
			b.catTail(m, .72, func(u float64) float64 { return 3.5 - 1.3*u }, func(u float64) uint8 {
				if u > .62 {
					return w
				}
				return t
			})
		}}
}

func fox() *Animal {
	red, white, sock := rgb(0xe9632a), rgb(0xfff4e6), rgb(0x3b2220)
	return &Animal{Name: "Fox", Fur: red, Eyes: Eyes{Ring: gold, Pupil: 0x20110d, Up: .10},
		Coat: func(q vec) rgb {
			if q.x > 11 && q.z < 8 {
				return white
			}
			return red
		},
		Leg: func(front bool, z float64) rgb {
			if z < 6.5 {
				return sock
			}
			return red
		},
		Face: func(f, s, u float64) rgb {
			if u < -.10+.55*(math.Abs(s)-.45) && math.Abs(s) > .16 {
				return white
			}
			return red
		},
		Head: func(h head) {
			skin := h.shader(h.R, func(q vec) rgb {
				if q.z < -.30 {
					return white
				}
				return red
			})
			for i := 0; i <= 20; i++ {
				t := float64(i) / 20
				h.b(.62+.70*t, 0, -.26-.06*t, .40-.24*t, skin)
			}
			h.e(1.44, 0, -.27, .10, .13, .10, h.paint(dark))
			h.point(vec{-.08, .50, .55}, vec{-.14, .20, .82}, .43, h.soft(red), h.paint(sock))
		},
		Tail: func(b rig, m *motion) {
			r, w := b.paint(red), b.paint(white)
			b.brush(m, 6.2, 4, func(u float64) uint8 {
				if u > .70 {
					return w
				}
				return r
			})
		}}
}

func rabbit() *Animal {
	fur, belly, pink := rgb(0xcfb294), rgb(0xfff4e4), rgb(0xf4a5a8)
	return &Animal{Name: "Rabbit", Fur: fur, Build: Build{Above: 1, Len: .84}, Eyes: Eyes{Ring: cream, Pupil: 0x3a1d1d},
		Coat: func(q vec) rgb {
			if q.x > 8 && q.z < 6 {
				return belly
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			if f > .5 && u < -.30 && math.Abs(s) < .44 {
				return belly
			}
			return fur
		},
		Head: func(h head) {
			o, in, w := h.soft(fur), h.paint(pink), h.paint(belly)
			both(func(d float64) { h.e(.86, d*.14, -.36, .22, .19, .16, w) })
			h.e(1.04, 0, -.22, .09, .10, .075, h.paint(0xe9797f))
			both(func(d float64) {
				lag := .10 * math.Sin(h.t+d*.4)
				for i := 0; i <= 40; i++ {
					t := float64(i) / 40
					k := h.fold * 1.9
					p := vec{-.05 - (.22+.95*k)*t*t + lag*t*t, d * (.34 + .24*t + .10*k*t), .72 + 1.42*t - .85*k*t*t}
					w := .23 + .11*math.Sin(math.Pi*math.Pow(t, 1.15)) - .10*t
					h.b(p.x, p.y, p.z, w, o)
					if t > .12 && t < .88 {
						h.ball(p.mul(h.R).add(vec{w * h.R * .60, 0, .5}), w*h.R*.56, in)
					}
				}
			})
		},
		Tail: func(b rig, m *motion) { b.ball(m.rump.add(vec{-10.5, 0, 3}), 5.6, b.paint(belly)) }}
}

func bear() *Animal {
	fur, light := rgb(0x8a5636), rgb(0xd3a474)
	return &Animal{Name: "Bear", Fur: fur, Build: Build{Above: 2, Fat: 1.14, LegW: 1.2, HeadR: 1.02}, Eyes: Eyes{Ring: 0xf6cf86, Pupil: 0x1d100b, Up: .05},
		Leg: func(front bool, z float64) rgb {
			if z < 1.5 {
				return 0x6f432a
			}
			return fur
		},
		Head: func(h head) {
			h.snout(.80, -.30, .40, .42, .34, h.paint(light), 1.16, -.14, .18, .12, h.paint(dark))
			h.round(.72, .74, .36, .20, h.soft(fur), h.paint(light), .60)
		},
		Tail: func(b rig, m *motion) { b.ball(m.rump.add(vec{-12, 0, 4}), 3.8, b.paint(fur)) }}
}

func panda() *Animal {
	white, black := rgb(0xf7f0e2), rgb(0x16151a)
	return &Animal{Name: "Panda", Fur: white, Build: Build{Above: 2, Fat: 1.14, LegW: 1.2, HeadR: 1.04}, Eyes: Eyes{Ring: cream, Pupil: 0x16151a, Up: .04, Size: .82, Gap: 1.06},
		Coat: func(q vec) rgb {
			if q.x > 3 && q.x < 14 {
				return black
			}
			return white
		},
		Leg: func(front bool, z float64) rgb { return black },
		Face: func(f, s, u float64) rgb {
			a, b := math.Abs(s)*.893-f*.45*1.06, u
			x, y := a*.80+b*.60, b*.80-a*.60
			if f > .2 && x*x/.105+y*y/.17 < 1 {
				return black
			}
			return white
		},
		Head: func(h head) {
			h.snout(.84, -.34, .30, .34, .26, h.paint(white), 1.10, -.22, .15, .10, h.paint(black))
			h.round(.72, .74, .37, .22, h.paint(black), 0, 0)
		},
		Tail: func(b rig, m *motion) { b.ball(m.rump.add(vec{-12, 0, 3}), 4, b.paint(white)) }}
}

func koala() *Animal {
	fur, pale, nose := rgb(0x98a2ad), rgb(0xe9e6e4), rgb(0x2b2a33)
	return &Animal{Name: "Koala", Fur: fur, Build: Build{Len: .88, Fat: 1.08, LegW: 1.1}, Eyes: Eyes{Ring: gold, Pupil: 0x17161b, Up: .03, Gap: 1.16, Size: .90},
		Coat: func(q vec) rgb {
			if q.x > 9 && q.z < 7 {
				return pale
			}
			return fur
		},
		Head: func(h head) {
			h.e(.97, 0, -.10, .22, .20, .32, h.paint(nose))
			o, in := h.soft(fur), h.paint(pale)
			h.round(1.02, .46, .56, .24, o, in, .62)
			both(func(d float64) { // shaggy edge
				for i := 0; i < 7; i++ {
					a := -.9 + float64(i)*.42
					h.b(-.12-.15*h.fold, d*(1.02+.50*math.Cos(a)), .46-.10*h.fold+.50*math.Sin(a), .14, o)
				}
			})
		}}
}

func tiger() *Animal {
	fur, white, black := rgb(0xf4952b), rgb(0xfff3df), rgb(0x1d1413)
	return &Animal{Name: "Tiger", Fur: fur, Build: Build{Above: 1, Fat: 1.06, LegW: 1.12, HeadR: 1.02}, Eyes: Eyes{Ring: gold, Pupil: black, Up: .06},
		Coat: func(q vec) rgb {
			if q.z < -6 || q.x > 12 && q.z < 5 {
				return white
			}
			if stripe(q.x+1.4*math.Sin(q.z*.5)+.12*math.Abs(q.y), 6.4, .95+.085*(q.z+6)) {
				return black
			}
			return fur
		},
		Leg: func(front bool, z float64) rgb {
			if z > 1.5 && stripe(z-5, 4.6, .8) {
				return black
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			if u < -.16 && d > .30 {
				if d > .70 && stripe(u+.34, .30, .045) {
					return black
				}
				return white
			}
			if u > .36 && f > .1 && (d < .055 && u < .86 || within((d-.27)*1.0, (u-.60)*.32, .060)) {
				return black
			}
			if d > .82 && stripe(u-.10, .30, .055) {
				return black
			}
			if u > .20 && u < .36 && within(d-.36, (u-.34)*2.2, .16) && f > .3 {
				return white
			}
			return fur
		},
		Head: func(h head) {
			h.snout(.84, -.31, .34, .38, .27, h.paint(white), 1.14, -.16, .14, .10, h.paint(0xe0707a))
			h.round(.66, .78, .33, .20, h.paint(black), h.paint(white), .55)
		},
		Tail: func(b rig, m *motion) {
			o, k := b.paint(fur), b.paint(black)
			b.catTail(m, 1, func(u float64) float64 { return 3.7 - 1.2*u }, func(u float64) uint8 {
				if u > .90 || u > .2 && stripe(u, .16, .035) {
					return k
				}
				return o
			})
		}}
}

func lion() *Animal {
	fur, mane, pale := rgb(0xefb24a), rgb(0xa0531f), rgb(0xffe6b8)
	return &Animal{Name: "Lion", Fur: fur, Build: Build{Fat: 1.02, LegW: 1.1, HeadR: .92, HeadX: 1.5, HeadZ: 1}, Eyes: Eyes{Ring: cream, Pupil: 0x2e160c, Up: .07},
		Head: func(h head) {
			h.snout(.84, -.31, .36, .40, .29, h.paint(pale), 1.17, -.15, .16, .11, h.paint(0x5a2a1c))
			m1, m2 := h.paint(mane), h.soft(mane)
			for i := 0; i < 15; i++ {
				a := float64(i)*tau/15 + .1
				s, c := math.Sincos(a)
				w := .40 + .03*math.Sin(h.t+a*3)
				h.b(-.26, c*1.02, s*1.02-.04, w, m1)
				h.b(-.62, c*.84, s*.84-.10, w+.10, m1)
			}
			h.b(-.42, 0, -.06, 1.04, m2)
			h.round(.62, .82, .26, .18, h.paint(fur), h.paint(pale), .55)
		},
		Tail: func(b rig, m *motion) {
			o, k := b.paint(fur), b.paint(mane)
			b.catTail(m, .92, func(u float64) float64 {
				if u > .80 {
					return 1.9 + 3.4*math.Sin(math.Pi*(u-.80)/.24)
				}
				return 2.6 - .8*u
			}, func(u float64) uint8 {
				if u > .80 {
					return k
				}
				return o
			})
		}}
}

func monkey() *Animal {
	fur, skin := rgb(0x7b4a2d), rgb(0xf3c596)
	return &Animal{Name: "Monkey", Fur: fur, Build: Build{Len: .90, Fat: .92, LegW: .9}, Eyes: Eyes{Ring: cream, Pupil: 0x24120b, Up: .02, Gap: .84},
		Coat: func(q vec) rgb {
			if q.x > 9 && math.Abs(q.y) < 6 && q.z < 6 {
				return skin
			}
			return fur
		},
		Leg: func(front bool, z float64) rgb {
			if z < 3.4 {
				return skin
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			if f > .1 && (within(d-.30, u-.10, .40) || within(s*.72, u+.36, .44)) {
				return skin
			}
			return fur
		},
		Head: func(h head) {
			h.e(.80, 0, -.38, .34, .44, .27, h.paint(skin))
			n := h.paint(0x8c5636)
			both(func(d float64) { h.b(1.10, d*.07, -.25, .042, n) })
			h.round(1.04, .08, .34, .16, h.paint(fur), h.paint(skin), .66)
			t := h.soft(fur)
			for i := 0; i < 5; i++ {
				h.b(-.02-.02*float64(i), .07*float64(i-2), .98+.10*math.Cos(float64(i-2)), .13, t)
			}
		},
		Tail: func(b rig, m *motion) {
			id := b.paint(fur)
			if m.sleeping || m.sprint {
				b.catTail(m, 1.05, func(u float64) float64 { return 2.6 - .7*u }, only(id))
				return
			}
			a0 := m.rump.add(vec{-7, 0, 2})
			end := vec{-31, 0, 36}
			b.tube(a0, a0.add(vec{-16, 0, -4}), vec{-41, 3 * m.sn, 18}, end, func(u float64) float64 { return 2.7 - .4*u }, only(id))
			for i := 0; i <= 60; i++ { // the curl
				u := float64(i) / 60
				s, c := math.Sincos(2.75 - u*4.9)
				w := 6.2 * (1 - .45*u)
				b.ball(end.add(vec{5.7 + c*w, 2 * m.sn * u, s*w - 2.4}), 2.3-.5*u, id)
			}
		}}
}

func raccoon() *Animal {
	fur, mask, pale := rgb(0x8f9199), rgb(0x25242b), rgb(0xf4efe8)
	return &Animal{Name: "Raccoon", Fur: fur, Build: Build{Fat: 1.05}, Eyes: Eyes{Ring: gold, Pupil: 0x0c0b0e, Up: .06},
		Leg: func(front bool, z float64) rgb {
			if z < 5 {
				return mask
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			c := .06 - .34*(d-.35)
			if f > -.1 && d > .10 && u > c-.27 && u < c+.27 {
				return mask
			}
			if f > -.1 && (d > .14 && u >= c+.27 && u < c+.44 || u <= c-.27 && u > c-.62) {
				return pale
			}
			if d <= .10 && f > .2 {
				return 0x5d5e66
			}
			return fur
		},
		Head: func(h head) {
			for i := 0; i <= 14; i++ {
				t := float64(i) / 14
				h.b(.70+.44*t, 0, -.30, .36-.13*t, h.soft(pale))
			}
			h.e(1.35, 0, -.24, .10, .14, .11, h.paint(dark))
			h.point(vec{-.08, .56, .60}, vec{-.06, .16, .42}, .36, h.soft(fur), h.paint(pale))
		},
		Tail: func(b rig, m *motion) {
			g, k := b.paint(fur), b.paint(mask)
			b.brush(m, 5.4, 9, func(u float64) uint8 {
				if u > .88 || stripe(u-.02, .22, .055) {
					return k
				}
				return g
			})
		}}
}

func redPanda() *Animal {
	fur, black, pale := rgb(0xc8502a), rgb(0x2d1a19), rgb(0xfff0dc)
	return &Animal{Name: "Red panda", Fur: fur, Build: Build{Fat: 1.06, LegW: 1.08}, Eyes: Eyes{Ring: gold, Pupil: 0x160b0a, Up: .03},
		Coat: func(q vec) rgb {
			if q.z < -3 || q.x > 11 && q.z < 6 {
				return black
			}
			return fur
		},
		Leg: func(front bool, z float64) rgb { return black },
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			if within(d-.36, (u-.44)*1.5, .16) && f > .2 {
				return pale
			}
			if u < -.12 && d > .52 {
				return pale
			}
			return fur
		},
		Head: func(h head) {
			h.snout(.82, -.33, .34, .37, .27, h.paint(pale), 1.12, -.18, .15, .11, h.paint(dark))
			h.point(vec{-.08, .60, .54}, vec{-.02, .30, .46}, .40, h.paint(pale), h.paint(fur))
		},
		Tail: func(b rig, m *motion) {
			g, k := b.paint(fur), b.paint(0xf0a262)
			b.brush(m, 6.4, 8, func(u float64) uint8 {
				if u < .9 && stripe(u-.02, .20, .034) {
					return k
				}
				return g
			})
		}}
}

func squirrel() *Animal {
	fur, belly := rgb(0xb9622c), rgb(0xffe9cf)
	return &Animal{Name: "Squirrel", Fur: fur, Build: Build{Len: .80, Fat: .92, LegW: .88}, Eyes: Eyes{Ring: cream, Pupil: 0x28120a},
		Coat: func(q vec) rgb {
			if q.x > 7 && q.z < 6 {
				return belly
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			if u < -.26 && f > .1 {
				return belly
			}
			return fur
		},
		Head: func(h head) {
			w := h.paint(belly)
			both(func(d float64) { h.e(.86, d*.13, -.36, .20, .18, .16, w) })
			h.e(1.04, 0, -.23, .09, .10, .08, h.paint(0x4a2316))
			h.point(vec{-.06, .50, .62}, vec{-.12, .10, .66}, .26, h.soft(fur), h.paint(0xf0a878))
		},
		Tail: func(b rig, m *motion) {
			id, tip := b.paint(0xa8541f), b.paint(0xe08a48)
			a0 := m.rump.add(vec{-7, 0, 0})
			if !m.sprint && !m.sleeping { // up the back, then the tip curls away
				y := 2.5 * math.Sin(m.t-.8)
				end := a0.add(vec{-12, y * .5, 29})
				b.tube(a0, a0.add(vec{-18, 0, -3}), a0.add(vec{-15, 0, 16}), end, func(u float64) float64 { return 3.6 + 5.2*smooth(u*1.5) }, only(id))
				for i := 0; i <= 120; i++ {
					u := float64(i) / 120
					s, c := math.Sincos(u * 4.1)
					w := 9.6 * (1 - .34*u)
					p := id
					if u > .62 {
						p = tip
					}
					b.ball(end.add(vec{-9.6 + c*w, y * (.5 + .5*u), s * w}), 8.8-4.6*u, p)
				}
				return
			}
			var b0, c, e vec
			if m.sprint {
				b0, c, e = a0.add(vec{-16, 0, 6}), a0.add(vec{-24, 3 * m.sn, 12}), a0.add(vec{-36, 4 * m.sn, 12 + 4*m.cs})
			}
			if m.sleeping {
				b0, c, e = a0.add(vec{-20, 4, 2}), a0.add(vec{-14, 16, 14}), vec{6, 15, 12 + m.sn*.6}
			}
			b.tube(a0, b0, c, e, func(u float64) float64 {
				return 3.4 + 6.6*math.Pow(math.Sin(math.Pi*(.06+.86*u)), .8)
			}, func(u float64) uint8 {
				if u > .86 {
					return tip
				}
				return id
			})
		}}
}

func mouse() *Animal {
	fur, belly, pink := rgb(0xa3a6b4), rgb(0xf3eff0), rgb(0xf5a6b2)
	return &Animal{Name: "Mouse", Fur: fur, Build: Build{Len: .78, Fat: .86, LegW: .74, HeadR: .96, Hoof: pink}, Eyes: Eyes{Ring: cream, Pupil: 0x1c1b22, Up: .02, Size: .94},
		Coat: func(q vec) rgb {
			if q.x > 7 && q.z < 5 {
				return belly
			}
			return fur
		},
		Head: func(h head) {
			skin := h.paint(fur)
			for i := 0; i <= 14; i++ {
				t := float64(i) / 14
				h.b(.62+.56*t, 0, -.30, .36-.20*t, skin)
			}
			h.b(1.36, 0, -.29, .11, h.paint(0xe8687c))
			h.round(.92, .80, .62, .16, h.paint(fur), h.paint(pink), .72)
		},
		Tail: func(b rig, m *motion) {
			b.catTail(m, .98, func(u float64) float64 { return 1.7 - .8*u }, only(b.paint(pink)))
		}}
}

func hamster() *Animal {
	fur, belly := rgb(0xeba556), rgb(0xfff2de)
	return &Animal{Name: "Hamster", Fur: fur, Build: Build{Len: .70, Fat: 1.16, LegW: .72, HeadR: 1.04, HeadZ: -5.5, HeadX: -1, Leg: -2.5, Hoof: 0xf7b9ae}, Eyes: Eyes{Ring: cream, Pupil: 0x2a140c, Up: .04, Gap: 1.04},
		Coat: func(q vec) rgb {
			if q.z < -1.5 || q.x > 9 {
				return belly
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			if u < -.14 || math.Abs(s) < .11 && f > 0 {
				return belly
			}
			return fur
		},
		Head: func(h head) {
			c := h.soft(belly)
			both(func(d float64) { h.b(.38, d*.62, -.42, .46, c) })
			w := h.paint(belly)
			both(func(d float64) { h.e(.92, d*.12, -.30, .18, .16, .14, w) })
			h.e(1.08, 0, -.19, .08, .09, .07, h.paint(0xe8687c))
			h.round(.72, .74, .27, .15, h.soft(fur), h.paint(0xf5a99c), .66)
		},
		Tail: func(b rig, m *motion) { b.ball(m.rump.add(vec{-12, 0, 0}), 2.4, b.paint(0xf7b9ae)) }}
}

func hedgehog() *Animal {
	spine, tip, skin := rgb(0x5d4033), rgb(0x8d6750), rgb(0xf3d3a6)
	return &Animal{Name: "Hedgehog", Fur: skin, Build: Build{Len: .80, Fat: 1.06, LegW: .74, HeadR: .92, HeadZ: -6, Leg: -2, Hoof: 0xd59a72}, Eyes: Eyes{Ring: cream, Pupil: 0x24150f, Up: .02},
		Head: func(h head) {
			s := h.soft(skin)
			for i := 0; i <= 16; i++ {
				t := float64(i) / 16
				h.b(.60+.72*t, 0, -.24+.04*t, .40-.25*t, s)
			}
			h.b(1.46, 0, -.17, .14, h.paint(dark))
			both(func(d float64) {
				e := h.in(.26-.1*h.fold, d*.80, .50)
				e.rig = e.yaw(d * .5)
				e.e(0, 0, 0, .12, .24, .24, h.paint(skin))
				e.e(.08, 0, 0, .08, .15, .15, h.paint(0xd59a72))
			})
			a, b := h.paint(spine), h.paint(tip)
			for i := 0; i < 70; i++ { // brow of spines
				z := 1 - 2*(float64(i)+.5)/70
				w := math.Sqrt(1 - z*z)
				sn, cs := math.Sincos(float64(i) * 2.39996)
				p := vec{w * cs, w * sn, z}
				if p.x > .46-.55*p.z || p.z < -.35 {
					continue
				}
				spike(h.rig, p.mul(h.R*.96), p.add(vec{-.35, 0, .1}), 5.6, 2.5, a, b)
			}
		},
		Torso: func(r rig, m *motion) {
			a, b := r.paint(spine), r.paint(tip)
			c := blend(m.rump, m.chest, .42).add(vec{-1, 0, 2})
			r.egg(c, 16.5, 12.6, 12.2, a)
			for i := 0; i < 190; i++ {
				z := 1 - 2*(float64(i)+.5)/190
				w := math.Sqrt(1 - z*z)
				sn, cs := math.Sincos(float64(i) * 2.39996)
				p := vec{w * cs, w * sn, z}
				if p.z < -.45 {
					continue
				}
				spike(r, c.add(vec{p.x * 16, p.y * 12.2, p.z * 11.8}), p.add(vec{-.55, 0, .15}), 6.2, 2.7, a, b)
			}
		}}
}

func spike(r rig, at, dir vec, long, w float64, a, b uint8) {
	dir = dir.mul(1 / math.Sqrt(dir.dot(dir)))
	for i := 0; i <= 12; i++ {
		t := float64(i) / 12
		id := a
		if t > .52 {
			id = b
		}
		r.ball(at.add(dir.mul(long*t)), w*(1-.86*t), id)
	}
}

func pig() *Animal {
	pink, deep := rgb(0xf6a5b0), rgb(0xe77c8d)
	return &Animal{Name: "Pig", Fur: pink, Build: Build{Fat: 1.18, LegW: .98, Hoof: 0xb35a6b, Leg: -1}, Eyes: Eyes{Ring: cream, Pupil: 0x3b1a22, Up: .09, Gap: 1.08},
		Head: func(h head) {
			h.e(.86, 0, -.24, .38, .34, .28, h.paint(deep))
			n := h.paint(0xa8475a)
			both(func(d float64) { h.e(1.215, d*.12, -.19, .05, .060, .095, n) })
			o, in := h.paint(pink), h.paint(deep)
			both(func(d float64) {
				for i := 0; i <= 24; i++ { // ears fold over at the tip
					t := float64(i) / 24
					p := vec{-.10 + .52*t*t, d * (.56 + .24*t + .3*h.fold*t), .74 + .74*t - .52*t*t}
					w := .36 * (1 - .80*t)
					h.b(p.x, p.y, p.z, w, o)
					if t > .15 && t < .86 {
						h.b(p.x+w*.50, p.y-d*.02, p.z-.02, w*.64, in)
					}
				}
			})
		},
		Tail: func(b rig, m *motion) {
			id := b.paint(deep)
			a0 := m.rump.add(vec{-11.5, 0, 5})
			for i := 0; i <= 90; i++ {
				u := float64(i) / 90
				s, c := math.Sincos(u*tau*1.6 + m.sn*.4)
				b.ball(a0.add(vec{-8.5 * u, 3.4 * s * math.Min(1, u*3), 3.4*(1-c)*.9 + 2*u}), 1.65-.5*u, id)
			}
		}}
}

func cow() *Animal {
	white, black, pink := rgb(0xfbf3e6), rgb(0x2a2526), rgb(0xf3aeb0)
	return &Animal{Name: "Cow", Fur: white, Build: Build{Above: 3, Fat: 1.12, Len: 1.06, LegW: 1.02, Hoof: 0x4a3b3a, Leg: 1}, Eyes: Eyes{Ring: gold, Pupil: 0x141112, Up: .13, Gap: 1.10},
		Coat: func(q vec) rgb {
			for _, p := range [...][4]float64{{-10, 8, 5, 7.5}, {5, 8, 7, 6.2}, {-3, -9, 4, 7}, {-19, -2, 4, 6}, {9, -8, 6, 5}, {-1, 10, -6, 4.2}} {
				d := vec{q.x - p[0], (q.y - p[1]) * .8, q.z - p[2]}
				if d.dot(d) < p[3]*p[3] {
					return black
				}
			}
			return white
		},
		Leg: func(front bool, z float64) rgb { return white },
		Face: func(f, s, u float64) rgb {
			if math.Abs(s) > .15+.12*math.Max(0, -u) && u > -.5 {
				return black
			}
			return white
		},
		Head: func(h head) {
			h.e(.76, 0, -.34, .44, .50, .34, h.paint(pink))
			n := h.paint(0xb9626b)
			both(func(d float64) { h.e(1.13, d*.20, -.24, .07, .065, .075, n) })
			h.leaf(.86, .42, .34, .20, .22, h.paint(black), h.paint(pink))
			horn := h.paint(0xe5c795)
			both(func(d float64) {
				h.l(vec{-.05, d * .46, .84}, vec{-.05, d * .84, .94}, vec{.02, d * .76, 1.30}, .15, .055, horn)
			})
		},
		Tail: func(b rig, m *motion) { b.tuft(m, 1.5, 1.05, 3, b.paint(white), b.paint(black)) }}
}

func sheep() *Animal {
	wool, face := rgb(0xf5e9d3), rgb(0x514449)
	return &Animal{Name: "Sheep", Fur: wool, Build: Build{Above: 8, Fat: 1.0, LegW: .80, HeadR: .92, Leg: 1, HeadX: 3}, Eyes: Eyes{Ring: gold, Pupil: 0x171214, Up: .02},
		Leg:  func(front bool, z float64) rgb { return face },
		Face: func(f, s, u float64) rgb { return face },
		Head: func(h head) {
			h.e(.74, 0, -.32, .40, .38, .32, h.paint(0x65565b))
			h.leaf(.88, .20, .33, .19, .34, h.paint(face), h.paint(0xd99a98))
			a := h.paint(wool)
			for _, p := range [...][4]float64{{.30, 0, .92, .40}, {.16, .40, .86, .38}, {.16, -.40, .86, .38}, {-.28, .22, 1.00, .42}, {-.28, -.30, .98, .42}, {-.40, .66, .62, .42}, {-.40, -.66, .62, .42}, {-.70, 0, .72, .46}, {-.72, .50, .16, .46}, {-.72, -.50, .16, .46}} {
				h.b(p[0], p[1], p[2], p[3], a)
			}
		},
		Torso: func(r rig, m *motion) {
			a := [3]uint8{r.paint(wool), r.paint(wool), r.paint(wool)}
			c := blend(m.rump, m.chest, .5).add(vec{0, 0, 1.5})
			for i := 0; i < 62; i++ {
				z := 1 - 2*(float64(i)+.5)/62
				w := math.Sqrt(1 - z*z)
				sn, cs := math.Sincos(float64(i) * 2.39996)
				if z < -.62 {
					continue
				}
				r.ball(c.add(vec{w * cs * 17, w * sn * 10.6, z * 10.4}), 5.5, a[i%3])
			}
		},
		Tail: func(b rig, m *motion) { b.ball(m.rump.add(vec{-13.5, 0, 3}), 4.8, b.paint(wool)) }}
}

func deer() *Animal {
	fur, pale, horn := rgb(0xc07a41), rgb(0xfff0da), rgb(0x7a5335)
	return &Animal{Name: "Deer", Fur: fur, Build: Build{Above: 13, Fat: .92, LegW: .74, Leg: 6, HeadR: .94, NeckW: .76, Neck: 3, HeadX: 1, Hoof: 0x3e2a22}, Eyes: Eyes{Ring: cream, Pupil: 0x23130c, Up: .09, Gap: 1.10},
		Coat: func(q vec) rgb {
			if q.z < -5 || q.x > 10 && q.z < 4 {
				return pale
			}
			if q.x < 9 && q.z > -1 {
				a := math.Remainder(q.x+3*math.Floor(q.z/4.4+.5), 6.2)
				b := math.Remainder(q.z, 4.4)
				if within(a, b, 1.25) {
					return pale
				}
			}
			return fur
		},
		Head: func(h head) {
			skin := h.shader(h.R, func(q vec) rgb {
				if q.x > 1.02 || q.z < -.40 {
					return pale
				}
				return fur
			})
			for i := 0; i <= 18; i++ {
				t := float64(i) / 18
				h.b(.58+.58*t, 0, -.28-.04*t, .42-.16*t, skin)
			}
			h.e(1.40, 0, -.24, .10, .15, .11, h.paint(dark))
			h.leaf(.80, .52, .38, .19, -.22, h.paint(fur), h.paint(pale))
			id := h.paint(horn)
			both(func(d float64) {
				a, b, c := vec{-.12, d * .34, .84}, vec{-.34, d * .92, 1.24}, vec{-.02, d * .84, 1.98}
				h.l(a, b, c, .105, .06, id)
				h.l(vec{-.20, d * .60, 1.18}, vec{.10, d * .56, 1.30}, vec{.16, d * .42, 1.60}, .075, .05, id)
				h.l(vec{-.19, d * .80, 1.50}, vec{-.30, d * 1.10, 1.58}, vec{-.24, d * 1.22, 1.88}, .07, .05, id)
			})
		},
		Tail: func(b rig, m *motion) {
			b.limb(m.rump.add(vec{-8, 0, 4}), m.rump.add(vec{-13, 0, 6}), m.rump.add(vec{-14, m.sn, 10}), 3.4, 2, b.paint(pale))
		}}
}

func giraffe() *Animal {
	fur, patch, pale := rgb(0xf6c75f), rgb(0xb5672d), rgb(0xffeecb)
	return &Animal{Name: "Giraffe", Fur: fur, Build: Build{Above: 41, Len: .92, Fat: .92, LegW: .76, Leg: 8, HeadR: .82, NeckW: .56, Neck: 29, HeadX: 4, Hoof: 0x6b4028}, Eyes: Eyes{Ring: cream, Pupil: 0x2b170d, Up: .12, Gap: 1.08},
		Coat: func(q vec) rgb {
			if q.z < -6.5 {
				return pale
			}
			if tiles(q.x+q.y*.9, q.z-q.y*.25, 7.2) > 1.45 {
				return patch
			}
			return fur
		},
		Leg: func(front bool, z float64) rgb {
			if z < 8 {
				return pale
			}
			return fur
		},
		Face: func(f, s, u float64) rgb {
			if math.Abs(s) > .84 && u < .2 || f < -.45 {
				return patch
			}
			return fur
		},
		Head: func(h head) {
			skin := h.paint(pale)
			for i := 0; i <= 18; i++ {
				t := float64(i) / 18
				h.b(.56+.66*t, 0, -.30-.06*t, .42-.08*t, skin)
			}
			n := h.paint(0x8c5636)
			both(func(d float64) { h.b(1.50, d*.15, -.24, .055, n) })
			h.leaf(.80, .52, .34, .16, -.05, h.paint(fur), h.paint(0xf2a58a))
			id, tip := h.paint(fur), h.paint(0x5b3420)
			both(func(d float64) {
				h.l(vec{-.10, d * .30, .86}, vec{-.14, d * .34, 1.10}, vec{-.16, d * .36, 1.36}, .10, .09, id)
				h.b(-.16, d*.36, 1.46, .17, tip)
			})
		},
		Torso: func(r rig, m *motion) { // short mane down the neck
			id := r.paint(patch)
			for i := 0; i <= 26; i++ {
				t := float64(i) / 26
				p := blend(m.chest, m.skull, t)
				r.ball(p.add(vec{-7.4 + .6*t, 0, 2.5}), 2.3, id)
			}
		},
		Tail: func(b rig, m *motion) { b.tuft(m, 1.3, 1.0, 2.7, b.paint(fur), b.paint(0x5b3420)) }}
}

func zebra() *Animal {
	white, black := rgb(0xf8f1e6), rgb(0x211d21)
	return &Animal{Name: "Zebra", Fur: white, Build: Build{Above: 19, Fat: 1.0, LegW: .86, Leg: 4, HeadR: .94, NeckW: .82, Neck: 4, HeadX: 2, Hoof: black}, Eyes: Eyes{Ring: gold, Pupil: 0x141114, Up: .11, Gap: 1.10},
		Coat: func(q vec) rgb {
			if stripe(q.x+.28*q.z+1.0*math.Sin(q.z*.36+q.y*.15), 6.8, 1.45) {
				return black
			}
			return white
		},
		Leg: func(front bool, z float64) rgb {
			if stripe(z-1.4, 5.2, 1.1) {
				return black
			}
			return white
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			if f > .1 && u > .40 && (d < .05 || within(d-.27, (u-.66)*.30, .062)) {
				return black
			}
			if d > .74 && stripe(u+.10, .36, .070) {
				return black
			}
			return white
		},
		Head: func(h head) {
			skin := h.shader(h.R, func(q vec) rgb {
				if q.x > .98 {
					return black
				}
				return white
			})
			for i := 0; i <= 20; i++ {
				t := float64(i) / 20
				h.b(.54+.62*t, 0, -.28-.10*t, .45-.10*t, skin)
			}
			n := h.paint(0x6a5f66)
			both(func(d float64) { h.b(1.46, d*.15, -.28, .055, n) })
			h.point(vec{-.12, .46, .74}, vec{-.06, .14, .56}, .23, h.paint(white), h.paint(0x3b3338))
			id := h.paint(black)
			for i := 0; i <= 16; i++ { // upright mane
				a := .35 + float64(i)/16*2.3
				h.b(math.Cos(a)*1.02, 0, math.Sin(a)*1.10, .19, id)
			}
		},
		Torso: func(r rig, m *motion) {
			id := r.paint(black)
			for i := 0; i <= 20; i++ {
				t := float64(i) / 20
				r.ball(blend(m.chest, m.skull, t).add(vec{-8.6 - 3*t, 0, 6 - 1.5*t}), 2.9, id)
			}
		},
		Tail: func(b rig, m *motion) { b.tuft(m, 1.4, 1.1, 3, b.paint(white), b.paint(black)) }}
}

func elephant() *Animal {
	fur, in := rgb(0x8ea4bb), rgb(0xe9b0b4)
	return &Animal{Name: "Elephant", Fur: fur, Build: Build{Ahead: 5, Above: 15, Fat: 1.22, LegW: 1.38, HeadR: 1.02, HeadX: 1}, Eyes: Eyes{Ring: cream, Pupil: 0x1d2430, Up: .08, Gap: 1.22, Size: .92},
		Leg: func(front bool, z float64) rgb {
			if z < -1.4 {
				return 0xe8e1d6
			}
			return fur
		},
		Head: func(h head) {
			skin := h.paint(fur)
			swing := .10 * h.sn
			lift := .55 * h.stretch
			if h.Action == Purr {
				lift = .45
			}
			p := [4]vec{{.70, 0, -.10}, {1.60, 0, -.12}, {1.36, swing, -1.30 + lift}, {2.10, swing * 1.6, -.52 + lift*1.6}}
			if h.sleeping {
				p = [4]vec{{.70, 0, -.14}, {1.30, 0, -.20}, {1.45, .12, -.80}, {1.92, .24, -.70}}
			}
			h.tube(p[0].mul(h.R), p[1].mul(h.R), p[2].mul(h.R), p[3].mul(h.R), func(u float64) float64 { return (.37 - .18*u) * h.R }, only(skin))
			tusk := h.paint(0xfff6e2)
			both(func(d float64) {
				h.l(vec{.70, d * .40, -.46}, vec{1.02, d * .48, -.72}, vec{1.24, d * .46, -.54}, .11, .05, tusk)
			})
			o, i := h.paint(fur), h.paint(in)
			both(func(d float64) {
				e := h.in(-.22, d*.80, .22)
				e.rig = e.yaw(-d * (.34 + .16*h.sn*.5 + .5*h.fold)).roll(-d * .12)
				e.e(0, d*.50, -.06, .13, .66, .80, o)
				e.e(.06, d*.52, -.08, .11, .48, .60, i)
			})
		},
		Tail: func(b rig, m *motion) { b.tuft(m, 1.4, .95, 2.3, b.paint(fur), b.paint(0x4c5a6c)) }}
}

func capybara() *Animal {
	fur, deep := rgb(0xac7645), rgb(0x744a2b)
	return &Animal{Name: "Capybara", Fur: fur, Build: Build{Fat: 1.20, Len: 1.0, LegW: .90, HeadR: .92, HeadX: 2, HeadZ: -1.5, Leg: -2, Hoof: deep}, Eyes: Eyes{Ring: 0xffe0a8, Pupil: 0x22130b, Up: .20, Gap: 1.24, Size: .84},
		Head: func(h head) {
			skin := h.shader(h.R, func(q vec) rgb {
				if q.x > 1.02 && q.z > -.62 {
					return deep
				}
				return fur
			})
			for i := 0; i <= 16; i++ {
				t := float64(i) / 16
				h.e(.42+.46*t, 0, -.28, .46, .60-.06*t, .52-.03*t, skin)
			}
			n := h.paint(0x3a2215)
			both(func(d float64) { h.e(1.32, d*.17, -.12, .05, .07, .06, n) })
			h.round(.62, .84, .20, .14, h.paint(deep), 0, 0)
			// A yuzu on the head, the capybara's usual bath-time hat.
			o := h.in(-.04, 0, 1.24)
			o.rig = o.nod(.10)
			o.e(0, 0, 0, .34, .34, .30, h.paint(0xf9a826))
			o.e(.05, .15, .31, .11, .20, .05, h.paint(0x4d9a4a))
			o.b(0, 0, .32, .05, h.paint(0x5b3420))
		}}
}

func axolotl() *Animal {
	skin, gill, pale := rgb(0xf8b4c6), rgb(0xe0527e), rgb(0xffdfe6)
	return &Animal{Name: "Axolotl", Fur: skin, Build: Build{Ahead: 2, Len: 1.0, Fat: .84, LegW: .66, HeadR: 1.02, HeadZ: -8, HeadX: 1, Leg: -2.5, Wide: 2}, Eyes: Eyes{Ring: cream, Pupil: 0x3b1826, Up: .02, Gap: 1.34, Size: .80},
		Coat: func(q vec) rgb {
			if q.z < -3 {
				return pale
			}
			return skin
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			if f > .3 && math.Abs(u+.30-.9*(s*s-.02)) < .026 && d < .30 { // the smile
				return 0xc4507a
			}
			if within(d-.72, (u+.24)*1.4, .12) && f > .1 {
				return 0xf58fae
			}
			return skin
		},
		Head: func(h head) {
			g, f := h.paint(gill), h.paint(0xf0799c)
			both(func(d float64) {
				for i := 0; i < 3; i++ { // three feathery gills a side
					k := float64(i)
					e := h.in(-.16, d*(.74+.04*k), .46-.30*k)
					e.rig = e.roll(d * (.92 - .62*k + .09*math.Sin(h.t+k*.9) - .5*h.fold)).yaw(-d * -.30)
					long := .52 - .05*math.Abs(k-1)*1.2
					e.e(0, d*long, 0, .09, long, .165, f)
					e.l(vec{.05, 0, 0}, vec{.06, d * long, 0}, vec{.05, d * long * 1.72, 0}, .085, .045, g)
				}
			})
		},
		Tail: func(b rig, m *motion) {
			id, fin := b.paint(skin), b.paint(0xf28fae)
			a0 := m.rump.add(vec{-6, 0, 1})
			b0, c, e := a0.add(vec{-9, 0, 1}), a0.add(vec{-17, 7 * m.sn, 0}), a0.add(vec{-29, 9 * math.Sin(m.t-.9), 3})
			if m.sleeping {
				b0, c, e = a0.add(vec{-13, 6, -1}), vec{-20, 20, 4}, vec{-2, 21, 4}
			}
			b.tube(a0, b0, c, e, func(u float64) float64 { return 6.4 - 5*u }, only(id))
			for i := 0; i <= 60; i++ {
				u := float64(i) / 60
				p := curve(a0, b0, c, e, u)
				w := 6.4 - 5*u + 5.4*math.Pow(math.Sin(math.Pi*math.Min(1, u*.94)), .8)
				for z := 0.; z <= w; z += .8 {
					b.ball(p.add(vec{0, 0, z}), 1.1, fin)
				}
			}
		}}
}

func penguin() *Animal {
	navy, white, orange := rgb(0x262b3b), rgb(0xfff8ec), rgb(0xf79a2b)
	return &Animal{Name: "Penguin", Fur: navy, Build: Build{Bird: true, Upright: true, Hoof: orange, HeadR: .92}, Eyes: Eyes{Ring: gold, Pupil: 0x12141c, Up: .04},
		Coat: func(q vec) rgb {
			if q.x > 1.2 && math.Abs(q.y) < 8.4 && q.z < 11 {
				return white
			}
			return navy
		},
		Face: func(f, s, u float64) rgb {
			d := math.Abs(s)
			if f > .1 && (within(d-.36, u+.02, .37) || u < -.22 && d < .60) {
				return white
			}
			return navy
		},
		Head: func(h head) {
			id := h.paint(orange)
			for i := 0; i <= 14; i++ {
				t := float64(i) / 14
				h.e(.88+.40*t, 0, -.20-.05*t, .14, .22*(1-.62*t), .13*(1-.45*t), id)
			}
		},
		Tail: func(b rig, m *motion) {
			b.limb(vec{-8, 0, -9}, vec{-12, 0, -11}, vec{-15, 0, -11}, 3, 1.4, b.paint(navy))
		}}
}

func duck() *Animal {
	yellow, orange := rgb(0xfbcb3a), rgb(0xf0822a)
	return &Animal{Name: "Duck", Fur: yellow, Build: Build{Above: 5, Bird: true, Hoof: orange, HeadX: 1}, Eyes: Eyes{Ring: cream, Pupil: 0x33200c, Up: .08},
		Leg: func(front bool, z float64) rgb { return 0xf0b225 },
		Head: func(h head) {
			id := h.paint(orange)
			for i := 0; i <= 16; i++ {
				t := float64(i) / 16
				h.e(.84+.46*t, 0, -.22+.05*t*t, .16, .27+.07*math.Sin(math.Pi*t), .125-.045*t, id)
			}
			n := h.paint(0xa8501a)
			both(func(d float64) { h.b(1.12, d*.10, -.10, .035, n) })
			f := h.soft(yellow)
			h.l(vec{-.02, 0, .92}, vec{-.10, 0, 1.18}, vec{-.32, .03, 1.22}, .12, .05, f)
			h.l(vec{-.10, 0, .92}, vec{-.22, 0, 1.08}, vec{-.46, .03, 1.04}, .12, .05, f)
		},
		Tail: func(b rig, m *motion) {
			b.limb(vec{-10, 0, 2}, vec{-16, 0, 4}, vec{-18.5, m.sn, 10}, 5.4, 1.6, m.coat)
		}}
}

func hen() *Animal {
	white, red, beak := rgb(0xf6e6cb), rgb(0xdc3f36), rgb(0xf5a623)
	return &Animal{Name: "Chicken", Fur: white, Build: Build{Above: 7, Bird: true, Hoof: beak, HeadR: .90, HeadZ: 1}, Eyes: Eyes{Ring: gold, Pupil: 0x26150e, Up: .06},
		Leg: func(front bool, z float64) rgb { return 0xe3c79c },
		Head: func(h head) {
			id := h.paint(beak)
			for i := 0; i <= 14; i++ {
				t := float64(i) / 14
				h.e(.86+.40*t, 0, -.12-.10*t, .14, .20*(1-.75*t), .17*(1-.70*t), id)
			}
			r := h.paint(red)
			both(func(d float64) { h.e(.94, d*.10, -.50, .10, .10, .20, r) })
			for _, p := range [...][3]float64{{.42, .98, .20}, {.14, 1.16, .25}, {-.18, 1.14, .24}, {-.46, .98, .19}} {
				h.e(p[0], 0, p[1], p[2], .11, p[2]*1.05, r)
			}
		},
		Tail: func(b rig, m *motion) {
			id, k := b.paint(white), b.paint(0xc98f55)
			for i, p := range [...]vec{{-20, 0, 9}, {-20.5, 0, 14}, {-18, 0, 18.5}} {
				c := id
				if i == 1 {
					c = k
				}
				b.limb(vec{-9, 0, 2 + float64(i)*1.6}, vec{-15, 0, 4 + 3*float64(i)}, p.add(vec{0, m.sn * .8, 0}), 5.6, 2.9, c)
			}
		}}
}

func owl() *Animal {
	brown, pale, deep := rgb(0x8c6242), rgb(0xf6dfbb), rgb(0x5f3f2b)
	return &Animal{Name: "Owl", Fur: brown, Build: Build{Bird: true, Upright: true, Hoof: 0xeba02f, HeadR: 1.06, HeadZ: -1.5}, Eyes: Eyes{Ring: gold, Pupil: 0x1c110b, Up: .03, Size: 1.24, Gap: 1.02},
		Coat: func(q vec) rgb {
			if q.x > 1.5 && math.Abs(q.y) < 8.2 && q.z < 9 {
				if row := math.Round(q.z / 4.2); math.Abs(q.z-row*4.2+.55*math.Abs(math.Remainder(q.y+2.4*row, 4.8))-.9) < .55 && q.z > -10 {
					return 0xb98658
				}
				return pale
			}
			return brown
		},
		Leg: func(front bool, z float64) rgb { return deep },
		Face: func(f, s, u float64) rgb {
			if f > .05 && within(math.Abs(s)-.40, u-.02, .43) {
				return pale
			}
			return brown
		},
		Head: func(h head) {
			id := h.paint(0xeba02f)
			for i := 0; i <= 12; i++ {
				t := float64(i) / 12
				h.e(.95+.16*t, 0, -.10-.20*t, .11, .11*(1-.7*t), .13*(1-.5*t), id)
			}
			h.point(vec{-.02, .46, .72}, vec{-.02, .34, .46}, .24, h.paint(deep), 0)
		},
		Tail: func(b rig, m *motion) {
			b.limb(vec{-7, 0, -8}, vec{-12, 0, -11}, vec{-15, 0, -13}, 4, 2.4, b.paint(deep))
		}}
}

func frog() *Animal {
	green, pale, deep := rgb(0x72bf44), rgb(0xe9f2b4), rgb(0x4c9234)
	return &Animal{Name: "Frog", Fur: green, Build: Build{Len: .74, Fat: 1.02, LegW: .72, HeadR: 1.02, HeadZ: -9, HeadX: -1, Leg: -2.5, Wide: 3.4}, Eyes: Eyes{None: true},
		Coat: func(q vec) rgb {
			if q.z < -2.5 || q.x > 9.5 {
				return pale
			}
			for _, p := range [...][3]float64{{-8, 3, 2.6}, {-3, -4, 2.2}, {-13, -3, 2}, {1, 4, 1.9}} {
				if within(q.x-p[0], q.y-p[1], p[2]) && q.z > 0 {
					return deep
				}
			}
			return green
		},
		Face: func(f, s, u float64) rgb {
			if f > 0 && math.Abs(u+.34-.42*s*s) < .028 && math.Abs(s) < .74 { // wide mouth
				return 0x3c7a2a
			}
			if u < -.34+.42*s*s && f > -.2 {
				return pale
			}
			if within(math.Abs(s)-.70, (u+.14)*1.5, .11) && f > .1 {
				return 0xf0a48e
			}
			return green
		},
		Head: func(h head) {
			n := h.paint(deep)
			both(func(d float64) {
				h.b(.985, d*.09, .02, .035, n)
				e := h.in(.18, d*.56, .74)
				e.rig = e.yaw(d * .16).nod(.10)
				shut := h.Action == Sleep || h.Action == Purr || h.Action == Idle && h.Phase > .74 && h.Phase < .79
				id := e.shader(.42*h.R, func(q vec) rgb {
					if shut {
						z := q.z
						if h.Action == Purr {
							z = -z
						}
						if q.x > .2 && math.Abs(q.y) < .62 && math.Abs(z+.10-.7*q.y*q.y) < .10 {
							return 0x2f5f22
						}
						return green
					}
					if q.x > .1 && within(q.y, q.z, .46) {
						return 0x16240f
					}
					if q.x > .1 && within(q.y, q.z, .74) {
						return gold
					}
					return green
				})
				e.b(0, 0, 0, .42, id)
			})
		}}
}

func turtle() *Animal {
	skin, shell, line, rim := rgb(0x93c65c), rgb(0x57803f), rgb(0xa9b85a), rgb(0xd9b96a)
	return &Animal{Name: "Turtle", Fur: skin, Build: Build{Len: 1.0, Fat: .82, LegW: .92, HeadR: .86, HeadX: 8.5, HeadZ: -8, Leg: -2, Wide: 4, NeckW: .72}, Eyes: Eyes{Ring: cream, Pupil: 0x1a2612, Up: .05, Gap: 1.10},
		Face: func(f, s, u float64) rgb {
			if f > .3 && math.Abs(u+.36-.7*s*s) < .026 && math.Abs(s) < .32 {
				return 0x5b8a36
			}
			if u > .52 && within(s, (f-.1)*.7, .34) {
				return 0x7bb048
			}
			return skin
		},
		Torso: func(r rig, m *motion) {
			c := blend(m.rump, m.chest, .5).add(vec{-1.5, 0, 0})
			id := r.to(c).shader(1, func(q vec) rgb {
				// Plates laid over the dome: one row down the spine, one each side.
				x, y := q.x, q.y*1.05
				a := math.Remainder(x, 11)
				if math.Abs(y) < 6.2 {
					if math.Abs(math.Abs(a)-5.5) < .9 || math.Abs(y) > 5.3 {
						return line
					}
					return shell
				}
				if math.Abs(math.Remainder(x+5.5, 11)) > 4.7 {
					return line
				}
				return shell
			})
			r.egg(c.add(vec{0, 0, 2}), 20, 16.6, 14.5, id)
			b := r.paint(rim)
			for i := 0; i < 72; i++ {
				s, cs := math.Sincos(float64(i) * tau / 72)
				r.ball(c.add(vec{cs * 19.6, s * 16.2, .2}), 2.7, b)
			}
		},
		Tail: func(b rig, m *motion) {
			b.limb(m.rump.add(vec{-9, 0, -3}), m.rump.add(vec{-14, 0, -4}), m.rump.add(vec{-17, 2 * m.sn, -5}), 3, 1, b.paint(skin))
		}}
}
