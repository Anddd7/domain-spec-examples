# STORY-005: 团队成员承诺待办事项

**Status:** Draft
**Service:** 产品待办管理上下文

## User Value

As a 团队成员, I want 承诺冲刺中的待办事项, so that 团队能够明确当前由谁接手执行该工作项。

## Acceptance Criteria

1. 给定同租户团队成员和已排期到冲刺的待办事项，当调用 CommitBacklogItem 接口时，那么系统返回目标 sprintId，且待办事项状态更新为 Committed。
2. 给定成员不属于目标租户，当调用 CommitBacklogItem 接口时，那么系统返回拒绝访问语义，且待办事项状态保持不变。
3. 给定待办事项当前不处于 Scheduled 状态，当调用 CommitBacklogItem 接口时，那么系统返回规则校验失败语义。

## Architecture References

- [../../architecture/system/communication-map.md](../../architecture/system/communication-map.md)
- [../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
- [../../architecture/services/product-backlog-management/interface-contracts.md](../../architecture/services/product-backlog-management/interface-contracts.md)
- ADR-004
- ADR-005

## Procedure References

- PROC-001
- PROC-002

## Dependencies

- STORY-004

## Out of Scope

- 成员分配历史记录。
- 多成员共同承诺同一待办事项的协作规则。
- 团队成员目录管理。
