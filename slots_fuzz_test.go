package main

import (
	"testing"
	"time"
)

func FuzzGenerateSlots(f *testing.F) {
	f.Add("2026-12-14", "09:00", "17:00", 30)
	f.Add("2026-12-14", "08:00", "12:15", 45)

	f.Fuzz(func(t *testing.T, dateStr, startStr, endStr string, duration int) {
		slots, err := GenerateSlots(WorkingHourRule{
			Date:                dateStr,
			StartTime:           startStr,
			EndTime:             endStr,
			SlotDurationMinutes: duration,
		})
		if err != nil {
			return
		}

		winStart, err1 := time.Parse("15:04", startStr)
		winEnd, err2 := time.Parse("15:04", endStr)
		if err1 != nil || err2 != nil {
			return
		}

		var prevEnd time.Time
		for i, s := range slots {
			st, errS := time.Parse("15:04", s.Start)
			en, errE := time.Parse("15:04", s.End)
			if errS != nil || errE != nil || !en.After(st) {
				t.Fatalf("invalid slot bounds: %+v", s)
			}
			if st.Before(winStart) || en.After(winEnd) {
				t.Fatalf("slot %+v outside [%s, %s]", s, startStr, endStr)
			}
			if i > 0 && st.Before(prevEnd) {
				t.Fatalf("overlapping or unsorted slots at %d: %+v after %v", i, s, prevEnd)
			}
			prevEnd = en
		}
	})
}