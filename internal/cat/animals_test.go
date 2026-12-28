package cat

import (
	"image"
	"math"
	"testing"
)

func TestAnimalsFitAndPremultiply(t *testing.T) {
	for c := firstAnimal; int(c) < Coats; c++ {
		t.Run(c.Name(), func(t *testing.T) {
			t.Parallel()
			var r Renderer
			for action := Idle; action <= Tumble; action++ {
				for i := 0; i < 16; i++ {
					p := Pose{Action: action, Heading: math.Pi * float64(i) / 8, Phase: math.Mod(float64(i)*.41, 1), Coat: c}
					frame := r.Render(p, 40)
					if frame.Ink.Empty() || !frame.Ink.In(frame.Image.Rect.Inset(2)) {
						t.Errorf("clipped at %v in %#v", frame.Ink, p)
					}
					data := frame.Image.Pix
					for k := 0; k < len(data); k += 4 {
						if max(data[k], data[k+1], data[k+2]) > data[k+3] {
							t.Fatalf("unpremultiplied pixel at %d for %v", k, p)
						}
					}
				}
			}
		})
	}
}

// Every companion must leave the hotspot in view while it follows, and put a
// paw or beak on it for a click or drag.
func TestPointerStaysClear(t *testing.T) {
	for c := range Coats {
		t.Run(Coat(c).Name(), func(t *testing.T) {
			t.Parallel()
			pointerStaysClear(t, Coat(c))
		})
	}
}

func pointerStaysClear(t *testing.T, c Coat) {
	screen := image.Rect(0, 0, 1200, 800)
	var r Renderer
	s := Defaults()
	s.Coat, s.Gap, s.Size = c, 0, 104
	// near reports solid ink within a few pixels of the hotspot.
	near := func(m Sample, sc Scene, within int) bool {
		f := r.Render(sc.Pose, sc.Height)
		at := m.Pointer.Sub(f.Place(sc.Origin, screen))
		for y := -within; y <= within; y++ {
			for x := -within; x <= within; x++ {
				if f.Image.RGBAAt(at.X+x, at.Y+y).A >= 250 {
					return true
				}
			}
		}
		return false
	}
	for i := 0; i < 24; i++ {
		var f Follower
		sn, cs := math.Sincos(float64(i) * tau / 24)
		m := Sample{Screen: screen, Scale: 1}
		for j := 0; j < 36; j++ {
			d := float64(j-20) * 9
			m.Pointer = image.Pt(600+int(cs*d), 450+int(sn*d))
			sc := f.Advance(dt, m, s)
			if j > 20 && j%3 == 0 && near(m, sc, 0) {
				t.Fatalf("hides the pointer while moving at %d degrees", i*15)
			}
		}
	}
	var f Follower
	m := Sample{Screen: screen, Scale: 1, Pointer: image.Pt(600, 450)}
	f.Advance(dt, m, s)
	m.Buttons = Primary
	touched := false
	for j := 0; j < 18; j++ {
		sc := f.Advance(dt, m, s)
		touched = touched || sc.Pose.Action == Tap && near(m, sc, 6)
	}
	if !touched {
		t.Error("misses the pointer on a click")
	}
	for j := 0; j < 30; j++ {
		m.Pointer.X += 3
		sc := f.Advance(dt, m, s)
		if j > 5 && j%4 == 0 && (sc.Pose.Action != Grab || !near(m, sc, 8)) {
			t.Fatal("lets go of the pointer in a drag")
		}
	}
}
