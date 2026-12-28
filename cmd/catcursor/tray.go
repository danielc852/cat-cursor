//go:build windows || linux

package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"time"

	"catcursor/internal/cat"
	"fyne.io/systray"
)

// All animation, menu state and preferences are owned by the overlay loop.
// Menu notifications and the exit signal only enqueue commands.
type tray struct {
	a     *app
	items map[int]*systray.MenuItem
	done  chan struct{}
	coat  cat.Coat
}

func (t *tray) watch(id int, item *systray.MenuItem) {
	t.items[id] = item
	go func() {
		for {
			select {
			case <-item.ClickedCh:
				select {
				case t.a.actions <- id:
				case <-t.done:
					return
				}
			case <-t.done:
				return
			}
		}
	}()
}
func (t *tray) build() {
	t.items = map[int]*systray.MenuItem{}
	a := t.a
	t.coat = a.settings.Coat
	systray.SetIcon(cat.TrayIcon(t.coat, runtime.GOOS == "windows"))
	systray.SetTitle(title)
	systray.SetTooltip(title)
	t.watch(settingsWindow, systray.AddMenuItem("Settings…", "Choose an animal and adjust tracking"))
	t.watch(toggle, systray.AddMenuItem(a.pauseTitle(), "Show or hide your companion"))
	systray.AddSeparator()
	for _, g := range a.groups() {
		parent := systray.AddMenuItem(g.title, "")
		for i, label := range g.labels {
			t.watch(g.base+i, parent.AddSubMenuItemCheckbox(label, "", i == g.selected))
		}
	}
	for _, o := range a.options() {
		t.watch(o.id, systray.AddMenuItemCheckbox(o.label, "", o.checked))
	}
	systray.AddSeparator()
	t.watch(reset, systray.AddMenuItem("Reset preferences", ""))
	t.watch(quit, systray.AddMenuItem("Quit "+title, ""))
}
func (t *tray) sync() {
	if t.items == nil {
		return
	}
	if t.coat != t.a.settings.Coat {
		t.coat = t.a.settings.Coat
		systray.SetIcon(cat.TrayIcon(t.coat, runtime.GOOS == "windows"))
	}
	t.items[toggle].SetTitle(t.a.pauseTitle())
	check := func(id int, yes bool) {
		item := t.items[id]
		if item.Checked() != yes {
			if yes {
				item.Check()
			} else {
				item.Uncheck()
			}
		}
	}
	for _, g := range t.a.groups() {
		for i := range g.labels {
			check(g.base+i, i == g.selected)
		}
	}
	for _, o := range t.a.options() {
		check(o.id, o.checked)
	}
}

// A separate UI thread is important on Windows. A modal tray menu must not
// block animation, and the native window must be destroyed on its owner thread.
func (a *app) runOverlay(t *tray) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a.refresh = t.sync
	o, err := a.open()
	if err != nil {
		return err
	}
	defer o.close()
	timer := time.NewTimer(0)
	defer timer.Stop()
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)
	for {
		select {
		case <-interrupts:
			return nil
		case id := <-a.actions:
			if a.choose(id) {
				return nil
			}
			if id == toggle {
				t.sync()
			}
			timer.Reset(0)
		case <-timer.C:
			started := time.Now()
			delay, err := a.tick(o, started)
			if err == end {
				return nil
			}
			if err != nil {
				return err
			}
			timer.Reset(max(time.Millisecond, delay-time.Since(started)))
		}
	}
}

func (a *app) withTray() error {
	t := &tray{a: a, done: make(chan struct{})}
	defer close(t.done)
	if a.noTray {
		fmt.Fprintln(os.Stderr, "Cat Cursor is running. Press Ctrl+C in this terminal to quit.")
		return a.runOverlay(t)
	}
	result := make(chan error, 1)
	systray.Run(func() {
		t.build()
		go func() {
			result <- a.runOverlay(t)
			systray.Quit()
		}()
	}, func() {
		select {
		case a.actions <- quit:
		default:
		}
	})
	select {
	case err := <-result:
		return err
	case <-time.After(2 * time.Second):
		return fmt.Errorf("the tray closed before the overlay stopped")
	}
}

// The desktop buffers on little-endian Windows and X11 need premultiplied BGRA.
func bgra(dst, src []byte) {
	for i := 0; i < len(src); i += 4 {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
	}
}
