# STORY-004: Task Lifecycle API Surface for Backlog Items

**Status:** Draft
**Service:** Product Backlog Management Context

## User Value

As a Team Member, I want to create and manage Tasks under a Backlog Item, so that work progress can be tracked at finer granularity.

## Acceptance Criteria

1. Given a valid Backlog Item and authorized Team Member, when AddTask is invoked, then a new Task is created under that Backlog Item with name, description, estimated hours, and default state Not Started.
2. Given an existing Task under a Backlog Item, when UpdateTaskRemainingHours is invoked, then the Task remaining hours is updated and reflected in the response.
3. Given an existing Task under a Backlog Item, when AssignTask is invoked with a Team Member identifier, then assignment is recorded as optional Task ownership metadata.
4. Given an existing Task under a Backlog Item, when MarkTaskDone is invoked with remaining hours equal to zero, then Task state transitions to Done.
5. Given any protected Task mutation, when access verification returns deny, then no Task mutation is persisted.

## Architecture References

- spec/architecture/system/communication-map.md
- spec/architecture/services/product-backlog-management-context/component-diagram.md
- spec/architecture/services/product-backlog-management-context/interface-contracts.md
- spec/architecture/services/tenant-access-context/interface-contracts.md

## Procedure References

- PROC-001
- PROC-003

## Dependencies

- STORY-003

## Out of Scope

- Backlog Item automatic state transition based on Task status.
- Cross-Backlog Task movement or Task reuse across Backlog Items.
- Bulk Task mutation endpoints.
- Notification delivery channels beyond contract response behavior.
