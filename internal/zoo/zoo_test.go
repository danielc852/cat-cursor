package zoo

import (
	"image"
	"testing"
)

func TestPortraits(t *testing.T) {
	seen := map[string]bool{}
	for i, a := range Animals {
		if a.Name == "" || seen[a.Name] {
			t.Errorf("animal %d has a missing or repeated name %q", i, a.Name)
		}
		seen[a.Name] = true
		f := Portrait(i, 320)
		if f.Ink.Empty() || !f.Ink.In(f.Image.Rect.Inset(2)) {
			t.Errorf("%s portrait clipped at %v", a.Name, f.Ink)
		}
	}
}

// Clearing only part of a surface would leave pieces of the last animal.
func TestReusedSurface(t *testing.T) {
	var shared Renderer
	for i := range Animals {
		p := Pose{Action: Run, Phase: .3, Heading: float64(i)}
		var fresh Renderer
		a, b := shared.Render(i, p, 56), fresh.Render(i, p, 56)
		if a.Ink != b.Ink || a.Image.Rect != image.Rect(0, 0, 145, 145) || string(a.Image.Pix) != string(b.Image.Pix) {
			t.Fatalf("%s depends on the previous frame", Animals[i].Name)
		}
	}
}

func BenchmarkRender(b *testing.B) {
	for i, a := range Animals {
		b.Run(a.Name, func(b *testing.B) {
			var r Renderer
			b.ReportAllocs()
			for j := 0; b.Loop(); j++ {
				r.Render(i, Pose{Action: Run, Heading: float64(j%200) * .01, Phase: float64(j%24) / 24}, 112)
			}
		})
	}
}
