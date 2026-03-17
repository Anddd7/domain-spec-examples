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
    Task["Task"]
    Sprint["Sprint"]
    BacklogItemState["Backlog Item State"]
    TaskState["Task State"]
    RemainingHours["Remaining Hours"]
    CompletionRecommendation["Backlog Completion Recommendation"]
    StoryPoints["Story Points"]
    Priority["Priority"]
  end

  subgraph PersistenceLayer["Persistence Layer"]
    Product[("Product")]
    ProductBacklog[("Product Backlog")]
    BacklogItem[("Backlog Item")]
    Task[("Task")]
    Sprint[("Sprint")]
  end

  subgraph ExternalAdapterLayer["External Adapter Layer"]
    TenantAccessContext["Tenant Access Context"]
  end

  ProductOwner --> Product
  ProductOwner --> ProductBacklog
  ProductOwner --> Sprint
  TeamMember --> BacklogItem
  TeamMember --> Task

  Product --> ProductBacklog
  ProductBacklog --> BacklogItem
  BacklogItem --> Task
  BacklogItem --> BacklogItemState
  Task --> TaskState
  Task --> RemainingHours
  Task --> CompletionRecommendation
  BacklogItem --> StoryPoints
  BacklogItem --> Priority
  Sprint --> BacklogItem

  Product --> Product
  ProductBacklog --> ProductBacklog
  BacklogItem --> BacklogItem
  Task --> Task
  Sprint --> Sprint

  Product --> TenantAccessContext
  ProductBacklog --> TenantAccessContext
  BacklogItem --> TenantAccessContext
  Task --> TenantAccessContext
  Sprint --> TenantAccessContext
```

## Components

- Product Owner: entry point for owner operations (create Product, add Backlog Item, create Sprint, schedule Backlog Item).
- Team Member: entry point for member operations (commit Backlog Item, mark Done).
- Team Member: entry point for member operations (commit Backlog Item, mark Done, and manage Task lifecycle).
- Product: governs Product-level lifecycle and same-Product constraints.
- Product Backlog: maintains collection-level backlog invariants.
- Backlog Item: governs state transitions Planned -> Scheduled -> Committed -> Done/Removed.
- Task: governs Task ownership under Backlog Item, assignment metadata, and lifecycle transitions Not Started -> In Progress -> Done.
- Sprint: governs Sprint scheduling window and date validity.
- Backlog Item State: lifecycle state model used by Backlog Item.
- Task State: lifecycle state model used by Task operations.
- Remaining Hours: enforces non-negative Task remaining-hours invariant and Done guard requiring zero.
- Backlog Completion Recommendation: evaluates all Task outcomes and returns advisory recommendation without auto-transitioning Backlog Item state.
- Story Points: enforces Fibonacci value constraints.
- Priority: supports backlog ordering rules.
- Tenant Access Context: outbound dependency for Tenant membership validation before protected operations.
