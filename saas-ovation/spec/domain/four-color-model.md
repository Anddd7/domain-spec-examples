# Four-Color Model

> Last updated: 2026-03-17
> Source: saas-ovation/README.md (Initial Release - Product Backlog Management)

## Object Classification

| Name                    | Color | Definition                                                                                                    | Confidence | ConfidenceNote                                                                             |
| ----------------------- | ----- | ------------------------------------------------------------------------------------------------------------- | ---------- | ------------------------------------------------------------------------------------------ |
| Tenant                  | PPT   | Organization boundary that owns Products, Sprints, and member registrations.                                  | high       | null                                                                                       |
| Product                 | PPT   | Managed work product within a Tenant, with name and description.                                              | high       | null                                                                                       |
| Backlog Item            | PPT   | Unit of work tracked under a Product Backlog and moved through lifecycle states.                              | high       | null                                                                                       |
| Sprint                  | PPT   | Time-boxed execution container for Backlog Items with goal, start date, and end date.                         | high       | null                                                                                       |
| Product Owner           | Role  | Role responsible for creating Products, Backlog Items, and Sprints, and for scheduling Backlog Items.         | high       | null                                                                                       |
| Team Member             | Role  | Role that commits to and completes scheduled Backlog Items.                                                   | high       | null                                                                                       |
| Product Backlog         | Desc  | Planning construct that contains Backlog Items for a Product.                                                 | medium     | In practice this may be modeled as part of Product rather than a separate object.          |
| Backlog Item State      | Desc  | Allowed lifecycle values for a Backlog Item: Planned, Scheduled, Committed, Done, Removed.                    | high       | null                                                                                       |
| Story Points            | Desc  | Fibonacci-based effort estimate allowed values: 1, 2, 3, 5, 8, 13, 20.                                        | high       | null                                                                                       |
| Priority                | Desc  | Relative ordering attribute used by Product Owner when managing Backlog Items.                                | medium     | Priority scale is mentioned but exact enumeration is not provided.                         |
| Backlog Item Scheduling | MI    | Moment-interval where a Product Owner assigns a Backlog Item to a Sprint and transitions state to Scheduled.  | high       | null                                                                                       |
| Backlog Item Commitment | MI    | Moment-interval where a Team Member commits to a Backlog Item in a Sprint and transitions state to Committed. | high       | null                                                                                       |
| Backlog Item Completion | MI    | Moment-interval where a Team Member marks a Backlog Item as Done.                                             | high       | null                                                                                       |
| Tenant Membership       | Role  | Role relation constraining which Team Members may interact with Tenant-owned Products and Sprints.            | medium     | Requirement R8 implies registration and authorization behavior without detailed lifecycle. |

## Mermaid Diagram

```mermaid
classDiagram
  class Tenant:::ppt {
    <<PPT>>
  }
  class Product:::ppt {
    <<PPT>>
  }
  class BacklogItem:::ppt {
    <<PPT>>
  }
  class Sprint:::ppt {
    <<PPT>>
  }

  class ProductOwner:::role {
    <<Role>>
  }
  class TeamMember:::role {
    <<Role>>
  }
  class TenantMembership:::role {
    <<Role>>
  }

  class ProductBacklog:::desc {
    <<Desc>>
  }
  class BacklogItemState:::desc {
    <<Desc>>
  }
  class StoryPoints:::desc {
    <<Desc>>
  }
  class Priority:::desc {
    <<Desc>>
  }

  class BacklogItemScheduling:::mi {
    <<MI>>
  }
  class BacklogItemCommitment:::mi {
    <<MI>>
  }
  class BacklogItemCompletion:::mi {
    <<MI>>
  }

  ProductOwner --> TenantMembership : plays
  TeamMember --> TenantMembership : plays
  TenantMembership --> Tenant : scoped to

  Product --> Tenant : belongs to
  Product --> ProductBacklog : maintains
  ProductBacklog --> BacklogItem : contains

  BacklogItem --> BacklogItemState : follows
  BacklogItem --> StoryPoints : estimated by
  BacklogItem --> Priority : ordered by

  BacklogItemScheduling --> ProductOwner : involves
  BacklogItemScheduling --> BacklogItem : changes
  BacklogItemScheduling --> Sprint : assigns to

  BacklogItemCommitment --> TeamMember : involves
  BacklogItemCommitment --> BacklogItem : changes
  BacklogItemCommitment --> Sprint : within

  BacklogItemCompletion --> TeamMember : involves
  BacklogItemCompletion --> BacklogItem : changes

  classDef mi fill:#ffe5e5,stroke:#cc0000,stroke-width:1.5px,color:#111
  classDef role fill:#fff6cc,stroke:#c9a300,stroke-width:1.5px,color:#111
  classDef desc fill:#e5f1ff,stroke:#1f6fb2,stroke-width:1.5px,color:#111
  classDef ppt fill:#e7f8e7,stroke:#2e8b57,stroke-width:1.5px,color:#111
```
