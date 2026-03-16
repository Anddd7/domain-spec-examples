# ProjectOvation - Feature 1 Requirements

## Increment 1 - Task Management within Backlog Items

> The team wants to break down Backlog Items into smaller **Tasks** so that Team Members can track progress at a finer granularity.

### New Requirements

| #     | Requirement                                                                                                                                                       |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| I1-R1 | A **Team Member** can add a **Task** to a **Backlog Item**, with a name, description, and estimated hours                                                         |
| I1-R2 | A **Task** can be in one of the following states: `Not Started`, `In Progress`, `Done`                                                                            |
| I1-R3 | A **Team Member** can update the remaining hours on a Task                                                                                                        |
| I1-R4 | When all Tasks under a Backlog Item are `Done`, the system **recommends** that the Team Member mark the Backlog Item as `Done` - but does not do so automatically |
| I1-R5 | A Task can be voluntarily assigned to a specific Team Member; if unassigned, any Team Member may work on it                                                       |

### Domain Constraints

- Tasks belong to a Backlog Item; they cannot exist independently
- Remaining hours cannot be negative
- A Task can only be marked `Done` if remaining hours is zero
