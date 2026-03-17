# Domain Glossary

> Last updated: 2026-03-17
> All terms in this glossary constitute the Ubiquitous Language of this project.
> No synonyms. No informal aliases.

---

**Backlog Item** - A unit of Product work with summary, story points, priority, and lifecycle state.

**Backlog Item Commitment** - The domain action where a Team Member commits to a Backlog Item within a Sprint and the item state becomes Committed.

**Backlog Item Completion** - The domain action where a Team Member marks a Backlog Item as Done.

**Backlog Item Completion Recommendation** - The domain action where the system recommends Backlog Item completion when all child Tasks are Done.

**Backlog Item Scheduled** - Domain Event emitted when a Product Owner schedules a Backlog Item into a Sprint.

**Backlog Item Scheduling** - The domain action where a Product Owner assigns a Backlog Item to a Sprint and the item state becomes Scheduled.

**Backlog Item State** - Lifecycle classification of a Backlog Item: Planned, Scheduled, Committed, Done, or Removed.

**Backlog Item Added** - Domain Event emitted when a Product Owner adds a Backlog Item to a Product.

**Backlog Item Completion Recommended** - Domain Event emitted when all Tasks under a Backlog Item are Done and the system recommends marking the Backlog Item as Done.

**Backlog Item Committed** - Domain Event emitted when a Team Member commits to a Backlog Item.

**Backlog Item Marked Done** - Domain Event emitted when a Team Member marks a Backlog Item as Done.

**Priority** - Relative ordering value used by the Product Owner to rank Backlog Items.

**Product** - A Tenant-scoped planning and delivery unit with a name, description, Product Owner, Team Members, Product Backlog, and Sprints.

**Product Backlog** - The collection of Backlog Items owned by a Product.

**Product Backlog Management Context** - Bounded Context that owns Product backlog planning, scheduling, commitment, and completion behaviors.

**Product Created** - Domain Event emitted when a Tenant creates a Product.

**Product Owner** - Role accountable for managing Product backlog and Sprint setup.

**Sprint** - A time-boxed period within a Product with goal, start date, and end date, used to execute scheduled Backlog Items.

**Sprint Created** - Domain Event emitted when a Product Owner creates a Sprint.

**Task** - A Backlog Item-owned unit of executable work with name, description, estimate, remaining hours, optional assignee, and lifecycle state.

**Task Added** - Domain Event emitted when a Team Member adds a Task to a Backlog Item.

**Task Addition** - The domain action where a Team Member adds a Task under a Backlog Item.

**Task Assigned** - Domain Event emitted when a Team Member voluntarily assigns a Task to a Team Member.

**Task Assignment** - The domain action where a Team Member voluntarily assigns a Task to a specific Team Member.

**Task Marked Done** - Domain Event emitted when a Task transitions to Done after remaining hours reaches zero.

**Task Completion** - The domain action where a Team Member marks a Task as Done once remaining hours reaches zero.

**Task Remaining Hours Updated** - Domain Event emitted when a Team Member updates Task remaining hours.

**Task Remaining Hours Update** - The domain action where a Team Member updates remaining hours on a Task.

**Task State** - Lifecycle classification of a Task: Not Started, In Progress, or Done.

**Story Points** - Fibonacci-constrained estimation value allowed for Backlog Items: 1, 2, 3, 5, 8, 13, 20.

**Team Member** - Role that commits to and completes Backlog Items under a Tenant.

**Team Member Access Verified** - Domain Event emitted when Tenant membership validation succeeds for a Team Member operation.

**Team Member Registered Under Tenant** - Domain Event emitted when a Team Member is registered to a Tenant.

**Tenant** - The organizational isolation boundary that owns Products, Sprints, and Team Member registrations.

**Tenant Access Context** - Bounded Context that owns Tenant membership and Team Member access verification rules.

**Tenant Membership** - Role relationship asserting that a Team Member is registered under a specific Tenant and therefore allowed to interact with that Tenant's resources.

**Remaining Hours** - Non-negative work hours left to complete a Task.

---

## Deprecated Terms

None.
