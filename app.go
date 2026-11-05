package main

import (
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"reminder/internal/format"
	"reminder/internal/model"
)

// app is the state of the window and the tray. Its view builds the
// interface from it on the main thread.
type app struct {
	settings model.Settings
	path     string // the settings file, empty when the app has no data directory
	formats  string // the locale of the user's regional formats
	selected string // the reminder the editor shows

	win  *mygo.Window
	tray *mygo.Tray
	// notes are the notifications shown, by ID. A reminder that fires again
	// shows a notification under the same ID: the one before it is closed
	// first, so that the tray icon it borrowed is free for the next.
	notes map[string]*mygo.Notification

	plans    chan model.Plan
	done     chan struct{}
	stopOnce sync.Once
	traySig  string

	quitting    bool
	showOnReady bool
	openAtLogin bool
	// editing is whether the narrow window shows the editor rather than
	// the list; the wide window shows both.
	editing bool
}

func newApp() *app {
	a := &app{
		plans: make(chan model.Plan, 1),
		done:  make(chan struct{}),
		notes: map[string]*mygo.Notification{},
	}
	a.settings = model.DefaultSettings()
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		a.path = filepath.Join(dir, "settings.json")
		a.settings = model.Load(a.path)
	}
	if len(a.settings.Reminders) > 0 {
		a.selected = a.settings.Reminders[0].ID
	}
	return a
}

func (a *app) ready() {
	a.formats = mygo.App.Region().FormatLocale(format.FallbackLocale)
	a.openAtLogin = mygo.App.OpenAtLogin()

	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "提醒",
		Width:     720,
		Height:    580,
		MinWidth:  420,
		MinHeight: 520,
		StateKey:  "main",
		// Started by the system at login: stay in the tray until asked.
		Hidden:  mygo.App.WasOpenedAtLogin() && !a.showOnReady,
		Content: ui.View(a.view),
	})
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting {
			return
		}
		// Closing keeps the reminders running: hide to the tray.
		e.PreventDefault()
		a.win.Hide()
	})

	a.initTray()

	a.reschedule()
	go a.schedule()
	go a.tick()
}

// changed applies the settings: they are saved, the schedule follows, and
// the window and tray menu are drawn again.
func (a *app) changed() {
	a.settings.Normalize()
	a.save()
	a.reschedule()
	a.syncTray()
	a.redraw()
}

func (a *app) redraw() {
	if a.win != nil {
		a.win.Invalidate()
	}
}

// save writes the settings beside the app's other data. Failures leave the
// app working with the settings of this run.
func (a *app) save() {
	if a.path == "" {
		return
	}
	model.Save(a.path, a.settings)
}

// locale is the locale dates and names are written in: the user's regional
// formats with the app's language.
func (a *app) locale() string {
	if a.formats == "" {
		return format.FallbackLocale
	}
	return a.formats
}

// show brings the window to the front, from the tray or another launch.
func (a *app) show() {
	if a.win == nil {
		a.showOnReady = true
		return
	}
	a.win.Restore()
	a.win.Show()
	a.win.Focus()
}

func (a *app) findReminder(id string) *model.Reminder {
	for i := range a.settings.Reminders {
		if a.settings.Reminders[i].ID == id {
			return &a.settings.Reminders[i]
		}
	}
	return nil
}

func (a *app) selectedReminder() *model.Reminder {
	if r := a.findReminder(a.selected); r != nil {
		return r
	}
	if len(a.settings.Reminders) > 0 {
		a.selected = a.settings.Reminders[0].ID
		return &a.settings.Reminders[0]
	}
	a.selected = ""
	return nil
}

func (a *app) selectReminder(id string) {
	if a.findReminder(id) == nil {
		return
	}
	a.selected = id
	a.editing = true
	a.redraw()
}

func (a *app) addReminder() {
	r := model.New()
	a.settings.Reminders = append(a.settings.Reminders, r)
	a.selected = r.ID
	a.editing = true
	a.changed()
}

func (a *app) deleteReminder(id string) {
	for i := range a.settings.Reminders {
		if a.settings.Reminders[i].ID != id {
			continue
		}
		a.settings.Reminders = append(a.settings.Reminders[:i], a.settings.Reminders[i+1:]...)
		if a.selected == id {
			a.selected = ""
			if i < len(a.settings.Reminders) {
				a.selected = a.settings.Reminders[i].ID
			} else if i > 0 {
				a.selected = a.settings.Reminders[i-1].ID
			}
		}
		a.editing = false
		a.changed()
		return
	}
}

// setReminderEnabled turns one reminder on or off, from the window or the
// tray.
func (a *app) setReminderEnabled(id string, on bool) {
	r := a.findReminder(id)
	if r == nil || r.Enabled == on {
		return
	}
	r.Enabled = on
	if on && r.Repeat == model.RepeatInterval && !r.NextAt.After(time.Now()) {
		// Count from the start time kept: enabling again restarts the
		// countdown, not the time of day it counts from.
		r.StartInterval(r.IntervalStart(time.Now()))
	}
	a.changed()
}

// setRepeat changes the repeat and, for an interval, starts it now.
func (a *app) setRepeat(r *model.Reminder, m model.RepeatMode) {
	if r.Repeat == m {
		return
	}
	r.Repeat = m
	if m == model.RepeatInterval {
		if r.Every < 1 {
			r.Every = 30
		}
		r.RestartInterval(time.Now())
	}
	a.changed()
}

// setTheme applies the appearance the user chose and keeps it.
func (a *app) setTheme(m model.ThemeMode) {
	if a.settings.Theme == m {
		return
	}
	a.settings.Theme = m
	mygo.Theme.SetSource(themeSource(m))
	a.changed()
}

// setOpenAtLogin registers the app to start with the system, or removes it.
func (a *app) setOpenAtLogin(on bool) {
	if err := mygo.App.SetOpenAtLogin(on); err != nil {
		log.Println("open at login:", err)
		a.openAtLogin = mygo.App.OpenAtLogin()
	} else {
		a.openAtLogin = on
	}
	a.syncTray()
	a.redraw()
}
