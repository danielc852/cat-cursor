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

const Width, Height = 440, 712
const firstY, spacing = 504, 61
const sliderStart, sliderEnd = 31, 409

// The portraits sit in a grid between the preview and the sliders.
const columns = 8
const gridX, gridY = 45, 265 // middle of the first portrait
const cellX, cellY = 50, 44

func portrait(i int) (x, y int) { return gridX + i%columns*cellX, gridY + i/columns*cellY }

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
	icons           []*image.RGBA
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
	for i := range cat.Coats {
		cx, cy := portrait(i)
		if math.Hypot(x-float64(cx), y-float64(cy)) < cellY/2 {
			m.focus = 0
			s.Coat = cat.Coat(i)
			return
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
		if y > Height-51 && y < Height-6 {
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
	Above
	Below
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
	if m.focus == 0 {
		at := int(s.Coat)
		switch key {
		case More:
			at = min(at+1, cat.Coats-1)
		case Less:
			at = max(at-1, 0)
		case Above:
			at -= columns
		case Below:
			at += columns
		case First:
			at = 0
		case Last:
			at = cat.Coats - 1
		case Activate:
			at = (at + 1) % cat.Coats
		}
		if at >= 0 && at < cat.Coats {
			s.Coat = cat.Coat(at)
		}
		return
	}
	// Outside the grid, up and down adjust a control like right and left.
	switch key {
	case Above:
		key = More
	case Below:
		key = Less
	}
	switch m.focus {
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
