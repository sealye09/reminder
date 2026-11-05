// Package format writes the app's texts that follow the user's regional
// formats: times of day, dates, weekday names, and the schedule lines the
// interface builds from them.
package format

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/i18n"

	"reminder/internal/model"
)

// FallbackLocale is the locale used when the user's regional formats are
// unknown.
const FallbackLocale = "zh-CN"

// Clock writes a time of day, in the user's regional formats.
func Clock(locale string, hour, minute int) string {
	return i18n.FormatDate(locale, time.Date(2000, 1, 1, hour, minute, 0, 0, time.Local),
		i18n.DateOptions{Time: i18n.ShortStyle})
}

// When writes the time a reminder is due: today, tomorrow and the day
// after by name, later days by date, in the user's regional formats.
func When(locale string, now, at time.Time) string {
	now, at = now.In(time.Local), at.In(time.Local)
	clock := Clock(locale, at.Hour(), at.Minute())
	switch calendarDays(now, at) {
	case 0:
		return "今天 " + clock
	case 1:
		return "明天 " + clock
	case 2:
		return "后天 " + clock
	}
	date := i18n.FormatDate(locale, at, i18n.DateOptions{Skeleton: "MMMd"})
	return date + " " + clock
}

// calendarDays counts the days from now's date to at's, which across a
// daylight saving change differ from the elapsed hours.
func calendarDays(now, at time.Time) int {
	y1, m1, d1 := now.Date()
	y2, m2, d2 := at.Date()
	from := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	to := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return int(to.Sub(from) / (24 * time.Hour))
}

// WeekdayNames lists the weekday names in the locale's own order.
func WeekdayNames(locale string) [7]string {
	return i18n.Weekdays(locale, i18n.Wide, true)
}

// WeekdayName is the name of one weekday.
func WeekdayName(locale string, w time.Weekday) string {
	return WeekdayNames(locale)[int(w)%7]
}

// ScheduleText is the short line the reminder list shows.
func ScheduleText(locale string, r model.Reminder) string {
	switch r.Repeat {
	case model.RepeatOnce:
		return "仅一次 · " + Clock(locale, r.Hour, r.Minute)
	case model.RepeatDaily:
		return "每天 " + Clock(locale, r.Hour, r.Minute)
	case model.RepeatWeekdays:
		return "工作日 " + Clock(locale, r.Hour, r.Minute)
	case model.RepeatWeekly:
		return "每周 " + WeekdayName(locale, time.Weekday(r.Weekday)) + " " + Clock(locale, r.Hour, r.Minute)
	case model.RepeatInterval:
		return fmt.Sprintf("每 %d %s", r.Every, model.UnitLabel(r.Unit))
	}
	return ""
}

// NextTimeText is when a reminder comes next, as the editor card shows
// it; a paused reminder comes never.
func NextTimeText(locale string, now time.Time, r model.Reminder) string {
	if !r.Enabled {
		return "已暂停"
	}
	at := model.NextDue(now, r)
	if at.IsZero() {
		return "不在工作时间"
	}
	return When(locale, now, at)
}
