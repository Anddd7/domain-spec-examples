# PLAN-STORY-004

**Story:** STORY-004-task-lifecycle-api-surface (bundle with STORY-005, STORY-006)
**Status:** Confirmed
**Date:** 2026-03-17

## Scope

Implement Task lifecycle APIs in Product Backlog service, enforce Task invariants and transitions, and return completion recommendation signals when all Tasks under a Backlog Item are Done.

## Requirement Traceability

- STORY-004 AC1: Add Task under Backlog Item with name, description, estimated hours, default state Not Started.
- STORY-004 AC2: Update Task remaining hours.
- STORY-004 AC3: Assign Task to Team Member as optional assignee metadata.
- STORY-004 AC4: Mark Task Done when remaining hours is zero.
- STORY-004 AC5: Denied access must not persist Task mutation.
- STORY-005 AC1: Reject negative remaining hours.
- STORY-005 AC2: Reject Task Done when remaining hours is non-zero.
- STORY-005 AC3: Reject mutation when Task does not belong to referenced Backlog Item.
- STORY-005 AC4: Accept valid transition path Not Started -> In Progress -> Done.
- STORY-006 AC1: Return completion recommendation signal when all Tasks are Done.
- STORY-006 AC2: Do not return recommendation while any Task is not Done.
- STORY-006 AC3: Recommendation must not auto-transition Backlog Item state.
- STORY-006 AC4: Recommendation behavior independent of assignment presence.

## Architecture and Procedure Constraints

- Architecture refs:
  - spec/architecture/system/communication-map.md
  - spec/architecture/services/product-backlog-management-context/component-diagram.md
  - spec/architecture/services/product-backlog-management-context/interface-contracts.md
  - spec/architecture/services/tenant-access-context/interface-contracts.md
- Procedure refs:
  - spec/process/procedures/PROC-001-gateway-routed-access-check.md
  - spec/process/procedures/PROC-002-backlog-state-transition-governance.md
  - spec/process/procedures/PROC-003-task-lifecycle-and-completion-recommendation.md
- CR alignment:
  - Apply CR-PROC-002 recommendation option 1 by implementing explicit Task operation API contracts and recommendation response semantics.

## Technical Decisions

1. Persist Task records in a dedicated bbolt bucket keyed by taskId.
2. Use nested Task routes under Backlog Item paths for strict ownership modeling.
3. Keep access verification synchronous for every Task mutation operation.
4. Model Task state as Not Started, In Progress, Done with transition guards.
5. Evaluate recommendation after each Task mutation by scanning Tasks under the same Backlog Item.

## Implementation Steps

1. Extend Product Backlog model and repository with Task persistence and per-Backlog Task listing.
2. Add Task mutation handlers: AddTask, UpdateTaskRemainingHours, AssignTask, StartTask, MarkTaskDone.
3. Enforce ownership and invariant checks before persistence mutation.
4. Return Task operation outcomes with optional completionRecommendation signal.
5. Add unit tests for lifecycle success, negative and invalid transitions, ownership mismatch, recommendation behavior, and denied-access persistence checks.

## Unit Test Plan

1. Task lifecycle success path with recommendation when all Tasks are Done.
2. Denied access blocks Task persistence.
3. Negative remaining-hours update rejected.
4. Done transition rejected when remaining hours is non-zero.
5. Mutation rejected when Task-backlog relationship is invalid.
6. Recommendation absent until all Tasks are Done, then present.
7. Backlog Item state remains unchanged by recommendation behavior.

## Blockers

- None.
