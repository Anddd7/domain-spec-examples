# Domain Event Map

> Last updated: 2026-03-17
> Source: saas-ovation/README.md (Initial Release - Product Backlog Management)

## Event Ownership and Flow

| Domain Event                        | Owning Context                     | Producer          | Consumer(s)                                               | Trigger                                             |
| ----------------------------------- | ---------------------------------- | ----------------- | --------------------------------------------------------- | --------------------------------------------------- |
| Product Created                     | Product Backlog Management Context | Product           | Product Backlog Management Context                        | Tenant creates Product (R1)                         |
| Backlog Item Added                  | Product Backlog Management Context | Product Backlog   | Product Backlog Management Context                        | Product Owner adds Backlog Item (R2)                |
| Sprint Created                      | Product Backlog Management Context | Sprint            | Product Backlog Management Context                        | Product Owner creates Sprint (R4)                   |
| Backlog Item Scheduled              | Product Backlog Management Context | Sprint            | Product Backlog Management Context                        | Product Owner schedules Backlog Item to Sprint (R5) |
| Backlog Item Committed              | Product Backlog Management Context | Backlog Item      | Product Backlog Management Context                        | Team Member commits to Backlog Item (R6)            |
| Backlog Item Marked Done            | Product Backlog Management Context | Backlog Item      | Product Backlog Management Context                        | Team Member marks Backlog Item Done (R7)            |
| Team Member Registered Under Tenant | Tenant Access Context              | Tenant            | Tenant Access Context, Product Backlog Management Context | Team Member is registered under Tenant (R8)         |
| Team Member Access Verified         | Tenant Access Context              | Tenant Membership | Product Backlog Management Context                        | Access check before Team Member interaction (R8)    |

## Constraint Traceability

- Cross-product scheduling is invalid: Backlog Item and Sprint must belong to the same Product.
- Single active Sprint assignment: a Backlog Item cannot be scheduled into more than one active Sprint at a time.
- Story points are restricted to Fibonacci values: 1, 2, 3, 5, 8, 13, 20.
- Sprint date integrity: Sprint end date must be after start date.
