package zoo

import "math"

// Shared ears, snouts and tails.

func both(f func(d float64)) { f(-1); f(1) }

// Pointed ear with the cat's taper. at is the base on a unit head; reach is the tip offset.
func (h head) point(base, tip vec, w float64, outer, inner uint8) {
	h.points(base, tip, w, func(float64) uint8 { return outer }, inner)
}

// points lets the two ears differ in colour. d is -1 or 1.
func (h head) points(base, tip vec, w float64, colour func(d float64) uint8, inner uint8) {
	both(func(d float64) {
		outer := colour(d)
		for i := 0; i <= 30; i++ {
			t := float64(i) / 30
			fold := h.fold * t
			p := vec{base.x + tip.x*t - .18*fold, d * (base.y + tip.y*t + .40*fold), base.z + tip.z*t - .46*fold}
			r := w*(1-.76*t) + .03*math.Sin(math.Pi*t)
			h.b(p.x, p.y, p.z, r, outer)
			if inner != 0 && t > .10 && t < .84 {
				h.ball(p.mul(h.R).add(vec{r * h.R * .58, -d * .15 * r * h.R, .02}), r*h.R*.59, inner)
			}
		}
	})
}

// Round ear facing forward.
func (h head) round(y, z, r, depth float64, outer, inner uint8, k float64) {
	both(func(d float64) {
		e := h.in(-.10-.15*h.fold, d*y, z-.10*h.fold)
		e.rig = e.yaw(d * .30)
		e.e(0, 0, 0, depth, r, r, outer)
		if inner != 0 {
			e.e(depth*.62, 0, -.02, depth*.62, r*k, r*k, inner)
		}
	})
}

// Leaf ear pointing out to the side, for grazing animals.
func (h head) leaf(y, z, long, wide, droop float64, outer, inner uint8) {
	both(func(d float64) {
		e := h.in(-.12, d*y, z)
		e.rig = e.roll(-d * (droop + .5*h.fold)).yaw(-d * .25)
		e.e(0, d*long*.8, 0, .15, long, wide, outer)
		if inner != 0 {
			e.e(.09, d*long*.82, 0, .10, long*.72, wide*.60, inner)
		}
	})
}

// Hanging ear.
func (h head) flop(y, z, long, wide float64, id uint8) {
	both(func(d float64) {
		e := h.in(-.04, d*y, z)
		e.rig = e.roll(d * (.16 + 1.5*h.fold))
		for i := 0; i <= 24; i++ {
			t := float64(i) / 24
			e.e(.03*t, d*.10*math.Sin(t*2), -long*t, wide*(.62+.55*t-.35*t*t), .13, wide*.55, id)
		}
	})
}

// Snout: a soft block in front of the face with a nose on the tip.
func (h head) snout(x, z, rx, ry, rz float64, skin uint8, nx, nz, ny, nh float64, nose uint8) {
	h.e(x, 0, z, rx, ry, rz, skin)
	if nose != 0 {
		h.e(nx, 0, nz, .11, ny, nh, nose)
	}
}

// Tail paths follow the cat's: a lazy curve that lags the step.
func (b rig) catTail(m *motion, long float64, w func(u float64) float64, id func(u float64) uint8) {
	a0 := m.rump.add(vec{-6, 0, 2})
	b0 := a0.add(vec{-10, 0, 6})
	c := vec{-27, 4 + m.sn*7, 42}
	tip := vec{-26, -2 + 9*math.Sin(m.t-.9), 49 + m.cs*1.6}
	if m.moving {
		c.y = 3 * m.sn
		tip.y = 5 * math.Sin(m.t-.7)
		tip.z = 46 + 2*math.Cos(2*m.t-.8)
	}
	if m.sprint {
		c = vec{-34, 4 * m.sn, 29}
		tip = vec{-43, 6 * m.sn, 29 + m.cs*6}
	}
	if m.sleeping {
		a0 = m.rump.add(vec{-7, 0, 0})
		b0, c, tip = vec{-31, 6, 4}, vec{-16, 23, 3}, vec{5, 16, 4 + m.sn*.9}
	} else {
		c = blend(a0, c, long)
		tip = blend(a0, tip, long)
	}
	b.tube(a0, b0, c, tip, w, id)
}

// A brush tail: held low and full, for foxes and their neighbours.
func (b rig) brush(m *motion, fat, up float64, id func(u float64) uint8) {
	a0 := m.rump.add(vec{-6, 0, 1})
	b0 := a0.add(vec{-10, 0, -1})
	c := a0.add(vec{-19, 5 * m.sn, 4 + up*.6})
	tip := a0.add(vec{-25, 8 * math.Sin(m.t-.8), 13 + up + m.cs*1.4})
	if m.sprint {
		c, tip = a0.add(vec{-20, 3 * m.sn, 1}), a0.add(vec{-33, 5 * m.sn, 2 + 4*m.cs})
	}
	if m.sleeping {
		b0, c, tip = a0.add(vec{-13, 6, -3}), vec{-14, 24, 6}, vec{6, 17, 6 + m.sn*.7}
	}
	b.tube(a0, b0, c, tip, func(u float64) float64 {
		return fat * (.42 + 1.0*math.Pow(math.Sin(math.Pi*math.Pow(u, .80)*.90), .9)) * (1 - .30*u*u)
	}, id)
}

// A thin tail with a tuft, hanging and swinging.
func (b rig) tuft(m *motion, w, long, tuftR float64, id, end uint8) {
	a0 := m.rump.add(vec{-8, 0, 4})
	b0 := a0.add(vec{-8, 0, 2})
	c := a0.add(vec{-9, 5 * m.sn, -9 * long})
	tip := a0.add(vec{-10, 9 * math.Sin(m.t-.7), -13 * long})
	if m.sprint {
		b0, c, tip = a0.add(vec{-9, 0, 4}), a0.add(vec{-15 * long, 4 * m.sn, 4}), a0.add(vec{-20 * long, 6 * m.sn, 0 + 3*m.cs})
	}
	if m.sleeping {
		b0, c, tip = a0.add(vec{-10, 5, -5}), vec{-18, 19, 3}, vec{-6, 20, 3.2}
	}
	b.tube(a0, b0, c, tip, func(u float64) float64 { return w }, only(id))
	d := tip.add(c.mul(-1))
	d = d.mul(1 / math.Sqrt(d.dot(d)+1e-9))
	for i := 0; i <= 16; i++ {
		u := float64(i) / 16
		b.ball(tip.add(d.mul((u-.2)*tuftR*2)), tuftR*(.45+.75*math.Sin(math.Pi*(u*.85+.08))), end)
	}
}

// within reports whether a point lies inside a circle of radius r.
func within(a, b, r float64) bool { return a*a+b*b < r*r }

// tiles returns the distance to the nearest cell border of a jittered grid,
// used for giraffe patches and turtle shell plates.
func tiles(x, y, size float64) float64 {
	x, y = x/size, y/size
	ix, iy := math.Floor(x), math.Floor(y)
	d1, d2 := 9., 9.
	for j := -1.; j <= 1; j++ {
		for i := -1.; i <= 1; i++ {
			cx, cy := ix+i, iy+j
			h := math.Sin(cx*127.1+cy*311.7) * 43758.5453
			g := math.Sin(cx*269.5+cy*183.3) * 43758.5453
			px, py := cx+.5+.32*(2*(h-math.Floor(h))-1), cy+.5+.32*(2*(g-math.Floor(g))-1)
			d := math.Hypot(px-x, py-y)
			if d < d1 {
				d1, d2 = d, d1
			} else if d < d2 {
				d2 = d
			}
		}
	}
	return (d2 - d1) * size
}
