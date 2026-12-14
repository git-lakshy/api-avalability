# Implementation Notes

## 1. Approach & Architecture
The service is organized into three small, focused files using Go's standard library only:
- `main.go` - Reads `PORT` from the environment, configures `http.Server` with explicit timeouts, and registers routes on `http.ServeMux`.
- `handlers.go` - Handles HTTP method checks (`405`), request body size limits (`http.MaxBytesReader`), strict JSON decoding (`DisallowUnknownFields`), and consistent JSON error responses (`{"error": "..."}`).
- `slots.go` - Pure, stateless slot-generation logic with zero HTTP dependencies so business rules can be tested directly.

## 2. Tools & Engineering Setup
- **Language / Runtime:** Go (`net/http`, `encoding/json`, `time`, `testing`)
- **Containerization:** Multi-stage `Dockerfile` (builds a static binary with `CGO_ENABLED=0` and runs it as non-root UID `10001` on Alpine) plus `.dockerignore`.
- **CI:** GitHub Actions workflow running `gofmt -l`, `go vet`, and `go test -race`.
- **Configuration & Secrets:** Environment variables only (`PORT`, documented in `.env.example`). `.env` is ignored by Git; no secrets are stored in the repository.

## 3. Business & Boundary Rules
- **No partial trailing slots:** Slots step forward from `start_time` by `slot_duration_minutes`; any candidate whose end exceeds `end_time` is excluded.
- **Break overlap rule:** Intervals are treated as half-open `[start, end)`. A slot overlaps a break when `slotStart < breakEnd && breakStart < slotEnd`. A slot ending right when a break starts is kept.
- **Validation:** Rejects non-positive durations, invalid `YYYY-MM-DD` dates, invalid 24-hour `HH:MM` times, `end_time <= start_time`, invalid break ordering, unknown JSON fields, and malformed JSON.
- **Determinism & Repeatability:** No database, in-memory mutation, or system clock dependency—identical requests always produce identical responses.

## 4. Trade-Offs & Assumptions
- **Stateless by design:** Rules are passed directly in the request body instead of persisted in a databaase for now.
- **Single-day window:** Each request evaluates working hours and breaks on one calendar date in UTC.