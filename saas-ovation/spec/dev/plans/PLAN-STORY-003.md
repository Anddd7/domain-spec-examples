# PLAN-STORY-003

**Story:** STORY-003-backlog-service-bootstrap
**Status:** Confirmed
**Date:** 2026-03-17

## Scope

Implement a runnable Product Backlog service in Go with an embedded binary database for local development, exposing contract-compatible product/backlog/sprint endpoints and protected state transitions.

## Requirement Traceability

- AC1: Implement contract-compatible CreateProduct, AddBacklogItem, CreateSprint, ScheduleBacklogItem, CommitBacklogItem, MarkBacklogItemDone.
- AC2: Reject scheduling when Backlog Item and Sprint belong to different Products.
- AC3: Reject scheduling when Backlog Item is already assigned to an active Sprint.
- AC4: Runtime is Go and persistence uses local embedded binary database.
- AC5: If Tenant Access verification denies, no protected state transition is persisted.

## Architecture and Procedure Constraints

- Architecture refs:
  - spec/architecture/system/service-decomposition.md
  - spec/architecture/system/communication-map.md
  - spec/architecture/services/product-backlog-management-context/component-diagram.md
  - spec/architecture/services/product-backlog-management-context/interface-contracts.md
  - spec/architecture/system/adr/ADR-003-sync-access-verification.md
- Procedure refs:
  - spec/process/procedures/PROC-001-gateway-routed-access-check.md
  - spec/process/procedures/PROC-002-backlog-state-transition-governance.md
- Constraints:
  - No business rules beyond defined story and domain constraints.
  - Protected operations must call Tenant Access verification before persistence mutation.

## Technical Decisions

1. Runtime: Go with standard net/http server.
2. Persistence: bbolt embedded binary DB file under local data directory.
3. State model: Planned -> Scheduled -> Committed -> Done.
4. Verification strategy: HTTP call to Tenant Access verify endpoint for schedule/commit/done.
5. Validation strategy:
   - Fibonacci story points only.
   - Sprint end date must be after start date.
   - Backlog Item and Sprint must belong to same Product for scheduling.
   - Backlog Item cannot be scheduled to more than one active Sprint.

## Implementation Steps

1. Initialize Go module and service entrypoint.
2. Implement bbolt-backed repositories for Product, Sprint, and Backlog Item.
3. Implement handlers for all inbound contracts.
4. Implement protected-operation access verification adapter.
5. Implement constraint checks and deterministic error mapping.
6. Add tests covering contract paths and AC2/AC3/AC5 rejection semantics.

## Unit Test Plan

1. Contract flow test for CreateProduct, AddBacklogItem, CreateSprint, ScheduleBacklogItem, CommitBacklogItem, MarkBacklogItemDone.
2. Scheduling rejects cross-Product Backlog Item/Sprint pair.
3. Scheduling rejects already-scheduled Backlog Item.
4. Denied access verification prevents persisted transition.

## Blockers

- None.
- Dependency on STORY-002 implementation for realistic local integration; tests may use stub verify endpoint.
- Open cross-layer CR exists: spec/change-requests/CR-PROC-001-runtime-and-local-db-constraints.md (non-blocking for this story).
