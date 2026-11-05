package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"reminder/internal/model"
)

func newTestApp(t *testing.T) *app {
	t.Helper()
	a := &app{
		plans: make(chan model.Plan, 1),
		done:  make(chan struct{}),
	}
	a.settings = model.DefaultSettings()
	a.path = filepath.Join(t.TempDir(), "settings.json")
	a.selected = a.settings.Reminders[0].ID
	return a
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

	// A new reminder works all day until it gets a work period.
	if !tt.HasText("工作时间") || !tt.HasText("全天") {
		t.Errorf("texts %q without work periods", tt.Texts())
	}
	if err := tt.Click("＋ 添加时间段"); err != nil {
		t.Fatal(err)
	}
	if work := a.settings.Reminders[1].Work; len(work) != 1 || work[0].Start != 9*60 || work[0].End != 18*60 {
		t.Errorf("work periods %v", work)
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
	if a.settings.Reminders[1].Repeat != model.RepeatInterval {
		t.Errorf("repeat %q, want interval", a.settings.Reminders[1].Repeat)
	}
	if !tt.HasText("间隔") || !tt.HasText("分钟") {
		t.Errorf("texts %q with an interval repeat", tt.Texts())
	}
	// The interval counts from now, its default start time of day.
	interval := a.settings.Reminders[1]
	if interval.Start.IsZero() {
		t.Error("the interval starts at no time")
	}
	if d := time.Until(interval.NextAt); d <= 0 || d > 30*time.Minute {
		t.Errorf("next in %v, want one 30 minute step", d)
	}
	if !tt.HasText("开始时间") {
		t.Errorf("texts %q without the start time", tt.Texts())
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

func TestReenableKeepsIntervalStart(t *testing.T) {
	a := newTestApp(t)
	start := time.Date(2000, 1, 1, 9, 0, 0, 0, time.Local)
	reminder := model.Reminder{
		ID: "interval", Enabled: true, Repeat: model.RepeatInterval,
		Every: 30, Unit: model.UnitMinutes,
		Start: start, NextAt: time.Now().Add(-time.Hour),
	}
	a.settings.Reminders = append(a.settings.Reminders, reminder)

	a.setReminderEnabled(reminder.ID, false)
	a.setReminderEnabled(reminder.ID, true)

	got := a.findReminder(reminder.ID)
	if !got.Start.Equal(start) {
		t.Errorf("start %v, want the time of day kept %v", got.Start, start)
	}
	if next := model.NextDue(time.Now(), *got); !next.After(time.Now()) {
		t.Errorf("next due %v, want a time ahead", next)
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
