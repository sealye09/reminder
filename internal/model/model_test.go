package model

import (
	"testing"
	"time"
)

func TestNormalizeWorkPeriods(t *testing.T) {
	r := Reminder{Work: []WorkPeriod{
		{Start: -10, End: DayMinutes + 10},
		{Start: 12 * 60, End: 12 * 60},
	}}
	r.Normalize()
	if len(r.Work) != 2 {
		t.Fatalf("periods %v, want both kept", r.Work)
	}
	if p := r.Work[0]; p.Start != 0 || p.End != DayMinutes-1 {
		t.Errorf("clamped period %+v", p)
	}
	// Its ends still meet: the period allows no time of day.
	if p := r.Work[1]; p.contains(12 * 60) {
		t.Errorf("empty period %+v covers noon", p)
	}

	r.Work = nil
	r.Normalize()
	if r.Work != nil {
		t.Errorf("no periods became %v", r.Work)
	}
}

func TestWorkPeriodContains(t *testing.T) {
	p := WorkPeriod{Start: 9 * 60, End: 18 * 60}
	for _, tc := range []struct {
		m    int
		want bool
	}{
		{8*60 + 59, false},
		{9 * 60, true},
		{17*60 + 59, true},
		{18 * 60, false},
	} {
		if got := p.contains(tc.m); got != tc.want {
			t.Errorf("%d minutes: got %t, want %t", tc.m, got, tc.want)
		}
	}

	night := WorkPeriod{Start: 22 * 60, End: 6 * 60}
	for _, tc := range []struct {
		m    int
		want bool
	}{
		{21*60 + 59, false},
		{22 * 60, true},
		{23*60 + 59, true},
		{0, true},
		{5*60 + 59, true},
		{6 * 60, false},
	} {
		if got := night.contains(tc.m); got != tc.want {
			t.Errorf("night %d minutes: got %t, want %t", tc.m, got, tc.want)
		}
	}
}

func TestRestartInterval(t *testing.T) {
	r := Reminder{Repeat: RepeatInterval, Every: 30, Unit: UnitMinutes}
	r.RestartInterval(local(2026, 10, 29, 9, 0))

	// The start keeps its time of day, not its date.
	start := time.Date(2000, 1, 1, 9, 0, 0, 0, time.Local)
	if !r.Start.Equal(start) {
		t.Errorf("start %v, want %v", r.Start, start)
	}
	if want := local(2026, 10, 29, 9, 30); !r.NextAt.Equal(want) {
		t.Errorf("next %v, want %v", r.NextAt, want)
	}

	// Every day counts from that time of day again.
	if got, want := r.IntervalStart(local(2026, 10, 30, 8, 0)), local(2026, 10, 30, 9, 0); !got.Equal(want) {
		t.Errorf("on the next day: counts from %v, want %v", got, want)
	}
}

func TestIntervalStartWithoutOne(t *testing.T) {
	r := Reminder{
		Repeat: RepeatInterval, Every: 45, Unit: UnitMinutes,
		NextAt: local(2026, 10, 29, 12, 0),
	}
	now := local(2026, 10, 29, 13, 0)
	if want := local(2026, 10, 29, 11, 15); !r.IntervalStart(now).Equal(want) {
		t.Errorf("counts from %v, want %v", r.IntervalStart(now), want)
	}
}
