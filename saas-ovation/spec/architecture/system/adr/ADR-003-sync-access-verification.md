# ADR-003: Use Synchronous Access Verification for Protected Backlog Operations

**Date:** 2026-03-17
**Status:** Accepted
**Deciders:** Architecture Designer

## Context

Backlog operations must enforce R8 at request time. A delayed access decision would allow state transitions to proceed before authorization is confirmed.

## Decision

Product Backlog Management Context calls Tenant Access Context synchronously for Tenant membership verification before protected operations are accepted.

## Consequences

- Authorization decision is immediate and deterministic for each protected request.
- Product Backlog Management Context has runtime dependency on Tenant Access Context availability.
- Asynchronous infrastructure is avoided in the initial release.

## Requirement Traceability

- Functional: R8 (same-Tenant access constraint).
- Functional: R5-R7 (operations requiring authorization before state transitions).
