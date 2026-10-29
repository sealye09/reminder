package model

import (
	"testing"
	"time"
)

func local(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.Local)
}

func TestNextRun(t *testing.T) {
	daily := Reminder{Hour: 8, Repeat: RepeatDaily}

	if now, want := local(2026, 10, 29, 7, 0), local(2026, 10, 29, 8, 0); !NextDue(now, daily).Equal(want) {
		t.Errorf("daily before its time: got %v, want %v", NextDue(now, daily), want)
	}
	if now, want := local(2026, 10, 29, 9, 0), local(2026, 10, 30, 8, 0); !NextDue(now, daily).Equal(want) {
		t.Errorf("daily after its time: got %v, want %v", NextDue(now, daily), want)
	}

	once := daily
	once.Repeat = RepeatOnce
	if now, want := local(2026, 10, 29, 9, 0), local(2026, 10, 30, 8, 0); !NextDue(now, once).Equal(want) {
		t.Errorf("once: got %v, want %v", NextDue(now, once), want)
	}

	weekdays := Reminder{Hour: 9, Repeat: RepeatWeekdays}
	// 2026-10-31 is a Saturday: the next weekday morning is Monday.
	got := NextDue(local(2026, 10, 31, 10, 0), weekdays)
	if want := local(2026, 11, 2, 9, 0); !got.Equal(want) {
		t.Errorf("weekdays from Saturday: got %v, want %v", got, want)
	}

	weekly := Reminder{Hour: 9, Repeat: RepeatWeekly, Weekday: int(time.Monday)}
	got = NextDue(local(2026, 10, 29, 12, 0), weekly)
	if want := local(2026, 11, 2, 9, 0); !got.Equal(want) {
		t.Errorf("weekly from Thursday: got %v, want %v", got, want)
	}
	// On the day itself, after its time, a week later.
	got = NextDue(local(2026, 11, 2, 10, 0), weekly)
	if want := local(2026, 11, 9, 9, 0); !got.Equal(want) {
		t.Errorf("weekly on the day after its time: got %v, want %v", got, want)
	}
}

func TestNextInterval(t *testing.T) {
	now := local(2026, 10, 29, 12, 0)
	r := Reminder{Repeat: RepeatInterval, Every: 45, Unit: UnitMinutes}

	if want := now.Add(45 * time.Minute); !NextDue(now, r).Equal(want) {
		t.Errorf("a new interval: got %v, want %v", NextDue(now, r), want)
	}

	r.NextAt = now.Add(10 * time.Minute)
	if want := now.Add(10 * time.Minute); !NextDue(now, r).Equal(want) {
		t.Errorf("a running interval: got %v, want %v", NextDue(now, r), want)
	}

	// Missed while the app was not running: skip to the next one ahead.
	r.NextAt = now.Add(-100 * time.Minute)
	if want := now.Add(35 * time.Minute); !NextDue(now, r).Equal(want) {
		t.Errorf("missed intervals: got %v, want %v", NextDue(now, r), want)
	}

	hours := Reminder{Repeat: RepeatInterval, Every: 2, Unit: UnitHours}
	if want := now.Add(2 * time.Hour); !NextDue(now, hours).Equal(want) {
		t.Errorf("hours: got %v, want %v", NextDue(now, hours), want)
	}
}

func TestNextPlanSharesOneTime(t *testing.T) {
	reminders := []Reminder{
		{ID: "a", Enabled: true, Repeat: RepeatDaily, Hour: 9},
		{ID: "b", Enabled: true, Repeat: RepeatDaily, Hour: 9},
		{ID: "c", Enabled: false, Repeat: RepeatDaily, Hour: 9},
	}
	now := local(2026, 10, 29, 8, 0)
	p := NextPlan(now, reminders)
	if len(p.Items) != 2 {
		t.Fatalf("items %v, want the two enabled reminders", p.Items)
	}
	if p.Items[0].ID != "a" || p.Items[1].ID != "b" {
		t.Errorf("items %v", p.Items)
	}
	if want := local(2026, 10, 29, 9, 0); !p.Items[0].At.Equal(want) {
		t.Errorf("at %v, want %v", p.Items[0].At, want)
	}
}
