package cat

import (
	"image"
	"math"
	"testing"
)

const dt = 1. / 60

func middle() Sample {
	return Sample{Pointer: image.Pt(600, 400), Screen: image.Rect(0, 0, 1200, 800), Scale: 1}
}
func TestActions(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	check := func(action Action, n int) {
		t.Helper()
		var sc Scene
		for i := 0; i < n; i++ {
			sc = f.Advance(dt, m, s)
		}
		if sc.Pose.Action != action {
			t.Fatalf("got action %v, want %v", sc.Pose.Action, action)
		}
	}
	check(Idle, 2)
	check(Sleep, 430)
	m.Pointer.X++
	check(Wake, 1)
	check(Idle, 60)
	m.Buttons = Primary
	check(Tap, 1)
	m.Pointer.X += 2
	check(Tap, 1)
	m.Pointer.X += 4
	check(Grab, 1)
	check(Grab, 460)
	m.Buttons = 0
	check(Idle, 30)
	m.Buttons = Secondary
	check(Reach, 1)
	m.Buttons = 0
	check(Idle, 40)
	m.Buttons = Middle
	check(Tap, 1)
	m.Buttons = 0
	s.NoSleep = true
	check(Idle, 540)
	m.Pointer.Y += 4
	check(Walk, 1)
	m.Pointer.X += 100
	check(Run, 1)
	s.Still = true
	m.Buttons = Primary
	check(Idle, 1)
	first := f.Advance(dt, m, s)
	if first != f.Advance(dt, m, s) {
		t.Error("reduced-motion cat moved at rest")
	}
}

func TestGrabStaysAtHotspot(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 2} {
		for i := range Heights {
			for speed := 0; speed < 3; speed++ {
				var f Follower
				s, m := Defaults(), middle()
				m.Scale = scale
				s.Size = Heights[i]
				s.Gap = 32
				s.Speed = Speeds[speed]
				f.Advance(dt, m, s)
				m.Buttons = Primary
				f.Advance(dt, m, s)
				for _, p := range []image.Point{{750, 430}, {350, 350}, {800, 600}, {680, 480}} {
					m.Pointer = p
					sc := f.Advance(dt, m, s)
					if sc.Pose.Action != Grab {
						t.Fatal("drag lost")
					}
					k := float64(sc.Height) / UnitHeight
					sn, cs := math.Sincos(sc.Pose.Heading)
					px := float64(sc.Origin.X) + 32.83*k*cs
					py := float64(sc.Origin.Y) + (32.83*sn*Pitch-3.75*rise)*k
					if math.Hypot(px-float64(p.X), py-float64(p.Y)) > k*2+.8 {
						t.Fatalf("paw slipped at scale %v and speed %v", scale, speed)
					}
				}
			}
		}
	}
}

func TestChaseAndShake(t *testing.T) {
	m := middle()
	for speed := 0; speed < 3; speed++ {
		var f Follower
		s := Defaults()
		s.Speed = Speeds[speed]
		f.Advance(dt, m, s)
		m.Pointer.X += 130
		f.Advance(dt, m, s)
		if (f.x == float64(m.Pointer.X)) != (speed == 2) {
			t.Fatalf("unexpected delay at speed %d", speed)
		}
		for i := 0; i < 180; i++ {
			f.Advance(dt, m, s)
		}
		if f.x != float64(m.Pointer.X) {
			t.Error("did not settle")
		}
		m.Pointer.X -= 130
	}
	for _, a := range []Action{Purr, Tumble} {
		var f Follower
		s := Defaults()
		for i := 0; i < 120; i++ {
			f.Advance(dt, m, s)
		}
		step := 4
		if a == Tumble {
			step = 35
		}
		var sc Scene
		for i := 0; i < 6; i++ {
			for j := 0; j < 5; j++ {
				m.Pointer.X += step
				sc = f.Advance(dt, m, s)
			}
			step = -step
		}
		if sc.Pose.Action != a {
			t.Fatalf("shake returned %d, expected %d", sc.Pose.Action, a)
		}
	}
}

func TestNegativeAndScaledDisplays(t *testing.T) {
	var f Follower
	var r Renderer
	for _, screen := range []image.Rectangle{image.Rect(-1920, -200, 0, 880), image.Rect(0, 0, 2560, 1440)} {
		for _, p := range []image.Point{screen.Min, screen.Max.Sub(image.Pt(1, 1)), image.Pt(screen.Min.X, screen.Max.Y-1), image.Pt(screen.Max.X-1, screen.Min.Y)} {
			m := Sample{Screen: screen, Pointer: p, Scale: 1.5}
			crossing := f.previous.Screen != screen
			sc := f.Advance(dt, m, Defaults())
			if crossing && (f.x != float64(p.X) || f.y != float64(p.Y)) {
				t.Fatal("interpolated between separate displays")
			}
			// Corner-to-corner travel within one display is a normal chase.
			for i := 0; i < 60; i++ {
				sc = f.Advance(dt, m, Defaults())
			}
			fr := r.Render(sc.Pose, sc.Height)
			pos := fr.Place(sc.Origin, screen)
			if !fr.Ink.Add(pos).In(screen) {
				t.Errorf("cat outside %v at %v", screen, p)
			}
			if math.Hypot(float64(pos.X+fr.Origin.X-p.X), float64(pos.Y+fr.Origin.Y-p.Y)) > 150 {
				t.Error("cat lost on screen change")
			}
		}
	}
}

func TestFidgets(t *testing.T) {
	s, m := Defaults(), middle()
	var f Follower
	seen := map[Action]bool{}
	for rest := 0; rest < 3; rest++ {
		asleep := false
		for i := 0; i < 450; i++ {
			sc := f.Advance(dt, m, s)
			seen[sc.Pose.Action] = true
			asleep = sc.Pose.Action == Sleep
		}
		if !asleep {
			t.Fatal("fidgets delay the nap")
		}
		m.Pointer.X += 40
		f.Advance(dt, m, s)
	}
	for a := Look; a <= Dance; a++ {
		if a != Jump && !seen[a] {
			t.Errorf("never plays action %d", a)
		}
	}
	// Moving the pointer interrupts a fidget at once.
	f = Follower{}
	for i := 0; i < 150; i++ {
		f.Advance(dt, m, s)
	}
	if !fidget(f.act) {
		t.Fatalf("no fidget at rest, got %d", f.act)
	}
	m.Pointer.X += 30
	if sc := f.Advance(dt, m, s); !moving(sc.Pose.Action) {
		t.Fatalf("fidget continues while following, got %d", sc.Pose.Action)
	}
	// Reduce motion keeps the companion still.
	f, s.Still = Follower{}, true
	for i := 0; i < 400; i++ {
		if sc := f.Advance(dt, m, s); sc.Pose.Action != Idle {
			t.Fatal("reduced-motion cat fidgets")
		}
	}
}

func TestDoubleClickHops(t *testing.T) {
	for _, wait := range []int{6, 40} {
		var f Follower
		s, m := Defaults(), middle()
		f.Advance(dt, m, s)
		var sc Scene
		for click := 0; click < 2; click++ {
			m.Buttons = Primary
			sc = f.Advance(dt, m, s)
			if click == 0 && sc.Pose.Action != Tap {
				t.Fatal("a single click must tap")
			}
			m.Buttons = 0
			for i := 0; click == 0 && i < wait; i++ {
				f.Advance(dt, m, s)
			}
		}
		want := Jump
		if wait == 40 {
			want = Tap
		}
		if sc.Pose.Action != want {
			t.Fatalf("second click after %d frames gave %d, want %d", wait, sc.Pose.Action, want)
		}
	}
}

func TestTripleClickDances(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	f.Advance(dt, m, s)
	var sc Scene
	for i := 0; i < 3*12; i++ {
		m.Buttons = 0
		if i%12 < 5 {
			m.Buttons = Primary
		}
		sc = f.Advance(dt, m, s)
	}
	m.Pointer.X++ // a slip of the hand
	for i := 0; i < 60; i++ {
		sc = f.Advance(dt, m, s)
	}
	if sc.Pose.Action != Dance {
		t.Fatalf("triple-click gave %d", sc.Pose.Action)
	}
	m.Pointer.X += 40
	if sc = f.Advance(dt, m, s); !moving(sc.Pose.Action) {
		t.Fatal("dance continues while following")
	}
}
