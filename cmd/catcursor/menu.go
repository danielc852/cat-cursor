package main

import (
	"fmt"
	"os"
	"slices"

	"catcursor/internal/cat"
)

const (
	toggle         = 1
	nap            = 2
	still          = 3
	reset          = 4
	quit           = 5
	settingsWindow = 6
	coatFirst      = 10
	sizeFirst      = 20
	gapFirst       = 30
	speedFirst     = 40
)

type option struct {
	id      int
	label   string
	checked bool
}
type group struct {
	title          string
	base, selected int
	labels         []string
}

func (a *app) groups() []group {
	s := a.settings
	return []group{
		{"Cat", coatFirst, int(s.Coat), []string{"Black", "Orange tabby"}},
		{"Cat size", sizeFirst, slices.Index(cat.Heights[:], s.Size), []string{"Small", "Medium", "Large", "Extra large"}},
		{"Pointer gap", gapFirst, slices.Index(cat.Gaps[:], s.Gap), []string{"Close", "Normal", "Wide"}},
		{"Max follow speed", speedFirst, slices.Index(cat.Speeds[:], s.Speed), []string{"Slow chase", "Quick chase", "Instant"}},
	}
}

func (a *app) pauseTitle() string {
	if a.paused {
		return "Resume cat"
	}
	return "Pause cat"
}

func (a *app) options() []option {
	return []option{{nap, "Sleep when idle", !a.settings.NoSleep}, {still, "Reduce motion", a.settings.Still}}
}

func (a *app) choose(id int) bool {
	s := &a.settings
	switch {
	case id == quit:
		return true
	case id == settingsWindow:
		a.openPanel = true
		return false
	case id == toggle:
		a.paused = !a.paused
		return false
	case id == nap:
		s.NoSleep = !s.NoSleep
	case id == still:
		s.Still = !s.Still
	case id == reset:
		*s = cat.Defaults()
	case id >= coatFirst && id < coatFirst+2:
		s.Coat = cat.Coat(id - coatFirst)
	case id >= sizeFirst && id < sizeFirst+4:
		s.Size = cat.Heights[id-sizeFirst]
	case id >= gapFirst && id < gapFirst+3:
		s.Gap = cat.Gaps[id-gapFirst]
	case id >= speedFirst && id < speedFirst+3:
		s.Speed = cat.Speeds[id-speedFirst]
	default:
		return false
	}
	a.commit()
	return false
}

func (a *app) commit() {
	a.follower = cat.Follower{}
	if err := save(a.settings, a.config); err != nil {
		fmt.Fprintln(os.Stderr, "Could not save preferences:", err)
	}
	if a.refresh != nil {
		a.refresh()
	}
}
