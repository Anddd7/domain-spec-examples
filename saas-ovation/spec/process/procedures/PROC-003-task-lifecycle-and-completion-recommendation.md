# PROC-003: Task Lifecycle and Backlog Completion Recommendation Governance

**Version:** 1.0.0
**Status:** Active
**Applies to:** product-backlog-management-context

## When to Use

Use when a Team Member requests Task creation, assignment, remaining-hours update, or Task completion under a Backlog Item.
Preconditions:

- Target Backlog Item identifier is present.
- Tenant-scoped access check has been completed per PROC-001.
- Backlog Item ownership scope is resolved before Task mutation.

## Modules and Architecture References

1. Product Backlog Management Context
   - spec/architecture/services/product-backlog-management-context/component-diagram.md
   - spec/architecture/services/product-backlog-management-context/interface-contracts.md
2. Tenant Access Context
   - spec/architecture/system/communication-map.md
   - spec/architecture/services/tenant-access-context/interface-contracts.md
3. Domain constraints reference
   - spec/domain/glossary.md
   - spec/domain/event-map.md

## Steps

1. Product Backlog Management Context validates that the target Task is scoped to the target Backlog Item before applying Task-level mutation.
2. Product Backlog Management Context validates Task lifecycle transitions across Not Started, In Progress, and Done.
3. Product Backlog Management Context validates remaining-hours invariants for Task updates and completion requests.
4. Product Backlog Management Context applies optional Task assignment when Team Member scope is valid for the same Tenant.
5. Product Backlog Management Context evaluates whether all Tasks under the Backlog Item are Done after each Task mutation.
6. Product Backlog Management Context emits or returns a Backlog Item completion recommendation when all Tasks are Done, without auto-transitioning Backlog Item state.

## Verification

- Ownership verification: Task mutation is rejected when Task-Backlog Item relation is invalid.
- State-machine verification: Task transitions outside allowed lifecycle are rejected.
- Constraint verification: remaining hours below zero is rejected.
- Constraint verification: Task Done transition is rejected when remaining hours is non-zero.
- Behavior verification: completion recommendation is produced only when all child Tasks are Done.
- Behavior verification: Backlog Item state remains unchanged by recommendation behavior alone.

## Related Procedures

- PROC-001
- PROC-002
