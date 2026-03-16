# STORY-004: 将待办事项排期到冲刺

**Status:** Draft
**Service:** 产品待办管理上下文

## User Value

As a 产品负责人, I want 将待办事项排期到冲刺, so that 待办事项可以进入可执行的冲刺计划。

## Acceptance Criteria

1. 给定同一产品下已存在的待办事项和冲刺，当调用 ScheduleBacklogItem 接口时，那么系统返回目标 sprintId，且待办事项状态更新为 Scheduled。
2. 给定待办事项所属产品与目标冲刺所属产品不一致，当调用 ScheduleBacklogItem 接口时，那么系统返回规则校验失败语义，且待办事项状态保持不变。
3. 给定待办事项已排入其他活跃冲刺，当再次调用 ScheduleBacklogItem 接口时，那么系统返回冲突错误语义，且不产生新的排期关系。

## Architecture References

- [../../architecture/system/communication-map.md](../../architecture/system/communication-map.md)
- [../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
- [../../architecture/services/product-backlog-management/interface-contracts.md](../../architecture/services/product-backlog-management/interface-contracts.md)
- ADR-005
- ADR-006

## Procedure References

- PROC-001
- PROC-002

## Dependencies

- STORY-002
- STORY-003

## Out of Scope

- 自动排期或批量排期。
- 跨产品冲刺协调。
- 冲刺容量超限判定。
