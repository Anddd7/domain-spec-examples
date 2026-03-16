# STORY-006: 团队成员完成待办事项

**Status:** Draft
**Service:** 产品待办管理上下文

## User Value

As a 团队成员, I want 将待办事项标记为完成, so that 冲刺中的工作进展能够被准确反映。

## Acceptance Criteria

1. 给定同租户团队成员和已承诺的待办事项，当调用 CompleteBacklogItem 接口时，那么系统返回 backlogItemId，且待办事项状态更新为 Done。
2. 给定成员不属于目标租户，当调用 CompleteBacklogItem 接口时，那么系统返回拒绝访问语义，且待办事项状态保持不变。
3. 给定待办事项当前不处于 Committed 状态，当调用 CompleteBacklogItem 接口时，那么系统返回规则校验失败语义。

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

- STORY-005

## Out of Scope

- 完成后的回退或重新打开。
- 工时登记与燃尽统计。
- 自动通知或外部集成。
