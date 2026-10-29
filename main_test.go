package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func newTestApp(t *testing.T) *app {
	t.Helper()
	a := &app{
		plans: make(chan plan, 1),
		done:  make(chan struct{}),
	}
	a.settings = defaultSettings()
	a.path = filepath.Join(t.TempDir(), "settings.json")
	a.selected = a.settings.Reminders[0].ID
	return a
}

func local(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.Local)
}

func TestNextRun(t *testing.T) {
	daily := reminder{Hour: 8, Repeat: repeatDaily}

	if now, want := local(2026, 10, 29, 7, 0), local(2026, 10, 29, 8, 0); !nextDue(now, daily).Equal(want) {
		t.Errorf("daily before its time: got %v, want %v", nextDue(now, daily), want)
	}
	if now, want := local(2026, 10, 29, 9, 0), local(2026, 10, 30, 8, 0); !nextDue(now, daily).Equal(want) {
		t.Errorf("daily after its time: got %v, want %v", nextDue(now, daily), want)
	}

	once := daily
	once.Repeat = repeatOnce
	if now, want := local(2026, 10, 29, 9, 0), local(2026, 10, 30, 8, 0); !nextDue(now, once).Equal(want) {
		t.Errorf("once: got %v, want %v", nextDue(now, once), want)
	}

	weekdays := reminder{Hour: 9, Repeat: repeatWeekdays}
	// 2026-10-31 is a Saturday: the next weekday morning is Monday.
	got := nextDue(local(2026, 10, 31, 10, 0), weekdays)
	if want := local(2026, 11, 2, 9, 0); !got.Equal(want) {
		t.Errorf("weekdays from Saturday: got %v, want %v", got, want)
	}

	weekly := reminder{Hour: 9, Repeat: repeatWeekly, Weekday: int(time.Monday)}
	got = nextDue(local(2026, 10, 29, 12, 0), weekly)
	if want := local(2026, 11, 2, 9, 0); !got.Equal(want) {
		t.Errorf("weekly from Thursday: got %v, want %v", got, want)
	}
	// On the day itself, after its time, a week later.
	got = nextDue(local(2026, 11, 2, 10, 0), weekly)
	if want := local(2026, 11, 9, 9, 0); !got.Equal(want) {
		t.Errorf("weekly on the day after its time: got %v, want %v", got, want)
	}
}

func TestNextInterval(t *testing.T) {
	now := local(2026, 10, 29, 12, 0)
	r := reminder{Repeat: repeatInterval, Every: 45, Unit: unitMinutes}

	if want := now.Add(45 * time.Minute); !nextDue(now, r).Equal(want) {
		t.Errorf("a new interval: got %v, want %v", nextDue(now, r), want)
	}

	r.NextAt = now.Add(10 * time.Minute)
	if want := now.Add(10 * time.Minute); !nextDue(now, r).Equal(want) {
		t.Errorf("a running interval: got %v, want %v", nextDue(now, r), want)
	}

	// Missed while the app was not running: skip to the next one ahead.
	r.NextAt = now.Add(-100 * time.Minute)
	if want := now.Add(35 * time.Minute); !nextDue(now, r).Equal(want) {
		t.Errorf("missed intervals: got %v, want %v", nextDue(now, r), want)
	}

	hours := reminder{Repeat: repeatInterval, Every: 2, Unit: unitHours}
	if want := now.Add(2 * time.Hour); !nextDue(now, hours).Equal(want) {
		t.Errorf("hours: got %v, want %v", nextDue(now, hours), want)
	}
}

func TestNextLabel(t *testing.T) {
	a := newTestApp(t)
	now := local(2026, 10, 29, 12, 0) // a Thursday
	a.settings.Reminders = []reminder{
		{ID: "off", Enabled: false, Repeat: repeatDaily, Hour: 13},
		{ID: "next", Enabled: true, Repeat: repeatDaily, Hour: 15, Minute: 5},
	}

	if got, want := a.nextLabel(now), "下次提醒 今天 15:05"; got != want {
		t.Errorf("later today: got %q, want %q", got, want)
	}

	// Past its time of day, a daily reminder comes tomorrow.
	a.settings.Reminders[1].Hour, a.settings.Reminders[1].Minute = 9, 0
	if got, want := a.nextLabel(now), "下次提醒 明天 09:00"; got != want {
		t.Errorf("tomorrow: got %q, want %q", got, want)
	}

	// Days beyond tomorrow are written by date.
	a.settings.Reminders[1].Repeat = repeatWeekly
	a.settings.Reminders[1].Weekday = int(time.Monday)
	if got, want := a.nextLabel(now), "下次提醒 11月2日 09:00"; got != want {
		t.Errorf("later this week: got %q, want %q", got, want)
	}

	a.settings.Reminders[1].Enabled = false
	if got := a.nextLabel(now); got != "" {
		t.Errorf("without an enabled reminder: got %q", got)
	}
}

func TestPlanSharesOneTime(t *testing.T) {
	a := newTestApp(t)
	a.settings.Reminders = []reminder{
		{ID: "a", Enabled: true, Repeat: repeatDaily, Hour: 9},
		{ID: "b", Enabled: true, Repeat: repeatDaily, Hour: 9},
		{ID: "c", Enabled: false, Repeat: repeatDaily, Hour: 9},
	}
	now := local(2026, 10, 29, 8, 0)
	p := a.planNow(now)
	if len(p.items) != 2 {
		t.Fatalf("items %v, want the two enabled reminders", p.items)
	}
	if p.items[0].id != "a" || p.items[1].id != "b" {
		t.Errorf("items %v", p.items)
	}
	if want := local(2026, 10, 29, 9, 0); !p.items[0].at.Equal(want) {
		t.Errorf("at %v, want %v", p.items[0].at, want)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	a := newTestApp(t)
	a.settings.Theme = themeDark
	a.settings.Reminders[0].Message = "喝水"
	a.settings.Reminders[0].Hour, a.settings.Reminders[0].Minute = 7, 30
	a.settings.Reminders[0].Repeat = repeatWeekly
	a.settings.Reminders[0].Weekday = int(time.Friday)
	a.settings.Reminders[0].LastFired = local(2026, 10, 29, 7, 30)
	a.settings.Reminders = append(a.settings.Reminders, reminder{
		ID: "second", Enabled: false, Message: "起来走走",
		Repeat: repeatInterval, Every: 2, Unit: unitHours,
		NextAt: local(2026, 10, 29, 14, 0),
	})
	a.save()

	b := newTestApp(t)
	b.path = a.path
	b.settings = defaultSettings()
	b.load()

	if b.settings.Theme != themeDark || len(b.settings.Reminders) != 2 {
		t.Fatalf("loaded theme %q with %d reminders", b.settings.Theme, len(b.settings.Reminders))
	}
	first := b.settings.Reminders[0]
	if first.Message != "喝水" || first.Hour != 7 || first.Minute != 30 ||
		first.Repeat != repeatWeekly || first.Weekday != int(time.Friday) ||
		!first.LastFired.Equal(a.settings.Reminders[0].LastFired) {
		t.Errorf("first reminder %+v", first)
	}
	second := b.settings.Reminders[1]
	if second.ID != "second" || second.Enabled || second.Every != 2 ||
		second.Unit != unitHours || !second.NextAt.Equal(a.settings.Reminders[1].NextAt) {
		t.Errorf("second reminder %+v", second)
	}
}

func TestLoadsOneReminderSettings(t *testing.T) {
	a := newTestApp(t)
	old := `{"message":"喝水","hour":7,"minute":30,"repeat":"weekly","weekday":5,"enabled":false}`
	if err := os.WriteFile(a.path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	a.load()
	if len(a.settings.Reminders) != 1 {
		t.Fatalf("%d reminders, want 1", len(a.settings.Reminders))
	}
	r := a.settings.Reminders[0]
	if r.Message != "喝水" || r.Hour != 7 || r.Minute != 30 ||
		r.Repeat != repeatWeekly || r.Weekday != int(time.Friday) || r.Enabled {
		t.Errorf("migrated %+v", r)
	}
}

func TestView(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 720, 580)

	if !tt.HasText("提醒内容") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if !tt.HasText("下次提醒") {
		t.Errorf("no next reminder in the header: %q", tt.Texts())
	}
	if err := tt.Click("＋ 新建提醒"); err != nil {
		t.Fatal(err)
	}
	if len(a.settings.Reminders) != 2 || a.selected != a.settings.Reminders[1].ID {
		t.Fatalf("%d reminders, selected %q", len(a.settings.Reminders), a.selected)
	}

	// The new reminder opens in the editor: turn it off.
	if err := tt.Click("启用提醒"); err != nil {
		t.Fatal(err)
	}
	if a.settings.Reminders[1].Enabled {
		t.Error("the switch did not pause the reminder")
	}
	if !tt.HasText("已暂停") {
		t.Errorf("texts %q after pausing", tt.Texts())
	}

	// Choose the interval repeat and check the fields it shows.
	if err := tt.Click("每天"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("每隔"); err != nil {
		t.Fatal(err)
	}
	if a.settings.Reminders[1].Repeat != repeatInterval {
		t.Errorf("repeat %q, want interval", a.settings.Reminders[1].Repeat)
	}
	if !tt.HasText("间隔") || !tt.HasText("分钟") {
		t.Errorf("texts %q with an interval repeat", tt.Texts())
	}

	if err := tt.Click("删除提醒"); err != nil {
		t.Fatal(err)
	}
	if len(a.settings.Reminders) != 1 {
		t.Errorf("%d reminders after deleting", len(a.settings.Reminders))
	}
	if _, err := os.Stat(a.path); err != nil {
		t.Errorf("settings were not saved: %v", err)
	}
}

func TestNarrowView(t *testing.T) {
	a := newTestApp(t)
	// Under the breakpoint the window shows the list alone until a
	// reminder is chosen.
	tt := ui.NewTester(a.view, 520, 520)
	if !tt.HasText("＋ 新建提醒") || tt.HasText("提醒内容") {
		t.Fatalf("texts %q on the list", tt.Texts())
	}
	if err := tt.Click("起来走走，喝口水。"); err != nil {
		t.Fatal(err)
	}
	if !a.editing || !tt.HasText("提醒内容") || !tt.HasText("返回列表") {
		t.Errorf("texts %q in the editor", tt.Texts())
	}
	if err := tt.Click("返回列表"); err != nil {
		t.Fatal(err)
	}
	if a.editing || tt.HasText("提醒内容") {
		t.Errorf("texts %q after going back", tt.Texts())
	}
}
