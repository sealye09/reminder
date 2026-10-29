package model

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

// Settings is what the app keeps between launches.
type Settings struct {
	Theme     ThemeMode  `json:"theme"`
	Reminders []Reminder `json:"reminders"`
}

// DefaultSettings is what an app without a settings file starts with.
func DefaultSettings() Settings {
	first := New()
	first.Message = "起来走走，喝口水。"
	return Settings{
		Theme:     ThemeSystem,
		Reminders: []Reminder{first},
	}
}

// Normalize pulls the settings back into the shapes the app writes.
func (s *Settings) Normalize() {
	if s.Theme != ThemeLight && s.Theme != ThemeDark {
		s.Theme = ThemeSystem
	}
	for i := range s.Reminders {
		s.Reminders[i].Normalize()
	}
}

// storedSettings reads both the current shape and the one of versions
// before multiple reminders, whose fields sat at the top level.
type storedSettings struct {
	Theme     ThemeMode  `json:"theme"`
	Reminders []Reminder `json:"reminders"`
	Message   string     `json:"message"`
	Hour      *int       `json:"hour"`
	Minute    *int       `json:"minute"`
	Repeat    RepeatMode `json:"repeat"`
	Weekday   *int       `json:"weekday"`
	Enabled   *bool      `json:"enabled"`
	LastFired time.Time  `json:"lastFired"`
}

// Load reads the settings file, settling for the defaults when it is
// missing or unreadable.
func Load(path string) Settings {
	s := DefaultSettings()
	b, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	var raw storedSettings
	if err := json.Unmarshal(b, &raw); err != nil {
		log.Println("settings:", err)
		return s
	}
	s = Settings{Theme: raw.Theme, Reminders: raw.Reminders}
	if len(s.Reminders) == 0 && raw.Hour != nil {
		// A reminder saved before the app kept several.
		r := Reminder{
			ID:        NewID(),
			Message:   raw.Message,
			Enabled:   true,
			Repeat:    raw.Repeat,
			Hour:      *raw.Hour,
			Every:     30,
			Unit:      UnitMinutes,
			LastFired: raw.LastFired,
		}
		if raw.Minute != nil {
			r.Minute = *raw.Minute
		}
		if raw.Weekday != nil {
			r.Weekday = *raw.Weekday
		}
		if raw.Enabled != nil {
			r.Enabled = *raw.Enabled
		}
		s.Reminders = []Reminder{r}
	}
	s.Normalize()
	return s
}

// Save writes the settings to the file, replacing it in one step.
// Failures are logged and leave the old file in place.
func Save(path string, s Settings) {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		log.Println("save settings:", err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		log.Println("save settings:", err)
	}
}
