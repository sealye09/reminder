package main

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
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
		if next := a.nextLabel(time.Now()); next != "" {
			ui.Text(c, next).FontSize(12).TextColor(t.TextMuted).Shrink(0)
		}
		ui.Text(c, a.countLabel()).FontSize(12).TextColor(t.TextMuted).Shrink(0)
	})
}

// nextLabel is the header's line for when the next reminder comes, in the
// words of the near days and by date beyond them.
func (a *app) nextLabel(now time.Time) string {
	at, ok := a.earliestDue(now)
	if !ok {
		return ""
	}
	return "下次提醒 " + a.whenText(now, at)
}

// earliestDue is when the enabled reminder due first comes.
func (a *app) earliestDue(now time.Time) (time.Time, bool) {
	var at time.Time
	found := false
	for i := range a.settings.Reminders {
		r := &a.settings.Reminders[i]
		if !r.Enabled {
			continue
		}
		if d := nextDue(now, *r); !found || d.Before(at) {
			at, found = d, true
		}
	}
	return at, found
}

// whenText writes the time a reminder is due: today, tomorrow and the day
// after by name, later days by date, in the user's regional formats.
func (a *app) whenText(now, at time.Time) string {
	now, at = now.In(time.Local), at.In(time.Local)
	clock := a.formatClock(at.Hour(), at.Minute())
	switch calendarDays(now, at) {
	case 0:
		return "今天 " + clock
	case 1:
		return "明天 " + clock
	case 2:
		return "后天 " + clock
	}
	date := i18n.FormatDate(a.locale(), at, i18n.DateOptions{Skeleton: "MMMd"})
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
		title, color := a.messageOf(*r), t.Text
		if r.Message == "" {
			title = "未命名提醒"
		}
		if !r.Enabled {
			color = t.TextMuted
		}
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(13).Bold().TextColor(color).SingleLine().Ellipsis("…")
			ui.Text(c, a.scheduleText(*r)).FontSize(11).TextColor(t.TextMuted)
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
						label := repeatLabel(r.Repeat)
						if ui.Select(c, &label, a.repeatOptions()).Width(160).Changed() {
							for _, m := range repeatOrder {
								if repeatLabel(m) == label {
									a.setRepeat(r, m)
									break
								}
							}
						}
					})
					switch r.Repeat {
					case repeatWeekly:
						ui.Field(c, "星期", func() { a.weekdayField(c, r) })
					case repeatInterval:
						ui.Field(c, "间隔", func() { a.intervalField(c, r) })
					}
					ui.Field(c, "启用提醒", func() {
						on := r.Enabled
						if ui.Switch(c, &on).Changed() {
							a.setReminderEnabled(r.ID, on)
						}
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

// setRepeat changes the repeat and, for an interval, starts it now.
func (a *app) setRepeat(r *reminder, m repeatMode) {
	if r.Repeat == m {
		return
	}
	r.Repeat = m
	if m == repeatInterval {
		if r.Every < 1 {
			r.Every = 30
		}
		r.NextAt = time.Now().Add(intervalStep(*r))
	}
	a.changed()
}

func (a *app) weekdayField(c *ui.Context, r *reminder) {
	options := a.weekdayOptions()
	label := options[(int(r.Weekday)+6)%7]
	if ui.Select(c, &label, options).Width(160).Changed() {
		for i, name := range options {
			if name == label {
				r.Weekday = (i + 1) % 7
				break
			}
		}
		a.changed()
	}
}

func (a *app) intervalField(c *ui.Context, r *reminder) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		lo, hi := 1.0, 1440.0
		if r.Unit == unitHours {
			lo, hi = 1, 168
		}
		every := float64(r.Every)
		if ui.NumberInput(c, &every, lo, hi, 1).Changed() {
			r.Every = int(every)
			r.NextAt = time.Now().Add(intervalStep(*r))
			a.changed()
		}
		unit := unitLabel(r.Unit)
		if ui.Select(c, &unit, []string{"分钟", "小时"}).Width(100).Changed() {
			next := unitByLabel(unit)
			if next != r.Unit {
				// Keep roughly the same interval: 90 minutes is 2 hours.
				if next == unitHours {
					r.Every = (r.Every + 59) / 60
				} else {
					r.Every *= 60
				}
				r.Unit = next
			}
			r.normalize()
			r.NextAt = time.Now().Add(intervalStep(*r))
			a.changed()
		}
	})
}

func (a *app) footer(c *ui.Context, t *ui.Theme) {
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, "主题").FontSize(12).TextColor(t.TextMuted)
		index := themeIndex(a.settings.Theme)
		if ui.Segmented(c, &index, "跟随系统", "浅色", "深色").Label("主题").Changed() {
			a.setTheme(themeOrder[index])
		}
		ui.Spacer(c)
		ui.Text(c, "开机自启").FontSize(12).TextColor(t.TextMuted)
		on := a.openAtLogin
		if ui.Switch(c, &on).Label("开机自启").Changed() {
			a.setOpenAtLogin(on)
		}
	})
}

func themeIndex(m themeMode) int {
	for i, t := range themeOrder {
		if t == m {
			return i
		}
	}
	return 0
}
