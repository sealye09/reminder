package main

import (
	"time"

	"reminder/internal/model"
)

// reschedule hands the scheduler the reminders due first. The channel
// holds one plan, so a stale one never delays the next.
func (a *app) reschedule() {
	p := model.NextPlan(time.Now(), a.settings.Reminders)
	select {
	case <-a.plans:
	default:
	}
	a.plans <- p
}

// schedule waits for the plan's time, then fires it on the main thread.
func (a *app) schedule() {
	var p model.Plan
	for {
		var timer *time.Timer
		var due <-chan time.Time
		if p.Enabled && len(p.Items) > 0 {
			d := max(time.Until(p.Items[0].At), 0)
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
			items := p.Items
			a.win.Update(func() { a.fire(items) })
			p = model.Plan{}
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
func (a *app) fire(items []model.Due) {
	now := time.Now()
	for _, item := range items {
		r := a.findReminder(item.ID)
		if r == nil || !r.Enabled {
			continue
		}
		// A timer that fired late, as one that slept through its time,
		// still respects the work periods.
		if !r.Allows(now) {
			continue
		}
		r.LastFired = item.At.In(time.Local)
		if r.Repeat == model.RepeatOnce {
			r.Enabled = false
		}
		if r.Repeat == model.RepeatInterval {
			r.StartInterval(item.At)
		}
		a.notify(r.ID, r.Body())
	}
	a.changed()
}
