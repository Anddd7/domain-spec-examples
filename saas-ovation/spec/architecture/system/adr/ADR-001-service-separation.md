# ADR-001: Keep Product Backlog Management and Tenant Access as Separate Services

**Date:** 2026-03-17
**Status:** Accepted
**Deciders:** Architecture Designer

## Context

The domain model defines two bounded contexts: Product Backlog Management Context and Tenant Access Context. R8 introduces explicit Tenant-scoped authorization constraints for Team Member interactions.

## Decision

Create one service per bounded context and keep them separate in the initial release.

## Consequences

- Easier to evolve authorization rules without changing backlog lifecycle logic.
- Independent scaling options for access checks versus backlog write operations.
- Additional inter-service call is introduced for protected operations.

## Requirement Traceability

- Functional: R1-R7 are backlog lifecycle behaviors.
- Functional: R8 requires Tenant membership enforcement.
- Architecture principle: bounded context ownership is preserved.
