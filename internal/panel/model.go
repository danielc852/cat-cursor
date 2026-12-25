// Package panel implements the small live settings surface shared by the
// desktop window adapters. All pointer input here is local to that window.
package panel

import (
	"catcursor/internal/cat"
	"golang.org/x/image/font"
	"image"
	"math"
	"time"
)

const Width, Height = 440, 472
const firstY, spacing = 264, 61
const sliderStart, sliderEnd = 31, 409

type Model struct {
	Visible         bool
	scale           float64
	focus, drag     int
	keyboard, dirty bool
	last            time.Time
	lastPointer     image.Point
	base, front     *image.RGBA
	cached          cat.Settings
	text, label     font.Face
	icons           [2]*image.RGBA
	follower        cat.Follower
	renderer        cat.Renderer
}

func (m *Model) Show() {
	m.Visible = true
	m.focus = 0
	m.drag = 0
	m.keyboard = false
	m.dirty = true
	m.follower = cat.Follower{}
	m.last = time.Time{}
}
func (m *Model) Hide() {
	m.Visible = false
	m.drag = 0
	m.base = nil
	m.front = nil
}
func (m *Model) Focus() int   { return m.focus }
func (m *Model) Active() bool { return m.drag != 0 }
func (m *Model) logical(pt image.Point) (float64, float64) {
	scale := m.scale
	if scale == 0 {
		scale = 1
	}
	return float64(pt.X) / scale, float64(pt.Y) / scale
}

func value(s *cat.Settings, row int) (*int, int, int) {
	switch row {
	case 1:
		return &s.Size, 32, 116
	case 2:
		return &s.Gap, 0, 32
	default:
		return &s.Speed, 0, 100
	}
}

func (m *Model) Down(pt image.Point, s *cat.Settings) {
	x, y := m.logical(pt)
	m.drag = 0
	m.keyboard = false
	m.dirty = true
	if y < 92 && x > 291 {
		for i, cx := range []float64{328, 383} {
			if math.Hypot(x-cx, y-56) < 24 {
				m.focus = 0
				s.Coat = cat.Coat(i)
				return
			}
		}
	}
	if x > 16 && x < Width-16 {
		for i := 0; i < 3; i++ {
			if math.Abs(y-float64(firstY+spacing*i)) <= 17 {
				m.focus = i + 1
				m.drag = m.focus
				m.Drag(pt, s)
				return
			}
		}
		if y > 421 && y < 466 {
			s.NoSleep = !s.NoSleep
			m.focus = 4
		}
	}
}

func (m *Model) Drag(pt image.Point, s *cat.Settings) {
	if m.drag == 0 {
		return
	}
	x, _ := m.logical(pt)
	p, lo, hi := value(s, m.drag)
	*p = max(lo, min(hi, lo+int(math.Round((x-sliderStart)*float64(hi-lo)/(sliderEnd-sliderStart)))))
}
func (m *Model) Up() { m.drag = 0 }

type Key int

const (
	Next Key = iota + 1
	Back
	More
	Less
	Activate
	First
	Last
	Cancel
)

func (m *Model) Key(key Key, s *cat.Settings) {
	m.keyboard = true
	m.dirty = true
	switch key {
	case Next:
		m.focus = (m.focus + 1) % 5
		return
	case Back:
		m.focus = (m.focus + 4) % 5
		return
	case Cancel:
		m.Hide()
		return
	}
	switch m.focus {
	case 0:
		if key == Activate {
			s.Coat = 1 - s.Coat
		} else if key == More || key == Last {
			s.Coat = cat.Ginger
		} else {
			s.Coat = cat.Black
		}
	case 4:
		if key == Activate {
			s.NoSleep = !s.NoSleep
		}
		if key == More || key == Last {
			s.NoSleep = false
		}
		if key == Less || key == First {
			s.NoSleep = true
		}
	default:
		p, lo, hi := value(s, m.focus)
		switch key {
		case Less:
			*p = max(lo, *p-1)
		case More:
			*p = min(hi, *p+1)
		case First:
			*p = lo
		case Last:
			*p = hi
		}
	}
}
