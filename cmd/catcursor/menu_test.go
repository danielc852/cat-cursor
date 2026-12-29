package main

import (
	"catcursor/internal/cat"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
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

func TestMenuListsEveryAnimal(t *testing.T) {
	a := app{settings: cat.Defaults(), config: ""}
	used := map[int]bool{toggle: true, nap: true, still: true, reset: true, quit: true, settingsWindow: true}
	for _, g := range a.groups() {
		for i := range g.labels {
			if used[g.base+i] {
				t.Errorf("menu id %d is used twice", g.base+i)
			}
			used[g.base+i] = true
		}
	}
	names := a.groups()[0].labels
	if len(names) != cat.Coats || len(names) != 40 {
		t.Fatalf("menu lists %d animals", len(names))
	}
	for i, name := range names {
		a.choose(coatFirst + i)
		if int(a.settings.Coat) != i || !a.settings.Valid() || a.settings.Coat.Name() != name {
			t.Errorf("menu cannot choose %s", name)
		}
	}
	for coat, want := range map[string]string{"Turtle": "Pause turtle", "Bengal cat": "Pause cat"} {
		a.settings.Coat = cat.Coat(slices.Index(names, coat))
		if a.pauseTitle() != want {
			t.Errorf("%s: %q, want %q", coat, a.pauseTitle(), want)
		}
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
