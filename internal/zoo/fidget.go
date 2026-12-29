package zoo

import "math"

// Fidget describes the small moves a companion makes on its own, plus the hop
// for a double-click. The rigs here and in internal/cat add these offsets to
// their resting pose, so every animal shares the same timing.
type Fidget struct {
	Nod, Tilt, Turn, Fold float64 // head; a positive nod lowers the nose
	Rump, Chest           float64 // height
	SkullX, SkullZ        float64
	Lift, Tuck            float64 // whole body off the ground, and legs pulled in
	Paw                   float64 // 0 on the ground, 1 at the mouth
	Lick                  float64 // -1 to 1, the stroke of a raised paw
	Reach                 float64 // both front feet slide forward
	Travel, Step, Pace    float64 // steps on the spot, in cycles per gesture
	Wings                 float64
	Rear                  float64 // 1 stands on the hind legs
	Sway                  float64 // -1 to 1, hips and paws to the beat
}

// Move returns the offsets for an action at a phase from 0 to 1. Every value is
// zero at both ends, so a move starts and stops without a jump.
func Move(a Action, p float64) (f Fidget) {
	// e eases in, holds and eases out.
	e := smooth(p*4) * (1 - smooth(p*4-3))
	switch a {
	case Look:
		f.Turn = .80 * math.Sin(p*tau) * e
		f.Tilt = .14 * math.Sin(p*tau) * e
		f.Nod = -.08 * e
		f.Fold = .22 * e * math.Max(0, math.Sin(p*tau*4))
	case Groom:
		f.Lick = math.Sin(p * tau * 5)
		f.Paw = e
		f.Nod = (.20 + .10*f.Lick) * e
		f.Rump, f.Chest = -3.5*e, 1*e
		f.Wings = .15 * e
	case Stretch:
		f.Rump, f.Chest = 3*e, -5.5*e
		f.SkullX, f.SkullZ = 1.5*e, -8*e
		f.Nod = -.30 * e
		f.Fold = .35 * e
		f.Reach = 10 * e
		f.Wings = 1.15 * e
	case Chase:
		f.Turn = .75 * e
		f.Nod = .10 * e
		f.Travel, f.Step, f.Pace = 5*e, 5*e, 5
		f.Fold = .15 * e
		f.Wings = .5 * e
	case Jump:
		crouch := smooth(p*6)*(1-smooth(p*6-1)) + .7*smooth(p*6-4.6)*(1-smooth(p*8-7))
		air := math.Sin(math.Pi * clamp((p-.20)/.62, 0, 1))
		f.Lift = 15 * air
		f.Tuck = air
		f.Rump, f.Chest = -3.5*crouch, -3*crouch
		f.SkullZ = -4 * crouch
		f.Nod = -.18 * air
		f.Fold = .30 * air
		f.Wings = 1.1 * air
	case Dance:
		// Five sways, with a bob on every step and a twirl in the middle.
		f.Rear = e
		f.Sway = math.Sin(p*tau*5) * e
		f.Tilt = .20 * f.Sway
		f.Turn = -.15 * f.Sway
		f.Lift = 2.2 * math.Abs(f.Sway)
		f.Step, f.Pace = 4*e, 5
		f.Wings = (.75 + .35*math.Sin(p*tau*10)) * e
	}
	return f
}

// Spin is how far a companion has turned around in a tail chase or a twirl.
func Spin(a Action, p float64) float64 {
	switch a {
	case Chase:
		return tau * smooth(p)
	case Dance:
		return tau * smooth((p-.40)/.22)
	}
	return 0
}

// Lids reports whether the eyes are closed.
func Lids(a Action, p float64) bool {
	switch a {
	case Sleep, Purr:
		return true
	case Idle:
		return p > .74 && p < .79
	case Groom:
		return p > .16 && p < .84
	case Dance:
		return p > .12 && p < .88
	case Stretch:
		return p > .24 && p < .74
	}
	return false
}

// Smiling reports whether closed eyes curve up.
func Smiling(a Action) bool { return a == Purr || a == Dance }

// Notes calls dot for every disc of the music notes above a dancer. Positions
// are in rig units on screen, relative to the top of the head.
func Notes(p float64, dot func(x, y, r float64)) {
	for j := 0.; j < 2; j++ {
		// Each note rises and shrinks away twice in a dance, half a turn apart.
		u := math.Mod(p*2+j*.5, 1)
		k := smooth(u*6) * (1 - smooth(u*5-4)) * smooth(p*8) * (1 - smooth(p*8-7))
		if k < .05 {
			continue
		}
		x, y := -11+22*j+2*math.Sin(u*tau), -9*u
		dot(x, y, 2.1*k)
		for i := 0.; i <= 16; i++ {
			dot(x+1.7*k, y-8*k*i/16, .65*k)
			dot(x+(1.7+3.2*i/16)*k, y+(-8+2.6*i*i/256)*k, .8*k)
		}
	}
}

// Yawning reports whether the mouth is open.
func Yawning(a Action, p float64) bool {
	return a == Wake && p > .20 && p < .75 || a == Stretch && p > .28 && p < .72
}

// Near reports whether a side of the body, -1 or 1, faces the viewer.
func Near(d, heading float64) bool { return d*math.Cos(heading) > 0 || d > 0 && math.Cos(heading) == 0 }
