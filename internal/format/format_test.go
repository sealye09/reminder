package format

import (
	"testing"
	"time"

	"reminder/internal/model"
)

func local(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.Local)
}

func TestNextTimeText(t *testing.T) {
	now := local(2026, 10, 29, 12, 0) // a Thursday
	r := model.Reminder{Enabled: true, Repeat: model.RepeatDaily, Hour: 15, Minute: 5}

	if got, want := NextTimeText(FallbackLocale, now, r), "今天 15:05"; got != want {
		t.Errorf("later today: got %q, want %q", got, want)
	}

	// Past its time of day, a daily reminder comes tomorrow.
	r.Hour, r.Minute = 9, 0
	if got, want := NextTimeText(FallbackLocale, now, r), "明天 09:00"; got != want {
		t.Errorf("tomorrow: got %q, want %q", got, want)
	}

	// Days beyond tomorrow are written by date.
	r.Repeat = model.RepeatWeekly
	r.Weekday = int(time.Monday)
	if got, want := NextTimeText(FallbackLocale, now, r), "11月2日 09:00"; got != want {
		t.Errorf("later this week: got %q, want %q", got, want)
	}

	r.Enabled = false
	if got, want := NextTimeText(FallbackLocale, now, r), "已暂停"; got != want {
		t.Errorf("paused: got %q, want %q", got, want)
	}

	// A reminder whose time of day is outside its work periods never comes.
	never := model.Reminder{
		Enabled: true, Repeat: model.RepeatDaily, Hour: 9, Minute: 0,
		Work: []model.WorkPeriod{{Start: 13 * 60, End: 18 * 60}},
	}
	if got, want := NextTimeText(FallbackLocale, now, never), "不在工作时间"; got != want {
		t.Errorf("outside the work periods: got %q, want %q", got, want)
	}
}
