// Reminder is a small reminder app in native UI: a time of day, an optional
// repeat, a tray icon, a notification when it is due, and starting with the
// system. Its window and its tray follow the system's light or dark
// appearance.
package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"

	"reminder/internal/model"
)

//go:embed resources/tray.png
var trayIcon []byte

func main() {
	// One instance: launching the app again brings the running one forward.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	a := newApp()
	mygo.App.OnSecondInstance(func([]string, string) { a.show() })

	// The window chrome and the native view take the appearance the user
	// chose: the system's light or dark, or one of them.
	mygo.Theme.SetSource(themeSource(a.settings.Theme))

	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.stopOnce.Do(func() { close(a.done) })
		if a.tray != nil {
			a.tray.Destroy()
		}
	})

	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// themeSource turns the theme the user chose into the source the window
// chrome and the native view follow.
func themeSource(m model.ThemeMode) mygo.ThemeSource {
	switch m {
	case model.ThemeLight:
		return mygo.ThemeLight
	case model.ThemeDark:
		return mygo.ThemeDark
	}
	return mygo.ThemeSystem
}
