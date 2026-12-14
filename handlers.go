package main

import (
	"encoding/json"
	"net/http"
)

type GenerateSlotsResponse struct{
	Date                string `json:"date"`
	SlotDurationMinutes int `json:"slot_duration_minutes"`
	Slots               []Slot `json:"slots"` 
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func healthHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status":"ok"})
}

const maxRequesBodyBytes int64 = 1 << 20

func generateSlotsHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequesBodyBytes)

	var req WorkingHourRule
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid JSON request body"})
		return
	}

	slots, err := GenerateSlots(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, GenerateSlotsResponse {
		Date : req.Date,
		SlotDurationMinutes: req.SlotDurationMinutes,
		Slots: slots,
	})
}