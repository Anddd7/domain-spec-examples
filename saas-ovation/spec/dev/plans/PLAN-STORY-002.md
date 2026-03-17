# PLAN-STORY-002

**Story:** STORY-002-tenant-access-service-bootstrap
**Status:** Confirmed
**Date:** 2026-03-17

## Scope

Implement a runnable Tenant Access service in Go with an embedded binary database for local development, exposing registration and access verification contracts.

## Requirement Traceability

- AC1: Expose RegisterTeamMemberUnderTenant and VerifyTeamMemberAccess endpoints matching interface contracts.
- AC2: After successful registration, verify returns allowed for the same Tenant-member pair.
- AC3: For unregistered Tenant-member pairs, verify returns deny with deterministic reason.
- AC4: Runtime is Go and persistence uses local embedded binary database.

## Architecture and Procedure Constraints

- Architecture refs:
  - spec/architecture/system/service-decomposition.md
  - spec/architecture/services/tenant-access-context/component-diagram.md
  - spec/architecture/services/tenant-access-context/interface-contracts.md
  - spec/architecture/system/adr/ADR-001-service-separation.md
- Procedure refs:
  - spec/process/procedures/PROC-001-gateway-routed-access-check.md
- Constraints:
  - No cross-service business logic in this service.
  - Keep implementation local-dev friendly.

## Technical Decisions

1. Runtime: Go with standard net/http server.
2. Persistence: bbolt embedded binary DB file under local data directory.
3. Contract behavior:
   - Register endpoint creates Tenant-member registration and returns registrationStatus.
   - Verify endpoint returns allowed=true for registered pair; otherwise allowed=false and deterministic reason.
4. Conflict behavior:
   - Duplicate registration returns 409 already-registered.

## Implementation Steps

1. Initialize Go module and service entrypoint.
2. Implement bbolt-backed membership repository.
3. Implement HTTP handlers for register and verify interfaces.
4. Implement request validation and deterministic error responses.
5. Add tests for contract behavior and registration/verification outcomes.

## Unit Test Plan

1. Register endpoint stores membership and returns contract response fields.
2. Verify endpoint returns allowed for registered pair.
3. Verify endpoint returns deterministic deny reason for unregistered pair.
4. Duplicate register request returns 409 already-registered.

## Blockers

- None.
- Open cross-layer CR exists: spec/change-requests/CR-PROC-001-runtime-and-local-db-constraints.md (non-blocking for this story).
