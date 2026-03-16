# STORY-003: 为产品创建冲刺

**Status:** Draft
**Service:** 产品待办管理上下文

## User Value

As a 产品负责人, I want 为产品创建冲刺, so that 我可以为待办事项排期提供有效的时间盒。

## Acceptance Criteria

1. 给定已存在的产品和合法的 name、goal、startDate、endDate，当调用 CreateSprint 接口时，那么系统返回新的 sprintId，并保存冲刺名称与所属产品关系。
2. 给定 endDate 不晚于 startDate，当调用 CreateSprint 接口时，那么系统返回规则校验失败语义，且不写入冲刺记录。
3. 给定 productId 不存在，当调用 CreateSprint 接口时，那么系统返回资源不存在语义。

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

- STORY-001

## Out of Scope

- 冲刺更新、取消或关闭。
- 冲刺容量计算。
- 冲刺列表查询与过滤。
