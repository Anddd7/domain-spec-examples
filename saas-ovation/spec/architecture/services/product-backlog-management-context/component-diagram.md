# Component Diagram - Product Backlog Management Context

> Last updated: 2026-03-17
> Mode: initialize

## Diagram

```mermaid
graph TD
  subgraph APILayer["API Layer"]
    ProductOwner["Product Owner"]
    TeamMember["Team Member"]
  end

  subgraph DomainLogicLayer["Domain Logic Layer"]
    Product["Product"]
    ProductBacklog["Product Backlog"]
    BacklogItem["Backlog Item"]
    Sprint["Sprint"]
    BacklogItemState["Backlog Item State"]
    StoryPoints["Story Points"]
    Priority["Priority"]
  end

  subgraph PersistenceLayer["Persistence Layer"]
    Product[("Product")]
    ProductBacklog[("Product Backlog")]
    BacklogItem[("Backlog Item")]
    Sprint[("Sprint")]
  end

  subgraph ExternalAdapterLayer["External Adapter Layer"]
    TenantAccessContext["Tenant Access Context"]
  end

  ProductOwner --> Product
  ProductOwner --> ProductBacklog
  ProductOwner --> Sprint
  TeamMember --> BacklogItem

  Product --> ProductBacklog
  ProductBacklog --> BacklogItem
  BacklogItem --> BacklogItemState
  BacklogItem --> StoryPoints
  BacklogItem --> Priority
  Sprint --> BacklogItem

  Product --> Product
  ProductBacklog --> ProductBacklog
  BacklogItem --> BacklogItem
  Sprint --> Sprint

  Product --> TenantAccessContext
  ProductBacklog --> TenantAccessContext
  BacklogItem --> TenantAccessContext
  Sprint --> TenantAccessContext
```

## Components

- Product Owner: entry point for owner operations (create Product, add Backlog Item, create Sprint, schedule Backlog Item).
- Team Member: entry point for member operations (commit Backlog Item, mark Done).
- Product: governs Product-level lifecycle and same-Product constraints.
- Product Backlog: maintains collection-level backlog invariants.
- Backlog Item: governs state transitions Planned -> Scheduled -> Committed -> Done/Removed.
- Sprint: governs Sprint scheduling window and date validity.
- Backlog Item State: lifecycle state model used by Backlog Item.
- Story Points: enforces Fibonacci value constraints.
- Priority: supports backlog ordering rules.
- Tenant Access Context: outbound dependency for Tenant membership validation before protected operations.
