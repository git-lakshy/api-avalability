# Availability API

Standalone Go backend service that generates bookable time slots from working-hour rules and optional break intervals.

## Features
- Pure, deterministic slot generation (`slots.go`) with half-open break overlap handling
- Request decoding, validation, and consistent JSON error responses (`handlers.go`)
- Configurable `http.Server` timeouts and request body size limits (`main.go`, `handlers.go`)
- Automated unit, HTTP, and fuzz tests (`*_test.go`)
- Multi-stage non-root `Dockerfile` and GitHub Actions CI (`gofmt`, `go vet`, `go test -race`)

## Architecture

```mermaid
flowchart LR
    Client["Client (Thunder Client / curl / CI)"] --> Server["http.Server (main.go)<br/>Timeouts + PORT env"]
    Server --> Router["http.ServeMux<br/>/health · /api/v1/slots"]
    Router --> Handler["handlers.go<br/>Method check · MaxBytesReader<br/>Strict JSON decode"]
    Handler --> Logic["slots.go<br/>Validate rule & breaks<br/>Generate half-open slots"]
    Logic -->|Valid| OK["200 OK<br/>{date, slot_duration_minutes, slots}"]
    Logic -->|Invalid| ERR["400 / 405<br/>{error}"]
```
## Slot Generation Example

Working hours `09:00–12:45`, `30`-minute slots, break `10:30–11:00`:

```mermaid
gantt
    title 30-Minute Slots with Break (09:00–12:45)
    dateFormat HH:mm
    axisFormat %H:%M

    section Working Hours
    Open Window           :09:00, 12:45

    section Break
    Lunch/Break           :crit, 10:30, 11:00

    section Generated Slots
    09:00-09:30           :done, 09:00, 09:30
    09:30-10:00           :done, 09:30, 10:00
    10:00-10:30           :done, 10:00, 10:30
    10:30-11:00 (dropped) :crit, 10:30, 11:00
    11:00-11:30           :done, 11:00, 11:30
    11:30-12:00           :done, 11:30, 12:00
    12:00-12:30           :done, 12:00, 12:30
```
## Configuration
Configured via environment variables (see `.env.example`; `.env` is ignored by Git):
- `PORT` (default: `8080`)

## Run Locally
```bash
go test -race ./...
go run .
```

## Run with Docker
```bash
docker build -t avl-api:local .
docker run --rm -p 8080:8080 avl-api:local
```

## Example Request
`POST /api/v1/slots`

```json
{
  "date": "2026-12-14",
  "start_time": "09:00",
  "end_time": "11:00",
  "slot_duration_minutes": 30,
  "breaks": [
    { "start": "10:00", "end": "10:30" }
  ]
}
```