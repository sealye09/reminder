package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
)

// initTray puts the icon in the notification area; failure only costs the
// tray, the window still works.
func (a *app) initTray() {
	if tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "reminder",
		Icon:    trayIcon,
		ToolTip: "提醒",
	}); err != nil {
		log.Println("tray:", err)
	} else {
		a.tray = tray
		a.syncTray()
		// A left click opens the window; the menu opens on a right click.
		tray.OnClick(a.show)
	}
}

// syncTray rebuilds the tray menu, but only when its contents changed.
func (a *app) syncTray() {
	if a.tray == nil {
		return
	}
	sig := a.traySignature()
	if sig == a.traySig {
		return
	}
	a.traySig = sig

	items := []*mygo.MenuItem{
		{ID: "open", Label: "打开提醒", Click: func(*mygo.MenuItem, *mygo.Window) { a.show() }},
		mygo.Separator(),
	}
	for i := range a.settings.Reminders {
		r := a.settings.Reminders[i]
		id := r.ID
		items = append(items, &mygo.MenuItem{
			ID:      "r-" + id,
			Label:   truncate(r.Body(), 20),
			Type:    mygo.MenuItemCheckbox,
			Checked: r.Enabled,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				a.setReminderEnabled(id, item.Checked)
			},
		})
	}
	if len(a.settings.Reminders) > 0 {
		items = append(items, mygo.Separator())
	}
	items = append(items, &mygo.MenuItem{Label: "主题", Submenu: a.themeMenuItems()})
	items = append(items,
		&mygo.MenuItem{
			ID: "login", Label: "开机自启", Type: mygo.MenuItemCheckbox, Checked: a.openAtLogin,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) { a.setOpenAtLogin(item.Checked) },
		},
		mygo.Separator(),
		&mygo.MenuItem{ID: "quit", Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	)
	a.tray.SetMenu(mygo.NewMenu(items))
}

func (a *app) themeMenuItems() []*mygo.MenuItem {
	items := make([]*mygo.MenuItem, 0, len(themeChoices()))
	for _, c := range themeChoices() {
		mode := c.value
		items = append(items, &mygo.MenuItem{
			Label:   c.label,
			Type:    mygo.MenuItemRadio,
			Checked: a.settings.Theme == mode,
			Click:   func(*mygo.MenuItem, *mygo.Window) { a.setTheme(mode) },
		})
	}
	return items
}

// traySignature is what the tray menu shows, as one line: the menu is
// rebuilt only when it changed.
func (a *app) traySignature() string {
	var b strings.Builder
	b.WriteString(string(a.settings.Theme))
	b.WriteByte('|')
	if a.openAtLogin {
		b.WriteByte('1')
	}
	for i := range a.settings.Reminders {
		r := a.settings.Reminders[i]
		fmt.Fprintf(&b, "|%s:%t:%s", r.ID, r.Enabled, r.Message)
	}
	return b.String()
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}
