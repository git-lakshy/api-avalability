package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGenerateSlots_ValidAndBoundary(t *testing.T) {
	slots, err := GenerateSlots(WorkingHourRule{
		Date:                "2026-12-14",
		StartTime:           "09:00",
		EndTime:             "10:15",
		SlotDurationMinutes: 30,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []Slot{
		{Start: "09:00", End: "09:30"},
		{Start: "09:30", End: "10:00"},
	}
	if !reflect.DeepEqual(slots, want) {
		t.Fatalf("got %+v, want %+v", slots, want)
	}
}

func TestGenerateSlots_InvalidInputs(t *testing.T) {
	cases := []struct {
		name string
		rule WorkingHourRule
	}{
		{"zero duration", WorkingHourRule{"2026-12-14", "09:00", "17:00", 0, nil}},
		{"negative duration", WorkingHourRule{"2026-12-14", "09:00", "17:00", -15, nil}},
		{"end before start", WorkingHourRule{"2026-12-14", "17:00", "09:00", 30, nil}},
		{"end equals start", WorkingHourRule{"2026-12-14", "09:00", "09:00", 30, nil}},
		{"invalid date", WorkingHourRule{"not-a-date", "09:00", "17:00", 30, nil}},
		{"invalid start time", WorkingHourRule{"2026-12-14", "9:00am", "17:00", 30, nil}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := GenerateSlots(tc.rule); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSlotsEndpoint_SuccessErrorAndRepeat(t *testing.T) {
	router := newRouter()

	validBody := []byte(`{"date":"2026-12-14","start_time":"09:00","end_time":"10:00","slot_duration_minutes":30}`)
	var resp1, resp2 []byte

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/slots", bytes.NewReader(validBody))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("attempt %d: expected status 200, got %d", i+1, rec.Code)
		}

		var parsed GenerateSlotsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
			t.Fatalf("attempt %d: failed to parse JSON: %v", i+1, err)
		}
		if len(parsed.Slots) != 2 {
			t.Fatalf("attempt %d: expected 2 slots, got %d", i+1, len(parsed.Slots))
		}

		if i == 0 {
			resp1 = bytes.TrimSpace(rec.Body.Bytes())
		} else {
			resp2 = bytes.TrimSpace(rec.Body.Bytes())
		}
	}

	if !bytes.Equal(resp1, resp2) {
		t.Fatalf("repeated requests did not match:\n1: %s\n2: %s", resp1, resp2)
	}

	badBody := []byte(`{"date":"2026-12-14","start_time":"17:00","end_time":"09:00","slot_duration_minutes":30}`)
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/slots", bytes.NewReader(badBody))
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)

	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for invalid input, got %d", badRec.Code)
	}
}

func TestGenerateSlots_Breaks(t *testing.T) {
	slots, err := GenerateSlots(WorkingHourRule{
		Date:                "2026-12-14",
		StartTime:           "09:00",
		EndTime:             "12:00",
		SlotDurationMinutes: 30,
		Breaks:              []TimeRange{{Start: "10:15", End: "10:45"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got []string
	for _, s := range slots {
		got = append(got, s.Start)
	}
	want := []string{"09:00", "09:30", "11:00", "11:30"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGenerateSlots_InvalidBreaks(t *testing.T) {
	for _, br := range []TimeRange{{"12:00", "11:00"}, {"xx", "11:00"}} {
		_, err := GenerateSlots(WorkingHourRule{"2026-12-14", "09:00", "17:00", 30, []TimeRange{br}})
		if err == nil {
			t.Fatalf("expected error for break %+v, got nil", br)
		}
	}
}
