# Service Decomposition

> Last updated: 2026-03-17
> Mode: initialize

| Service                            | Bounded Context                    | Responsibility                                                                  | Scaling Rationale                                                                               | Notes                                                                      |
| ---------------------------------- | ---------------------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| Product Backlog Management Context | Product Backlog Management Context | Manage Product, Sprint, and Backlog Item lifecycle and state transitions.       | Backlog operations and Sprint planning will drive higher write volume than membership checks.   | Kept separate to preserve domain ownership and future independent scaling. |
| Tenant Access Context              | Tenant Access Context              | Register Team Members under Tenant and verify Tenant-scoped access constraints. | Access verification and registration can scale independently from backlog lifecycle operations. | Kept separate to isolate authorization rules required by R8.               |

## Separation Rationale

- The two contexts have distinct responsibilities and change drivers.
- Access policy evolution (R8) should not force deployment changes to backlog lifecycle logic.
- No shared database is allowed across services.
