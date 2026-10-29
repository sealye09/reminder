package main

import (
	"reminder/internal/format"
	"reminder/internal/model"
)

// choice pairs a value with the label the interface shows for it, as the
// selects and the segmented control use.
type choice[T comparable] struct {
	value T
	label string
}

// choiceLabels lists the labels, in the choices' order.
func choiceLabels[T comparable](cs []choice[T]) []string {
	labels := make([]string, len(cs))
	for i, c := range cs {
		labels[i] = c.label
	}
	return labels
}

// choiceValue is the value behind label.
func choiceValue[T comparable](cs []choice[T], label string) (T, bool) {
	for _, c := range cs {
		if c.label == label {
			return c.value, true
		}
	}
	var zero T
	return zero, false
}

// choiceIndex is where value sits among the choices, for controls that
// work by index.
func choiceIndex[T comparable](cs []choice[T], value T) int {
	for i, c := range cs {
		if c.value == value {
			return i
		}
	}
	return 0
}

// repeatChoices are the repeat modes, in the order the menu shows them.
func repeatChoices() []choice[model.RepeatMode] {
	cs := make([]choice[model.RepeatMode], 0, len(model.RepeatOrder))
	for _, m := range model.RepeatOrder {
		cs = append(cs, choice[model.RepeatMode]{m, model.RepeatLabel(m)})
	}
	return cs
}

// weekdayChoices are the days Monday first, as the weekday menu shows
// them; each value is its time.Weekday number.
func weekdayChoices(locale string) []choice[int] {
	names := format.WeekdayNames(locale)
	cs := make([]choice[int], 7)
	for i := range cs {
		w := (i + 1) % 7
		cs[i] = choice[int]{w, names[w]}
	}
	return cs
}

// unitChoices are the interval units.
func unitChoices() []choice[model.IntervalUnit] {
	return []choice[model.IntervalUnit]{
		{model.UnitMinutes, model.UnitLabel(model.UnitMinutes)},
		{model.UnitHours, model.UnitLabel(model.UnitHours)},
	}
}

// themeChoices are the appearances, in the order they show in.
func themeChoices() []choice[model.ThemeMode] {
	cs := make([]choice[model.ThemeMode], 0, len(model.ThemeOrder))
	for _, m := range model.ThemeOrder {
		cs = append(cs, choice[model.ThemeMode]{m, model.ThemeLabel(m)})
	}
	return cs
}
