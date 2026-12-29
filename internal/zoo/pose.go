package zoo

import "math"

// Build holds the proportions. Zero values mean "same as the cat".
type Build struct {
	Len, Fat, LegW, HeadR, NeckW float64 // multipliers
	Leg, Neck, HeadX, HeadZ      float64 // offsets in rig units
	Wide                         float64 // extra stance width
	Ahead, Above                 float64 // extra room for the pointer in front of a trunk or above a tall head
	Hoof                         rgb
	Bird                         bool // two legs and wings
	Upright                      bool // bird that stands tall
}

type Eyes struct {
	Up, Gap, Size float64
	Ring, Pupil   rgb
	None          bool // drawn elsewhere, such as a frog's raised eyes
}

type Animal struct {
	Name  string
	Cat   bool // a breed of cat rather than another animal
	Build Build
	Eyes  Eyes
	Fur   rgb
	Coat  func(q vec) rgb                 // torso; origin at the middle of the body
	Leg   func(front bool, z float64) rgb // height above the foot
	Face  func(f, s, u float64) rgb       // unit sphere: forward, side, crown
	Head  func(h head)                    // ears, snout, horns
	Torso func(b rig, m *motion)          // shell, wool, mane, wings
	Tail  func(b rig, m *motion)
}

type motion struct {
	Pose
	t, sn, cs, fold, stretch, flap float64
	moving, sprint, sleeping, tap  bool
	rump, chest, skull             vec
	coat                           uint8
	fid                            Fidget
}

type head struct {
	rig
	R float64
	*motion
}

func (h head) e(x, y, z, rx, ry, rz float64, id uint8) {
	h.egg(vec{x, y, z}.mul(h.R), rx*h.R, ry*h.R, rz*h.R, id)
}
func (h head) b(x, y, z, w float64, id uint8) { h.ball(vec{x, y, z}.mul(h.R), w*h.R, id) }
func (h head) l(a, b, c vec, r0, r1 float64, id uint8) {
	h.limb(a.mul(h.R), b.mul(h.R), c.mul(h.R), r0*h.R, r1*h.R, id)
}
func (h head) in(x, y, z float64) head { h.rig = h.to(vec{x, y, z}.mul(h.R)); return h }

func or(x, d float64) float64 {
	if x == 0 {
		return d
	}
	return x
}

// The eye shader is the cat's: a ring and pupil in tangent-plane coordinates.
func (a *Animal) eye(m *motion, f, s, u float64) (rgb, bool) {
	e := a.Eyes
	if e.None || f < .30 {
		return 0, false
	}
	k := 1 / or(e.Size, 1)
	x, y := (math.Abs(s)*.893-f*.45*or(e.Gap, 1))*k, (u+.012-e.Up)*k
	if a.Cat && Yawning(m.Action, m.Phase) && u < -.21 && s*s*1.24+sq(u+.40) < .026 {
		if u < -.43 {
			return 0xff8390, true
		}
		return 0xa12d43, true
	}
	if Lids(m.Action, m.Phase) {
		if Smiling(m.Action) {
			y = -y
		}
		return e.Ring, math.Abs(x) < .202 && math.Abs(y+.058-2.8*x*x) < .042
	}
	d := x*x + y*y
	if d > .068 {
		return 0, false
	}
	if d > .035 {
		return e.Ring, true
	}
	return e.Pupil, true
}

func (a *Animal) face(r rig, m *motion, nod, tilt, turn float64) {
	R := 14.4 * or(a.Build.HeadR, 1)
	f := r.forward.mul(math.Cos(turn)).add(r.side.mul(math.Sin(turn)))
	s := r.side.mul(math.Cos(turn)).add(r.forward.mul(-math.Sin(turn)))
	f = f.mul(math.Cos(nod)).add(r.up.mul(-math.Sin(nod)))
	u := f.cross(s)
	s = s.mul(math.Cos(tilt)).add(u.mul(math.Sin(tilt)))
	u = f.cross(s)
	h := rig{r.c, f, s, u, r.pos(m.skull)}
	look := h.nod(.22)
	skin := look.shader(R, func(q vec) rgb {
		if c, ok := a.eye(m, q.x, q.y, q.z); ok {
			return c
		}
		if a.Face != nil {
			return a.Face(q.x, q.y, q.z)
		}
		return a.Fur
	})
	h.ball(vec{}, R, skin)
	if a.Head != nil {
		a.Head(head{h, R, m})
	}
}

func (a *Animal) draw(r rig) {
	p := r.c.pose
	m := &motion{Pose: p, t: p.Phase * tau, fid: Move(p.Action, p.Phase)}
	m.sn, m.cs = math.Sincos(m.t)
	m.moving = p.Action == Run || p.Action == Walk || p.Action == Grab
	m.sprint = p.Action == Run
	m.sleeping = p.Action == Sleep
	m.tap = p.Action == Tap || p.Action == Reach
	if m.tap {
		m.stretch = smooth(p.Phase*3.4) * (1 - smooth((p.Phase-.48)*2))
	}
	if a.Build.Bird {
		a.bird(r, m)
	} else {
		a.quad(r, m)
	}
}

// tumble rolls the whole figure about its middle, as the cat does.
func tumble(r rig, m *motion) (rig, float64) {
	if m.Action != Tumble {
		return r, 0
	}
	j := math.Sin(math.Pi * m.Phase)
	r.origin.z = 14 + 10*j
	r.forward = r.forward.mul(m.cs).add(r.up.mul(-m.sn))
	r.up = r.forward.cross(r.side)
	r.origin = r.origin.add(r.up.mul(-14))
	return r, j
}

func (m *motion) mood(nod, tilt, turn float64) (float64, float64, float64) {
	if !m.moving {
		turn = .20 * math.Cos(m.Heading)
		tilt += .065 * math.Cos(m.Heading)
	}
	switch m.Action {
	case Wake:
		nod -= .46 * math.Sin(m.t/2)
		tilt += .18 * m.sn
	case Purr:
		nod -= .12
		turn += .18 * math.Sin(3*m.t)
		tilt += .22 * math.Sin(3*m.t)
	case Grab:
		nod += .18
		m.fold = .27
	case Run:
		nod -= .075
		m.fold = .33 + .1*m.sn
	}
	if m.tap {
		nod += .15 * m.stretch
		m.fold = .17 * m.stretch
	}
	m.fold += m.fid.Fold
	return nod + m.fid.Nod, tilt + m.fid.Tilt, turn + m.fid.Turn
}

func (a *Animal) quad(r rig, m *motion) {
	b := a.Build
	ln, fat, lw := or(b.Len, 1), or(b.Fat, 1), or(b.LegW, 1)
	travel, step, bounce := 0., 0., .42*m.sn
	if m.moving {
		travel, step, bounce = 7.3, 4.5, 1.25-.98*math.Cos(2*m.t)
		if m.sprint {
			travel, step, bounce = 12, 7, 2.5+2.35*math.Cos(2*m.t)
		}
	}
	r, jump := tumble(r, m)
	if jump > 0 {
		step = 8 * jump
	}
	fid, gait := m.fid, m.t
	if fid.Pace != 0 {
		travel, step, gait = fid.Travel, fid.Step, m.t*fid.Pace
	}
	r.origin.z += fid.Lift
	nod, tilt, turn := m.mood(-.16, .035*m.sn, 0)
	lift := b.Leg + (fat-1)*7
	m.rump = vec{-10 * ln, 0, 14 + bounce + lift}
	m.chest = vec{8 * ln, 0, 16 + bounce + lift}
	m.skull = vec{13 + 8*(ln-1) + b.HeadX + 1.8*m.stretch, 0, 29 + b.Neck + b.HeadZ + bounce + lift - .9*m.stretch}
	if m.moving {
		m.skull.z -= 1.5
		m.skull.x += 1.25
		tilt += m.sn * .045
	}
	if m.sprint {
		m.skull.z -= 2.2
		m.skull.x += 2 + b.Neck*.2
	}
	if m.sleeping {
		m.rump = vec{-8 * ln, 0, 8 * fat}
		m.chest = vec{6 * ln, 0, 8*fat + .38*m.sn}
		m.skull = vec{15 + 6*(ln-1) + b.HeadX, -1, 14*or(b.HeadR, 1) + b.Neck*.42 + m.sn*.38}
		nod, tilt, turn, m.fold = .055, .13, .37*math.Cos(m.Heading), .42
	}
	if m.Action == Reach {
		m.skull.z += 3 * m.stretch
		nod -= .39 * m.stretch
	}
	m.skull.z -= .75 * b.Neck * jump // tuck a long neck into the roll
	m.rump.z += fid.Rump
	m.chest.z += fid.Chest
	m.skull = m.skull.add(vec{fid.SkullX, 0, fid.SkullZ})
	if fid.Rear > 0 {
		m.rump = m.rump.add(vec{4 * ln * fid.Rear, -2.5 * fid.Sway, 0})
		m.chest = m.chest.add(vec{-9 * ln * fid.Rear, 1.5 * fid.Sway, 11 * fid.Rear})
		m.skull = m.skull.add(vec{-10 * ln * fid.Rear, 3 * fid.Sway, 13 * fid.Rear})
	}
	r.c.shadowSize = 1. - .25*math.Max(jump, fid.Tuck)
	r.c.shadowLen = ln
	mid := blend(m.rump, m.chest, .5)
	coat := r.to(mid).shader(1, func(q vec) rgb {
		if a.Coat != nil {
			return a.Coat(q)
		}
		return a.Fur
	})
	m.coat = coat
	r.ball(m.rump, 10.6*fat, coat)
	r.ball(m.chest, 10.2*fat, coat)
	for j := 1; j < 10; j++ {
		r.ball(blend(m.rump, m.chest, float64(j)/10), 10.15*fat, coat)
	}
	nw := or(b.NeckW, 1)
	r.limb(m.chest, blend(m.chest, m.skull, .5), m.skull, 9.3*math.Min(1, nw*1.15), 9*nw, coat)

	for pair := 0; pair < 2; pair++ {
		front := pair == 0
		for side := 0; side < 2; side++ {
			d := float64(side*2 - 1)
			hip := m.chest
			if !front {
				hip = m.rump
			}
			hip.y += d * (5.7*fat + b.Wide*.5)
			phase := gait + float64(pair+side)*math.Pi
			if m.sprint {
				phase = m.t + float64(pair)*math.Pi + d*.47
			}
			foot := vec{hip.x + 1.8 + travel*math.Cos(phase), d * (6.2*math.Max(1, fat*.96) + b.Wide), 4.25*math.Min(1, lw) + step*math.Max(0, -math.Sin(phase))}
			if !front {
				foot.x -= 2
			}
			if m.sprint {
				foot.z += bounce * .66
			}
			if m.sleeping {
				foot.x += 4
				foot.y *= .8
			}
			if front {
				foot.x += fid.Reach + 5*fid.Tuck
				foot = blend(foot, m.chest.add(vec{12, d*(10*fat+b.Wide) + 2*fid.Sway, 1 + 5*d*fid.Sway}), fid.Rear)
				if fid.Paw > 0 && Near(d, m.Heading) {
					// Tall animals only lift the foot part of the way.
					lick := vec{m.skull.x + 14.5, d * 10.5, math.Min(m.skull.z-6, m.chest.z+9) + 3.5*fid.Lick}
					foot = blend(foot, lick, fid.Paw)
				}
			} else {
				foot.x -= 5 * fid.Tuck
			}
			foot.z += 3 * fid.Tuck
			if m.tap && front && ((m.Action == Tap) == (side == 1)) {
				toe := vec{32 + b.HeadX, .5, 3.1}
				if m.Action == Reach {
					toe = vec{29 + b.HeadX, -3, 16}
				}
				foot = blend(foot, toe, m.stretch)
				foot.z += 3 * math.Sin(math.Pi*m.stretch)
				if m.Action == Tap && m.stretch > .86 {
					r.flash(r.pos(foot), m.stretch)
				}
			}
			if m.Action == Grab && front {
				foot = vec{32 + b.HeadX, d * 3.6, 3.75}
				hip.x += 1.5
			}
			if m.Action == Tumble {
				foot.z += jump * 4
				foot.x += d * 4 * jump
			}
			knee := blend(hip, foot, .57)
			if front {
				knee.x -= 3.5
			} else {
				knee.x += 3
			}
			id := r.to(foot).shader(1, func(q vec) rgb {
				if a.Leg != nil {
					return a.Leg(front, q.z)
				}
				return a.Fur
			})
			r.limb(hip, knee, foot, 5.45*lw, 3.76*lw, id)
			if b.Hoof != 0 {
				id = r.paint(b.Hoof)
			}
			r.ball(foot.add(vec{.83, 0, 0}), 4.84*lw, id)
		}
	}
	if a.Torso != nil {
		a.Torso(r, m)
	}
	if a.Tail != nil {
		a.Tail(r, m)
	}
	a.face(r, m, nod, tilt, turn)
	if m.sleeping {
		r.snores(r.pos(m.skull), 26+(or(b.HeadR, 1)-1)*14)
	}
	if m.Action == Dance {
		r.notes(r.pos(m.skull), 26)
	}
}

// A peck lowers the head by peckX and peckZ. The beak meets the pointer at
// beakX and beakZ from the middle of the head.
const peckX, peckZ, beakX, beakZ = 9.5, 14., 16., 11.

// head returns the middle of a bird's head as it stands.
func (b Build) head() vec {
	if b.Upright {
		return vec{1.5 + b.HeadX, 0, 35.5 + b.Leg + b.HeadZ}
	}
	return vec{8 + b.HeadX, 0, 33 + b.Leg + b.HeadZ}
}

// Touch returns how far ahead of the feet, and how far up the screen, the
// paws or beak meet the pointer. A zero Build gives the cat's own reach.
func (b Build) Touch() (ahead, up float64) {
	if !b.Bird {
		return 34 + b.HeadX, 2.5
	}
	h := b.head()
	return h.x + peckX + beakX, (h.z - peckZ - beakZ) * rise
}

func (a *Animal) bird(r rig, m *motion) {
	b := a.Build
	fat := or(b.Fat, 1)
	travel, step, bounce, sway := 0., 0., .42*m.sn, 0.
	if m.moving {
		travel, step, bounce, sway = 5.5, 3.6, .9-.8*math.Cos(2*m.t), .10*m.sn
		if m.sprint {
			travel, step, bounce, sway = 9, 6, 2.2+2*math.Cos(2*m.t), .13*m.sn
		}
	}
	fid, gait := m.fid, m.t
	if fid.Pace != 0 {
		travel, step, gait = fid.Travel, fid.Step, m.t*fid.Pace
	}
	r, jump := tumble(r, m)
	r.origin.z += fid.Lift
	nod, tilt, turn := m.mood(-.14, .035*m.sn, 0)
	sway += .20 * fid.Sway
	tilt += sway * .6
	body := vec{-2, 0, 17 + b.Leg + bounce}
	m.skull = b.head().add(vec{0, 0, bounce})
	lean := .16
	if b.Upright {
		body = vec{-1, 0, 17 + b.Leg + bounce}
		lean = 0
	}
	m.flap = .10 + .04*m.sn
	switch {
	case m.sprint:
		m.flap = .95 + .42*math.Sin(2*m.t)
		lean -= .16
		m.skull.x += 3
		m.skull.z--
	case m.Action == Walk:
		m.flap = .28 + .12*m.sn
	case m.Action == Grab:
		m.flap = .55 + .25*math.Sin(2*m.t)
	case m.Action == Purr:
		m.flap = .35 + .2*math.Sin(3*m.t)
	case m.Action == Tumble:
		m.flap = .9 * jump
	case m.sleeping:
		body.z = 11.5 * fat
		m.skull.z = body.z + 13.5 + .38*m.sn
		m.skull.x += 2.5
		m.flap = .06
		nod, tilt, turn = .10, .13, .30*math.Cos(m.Heading)
	}
	// Birds peck where the cat taps, hold on with the beak and open their
	// wings to stretch.
	bite := 0.
	switch m.Action {
	case Tap:
		bite = m.stretch
		m.flap += .30 * bite
	case Grab:
		bite = 1
	case Reach:
		m.skull.z += 3 * m.stretch
		nod -= .45 * m.stretch
		m.flap += 1.15 * m.stretch
	}
	m.flap += fid.Wings
	if m.Action == Groom {
		// Preen: turn back and nibble at a wing.
		if Near(1, m.Heading) {
			turn += .95 * fid.Paw
		} else {
			turn -= .95 * fid.Paw
		}
		nod += .22 * fid.Paw
		m.skull.x -= 2 * fid.Paw
	}
	m.skull.x += peckX * bite
	m.skull.z -= peckZ * bite
	nod += .26 * bite
	lean -= .42 * bite
	r.c.shadowSize, r.c.shadowLen = .9-.25*jump, .55
	m.chest, m.rump = body, body
	bodyRig := r.to(body).roll(sway).nod(lean)
	coat := bodyRig.shader(1, func(q vec) rgb {
		if a.Coat != nil {
			return a.Coat(q)
		}
		return a.Fur
	})
	m.coat = coat
	if b.Upright {
		bodyRig.egg(vec{}, 11*fat, 11.8*fat, 14.5*fat, coat)
	} else {
		bodyRig.egg(vec{}, 14.6*fat, 11.4*fat, 11.6*fat, coat)
	}
	r.limb(body.add(vec{1, 0, 3}), blend(body, m.skull, .6), m.skull, 9*fat, 9*or(b.NeckW, 1), coat)
	for side := 0; side < 2; side++ {
		d := float64(side*2 - 1)
		phase := gait + float64(side)*math.Pi
		foot := vec{1.5 + travel*math.Cos(phase), d * 5.2, 1.7 + step*math.Max(0, -math.Sin(phase))}
		if m.sleeping {
			foot.x += 5
		}
		if m.Action == Tumble {
			foot.x += d * 3 * jump
		}
		id := r.paint(b.Hoof)
		r.limb(vec{body.x + 1, d * 5, body.z - 7}, vec{body.x, d * 5.2, body.z * .4}, foot, 2.2, 1.7, id)
		r.to(foot).yaw(d*.16).egg(vec{2.4, 0, 0}, 5.4, 3.7, 1.9, id)
		a.wing(bodyRig, m, d)
	}
	if a.Torso != nil {
		a.Torso(bodyRig, m)
	}
	if a.Tail != nil {
		a.Tail(bodyRig, m)
	}
	a.face(r, m, nod, tilt, turn)
	if m.tap && m.Action == Tap && m.stretch > .86 {
		r.flash(r.pos(m.skull.add(vec{beakX, 0, -beakZ})), m.stretch)
	}
	if m.sleeping {
		r.snores(r.pos(m.skull), 26)
	}
	if m.Action == Dance {
		r.notes(r.pos(m.skull), 22)
	}
}

func (a *Animal) wing(b rig, m *motion, d float64) {
	fat := or(a.Build.Fat, 1)
	col := a.Fur
	if a.Leg != nil {
		col = a.Leg(true, 0)
	}
	w := b.to(vec{-1, d * 9.6 * fat, 7}).roll(d * (m.flap + .10)).nod(.18)
	id := w.paint(col)
	if a.Build.Upright {
		w.egg(vec{0, d * 1.4, -9.5}, 6.6, 2.7, 11.5, id)
	} else {
		w = b.to(vec{1, d * 9.6 * fat, 4}).roll(d * m.flap).nod(-.10)
		id = w.paint(col)
		w.egg(vec{-4, d * 1.2, -3.4}, 10.5, 2.8, 6.6, id)
	}
}
