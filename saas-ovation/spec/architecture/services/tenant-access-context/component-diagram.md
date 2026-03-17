# Component Diagram - Tenant Access Context

> Last updated: 2026-03-17
> Mode: initialize

## Diagram

```mermaid
graph TD
  subgraph APILayer["API Layer"]
    Tenant["Tenant"]
    TeamMember["Team Member"]
  end

  subgraph DomainLogicLayer["Domain Logic Layer"]
    TenantMembership["Tenant Membership"]
    TeamMemberAccessVerified["Team Member Access Verified"]
    TeamMemberRegisteredUnderTenant["Team Member Registered Under Tenant"]
  end

  subgraph PersistenceLayer["Persistence Layer"]
    TenantStore[("Tenant")]
    MembershipStore[("Tenant Membership")]
  end

  subgraph ExternalAdapterLayer["External Adapter Layer"]
    ProductBacklogManagementContext["Product Backlog Management Context"]
  end

  Tenant --> TenantMembership
  TeamMember --> TenantMembership
  TenantMembership --> TeamMemberAccessVerified
  TenantMembership --> TeamMemberRegisteredUnderTenant

  Tenant --> TenantStore
  TenantMembership --> MembershipStore

  TeamMemberAccessVerified --> ProductBacklogManagementContext
```

## Components

- Tenant: entry for Tenant-scoped membership administration.
- Team Member: entry for Team Member registration and verification requests.
- Tenant Membership: enforces same-Tenant membership invariants.
- Team Member Access Verified: represents successful access verification result returned to consumers.
- Team Member Registered Under Tenant: represents successful registration outcome.
- Product Backlog Management Context: consuming external service for verification outcomes.
