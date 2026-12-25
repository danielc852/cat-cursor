package cat

import (
	"image"
	"math"
	"testing"
)

func TestRigFitsAndPremultiplies(t *testing.T) {
	var r Renderer
	for action := Idle; action <= Tumble; action++ {
		for i := 0; i < 28; i++ {
			p := Pose{Action: action, Heading: math.Pi * float64(i) / 14, Phase: math.Mod(float64(i)*.41, 1), Coat: Coat(i % 2)}
			frame := r.Render(p, 56)
			if frame.Ink.Empty() || !frame.Ink.In(frame.Image.Rect.Inset(2)) {
				t.Errorf("pose %#v clipped at %v", p, frame.Ink)
			}
			data := frame.Image.Pix
			for k := 0; k < len(data); k += 4 {
				if max(data[k], data[k+1], data[k+2]) > data[k+3] {
					t.Fatalf("unpremultiplied pixel at %d for %v", k, p)
				}
			}
		}
	}
}

func TestMenuIcon(t *testing.T) {
	for _, coat := range []Coat{Black, Ginger} {
		img := Icon(coat, 64)
		if img.Bounds() != image.Rect(0, 0, 64, 64) || img.RGBAAt(0, 0).A != 0 || img.RGBAAt(32, 32).A != 255 {
			t.Fatal("bad cat icon")
		}
	}
}

func BenchmarkRender(b *testing.B) {
	for _, sample := range []struct {
		name   string
		height int
	}{{"medium", 56}, {"retina", 112}, {"large", 208}} {
		b.Run(sample.name, func(b *testing.B) {
			var r Renderer
			r.Render(Pose{}, sample.height)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				r.Render(Pose{Action: Run, Heading: float64(i%200) * .01, Phase: float64(i%24) / 24}, sample.height)
			}
		})
	}
}
