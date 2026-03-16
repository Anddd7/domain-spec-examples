# ProjectOvation — Requirements

---

## Initial Release — Product Backlog Management

> A SaaS company called SaaSOvation is building a product called **ProjectOvation** — an agile project management tool. The first version focuses on managing a product backlog.

### Business Context

Teams using ProjectOvation are organized around a **Product**. Each Product has a **Product Owner** and a set of **Team Members**. The Product Owner manages a **Product Backlog** consisting of **Backlog Items**. Each Backlog Item represents a unit of work that can be scheduled into a **Sprint**.

### Core Requirements

| #   | Requirement                                                                                                                 |
| --- | --------------------------------------------------------------------------------------------------------------------------- |
| R1  | A **Tenant** can create a **Product** with a name and description                                                           |
| R2  | A **Product Owner** can add a **Backlog Item** to a Product, with a summary, story points, and priority                     |
| R3  | A **Backlog Item** can be in one of the following states: `Planned`, `Scheduled`, `Committed`, `Done`, `Removed`            |
| R4  | A **Product Owner** can create a **Sprint** for a Product, with a name, goal, start date, and end date                      |
| R5  | A **Product Owner** can schedule a **Backlog Item** into a **Sprint** — the Backlog Item's state transitions to `Scheduled` |
| R6  | A **Team Member** can commit to a **Backlog Item** within a Sprint — state transitions to `Committed`                       |
| R7  | A **Team Member** can mark a **Backlog Item** as `Done`                                                                     |
| R8  | Only **Team Members** registered under the same **Tenant** may interact with that Tenant's Products and Sprints             |

### Domain Constraints

- A Backlog Item can only be scheduled into a Sprint that belongs to the same Product
- A Backlog Item cannot be scheduled into more than one active Sprint at a time
- Story points must be a positive integer from the Fibonacci sequence: 1, 2, 3, 5, 8, 13, 20
- A Sprint's end date must be after its start date

---

## Increment 1 — Task Management within Backlog Items

> The team wants to break down Backlog Items into smaller **Tasks** so that Team Members can track progress at a finer granularity.

### New Requirements

| #     | Requirement                                                                                                                                                       |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| I1-R1 | A **Team Member** can add a **Task** to a **Backlog Item**, with a name, description, and estimated hours                                                         |
| I1-R2 | A **Task** can be in one of the following states: `Not Started`, `In Progress`, `Done`                                                                            |
| I1-R3 | A **Team Member** can update the remaining hours on a Task                                                                                                        |
| I1-R4 | When all Tasks under a Backlog Item are `Done`, the system **recommends** that the Team Member mark the Backlog Item as `Done` — but does not do so automatically |
| I1-R5 | A Task can be voluntarily assigned to a specific Team Member; if unassigned, any Team Member may work on it                                                       |

### Domain Constraints

- Tasks belong to a Backlog Item; they cannot exist independently
- Remaining hours cannot be negative
- A Task can only be marked `Done` if remaining hours is zero

---

## Increment 2 — Product Releases

> The Product Owner wants to group completed Backlog Items into a named **Release** to track what has been shipped to customers.

### New Requirements

| #     | Requirement                                                                                           |
| ----- | ----------------------------------------------------------------------------------------------------- |
| I2-R1 | A **Product Owner** can create a **Release** for a Product, with a name, description, and target date |
| I2-R2 | A **Product Owner** can add a `Done` **Backlog Item** to a **Release**                                |
| I2-R3 | A **Release** can be in one of the following states: `Planned`, `Released`                            |
| I2-R4 | A **Product Owner** can mark a **Release** as `Released`, recording the actual release date           |
| I2-R5 | A **Backlog Item** that has been added to a Release is visible on the Product's release history       |

### Domain Constraints

- Only Backlog Items in `Done` state can be added to a Release
- A Backlog Item can appear in at most one Release
- A Release cannot be marked `Released` if it contains no Backlog Items
- The actual release date may differ from the target date
