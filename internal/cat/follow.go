package cat

import (
	"image"
	"math"
)

// Size and gap use logical desktop units. A speed of 100 removes lag.
type Settings struct {
	Coat             Coat
	Size, Gap, Speed int
	NoSleep, Still   bool
}

func Defaults() Settings { return Settings{Size: 56, Gap: 8, Speed: 64} }
func (s Settings) Valid() bool {
	return int(s.Coat) < Coats && s.Size >= 32 && s.Size <= 116 && s.Gap >= 0 && s.Gap <= 32 && s.Speed >= 0 && s.Speed <= 100
}

var Heights = [...]int{38, 56, 78, 104}
var Gaps = [...]int{1, 8, 20}
var Speeds = [...]int{16, 64, 100}

const (
	Primary uint8 = 1 << iota
	Secondary
	Middle
)

type Sample struct {
	Pointer image.Point
	Screen  image.Rectangle
	Scale   float64 // device pixels per desktop unit
	Buttons uint8
}

type Scene struct {
	Pose   Pose
	Origin image.Point
	Height int
}

// Place prevents the cat from being cut off by display edges. Use the actual
// silhouette rather than the full transparent backing window.
func (f Frame) Place(origin image.Point, screen image.Rectangle) image.Point {
	p := origin.Sub(f.Origin)
	if !screen.Empty() {
		p.X = max(screen.Min.X-f.Ink.Min.X, min(p.X, screen.Max.X-f.Ink.Max.X))
		p.Y = max(screen.Min.Y-f.Ink.Min.Y, min(p.Y, screen.Max.Y-f.Ink.Max.Y))
	}
	return p
}

type Follower struct {
	ready, drag, left               bool
	previous                        Sample
	pressed                         image.Point
	x, y, aimX, aimY, heading, want float64
	idle, phase, speed              float64
	act, gesture                    Action
	elapsed, duration               float64
	horizontal, age, cooldown       float64
	flips                           int
}

func (f *Follower) gestureFor(kind Action, seconds float64) {
	f.gesture = kind
	f.elapsed = 0
	f.duration = seconds
}

func (f *Follower) shake(dx, dt, k float64) {
	f.age += dt
	f.cooldown -= dt
	if f.age > .32 {
		f.flips = 0
		f.horizontal = 0
	}
	if dx == 0 {
		return
	}
	if f.horizontal == 0 {
		f.age = 0
	}
	if dx*f.horizontal < 0 {
		if math.Abs(f.horizontal) > 14*k {
			f.flips++
			f.age = 0
		}
		f.horizontal = 0
	}
	f.horizontal += dx
	if f.flips >= 5 && f.cooldown <= 0 {
		if f.speed > 890*k {
			f.gestureFor(Tumble, .64)
		} else {
			f.gestureFor(Purr, .86)
		}
		f.flips = 0
		f.cooldown = 2
	}
}

func toward(from, to, t float64) float64 {
	return from + math.Remainder(to-from, tau)*t
}

// Advance takes elapsed seconds and absolute desktop coordinates. It never
// moves, grabs or changes the real cursor. No clocks or OS calls in this loop.
func (f *Follower) Advance(dt float64, m Sample, s Settings) Scene {
	if !s.Valid() {
		s = Defaults()
	}
	scale := clamp(m.Scale, 1, 4)
	height := min(384, int(math.Round(float64(s.Size)*scale)))
	k := float64(height) / UnitHeight
	x, y := float64(m.Pointer.X), float64(m.Pointer.Y)
	if !f.ready || dt > .75 || m.Screen != f.previous.Screen {
		left := m.Screen.Empty() || m.Pointer.X < m.Screen.Max.X-height
		angle := .80
		if left {
			angle = math.Pi - angle
		}
		*f = Follower{ready: true, left: left, previous: m, x: x, y: y, aimX: x, aimY: y, heading: angle, want: angle, pressed: m.Pointer}
	}
	dt = clamp(dt, .001, .12)
	dx, dy := float64(m.Pointer.X-f.previous.Pointer.X), float64(m.Pointer.Y-f.previous.Pointer.Y)
	distance := math.Hypot(dx, dy)
	down := m.Buttons &^ f.previous.Buttons
	f.speed += (distance/dt - f.speed) * (1 - math.Exp(-dt*15))
	f.idle += dt
	f.elapsed += dt
	if distance > 0 || m.Buttons != 0 || down != 0 {
		if f.act == Sleep && distance < 8*k {
			f.gestureFor(Wake, .53)
		}
		f.idle = 0
	}
	if m.Buttons == 0 {
		f.shake(dx, dt, k)
	} else {
		f.flips = 0
		f.horizontal = 0
	}
	if down != 0 {
		if down&Primary != 0 {
			f.pressed = m.Pointer
			f.drag = false
		}
		if down&Secondary != 0 {
			f.gestureFor(Reach, .4)
		} else {
			f.gestureFor(Tap, .32)
		}
	}
	if m.Buttons&Primary == 0 {
		f.drag = false
	} else if math.Hypot(float64(m.Pointer.X-f.pressed.X), float64(m.Pointer.Y-f.pressed.Y)) > 3*scale {
		f.drag = true
		f.duration = 0
	}
	if f.gesture == Wake && f.speed > 220*scale {
		f.duration = 0
	}

	// A short dead band lets slow, vertical and slightly jittery movements
	// have a stable heading. Correct for perspective in the ground plane.
	ax, ay := x-f.aimX, (y-f.aimY)/Pitch
	d := math.Hypot(ax, ay)
	if d > 6*k {
		f.aimX = x - ax/d*6*k
		f.aimY = y - ay/d*6*k*Pitch
		f.want = math.Atan2(ay, ax)
		if math.Abs(ax) > .24*d {
			f.left = ax < 0
		}
	}
	f.previous = m
	nearTop := false
	if !m.Screen.Empty() {
		nearTop = m.Pointer.Y-m.Screen.Min.Y < height
		if m.Pointer.X-m.Screen.Min.X < height {
			f.left = true
			f.want = math.Pi - .76
		} else if m.Screen.Max.X-m.Pointer.X < height {
			f.left = false
			f.want = .76
		}
	}
	gesturing := f.elapsed < f.duration
	if f.idle > .24 || s.Still || nearTop || gesturing || f.drag {
		f.want = .81
		if nearTop {
			f.want = .39
		}
		if f.left {
			f.want = math.Pi - f.want
		}
	}
	turnRate := 17.
	if f.idle > .24 {
		turnRate = 8
	}
	f.heading = toward(f.heading, f.want, 1-math.Exp(-dt*turnRate))
	if f.drag || s.Still || down != 0 || math.Abs(math.Remainder(f.heading-f.want, tau)) < .003 {
		f.heading = f.want
	}

	// A drag or press always catches up to the exact sampled location,
	// regardless of the follow speed. Do not interpolate over a screen change.
	ex, ey := x-f.x, y-f.y
	lag := math.Hypot(ex, ey)
	t := 1.
	if s.Speed < 100 && !f.drag && !s.Still && m.Buttons == 0 && !gesturing && lag > .35 {
		rate, limit := 7+.25*float64(s.Speed), 500+21.56*float64(s.Speed)
		t = math.Min(1-math.Exp(-rate*dt), dt*limit*scale/lag)
		t = math.Max(t, 1-5*float64(height)/lag)
	}
	f.x += ex * t
	f.y += ey * t
	action, cycles := Idle, .36
	switch {
	case s.Still:
	case f.drag:
		action, cycles = Grab, clamp(f.speed/(125*k), .36, 3.5)
	case gesturing:
		action = f.gesture
	case !s.NoSleep && f.idle > 7:
		action, cycles = Sleep, .32
	case f.speed > 410*k || lag > 50*k:
		action, cycles = Run, clamp(f.speed/(180*k), 2.1, 4.6)
	case f.speed > 8*k || lag > 2*k:
		action, cycles = Walk, clamp(f.speed/(120*k), .75, 2.55)
	}
	if action != f.act && !(moving(action) && moving(f.act)) {
		f.phase = 0
	}
	f.act = action
	f.phase = math.Mod(f.phase+dt*cycles, 1)
	phase := f.phase
	if gesturing {
		phase = f.elapsed / f.duration
	}
	if s.Still {
		phase = 0
	}
	// Stable quantization allows exact reuse of idle frames between samples.
	if action == Idle || action == Sleep {
		phase = math.Floor(phase*36) / 36
	}
	h := math.Round(f.heading*90) / 90
	pose := Pose{Action: action, Phase: phase, Heading: h, Coat: s.Coat}
	gap := float64(s.Gap) * scale
	build := s.Coat.build()
	reach := (35+build.HeadX+build.Ahead)*k + gap
	vertical := -gap * .34
	if action == Grab || action == Tap {
		ahead, up := build.Touch() // the paws or beak land on the hotspot
		reach, vertical = ahead*k, up*k
	}
	if nearTop {
		reach = math.Max(reach, 40*k)
	}
	sn, cs := math.Sincos(h)
	// The head leans over a cursor travelling straight upward. Keep the
	// hotspot clear of its silhouette even while the cat is facing away.
	if sn < 0 {
		reach += k * math.Pow(-sn, 3) * (55 + build.Above)
	}
	origin := image.Pt(int(math.Round(f.x-cs*reach)), int(math.Round(f.y-sn*reach*Pitch+vertical)))
	return Scene{pose, origin, height}
}
func moving(a Action) bool { return a == Run || a == Walk || a == Grab }
