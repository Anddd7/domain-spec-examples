# PROC-001: Gateway Routed Access Check Before Domain Mutation

**Version:** 1.0.0
**Status:** Active
**Applies to:** cross-service

## When to Use

Use for any external request that can create or mutate Product, Sprint, or Backlog Item state.
Preconditions:

- Request enters through API Gateway.
- Request targets Product Backlog Management Context.
- Request actor identity and Tenant scope are available in request context.

## Modules and Architecture References

1. API Gateway
   - spec/architecture/system/system-context.md
   - spec/architecture/system/communication-map.md
2. Product Backlog Management Context
   - spec/architecture/services/product-backlog-management-context/component-diagram.md
   - spec/architecture/services/product-backlog-management-context/interface-contracts.md
3. Tenant Access Context
   - spec/architecture/services/tenant-access-context/component-diagram.md
   - spec/architecture/services/tenant-access-context/interface-contracts.md
4. ADR references
   - spec/architecture/system/adr/ADR-002-api-gateway-entry.md
   - spec/architecture/system/adr/ADR-003-sync-access-verification.md

## Steps

1. API Gateway receives external request and routes it to the target service interface.
2. Product Backlog Management Context identifies whether the requested operation requires Tenant-scoped authorization.
3. For protected operations, Product Backlog Management Context requests a synchronous access decision from Tenant Access Context.
4. Tenant Access Context evaluates membership and returns allow or deny for the requested action.
5. Product Backlog Management Context proceeds with domain mutation only on allow.
6. Product Backlog Management Context rejects the operation with an authorization failure on deny.

## Verification

- Contract verification: access-check request and response fields conform to both services' interface contracts.
- Behavior verification: protected operations fail when actor-Tenant relationship is invalid.
- Behavior verification: protected operations succeed when actor-Tenant relationship is valid.
- Trace verification: authorization failures are observable at the API contract boundary.

## Related Procedures

- PROC-002
