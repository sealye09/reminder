// Package model holds the app's data model: what a reminder is, how it
// repeats, when it is next due, and the settings that keep them between
// launches. It draws no windows and knows nothing of the interface, so it
// can be tested and reused on its own.
package model

import (
	"fmt"
	"strings"
	"time"
)

// RepeatMode is how often a reminder comes back.
type RepeatMode string

const (
	RepeatOnce     RepeatMode = "once"
	RepeatDaily    RepeatMode = "daily"
	RepeatWeekdays RepeatMode = "weekdays"
	RepeatWeekly   RepeatMode = "weekly"
	RepeatInterval RepeatMode = "interval"
)

// RepeatOrder is the order the repeat options show in.
var RepeatOrder = []RepeatMode{
	RepeatOnce, RepeatDaily, RepeatWeekdays, RepeatWeekly, RepeatInterval,
}

// IntervalUnit is the unit of an interval repeat.
type IntervalUnit string

const (
	UnitMinutes IntervalUnit = "minutes"
	UnitHours   IntervalUnit = "hours"
)

// ThemeMode is the appearance the user chose.
type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
)

// ThemeOrder is the order the theme options show in.
var ThemeOrder = []ThemeMode{ThemeSystem, ThemeLight, ThemeDark}

// DayMinutes is the number of minutes in a day.
const DayMinutes = 24 * 60

// WorkPeriod is a span of the day, in minutes from midnight, in which a
// reminder may fire. A period that ends before it starts runs past
// midnight, as 22:00 to 06:00 does.
type WorkPeriod struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Reminder is one alarm the app keeps.
type Reminder struct {
	ID        string       `json:"id"`
	Message   string       `json:"message"`
	Enabled   bool         `json:"enabled"`
	Repeat    RepeatMode   `json:"repeat"`
	Hour      int          `json:"hour"`
	Minute    int          `json:"minute"`
	Weekday   int          `json:"weekday"`        // 0 is Sunday, as time.Weekday.
	Every     int          `json:"every"`          // the count of an interval repeat
	Unit      IntervalUnit `json:"unit"`           // its unit
	Work      []WorkPeriod `json:"work,omitempty"` // when it may fire; empty is all day
	NextAt    time.Time    `json:"nextAt,omitempty"`
	LastFired time.Time    `json:"lastFired,omitempty"`
}

// New is a fresh reminder, as a new one starts out.
func New() Reminder {
	return Reminder{
		ID:      NewID(),
		Enabled: true,
		Repeat:  RepeatDaily,
		Hour:    9,
		Every:   30,
		Unit:    UnitMinutes,
	}
}

// NewID names a reminder after the moment it was made.
func NewID() string {
	return fmt.Sprintf("r%d", time.Now().UnixNano())
}

// Normalize pulls the fields back into the ranges the app writes: a valid
// repeat, a time of day, and an interval within its unit's bounds.
func (r *Reminder) Normalize() {
	if r.ID == "" {
		r.ID = NewID()
	}
	r.Hour = clamp(r.Hour, 0, 23)
	r.Minute = clamp(r.Minute, 0, 59)
	if !validRepeat(r.Repeat) {
		r.Repeat = RepeatDaily
	}
	r.Weekday = ((r.Weekday % 7) + 7) % 7
	switch r.Unit {
	case UnitHours:
		r.Every = clampDefault(r.Every, 2, 168)
	default:
		r.Unit = UnitMinutes
		r.Every = clampDefault(r.Every, 30, 1440)
	}
	r.normalizeWork()
}

// normalizeWork pulls the work periods into the day. A period whose ends
// meet is left empty: the reminder then fires at no time of day until the
// user chooses one, rather than all day.
func (r *Reminder) normalizeWork() {
	if len(r.Work) == 0 {
		r.Work = nil
		return
	}
	for i := range r.Work {
		r.Work[i].Start = clamp(r.Work[i].Start, 0, DayMinutes-1)
		r.Work[i].End = clamp(r.Work[i].End, 0, DayMinutes-1)
	}
}

// Body is the text a notification shows: the reminder's message, or a
// plain line when it has none.
func (r Reminder) Body() string {
	if m := strings.TrimSpace(r.Message); m != "" {
		return m
	}
	return "时间到了。"
}

// StartInterval sets the next run of an interval repeat one step after
// from.
func (r *Reminder) StartInterval(from time.Time) {
	r.NextAt = from.Add(intervalStep(*r))
}

// clampDefault is an interval count: at least one, defaulted when unset,
// capped at hi.
func clampDefault(v, def, hi int) int {
	if v < 1 {
		v = def
	}
	return clamp(v, 1, hi)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func validRepeat(m RepeatMode) bool {
	for _, r := range RepeatOrder {
		if r == m {
			return true
		}
	}
	return false
}

// RepeatLabel is the name a repeat shows as.
func RepeatLabel(m RepeatMode) string {
	switch m {
	case RepeatOnce:
		return "仅一次"
	case RepeatWeekdays:
		return "工作日"
	case RepeatWeekly:
		return "每周"
	case RepeatInterval:
		return "每隔"
	}
	return "每天"
}

// UnitLabel is the name an interval unit shows as.
func UnitLabel(u IntervalUnit) string {
	if u == UnitHours {
		return "小时"
	}
	return "分钟"
}

// ThemeLabel is the name a theme shows as.
func ThemeLabel(m ThemeMode) string {
	switch m {
	case ThemeLight:
		return "浅色"
	case ThemeDark:
		return "深色"
	}
	return "跟随系统"
}
