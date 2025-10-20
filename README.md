# GO simple loadtest

Small HTTP load-test harness (single-file main) written in Go. Starts a ramping number of virtual users (VUs) that continuously issue GET requests to configured URL(s) and collect simple metrics (success/errors, response durations). I personally use this code as a starting point for custom load test scenarios.

## Overview
- Ramps up to MAX_VUSERS over RAMP_UP_TIME_S seconds.
- Each VU loops over configured URLs and performs `http.Get`.
- Tracks per-request duration, success and error counts.
- Runs at full load for TEST_DURATION_S seconds after ramp-up, then stops and prints aggregated stats (avg, p50, p95, p99, TPS, failure rate).

## Build & Run
Prerequisites: Go 1.18+ and a local `loadtest/pkg/utils` package providing:
- GetTs() string
- GetDurationAvg([]time.Duration) time.Duration
- GetDurationPercentile([]time.Duration, int) time.Duration

Build:
    go build -o loadtest

Run:
    ./loadtest
or
    go run ./...

## Configuration (in source)
- `var URLS = []string{"https://example.com"}` — target URLs (add as needed).
- `const MAX_VUSERS = 10`
- `const RAMP_UP_TIME_S = 5`
- `const TEST_DURATION_S = 5`

Adjust constants to change ramp, concurrency and test duration.

## Example output
    [2025-10-20T12:00:00Z] Load test starting for [https://example.com] with max 10 users ...
    ...
    [2025-10-20T12:00:10Z] Test completed. Total Success: 480, Total Errors: 20
    [2025-10-20T12:00:10Z] Failure Rate: 4.00%
    [2025-10-20T12:00:10Z] TPS results: 50.00
    [2025-10-20T12:00:10Z] -- RUN RESULTS --
        Average duration: 120ms
         p50: 100ms
         p95: 300ms
         p99: 450ms

## Known issues & recommended fixes
- `http.Get` uses the default client. For high load, configure a reusable `http.Client` with tuned Transport and timeouts.

## Improvements
- Use context/timeouts per request.
- Use a pooled `http.Client` with tuned Transport (MaxIdleConnsPerHost, IdleConnTimeout).
- Replace global slice contention with per-worker buffers then aggregate.
- Add graceful shutdown via signals.
- Add CSV/JSON output and richer histograms (hdrhistogram).
- Add command-line flags to configure URLs, VUs, ramp and duration.

## Design notes
- Worker model: each goroutine is a VU looping over URLs until the controller sets `shouldStop`.
- Ramp-up: workers are started in steps (stepSize = max(MAX_VUSERS/RAMP_UP_TIME_S, 1)).
- Completion: main waits for VU goroutines to acknowledge completion via a channel.

## License
Unlicensed (adapt as needed).