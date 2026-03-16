# ProjectOvation - Core Requirements

## Initial Release - Product Backlog Management

> A SaaS company called SaaSOvation is building a product called **ProjectOvation** - an agile project management tool. The first version focuses on managing a product backlog.

### Business Context

Teams using ProjectOvation are organized around a **Product**. Each Product has a **Product Owner** and a set of **Team Members**. The Product Owner manages a **Product Backlog** consisting of **Backlog Items**. Each Backlog Item represents a unit of work that can be scheduled into a **Sprint**.

### Core Requirements

| #   | Requirement                                                                                                                 |
| --- | --------------------------------------------------------------------------------------------------------------------------- |
| R1  | A **Tenant** can create a **Product** with a name and description                                                           |
| R2  | A **Product Owner** can add a **Backlog Item** to a Product, with a summary, story points, and priority                     |
| R3  | A **Backlog Item** can be in one of the following states: `Planned`, `Scheduled`, `Committed`, `Done`, `Removed`            |
| R4  | A **Product Owner** can create a **Sprint** for a Product, with a name, goal, start date, and end date                      |
| R5  | A **Product Owner** can schedule a **Backlog Item** into a **Sprint** - the Backlog Item's state transitions to `Scheduled` |
| R6  | A **Team Member** can commit to a **Backlog Item** within a Sprint - state transitions to `Committed`                       |
| R7  | A **Team Member** can mark a **Backlog Item** as `Done`                                                                     |
| R8  | Only **Team Members** registered under the same **Tenant** may interact with that Tenant's Products and Sprints             |

### Domain Constraints

- A Backlog Item can only be scheduled into a Sprint that belongs to the same Product
- A Backlog Item cannot be scheduled into more than one active Sprint at a time
- Story points must be a positive integer from the Fibonacci sequence: 1, 2, 3, 5, 8, 13, 20
- A Sprint's end date must be after its start date
