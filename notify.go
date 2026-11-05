package main

import (
	"log"

	"github.com/egoist/mygo"
)

// notify shows a system notification; clicking it opens the reminder.
//
// A Windows notification borrows a tray icon to show itself, and one shown
// again under the same ID would leave the icon of the one before it in the
// tray: mygo only frees that one as the new notification shows, after this
// code could. Closing it first keeps the reminder from adding an icon each
// time it fires.
func (a *app) notify(id, body string) {
	if !mygo.NotificationsSupported() {
		log.Println("notification: not supported on this system")
		return
	}
	opts := mygo.NotificationOptions{
		Title: "提醒",
		Body:  body,
	}
	if id != "" {
		opts.ID = "reminder-" + id
	}
	n := mygo.NewNotification(opts)
	key := n.ID()
	n.OnClick(func() {
		if id != "" {
			a.selectReminder(id)
		}
		a.show()
		n.Close()
		if a.notes[key] == n {
			delete(a.notes, key)
		}
	})
	if old := a.notes[key]; old != nil {
		old.Close()
	}
	a.notes[key] = n
	if err := n.Show(); err != nil {
		log.Println("notification:", err)
		delete(a.notes, key)
	}
}
