# ADR-002: Route External Traffic Through API Gateway

**Date:** 2026-03-17
**Status:** Accepted
**Deciders:** Architecture Designer

## Context

External actors (Product Owner, Team Member, Tenant Administrator) interact with multiple services. R8 requires consistent authentication before service-level authorization checks.

## Decision

Introduce an API Gateway as the single external entry point for ProjectOvation services.

## Consequences

- Centralized authentication and request entry policy.
- Reduced duplicated edge concerns in individual services.
- Gateway becomes a critical runtime dependency and must remain available.

## Requirement Traceability

- Functional: R1-R8 require external actor interactions.
- Functional: R8 requires secure and consistent Tenant-scoped access flow.
