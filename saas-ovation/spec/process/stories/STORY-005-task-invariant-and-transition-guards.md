# STORY-005: Task Invariant and Transition Guard Enforcement

**Status:** Draft
**Service:** Product Backlog Management Context

## User Value

As a Team Member, I want Task lifecycle and remaining-hours rules enforced consistently, so that Task progress data remains trustworthy.

## Acceptance Criteria

1. Given a Task remaining-hours update request below zero, when validation is executed, then the operation is rejected with an invalid-request style error.
2. Given a Task completion request with remaining hours greater than zero, when MarkTaskDone is invoked, then the operation is rejected as an invalid transition.
3. Given a Task mutation request where Task does not belong to the referenced Backlog Item, when validation is executed, then the operation is rejected.
4. Given valid Task lifecycle transitions (Not Started to In Progress, In Progress to Done), when requests are submitted with valid invariants, then transitions are accepted.

## Architecture References

- spec/architecture/services/product-backlog-management-context/component-diagram.md
- spec/architecture/services/product-backlog-management-context/interface-contracts.md
- spec/architecture/system/adr/ADR-001-service-separation.md

## Procedure References

- PROC-002
- PROC-003

## Dependencies

- STORY-004

## Out of Scope

- Story-point and priority policy redesign.
- Time-tracking analytics or forecasting algorithms.
- Workflow automation that mutates Backlog Item state.
