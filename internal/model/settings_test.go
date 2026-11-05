package model

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSettingsRoundTrip(t *testing.T) {
	s := DefaultSettings()
	s.Theme = ThemeDark
	s.Reminders[0].Message = "喝水"
	s.Reminders[0].Hour, s.Reminders[0].Minute = 7, 30
	s.Reminders[0].Repeat = RepeatWeekly
	s.Reminders[0].Weekday = int(time.Friday)
	s.Reminders[0].Work = []WorkPeriod{{Start: 9 * 60, End: 12 * 60}, {Start: 14 * 60, End: 18 * 60}}
	s.Reminders[0].LastFired = local(2026, 10, 29, 7, 30)
	s.Reminders = append(s.Reminders, Reminder{
		ID: "second", Enabled: false, Message: "起来走走",
		Repeat: RepeatInterval, Every: 2, Unit: UnitHours,
		NextAt: local(2026, 10, 29, 14, 0),
	})
	path := filepath.Join(t.TempDir(), "settings.json")
	Save(path, s)

	loaded := Load(path)
	if loaded.Theme != ThemeDark || len(loaded.Reminders) != 2 {
		t.Fatalf("loaded theme %q with %d reminders", loaded.Theme, len(loaded.Reminders))
	}
	first := loaded.Reminders[0]
	if first.Message != "喝水" || first.Hour != 7 || first.Minute != 30 ||
		first.Repeat != RepeatWeekly || first.Weekday != int(time.Friday) ||
		!first.LastFired.Equal(s.Reminders[0].LastFired) {
		t.Errorf("first reminder %+v", first)
	}
	if len(first.Work) != 2 || first.Work[1].Start != 14*60 || first.Work[1].End != 18*60 {
		t.Errorf("work periods %v", first.Work)
	}
	second := loaded.Reminders[1]
	if second.ID != "second" || second.Enabled || second.Every != 2 ||
		second.Unit != UnitHours || !second.NextAt.Equal(s.Reminders[1].NextAt) {
		t.Errorf("second reminder %+v", second)
	}
}

func TestLoadsOneReminderSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	old := `{"message":"喝水","hour":7,"minute":30,"repeat":"weekly","weekday":5,"enabled":false}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Load(path)
	if len(got.Reminders) != 1 {
		t.Fatalf("%d reminders, want 1", len(got.Reminders))
	}
	r := got.Reminders[0]
	if r.Message != "喝水" || r.Hour != 7 || r.Minute != 30 ||
		r.Repeat != RepeatWeekly || r.Weekday != int(time.Friday) || r.Enabled {
		t.Errorf("migrated %+v", r)
	}
}
