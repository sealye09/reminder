package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"reminder/internal/format"
	"reminder/internal/model"
)

// breakpoint is the window width under which the list and the editor take
// turns filling the window instead of sitting side by side.
const breakpoint = 640

// sidebarWidth is the width of the list beside the editor: a share of the
// window, kept within the range a reminder row reads well in.
func sidebarWidth(w float32) float32 {
	width := w * 0.34
	if width < 210 {
		width = 210
	}
	if width > 270 {
		width = 270
	}
	return width
}

// view builds the window's interface from the app's state, on the main
// thread, whenever the window needs a frame.
func (a *app) view(c *ui.Context) {
	t := c.Theme()
	w, _ := c.Size()
	narrow := w < breakpoint

	ui.Column(c).Fill().Background(t.Background).Padding(20).Gap(14).Children(func() {
		a.header(c, t)
		a.body(c, t, w, narrow)
		ui.Divider(c)
		a.footer(c, t)
	})
}

func (a *app) header(c *ui.Context, t *ui.Theme) {
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, "提醒").FontSize(22).Bold()
		ui.Spacer(c)
		ui.Text(c, countLabel(a.settings.Reminders)).FontSize(12).TextColor(t.TextMuted)
	})
}

// countLabel is the line the header shows: how many reminders there are
// and how many run.
func countLabel(rs []model.Reminder) string {
	enabled := 0
	for i := range rs {
		if rs[i].Enabled {
			enabled++
		}
	}
	if len(rs) == 0 {
		return "还没有提醒"
	}
	return fmt.Sprintf("%d 条提醒 · %d 条运行中", len(rs), enabled)
}

// body lays out the list and the editor: side by side while the window is
// wide, one at a time while it is not.
func (a *app) body(c *ui.Context, t *ui.Theme, w float32, narrow bool) {
	// MinHeight(0) lets the panes shrink below their content, which the
	// editor scrolls instead of overflowing the window.
	row := ui.Row(c).Grow(1).MinHeight(0).Gap(16).AlignItems(ui.Stretch)
	row.Children(func() {
		switch {
		case !narrow:
			a.listPane(c, t, w, false)
			a.editor(c, t, false)
		case a.editing && a.selectedReminder() != nil:
			a.editor(c, t, true)
		default:
			a.listPane(c, t, w, true)
		}
	})
}

func (a *app) listPane(c *ui.Context, t *ui.Theme, w float32, narrow bool) {
	pane := ui.Column(c).Gap(10).MinHeight(0)
	if narrow {
		pane.Grow(1)
	} else {
		pane.Width(sidebarWidth(w)).Shrink(0)
	}
	pane.Children(func() {
		if len(a.settings.Reminders) == 0 {
			ui.Column(c).Grow(1).Center().Children(func() {
				ui.Text(c, "还没有提醒").FontSize(12).TextColor(t.TextMuted)
			})
		} else {
			ui.Scroll(c).Grow(1).MinHeight(0).Gap(6).Children(func() {
				for i := range a.settings.Reminders {
					a.reminderRow(c, t, i)
				}
			})
		}
		ui.PrimaryButton(c, "＋ 新建提醒").FillWidth().OnClick(a.addReminder)
	})
}

func (a *app) reminderRow(c *ui.Context, t *ui.Theme, i int) {
	r := &a.settings.Reminders[i]
	id := r.ID
	row := ui.Row(c.Key(id)).Padding(10, 12).Radius(8).Gap(8).AlignItems(ui.Center)
	if id == a.selected {
		row.Background(t.Background.Mix(t.Accent, 0.16))
	} else if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	row.OnClick(func() { a.selectReminder(id) })
	row.Children(func() {
		title, color := r.Message, t.Text
		if r.Message == "" {
			title = "未命名提醒"
		}
		if !r.Enabled {
			color = t.TextMuted
		}
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(13).Bold().TextColor(color).SingleLine().Ellipsis("…")
			ui.Text(c, format.ScheduleText(a.locale(), *r)).FontSize(11).TextColor(t.TextMuted)
		})
		if !r.Enabled {
			ui.Text(c, "已暂停").FontSize(11).TextColor(t.TextMuted).Shrink(0)
		}
	})
}

func (a *app) editor(c *ui.Context, t *ui.Theme, narrow bool) {
	r := a.selectedReminder()
	if r == nil {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Text(c, "还没有提醒").FontSize(16).Bold()
			ui.Text(c, "点“新建提醒”添加一条。").FontSize(12).TextColor(t.TextMuted)
		})
		return
	}
	card := ui.Column(c).Grow(1).MinHeight(0).Padding(18).Radius(12).
		Background(t.Surface).Border(1, t.Border).Clip()
	card.Children(func() {
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).Gap(16).Children(func() {
				if narrow {
					ui.Row(c).AlignItems(ui.Center).Children(func() {
						ui.Button(c, "返回列表").OnClick(func() {
							a.editing = false
							a.redraw()
						})
					})
				}
				ui.Form(c, func() {
					ui.Field(c, "提醒内容", func() {
						if ui.TextInput(c, &r.Message).FillWidth().
							Placeholder("例如：起来走一走").Changed() {
							a.changed()
						}
					})
					ui.Field(c, "重复", func() {
						cs := repeatChoices()
						label := model.RepeatLabel(r.Repeat)
						if ui.Select(c, &label, choiceLabels(cs)).Width(160).Changed() {
							if m, ok := choiceValue(cs, label); ok {
								a.setRepeat(r, m)
							}
						}
					})
					switch r.Repeat {
					case model.RepeatWeekly:
						ui.Field(c, "星期", func() { a.weekdayField(c, r) })
					case model.RepeatInterval:
						ui.Field(c, "间隔", func() { a.intervalField(c, r) })
						ui.Field(c, "开始时间", func() { a.startField(c, r) })
					}
					ui.Field(c, "工作时间", func() { a.workField(c, t, r) })
					ui.Field(c, "启用提醒", func() {
						on := r.Enabled
						if ui.Switch(c, &on).Changed() {
							a.setReminderEnabled(r.ID, on)
						}
					})
					ui.Field(c, "下次提醒", func() {
						color := t.Text
						if !r.Enabled {
							color = t.TextMuted
						}
						ui.Text(c, format.NextTimeText(a.locale(), time.Now(), *r)).FontSize(13).TextColor(color)
					})
				})
				ui.Divider(c)
				ui.Row(c).AlignItems(ui.Center).Children(func() {
					ui.Spacer(c)
					id := r.ID
					ui.Button(c, "删除提醒").OnClick(func() { a.deleteReminder(id) })
				})
			})
		})
	})
}

func (a *app) weekdayField(c *ui.Context, r *model.Reminder) {
	cs := weekdayChoices(a.locale())
	label := cs[(int(r.Weekday)+6)%7].label
	if ui.Select(c, &label, choiceLabels(cs)).Width(160).Changed() {
		if w, ok := choiceValue(cs, label); ok {
			r.Weekday = w
			a.changed()
		}
	}
}

func (a *app) intervalField(c *ui.Context, r *model.Reminder) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		lo, hi := 1.0, 1440.0
		if r.Unit == model.UnitHours {
			lo, hi = 1, 168
		}
		every := float64(r.Every)
		if ui.NumberInput(c, &every, lo, hi, 1).Changed() {
			r.Every = int(every)
			r.StartInterval(r.IntervalStart(time.Now()))
			a.changed()
		}
		cs := unitChoices()
		unit := model.UnitLabel(r.Unit)
		if ui.Select(c, &unit, choiceLabels(cs)).Width(100).Changed() {
			if next, ok := choiceValue(cs, unit); ok && next != r.Unit {
				// Keep roughly the same interval: 90 minutes is 2 hours.
				if next == model.UnitHours {
					r.Every = (r.Every + 59) / 60
				} else {
					r.Every *= 60
				}
				r.Unit = next
			}
			r.Normalize()
			r.StartInterval(r.IntervalStart(time.Now()))
			a.changed()
		}
	})
}

// startField edits the time of day an interval repeat counts from: the
// next run is one step after it.
func (a *app) startField(c *ui.Context, r *model.Reminder) {
	start := r.IntervalStart(time.Now())
	if ui.TimeInput(c, &start).Changed() {
		r.RestartInterval(start)
		a.changed()
	}
}

// workField edits the periods of the day in which a reminder may fire; no
// period is all day.
func (a *app) workField(c *ui.Context, t *ui.Theme, r *model.Reminder) {
	ui.Column(c).Gap(8).Children(func() {
		if len(r.Work) == 0 {
			ui.Text(c, "全天").FontSize(12).TextColor(t.TextMuted)
		}
		for i := range r.Work {
			a.workRow(c, t, r, i)
		}
		ui.Button(c, "＋ 添加时间段").OnClick(func() {
			r.Work = append(r.Work, model.WorkPeriod{Start: 9 * 60, End: 18 * 60})
			a.changed()
		})
	})
}

// workRow edits one work period: its start, its end, and its removal.
func (a *app) workRow(c *ui.Context, t *ui.Theme, r *model.Reminder, i int) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		start := clockTime(r.Work[i].Start)
		if ui.TimeInput(c, &start).Changed() {
			r.Work[i].Start = clockMinutes(start)
			a.changed()
		}
		ui.Text(c, "–").TextColor(t.TextMuted)
		end := clockTime(r.Work[i].End)
		if ui.TimeInput(c, &end).Changed() {
			r.Work[i].End = clockMinutes(end)
			a.changed()
		}
		ui.Button(c, "移除").OnClick(func() {
			r.Work = append(r.Work[:i], r.Work[i+1:]...)
			a.changed()
		})
	})
}

// clockTime is a time of day as the time the time input edits.
func clockTime(minutes int) time.Time {
	return time.Date(2000, 1, 1, minutes/60, minutes%60, 0, 0, time.Local)
}

// clockMinutes is a time in minutes from midnight.
func clockMinutes(t time.Time) int {
	return t.Hour()*60 + t.Minute()
}

func (a *app) footer(c *ui.Context, t *ui.Theme) {
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, "主题").FontSize(12).TextColor(t.TextMuted)
		cs := themeChoices()
		index := choiceIndex(cs, a.settings.Theme)
		if ui.Segmented(c, &index, choiceLabels(cs)...).Label("主题").Changed() {
			a.setTheme(cs[index].value)
		}
		ui.Spacer(c)
		ui.Text(c, "开机自启").FontSize(12).TextColor(t.TextMuted)
		on := a.openAtLogin
		if ui.Switch(c, &on).Label("开机自启").Changed() {
			a.setOpenAtLogin(on)
		}
	})
}
