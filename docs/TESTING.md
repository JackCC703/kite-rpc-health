# Testing and deployment

```sh
go test -race ./...
go vet ./...
go build ./cmd/kite-rpc-health
```

Test cases include successful KiteAI chain ID and block height, a wrong chain, JSON-RPC errors, malformed JSON, and HTTP failure. All network tests use `httptest` and are deterministic.

Deployment: build and copy the binary for the target OS/architecture using `GOOS`/`GOARCH`; invoke it from a cron job or CI monitor. Do not treat a one-shot CLI success as production-grade availability monitoring.

Troubleshooting: if a public RPC is unreachable, verify internet/DNS connectivity and try an operator-approved endpoint. If the result is a wrong chain ID, check the URL rather than bypassing validation.

## Live KiteAI testnet verification (2026-11-18)

On the contributor's macOS machine, the following commands succeeded:

```sh
go test ./...
go vet ./...
go run ./cmd/kite-rpc-health -timeout 8s
```

Observed JSON-RPC response (snapshot, **not** a constant or mock value):

```json
{"rpc_url":"https://rpc-testnet.gokite.ai/","chain_id":2368,"block_number":22045141,"latency_ms":6597,"healthy":true}
```

The check completed with exit code 0. Latency and block height are point-in-time observations; availability can change. This demonstrates basic RPC connectivity and chain-ID validation, not transaction settlement or consensus correctness.

## Error-handling regression coverage (2026-11-22)

Local HTTP test servers verify that a slow RPC request fails with a deadline error and that mismatched JSON-RPC response IDs, unsupported protocol versions, missing results, and invalid hex quantities are rejected. No public endpoint or credentials are needed for these deterministic tests.

## Diagnostic output and response limits (2026-11-23)

When a reachable RPC reports a different chain ID, or the block-number RPC fails after chain identification, the health-check JSON includes the observed `chain_id` alongside `healthy: false` and the error. This helps diagnose wrong-network URLs and partial endpoint failures. The checker also rejects JSON-RPC bodies larger than 1 MiB; deterministic local-server tests cover both partial failure and oversize-response handling.

## Minimum-block freshness threshold (2026-11-25)

The `-min-block` CLI flag passes a nonnegative minimum acceptable block number to `CheckWithMinBlock`. The default `0` leaves the prior behavior unchanged. If the reported chain is Kite Testnet but its block height is lower than the threshold, the result includes the actual `chain_id`, `block_number`, `healthy: false`, and a specific "below minimum" error; the process exits 1. A failed JSON-RPC read remains the primary error instead of being confused with a stale-block error. Tests cover disabled, lower, equal, and higher thresholds as well as RPC failure.

Example: `go run ./cmd/kite-rpc-health -min-block 22000000`. Use a recent trusted reference height when setting the threshold; this option alone cannot establish finality or detect chain reorganization.

## Multi-endpoint comparison (2026-11-26)

Local HTTP fixtures cover lagging nodes, the exact lag threshold, wrong-chain exclusion, HTTP failures, the absence of a usable reference, valid zero block heights, and interaction with the absolute minimum block threshold. The comparison preserves input ordering and shares an HTTP client across bounded concurrent workers. Run `go test -race ./...` to check concurrent access.

## Latest block freshness (2026-11-27)

Local JSON-RPC fixtures cover fresh and stale blocks, future timestamps, missing and invalid timestamp fields, null results, overflowing quantities, exact RPC parameters, and exclusion of stale endpoints from the comparison reference. Existing single-node and comparison tests continue to run with freshness disabled.

## Live testnet freshness and quantity validation (2026-11-28)

A manual read-only check of https://rpc-testnet.gokite.ai/ with a two-minute freshness threshold returned chain ID 2368, block 22045558, timestamp 1795840540, age 1841 seconds, and latency 1376 ms. The checker correctly reported unhealthy (exit 1). A subsequent basic check without the freshness threshold returned the same height and reported healthy. This is a point-in-time observation of one RPC endpoint, not evidence of a network-wide halt. Local clock accuracy matters.

Regression tests now verify minimal hexadecimal quantity encoding, reject leading zeros, signs, invalid digits and overflow, and accept zero and the maximum uint64 value.

## JSON-RPC response envelope validation (2026-11-29)

The checker rejects responses containing both result and error, including explicit null errors, and requires error objects to contain an integer code and a string message. Local HTTP fixtures cover nine valid-error and malformed-envelope cases. Valid RPC errors retain their original diagnostic code and message.

## Cancellation (2026-11-30)

Local HTTP fixtures verify that an already canceled comparison sends no requests and retains endpoint diagnostics, and that canceling an in-flight HTTP request returns promptly. The CLI propagates interrupt and termination signals through the request context.

## Latency threshold (2026-12-01)

Tests cover a disabled threshold, elapsed time below and equal to the limit, a nanosecond over the limit, slow responses retaining diagnostics, RPC error precedence, and exclusion of a slow endpoint from the comparison reference. Delayed local HTTP fixtures exercise the complete checker path.

## Overall deadline (2026-12-02)

A local HTTP fixture returns chain identity and stalls the subsequent block request. The shared context deadline cancels the request and retains the observed chain ID.
