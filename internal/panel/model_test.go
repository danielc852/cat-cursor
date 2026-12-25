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
		m.Down(image.Pt(383, 56).Mul(k), &s)
		m.Up()
		for row := 0; row < 3; row++ {
			m.Down(image.Pt(40, 264+61*row).Mul(k), &s)
			m.Drag(image.Pt(600, 280).Mul(k), &s)
			m.Up()
		}
		if s.Coat != cat.Ginger || s.Size != 116 || s.Gap != 32 || s.Speed != 100 {
			t.Fatalf("wrong settings: %+v", s)
		}
		m.Key(Less, &s)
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
