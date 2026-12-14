package main

import (
	"errors"
	"time"
)

type Slot struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type WorkingHourRule struct {
	Date                string `json:"date"`
	StartTime           string `json:"start_time"`
	EndTime             string `json:"end_time"`
	SlotDurationMinutes int `json:"slot_duration_minutes"`
	Breaks              []TimeRange `json:"breaks,omitempty"`
}

type TimeRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

func GenerateSlots(rule WorkingHourRule) ([]Slot, error){
	if rule.SlotDurationMinutes <= 0 {
		return nil, errors.New("slot duration must be a positive integer")
	}

	date, err := time.Parse("2006-01-02", rule.Date)
	if err != nil {
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	startClock, err := time.Parse("15:04", rule.StartTime)
	if err != nil {
		return nil, errors.New("invalid start time format, expected HH:MM (24-hour format)")
	}

	endClock, err := time.Parse("15:04", rule.EndTime)
	if err != nil {
		return nil, errors.New("invalid end time format, expected HH:MM (24-hour format)")
	}

	start := time.Date(
		date.Year(), date.Month(), date.Day(),
		startClock.Hour(), startClock.Minute(), 0, 0, time.UTC,
	)

	end := time.Date(
		date.Year(), date.Month(), date.Day(),
		endClock.Hour(), endClock.Minute(), 0, 0, time.UTC,
	)

	if !end.After(start) {
		return nil, errors.New("end time must be after start time")
	}

	breaks := make([][2]time.Time, 0, len(rule.Breaks))
	for _, b := range rule.Breaks {
		bs, errStart := time.Parse("15:04", b.Start)
		be, errEnd := time.Parse("15:04", b.End)
		if errStart != nil || errEnd != nil {
			return nil, errors.New("invalid break time format, expected HH:MM (24-hour format)")
		}
		if !be.After(bs) {
			return nil, errors.New("break end time must be after break start time")
		}
		breaks = append(breaks, [2]time.Time{
			time.Date(date.Year(), date.Month(), date.Day(), bs.Hour(), bs.Minute(), 0, 0, time.UTC),
			time.Date(date.Year(), date.Month(), date.Day(), be.Hour(), be.Minute(), 0, 0, time.UTC),
		})
	}

	step := time.Duration(rule.SlotDurationMinutes) * time.Minute
	slots := make([]Slot, 0)

	for cur := start; !cur.Add(step).After(end); cur = cur.Add(step) {
		next := cur.Add(step)
		if overlapsBreak(cur, next, breaks) {
			continue
		}
		slots = append(slots, Slot{
			Start: cur.Format("15:04"),
			End: next.Format("15:04"),
		})
	}

	return slots, nil
}

func overlapsBreak(start, end time.Time, breaks [][2]time.Time) bool {
	for _, b := range breaks {
		if start.Before(b[1]) && b[0].Before(end) {
			return true
		}
	}
	return false
}
