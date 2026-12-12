# Changelog

## 0.1.0 - 2026-11-18

- Add KiteAI testnet chain ID and block-height health check.
- Add JSON output, exit status, error validation, timeout configuration.
- Add deterministic HTTP test fixtures and project documentation.

## 2026-11-25
- Add an optional minimum block-height health threshold (`-min-block`) for detecting lagging KiteAI testnet RPC endpoints, with regression tests and documentation.

## 2026-11-26
- Add bounded concurrent multi-RPC comparison with configurable maximum relative block lag, per-endpoint diagnostics, and backward-compatible single-node output.

## 2026-11-27
- Add optional latest-block timestamp health checking via `-max-block-age`, including per-endpoint freshness diagnostics and comparison support.

## 2026-11-28
- Enforce canonical hexadecimal JSON-RPC quantity encoding and add regression tests.
- Record a manual live KiteAI testnet freshness check and its limitations.

## 2026-11-29
- Validate JSON-RPC response result/error exclusivity and required error-object fields, with regression coverage.

## 2026-11-30
- Propagate process cancellation to RPC requests and stop dispatching canceled comparisons while preserving per-endpoint diagnostics.

## 2026-12-01
- Add optional total RPC check latency threshold for single and comparison modes, retaining diagnostics and excluding slow reference endpoints.

## 2026-12-02
- Add an optional overall check deadline shared by all RPC requests.

## 2026-12-03
- Cover shared comparison deadlines across active and queued endpoints, preserving successful reference and per-endpoint diagnostics.

## 2026-12-04
- Reject RPC HTTP redirects rather than silently probing a different endpoint; cover 301, 302, 303, 307 and 308.

## 2026-12-06
- Add regression coverage for RPC response bodies below, at, and above the 1 MiB limit.

## 2026-12-07
- Reject ambiguous duplicate JSON-RPC envelope fields.

## 2026-12-10
- Reject duplicate fields in JSON-RPC error objects.

## 2026-12-11
- Reject duplicate latest-block fields before evaluating height and freshness.

## 2026-12-12
- Reject incorrectly cased JSON-RPC envelope member names rather than accepting Go's case-insensitive struct matching.
