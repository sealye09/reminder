package main

import (
	"log"

	"github.com/egoist/mygo"
)

// notify shows a system notification; clicking it opens the reminder.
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
	n.OnClick(func() {
		if id != "" {
			a.selectReminder(id)
		}
		a.show()
		n.Close()
	})
	if err := n.Show(); err != nil {
		log.Println("notification:", err)
	}
}
