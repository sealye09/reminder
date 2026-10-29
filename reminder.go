package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// repeatMode is how often a reminder comes back.
type repeatMode string

const (
	repeatOnce     repeatMode = "once"
	repeatDaily    repeatMode = "daily"
	repeatWeekdays repeatMode = "weekdays"
	repeatWeekly   repeatMode = "weekly"
	repeatInterval repeatMode = "interval"
)

// repeatOrder is the order the repeat options show in.
var repeatOrder = []repeatMode{
	repeatOnce, repeatDaily, repeatWeekdays, repeatWeekly, repeatInterval,
}

// intervalUnit is the unit of an interval repeat.
type intervalUnit string

const (
	unitMinutes intervalUnit = "minutes"
	unitHours   intervalUnit = "hours"
)

// themeMode is the appearance the user chose.
type themeMode string

const (
	themeSystem themeMode = "system"
	themeLight  themeMode = "light"
	themeDark   themeMode = "dark"
)

var themeOrder = []themeMode{themeSystem, themeLight, themeDark}

// appLanguage is the language of the app's own texts; dates and times
// follow it and the user's regional formats.
const appLanguage = "zh-CN"

// reminder is one alarm the app keeps.
type reminder struct {
	ID        string       `json:"id"`
	Message   string       `json:"message"`
	Enabled   bool         `json:"enabled"`
	Repeat    repeatMode   `json:"repeat"`
	Hour      int          `json:"hour"`
	Minute    int          `json:"minute"`
	Weekday   int          `json:"weekday"` // 0 is Sunday, as time.Weekday.
	Every     int          `json:"every"`   // the count of an interval repeat
	Unit      intervalUnit `json:"unit"`    // its unit
	NextAt    time.Time    `json:"nextAt,omitempty"`
	LastFired time.Time    `json:"lastFired,omitempty"`
}

func (r *reminder) normalize() {
	if r.ID == "" {
		r.ID = newReminderID()
	}
	r.Hour = clampInt(r.Hour, 0, 23)
	r.Minute = clampInt(r.Minute, 0, 59)
	if !validRepeat(r.Repeat) {
		r.Repeat = repeatDaily
	}
	r.Weekday = ((r.Weekday % 7) + 7) % 7
	switch r.Unit {
	case unitHours:
		if r.Every < 1 {
			r.Every = 2
		}
		r.Every = clampInt(r.Every, 1, 168)
	case unitMinutes:
		if r.Every < 1 {
			r.Every = 30
		}
		r.Every = clampInt(r.Every, 1, 1440)
	default:
		r.Unit = unitMinutes
		if r.Every < 1 {
			r.Every = 30
		}
		r.Every = clampInt(r.Every, 1, 1440)
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func validRepeat(m repeatMode) bool {
	for _, r := range repeatOrder {
		if r == m {
			return true
		}
	}
	return false
}

func newReminderID() string {
	return fmt.Sprintf("r%d", time.Now().UnixNano())
}

// settings is what the app keeps between launches. It is read and changed
// on the main thread only; the scheduler gets copies of it as a plan.
type settings struct {
	Theme     themeMode  `json:"theme"`
	Reminders []reminder `json:"reminders"`
}

// storedSettings reads both the current shape and the one of versions
// before multiple reminders, whose fields sat at the top level.
type storedSettings struct {
	Theme     themeMode  `json:"theme"`
	Reminders []reminder `json:"reminders"`
	Message   string     `json:"message"`
	Hour      *int       `json:"hour"`
	Minute    *int       `json:"minute"`
	Repeat    repeatMode `json:"repeat"`
	Weekday   *int       `json:"weekday"`
	Enabled   *bool      `json:"enabled"`
	LastFired time.Time  `json:"lastFired"`
}

func defaultSettings() settings {
	return settings{
		Theme: themeSystem,
		Reminders: []reminder{{
			ID:      newReminderID(),
			Message: "起来走走，喝口水。",
			Enabled: true,
			Repeat:  repeatDaily,
			Hour:    9,
			Every:   30,
			Unit:    unitMinutes,
		}},
	}
}

func (s *settings) normalize() {
	if s.Theme != themeLight && s.Theme != themeDark {
		s.Theme = themeSystem
	}
	for i := range s.Reminders {
		s.Reminders[i].normalize()
	}
}

// dueItem is one reminder the scheduler fires at a time.
type dueItem struct {
	id string
	at time.Time
}

// plan is the schedule the scheduler waits for: the reminders due first.
type plan struct {
	enabled bool
	items   []dueItem
}

// app is the state of the window and the tray. Its view builds the
// interface from it on the main thread.
type app struct {
	settings settings
	path     string // the settings file, empty when the app has no data directory
	formats  string // the locale of the user's regional formats
	selected string // the reminder the editor shows

	win  *mygo.Window
	tray *mygo.Tray

	plans    chan plan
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
		plans: make(chan plan, 1),
		done:  make(chan struct{}),
	}
	a.settings = defaultSettings()
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		a.path = filepath.Join(dir, "settings.json")
		a.load()
	}
	if len(a.settings.Reminders) > 0 {
		a.selected = a.settings.Reminders[0].ID
	}
	return a
}

func (a *app) ready() {
	a.formats = mygo.App.Region().FormatLocale(appLanguage)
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

	a.reschedule()
	go a.schedule()
	go a.tick()
}

// changed applies the settings: they are saved, the schedule follows, and
// the window and tray menu are drawn again.
func (a *app) changed() {
	a.settings.normalize()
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

// reschedule hands the scheduler the reminders due first. The channel
// holds one plan, so a stale one never delays the next.
func (a *app) reschedule() {
	p := a.planNow(time.Now())
	select {
	case <-a.plans:
	default:
	}
	a.plans <- p
}

// planNow is the earliest due reminders: those that share its time, within
// a second, so that reminders set to the same minute all fire.
func (a *app) planNow(now time.Time) plan {
	var earliest time.Time
	for i := range a.settings.Reminders {
		r := &a.settings.Reminders[i]
		if !r.Enabled {
			continue
		}
		if d := nextDue(now, *r); earliest.IsZero() || d.Before(earliest) {
			earliest = d
		}
	}
	if earliest.IsZero() {
		return plan{}
	}
	p := plan{enabled: true}
	for i := range a.settings.Reminders {
		r := &a.settings.Reminders[i]
		if !r.Enabled {
			continue
		}
		if d := nextDue(now, *r); !d.After(earliest.Add(time.Second)) {
			p.items = append(p.items, dueItem{id: r.ID, at: d})
		}
	}
	return p
}

// schedule waits for the plan's time, then fires it on the main thread.
func (a *app) schedule() {
	var p plan
	for {
		var timer *time.Timer
		var due <-chan time.Time
		if p.enabled && len(p.items) > 0 {
			d := time.Until(p.items[0].at)
			if d < 0 {
				d = 0
			}
			timer = time.NewTimer(d)
			due = timer.C
		}
		select {
		case <-a.done:
			if timer != nil {
				timer.Stop()
			}
			return
		case next := <-a.plans:
			if timer != nil {
				timer.Stop()
			}
			p = next
		case <-due:
			items := p.items
			a.win.Update(func() { a.fire(items) })
			p = plan{}
		}
	}
}

// tick redraws the window as the clock moves on, so the next reminder it
// shows stays right: a time due today is written as tomorrow after midnight.
func (a *app) tick() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-a.done:
			return
		case <-t.C:
			a.redraw()
		}
	}
}

// fire runs on the main thread when reminders are due.
func (a *app) fire(items []dueItem) {
	for _, item := range items {
		r := a.findReminder(item.id)
		if r == nil || !r.Enabled {
			continue
		}
		r.LastFired = item.at.In(time.Local)
		if r.Repeat == repeatOnce {
			r.Enabled = false
		}
		if r.Repeat == repeatInterval {
			r.NextAt = item.at.Add(intervalStep(*r))
		}
		a.notify(r.ID, a.messageOf(*r))
	}
	a.changed()
}

func (a *app) messageOf(r reminder) string {
	if m := strings.TrimSpace(r.Message); m != "" {
		return m
	}
	return "时间到了。"
}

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

func (a *app) findReminder(id string) *reminder {
	for i := range a.settings.Reminders {
		if a.settings.Reminders[i].ID == id {
			return &a.settings.Reminders[i]
		}
	}
	return nil
}

func (a *app) selectedReminder() *reminder {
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
	r := reminder{
		ID:      newReminderID(),
		Enabled: true,
		Repeat:  repeatDaily,
		Hour:    9,
		Every:   30,
		Unit:    unitMinutes,
	}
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
	if on && r.Repeat == repeatInterval && !r.NextAt.After(time.Now()) {
		r.NextAt = time.Now().Add(intervalStep(*r))
	}
	a.changed()
}

// setTheme applies the appearance the user chose and keeps it.
func (a *app) setTheme(m themeMode) {
	if a.settings.Theme == m {
		return
	}
	a.settings.Theme = m
	mygo.Theme.SetSource(themeSource(m))
	a.changed()
}

func themeSource(m themeMode) mygo.ThemeSource {
	switch m {
	case themeLight:
		return mygo.ThemeLight
	case themeDark:
		return mygo.ThemeDark
	}
	return mygo.ThemeSystem
}

func themeLabel(m themeMode) string {
	switch m {
	case themeLight:
		return "浅色"
	case themeDark:
		return "深色"
	}
	return "跟随系统"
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
			Label:   truncate(a.messageOf(r), 20),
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
	items := make([]*mygo.MenuItem, 0, len(themeOrder))
	for _, m := range themeOrder {
		mode := m
		items = append(items, &mygo.MenuItem{
			Label:   themeLabel(mode),
			Type:    mygo.MenuItemRadio,
			Checked: a.settings.Theme == mode,
			Click:   func(*mygo.MenuItem, *mygo.Window) { a.setTheme(mode) },
		})
	}
	return items
}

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

func (a *app) load() {
	if a.path == "" {
		return
	}
	b, err := os.ReadFile(a.path)
	if err != nil {
		return
	}
	var raw storedSettings
	if err := json.Unmarshal(b, &raw); err != nil {
		log.Println("settings:", err)
		return
	}
	a.settings = settings{Theme: raw.Theme, Reminders: raw.Reminders}
	if len(a.settings.Reminders) == 0 && raw.Hour != nil {
		// A reminder saved before the app kept several.
		r := reminder{
			ID:        newReminderID(),
			Message:   raw.Message,
			Enabled:   true,
			Repeat:    raw.Repeat,
			Hour:      *raw.Hour,
			Every:     30,
			Unit:      unitMinutes,
			LastFired: raw.LastFired,
		}
		if raw.Minute != nil {
			r.Minute = *raw.Minute
		}
		if raw.Weekday != nil {
			r.Weekday = *raw.Weekday
		}
		if raw.Enabled != nil {
			r.Enabled = *raw.Enabled
		}
		a.settings.Reminders = []reminder{r}
	}
	a.settings.normalize()
}

// save writes the settings beside the app's other data. Failures leave the
// app working with the settings of this run.
func (a *app) save() {
	if a.path == "" {
		return
	}
	b, err := json.MarshalIndent(a.settings, "", "  ")
	if err != nil {
		return
	}
	tmp := a.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		log.Println("save settings:", err)
		return
	}
	if err := os.Rename(tmp, a.path); err != nil {
		log.Println("save settings:", err)
	}
}

func intervalStep(r reminder) time.Duration {
	n := r.Every
	if n < 1 {
		n = 1
	}
	if r.Unit == unitHours {
		return time.Duration(n) * time.Hour
	}
	return time.Duration(n) * time.Minute
}

// nextDue is when the reminder comes next, after now, in local time.
func nextDue(now time.Time, r reminder) time.Time {
	if r.Repeat == repeatInterval {
		return nextInterval(now, r)
	}
	return nextRun(now, r)
}

// nextInterval skips the intervals missed while the app was not running.
func nextInterval(now time.Time, r reminder) time.Time {
	step := intervalStep(r)
	next := r.NextAt.In(time.Local)
	if next.IsZero() || next.After(now) {
		if next.IsZero() {
			return now.In(time.Local).Add(step)
		}
		return next
	}
	missed := now.Sub(next)/step + 1
	return next.Add(missed * step)
}

// nextRun is the next time of day the reminder comes back, after now.
func nextRun(now time.Time, r reminder) time.Time {
	now = now.In(time.Local)
	at := time.Date(now.Year(), now.Month(), now.Day(), r.Hour, r.Minute, 0, 0, time.Local)
	switch r.Repeat {
	case repeatOnce, repeatDaily:
		if !at.After(now) {
			at = at.AddDate(0, 0, 1)
		}
	case repeatWeekdays:
		for i := 0; i < 8; i++ {
			if at.After(now) && at.Weekday() != time.Saturday && at.Weekday() != time.Sunday {
				return at
			}
			at = at.AddDate(0, 0, 1)
		}
	case repeatWeekly:
		for i := 0; i < 8; i++ {
			if at.After(now) && int(at.Weekday()) == r.Weekday {
				return at
			}
			at = at.AddDate(0, 0, 1)
		}
	}
	return at
}

// locale is the locale dates and names are written in: the user's regional
// formats with the app's language.
func (a *app) locale() string {
	if a.formats == "" {
		return appLanguage
	}
	return a.formats
}

// formatClock writes a time of day, in the user's regional formats.
func (a *app) formatClock(hour, minute int) string {
	return i18n.FormatDate(a.locale(), time.Date(2000, 1, 1, hour, minute, 0, 0, time.Local),
		i18n.DateOptions{Time: i18n.ShortStyle})
}

func (a *app) weekdayName(w time.Weekday) string {
	names := i18n.Weekdays(a.locale(), i18n.Wide, true)
	return names[int(w)%7]
}

// weekdayOptions lists the days Monday first, as the weekday menu shows
// them; index i is time.Weekday((i+1)%7).
func (a *app) weekdayOptions() []string {
	names := i18n.Weekdays(a.locale(), i18n.Wide, true)
	out := make([]string, 7)
	for i := range out {
		out[i] = names[(i+1)%7]
	}
	return out
}

func repeatLabel(m repeatMode) string {
	switch m {
	case repeatOnce:
		return "仅一次"
	case repeatDaily:
		return "每天"
	case repeatWeekdays:
		return "工作日"
	case repeatWeekly:
		return "每周"
	case repeatInterval:
		return "每隔"
	}
	return "每天"
}

func (a *app) repeatOptions() []string {
	out := make([]string, len(repeatOrder))
	for i, m := range repeatOrder {
		out[i] = repeatLabel(m)
	}
	return out
}

func unitLabel(u intervalUnit) string {
	if u == unitHours {
		return "小时"
	}
	return "分钟"
}

func unitByLabel(label string) intervalUnit {
	if label == "小时" {
		return unitHours
	}
	return unitMinutes
}

// scheduleText is the short line the reminder list shows.
func (a *app) scheduleText(r reminder) string {
	switch r.Repeat {
	case repeatOnce:
		return "仅一次 · " + a.formatClock(r.Hour, r.Minute)
	case repeatDaily:
		return "每天 " + a.formatClock(r.Hour, r.Minute)
	case repeatWeekdays:
		return "工作日 " + a.formatClock(r.Hour, r.Minute)
	case repeatWeekly:
		return "每周 " + a.weekdayName(time.Weekday(r.Weekday)) + " " + a.formatClock(r.Hour, r.Minute)
	case repeatInterval:
		return fmt.Sprintf("每 %d %s", r.Every, unitLabel(r.Unit))
	}
	return ""
}

func (a *app) countLabel() string {
	enabled := 0
	for i := range a.settings.Reminders {
		if a.settings.Reminders[i].Enabled {
			enabled++
		}
	}
	if len(a.settings.Reminders) == 0 {
		return "还没有提醒"
	}
	return fmt.Sprintf("%d 条提醒 · %d 条运行中", len(a.settings.Reminders), enabled)
}
