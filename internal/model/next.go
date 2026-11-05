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

// NextDue is when the reminder comes next, after now, in local time. A
// reminder whose time of day is outside its work periods never comes, and
// gives the zero time.
func NextDue(now time.Time, r Reminder) time.Time {
	if r.Repeat == RepeatInterval {
		return nextInterval(now, r)
	}
	if !r.allowsClock(r.Hour, r.Minute) {
		return time.Time{}
	}
	return nextRun(now, r)
}

// nextInterval skips the intervals missed while the app was not running,
// and waits for the next work period when the step falls outside them.
func nextInterval(now time.Time, r Reminder) time.Time {
	step := intervalStep(r)
	next := r.NextAt.In(time.Local)
	switch {
	case next.IsZero():
		next = now.In(time.Local).Add(step)
	case !next.After(now):
		missed := now.Sub(next)/step + 1
		next = next.Add(missed * step)
	}
	return r.withinWork(next)
}

// withinWork is at when a work period covers it, else the start of the
// next period, or the zero time when none comes.
func (r Reminder) withinWork(at time.Time) time.Time {
	if r.Allows(at) {
		return at
	}
	if start, ok := r.nextWorkStart(at); ok {
		return start
	}
	return time.Time{}
}

// Allows reports whether t falls in one of the reminder's work periods; a
// reminder without periods fires at any time.
func (r Reminder) Allows(t time.Time) bool {
	t = t.In(time.Local)
	return r.allowsClock(t.Hour(), t.Minute())
}

// allowsClock reports whether a time of day falls in one of the work
// periods. A period covers its start minute and not its end minute.
func (r Reminder) allowsClock(hour, minute int) bool {
	if len(r.Work) == 0 {
		return true
	}
	m := hour*60 + minute
	for _, p := range r.Work {
		if p.contains(m) {
			return true
		}
	}
	return false
}

// contains reports whether m, in minutes from midnight, is in the period.
func (p WorkPeriod) contains(m int) bool {
	if p.Start == p.End {
		return false // an empty period: the user has not chosen its ends
	}
	if p.Start < p.End {
		return m >= p.Start && m < p.End
	}
	return m >= p.Start || m < p.End // past midnight
}

// nextWorkStart is the moment the next work period starts, after at.
func (r Reminder) nextWorkStart(at time.Time) (time.Time, bool) {
	at = at.In(time.Local)
	y, m, d := at.Date()
	var next time.Time
	for _, p := range r.Work {
		if p.Start == p.End {
			continue // an empty period never starts
		}
		for day := 0; day < 2; day++ {
			t := time.Date(y, m, d+day, p.Start/60, p.Start%60, 0, 0, time.Local)
			if t.After(at) && (next.IsZero() || t.Before(next)) {
				next = t
			}
		}
	}
	return next, !next.IsZero()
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
		d := NextDue(now, reminders[i])
		if d.IsZero() {
			continue // outside its work periods, it never comes
		}
		if earliest.IsZero() || d.Before(earliest) {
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
		if d := NextDue(now, *r); !d.IsZero() && !d.After(earliest.Add(time.Second)) {
			p.Items = append(p.Items, Due{ID: r.ID, At: d})
		}
	}
	return p
}
