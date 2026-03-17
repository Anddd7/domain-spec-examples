# Context Map

> Last updated: 2026-03-17
> Source: saas-ovation/README.md (Initial Release - Product Backlog Management)

## Bounded Contexts

### Product Backlog Management Context

Responsibility: Manage Product, Sprint, and Backlog Item lifecycle for planning and delivery inside a Tenant boundary.

Owned concepts:

- Product
- Product Backlog
- Backlog Item
- Task
- Backlog Item State
- Task State
- Remaining Hours
- Story Points
- Priority
- Sprint
- Product Owner
- Team Member

Owned events:

- Product Created
- Backlog Item Added
- Sprint Created
- Backlog Item Scheduled
- Backlog Item Committed
- Backlog Item Marked Done
- Task Added
- Task Remaining Hours Updated
- Task Assigned
- Task Marked Done
- Backlog Item Completion Recommended

### Tenant Access Context

Responsibility: Define and enforce Tenant membership constraints for Team Member interaction with Tenant-owned resources.

Owned concepts:

- Tenant
- Tenant Membership

Owned events:

- Team Member Registered Under Tenant
- Team Member Access Verified

## Relationships

| From                               | To                                 | Pattern   | Description                                                                                         |
| ---------------------------------- | ---------------------------------- | --------- | --------------------------------------------------------------------------------------------------- |
| Tenant Access Context              | Product Backlog Management Context | U/D + OHS | Tenant Access Context provides membership verification used before Product and Sprint interactions. |
| Product Backlog Management Context | Tenant Access Context              | CS        | Product Backlog Management Context depends on clear membership and authorization semantics.         |

## Mermaid Diagram

```mermaid
graph LR
  TAC["Tenant Access Context\n(upstream)"]
  PBMC["Product Backlog Management Context\n(downstream)"]

  TAC -->|"U/D + OHS"| PBMC
  PBMC -->|"CS"| TAC
```
