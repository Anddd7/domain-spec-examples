# STORY-006: Backlog Completion Recommendation from Task Outcomes

**Status:** Draft
**Service:** Product Backlog Management Context

## User Value

As a Team Member, I want a recommendation when all Tasks are Done, so that I can decide whether to mark the Backlog Item Done.

## Acceptance Criteria

1. Given a Backlog Item with all child Tasks in Done state, when Task state evaluation is performed after mutation, then the service returns a completion recommendation signal in the operation outcome.
2. Given a Backlog Item with at least one Task not Done, when Task state evaluation is performed, then no completion recommendation is returned.
3. Given a completion recommendation has been returned, when no explicit MarkBacklogItemDone action is requested, then Backlog Item state remains unchanged.
4. Given Task assignment is optional, when all Tasks are Done regardless of assignment presence, then completion recommendation behavior is identical.

## Architecture References

- spec/architecture/services/product-backlog-management-context/component-diagram.md
- spec/architecture/services/product-backlog-management-context/interface-contracts.md
- spec/architecture/system/communication-map.md

## Procedure References

- PROC-003

## Dependencies

- STORY-004
- STORY-005

## Out of Scope

- Automatic completion of Backlog Item.
- Notification transport integrations (email, chat, push).
- Product-level reporting dashboards.
