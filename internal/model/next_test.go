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

func TestNextDueWorkPeriods(t *testing.T) {
	work := []WorkPeriod{{Start: 9 * 60, End: 12 * 60}, {Start: 14 * 60, End: 18 * 60}}
	now := local(2026, 10, 29, 8, 0)

	r := Reminder{Hour: 9, Repeat: RepeatDaily, Work: work}
	if want := local(2026, 10, 29, 9, 0); !NextDue(now, r).Equal(want) {
		t.Errorf("inside a period: got %v, want %v", NextDue(now, r), want)
	}

	// A period covers its start and not its end.
	r.Hour = 12
	if got := NextDue(now, r); !got.IsZero() {
		t.Errorf("the end of a period: got %v, want never", got)
	}
	r.Hour, r.Minute = 14, 0
	if want := local(2026, 10, 29, 14, 0); !NextDue(now, r).Equal(want) {
		t.Errorf("the start of a period: got %v, want %v", NextDue(now, r), want)
	}

	// Outside every period, a daily reminder never comes.
	r.Hour, r.Minute = 13, 0
	if got := NextDue(now, r); !got.IsZero() {
		t.Errorf("between periods: got %v, want never", got)
	}
}

func TestWorkPeriodPastMidnight(t *testing.T) {
	work := []WorkPeriod{{Start: 22 * 60, End: 6 * 60}}
	now := local(2026, 10, 29, 20, 0)

	if r := (Reminder{Hour: 23, Repeat: RepeatDaily, Work: work}); !NextDue(now, r).Equal(local(2026, 10, 29, 23, 0)) {
		t.Errorf("late: got %v", NextDue(now, r))
	}
	if r := (Reminder{Hour: 3, Repeat: RepeatDaily, Work: work}); !NextDue(now, r).Equal(local(2026, 10, 30, 3, 0)) {
		t.Errorf("early: got %v", NextDue(now, r))
	}
	if r := (Reminder{Hour: 12, Repeat: RepeatDaily, Work: work}); !NextDue(now, r).IsZero() {
		t.Errorf("noon: got %v, want never", NextDue(now, r))
	}
}

func TestNextIntervalWaitsForWork(t *testing.T) {
	r := Reminder{
		Repeat: RepeatInterval, Every: 30, Unit: UnitMinutes,
		Work:   []WorkPeriod{{Start: 9 * 60, End: 18 * 60}},
		NextAt: local(2026, 10, 29, 17, 45),
	}
	// The next step, 18:15, is past the period: it waits for the morning.
	if want := local(2026, 10, 30, 9, 0); !NextDue(local(2026, 10, 29, 17, 50), r).Equal(want) {
		t.Errorf("past the period: got %v, want %v", NextDue(local(2026, 10, 29, 17, 50), r), want)
	}

	// Inside the period the interval runs as usual.
	r.NextAt = local(2026, 10, 29, 9, 0)
	if want := local(2026, 10, 29, 9, 30); !NextDue(local(2026, 10, 29, 9, 5), r).Equal(want) {
		t.Errorf("inside the period: got %v, want %v", NextDue(local(2026, 10, 29, 9, 5), r), want)
	}
}

func TestNextPlanSkipsRemindersOutsideWork(t *testing.T) {
	now := local(2026, 10, 29, 8, 0)
	reminders := []Reminder{
		{
			ID: "evening", Enabled: true, Repeat: RepeatDaily, Hour: 20,
			Work: []WorkPeriod{{Start: 9 * 60, End: 18 * 60}},
		},
		{ID: "morning", Enabled: true, Repeat: RepeatDaily, Hour: 9},
	}
	p := NextPlan(now, reminders)
	if len(p.Items) != 1 || p.Items[0].ID != "morning" {
		t.Errorf("items %v, want only the morning reminder", p.Items)
	}
}
