# ProjectOvation - Feature 2 Requirements

## Increment 2 - Product Releases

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