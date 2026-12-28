package panel

import (
	"catcursor/internal/cat"
	"image"
	"os"
	"testing"
	"time"
)

func TestControls(t *testing.T) {
	for _, k := range []int{1, 2} {
		var m Model
		s := cat.Defaults()
		size := image.Pt(Width*k, Height*k)
		m.Show()
		now := time.Now()
		img := m.Draw(s, size, image.Pt(-1, -1), 0, now)
		if img == nil || img.Rect.Size() != size {
			t.Fatal("panel failed to draw")
		}
		if path := os.Getenv("CAT_CURSOR_PANEL"); path != "" && k == 2 {
			if err := os.WriteFile(path, cat.PNG(img), 0644); err != nil {
				t.Fatal(err)
			}
		}
		for i := range cat.Coats {
			x, y := portrait(i)
			m.Down(image.Pt(x+9, y-9).Mul(k), &s)
			m.Up()
			if int(s.Coat) != i || s.Size != cat.Defaults().Size {
				t.Fatalf("portrait %d chose %d", i, s.Coat)
			}
		}
		for _, step := range []struct {
			key  Key
			want int
		}{{More, cat.Coats - 1}, {Activate, 0}, {Less, 0}, {Above, 0}, {Below, columns}, {More, columns + 1}, {Above, 1}} {
			m.Key(step.key, &s)
			if int(s.Coat) != step.want {
				t.Fatalf("key %d chose %d, want %d", step.key, s.Coat, step.want)
			}
		}
		for row := 0; row < 3; row++ {
			m.Down(image.Pt(40, firstY+spacing*row).Mul(k), &s)
			m.Drag(image.Pt(600, 280).Mul(k), &s)
			m.Up()
		}
		if s.Coat != cat.Ginger || s.Size != 116 || s.Gap != 32 || s.Speed != 100 {
			t.Fatalf("wrong settings: %+v", s)
		}
		m.Key(Below, &s)
		m.Key(Less, &s)
		m.Key(Above, &s)
		if s.Speed != 99 {
			t.Fatal("missing keyboard step")
		}
		m.Key(Next, &s)
		m.Key(Activate, &s)
		if !s.NoSleep {
			t.Fatal("cannot change sleep")
		}
		m.Key(Cancel, &s)
		if m.Visible {
			t.Fatal("Escape failed")
		}
	}
}
