# PLAN-STORY-001

**Story:** STORY-001-minimal-api-gateway-forwarding
**Status:** Confirmed
**Date:** 2026-03-17

## Scope

Implement a minimal API Gateway in Node.js that performs transparent request forwarding for in-scope routes to Product Backlog Management and Tenant Access services, with deterministic not-found and upstream failure behavior.

## Requirement Traceability

- AC1: Forward in-scope requests and return upstream status/body transparently.
- AC2: Return deterministic not-found for unmatched routes.
- AC3: Return deterministic gateway error for timeout/connectivity failures.
- AC4: Use Node.js and keep gateway as forwarding-only behavior.

## Architecture and Procedure Constraints

- Architecture refs:
  - spec/architecture/system/system-context.md
  - spec/architecture/system/communication-map.md
  - spec/architecture/system/adr/ADR-002-api-gateway-entry.md
- Procedure refs:
  - spec/process/procedures/PROC-001-gateway-routed-access-check.md
- Constraints:
  - No business logic in gateway.
  - No request transformation except routing.

## Technical Decisions

1. Runtime: Node.js only, no framework dependency required.
2. Routing strategy:
   - `/products` prefix routes to PBM upstream.
   - `/tenant-access` and `/tenants` prefixes route to TAC upstream.
3. Forwarding strategy:
   - Preserve method, path, query, headers, and body.
   - Remove host header to avoid invalid upstream host forwarding.
4. Error strategy:
   - Unmatched route: `404` with `route-not-found` error code.
   - Upstream timeout: `504` with `upstream-timeout` error code.
   - Upstream connectivity/other fetch failure: `502` with `upstream-unreachable` error code.

## Implementation Steps

1. Create gateway config and route mapping helpers.
2. Implement HTTP server with route resolution and transparent proxying.
3. Add deterministic JSON error responses for not-found and upstream failures.
4. Add startup entrypoint and npm scripts.
5. Add unit tests with in-memory upstream servers for success, not-found, timeout, and connectivity failure cases.

## Unit Test Plan

1. Should forward `/products` request to PBM and preserve upstream status/body.
2. Should forward `/tenant-access/verify` request to TAC and preserve upstream status/body.
3. Should return `404 route-not-found` for unmatched route.
4. Should return `504 upstream-timeout` when upstream is too slow.
5. Should return `502 upstream-unreachable` when upstream cannot be reached.

## Blockers

- None for STORY-001 implementation.
- Open cross-layer CR exists: spec/change-requests/CR-PROC-001-runtime-and-local-db-constraints.md (non-blocking for this story).
