package main

import (
	"catcursor/internal/cat"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMenuSavesPreferences(t *testing.T) {
	a := app{settings: cat.Defaults(), config: filepath.Join(t.TempDir(), "prefs", "preferences.json")}
	for _, item := range []int{coatFirst + 1, sizeFirst + 3, gapFirst, speedFirst + 2, nap, still, toggle} {
		if a.choose(item) {
			t.Error("early exit")
		}
	}
	data, err := os.ReadFile(a.config)
	if err != nil {
		t.Fatal(err)
	}
	var saved cat.Settings
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved != a.settings || saved.Coat != cat.Ginger || saved.Size != 104 || saved.Gap != 1 || saved.Speed != 100 || !saved.NoSleep || !saved.Still || !a.paused {
		t.Error("menu did not round trip")
	}
	a.choose(reset)
	if a.settings != cat.Defaults() || !a.choose(quit) {
		t.Error("reset or quit failed")
	}
}

type dummy struct {
	visible      bool
	draws, hides int
}

func (d *dummy) sample() (cat.Sample, bool, error) {
	return cat.Sample{Pointer: image.Pt(400, 400), Scale: 1}, d.visible, nil
}
func (d *dummy) paint(*image.RGBA, image.Point, bool) error { d.draws++; return nil }
func (d *dummy) hide()                                      { d.hides++ }
func (d *dummy) close()                                     {}
func TestVisibility(t *testing.T) {
	a := app{settings: cat.Defaults()}
	o := &dummy{visible: true}
	now := time.Now()
	tick := func() {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	tick()
	a.choose(toggle)
	tick()
	tick()
	a.choose(toggle)
	tick()
	o.visible = false
	tick()
	tick()
	if o.draws != 2 || o.hides != 2 || a.shown {
		t.Fatalf("unexpected visibility: %+v", o)
	}
}
