package model

import "time"

// intervalStep is how long one round of an interval repeat takes.
func intervalStep(r Reminder) time.Duration {
	n := r.Every
	if n < 1 {
		n = 1
	}
	if r.Unit == UnitHours {
		return time.Duration(n) * time.Hour
	}
	return time.Duration(n) * time.Minute
}

// NextDue is when the reminder comes next, after now, in local time.
func NextDue(now time.Time, r Reminder) time.Time {
	if r.Repeat == RepeatInterval {
		return nextInterval(now, r)
	}
	return nextRun(now, r)
}

// nextInterval skips the intervals missed while the app was not running.
func nextInterval(now time.Time, r Reminder) time.Time {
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
func nextRun(now time.Time, r Reminder) time.Time {
	now = now.In(time.Local)
	at := time.Date(now.Year(), now.Month(), now.Day(), r.Hour, r.Minute, 0, 0, time.Local)
	switch r.Repeat {
	case RepeatOnce, RepeatDaily:
		if !at.After(now) {
			at = at.AddDate(0, 0, 1)
		}
	case RepeatWeekdays:
		for i := 0; i < 8; i++ {
			if at.After(now) && at.Weekday() != time.Saturday && at.Weekday() != time.Sunday {
				return at
			}
			at = at.AddDate(0, 0, 1)
		}
	case RepeatWeekly:
		for i := 0; i < 8; i++ {
			if at.After(now) && int(at.Weekday()) == r.Weekday {
				return at
			}
			at = at.AddDate(0, 0, 1)
		}
	}
	return at
}

// Due is one reminder the scheduler fires at a time.
type Due struct {
	ID string
	At time.Time
}

// Plan is the schedule the scheduler waits for: the reminders due first.
type Plan struct {
	Enabled bool
	Items   []Due
}

// NextPlan gathers the earliest due reminders: those that share the
// earliest time, within a second, so that reminders set to the same
// minute all fire.
func NextPlan(now time.Time, reminders []Reminder) Plan {
	var earliest time.Time
	for i := range reminders {
		if !reminders[i].Enabled {
			continue
		}
		if d := NextDue(now, reminders[i]); earliest.IsZero() || d.Before(earliest) {
			earliest = d
		}
	}
	if earliest.IsZero() {
		return Plan{}
	}
	p := Plan{Enabled: true}
	for i := range reminders {
		r := &reminders[i]
		if !r.Enabled {
			continue
		}
		if d := NextDue(now, *r); !d.After(earliest.Add(time.Second)) {
			p.Items = append(p.Items, Due{ID: r.ID, At: d})
		}
	}
	return p
}
