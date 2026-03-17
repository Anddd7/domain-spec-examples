# PROC-002: Backlog State Transition Governance

**Version:** 1.0.0
**Status:** Active
**Applies to:** product-backlog-management-context

## When to Use

Use when Product Owner or Team Member requests a Backlog Item state transition across Planned, Scheduled, Committed, Done, or Removed.
Preconditions:

- Product, Sprint, and Backlog Item identifiers are present.
- Tenant-scoped access check has been completed per PROC-001.

## Modules and Architecture References

1. Product Backlog Management Context
   - spec/architecture/services/product-backlog-management-context/component-diagram.md
   - spec/architecture/services/product-backlog-management-context/interface-contracts.md
2. Tenant Access Context
   - spec/architecture/system/communication-map.md
3. Domain constraints reference
   - spec/domain/event-map.md
   - spec/domain/glossary.md

## Steps

1. Product Backlog Management Context validates current Backlog Item state and requested target state.
2. Product Backlog Management Context validates Product-Sprint-Backlog Item ownership integrity.
3. Product Backlog Management Context validates single active Sprint assignment before scheduling.
4. Product Backlog Management Context applies transition only when all invariants are satisfied.
5. Product Backlog Management Context returns stateful outcome through the corresponding service contract.

## Verification

- State-machine verification: transitions follow allowed lifecycle ordering.
- Constraint verification: cross-Product scheduling is rejected.
- Constraint verification: multiple active Sprint assignment is rejected.
- Contract verification: responses reflect the new state for successful transitions.

## Related Procedures

- PROC-001
