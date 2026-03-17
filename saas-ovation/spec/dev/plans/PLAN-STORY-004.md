# PLAN-STORY-004: 将待办事项排期到冲刺

**Story:** STORY-004
**Version:** 1.0.0
**Status:** Confirmed

## Technical Decisions

1. API 网关扩展 `POST /products/{productId}/backlog-items/{backlogItemId}/schedule`。
2. 领域层执行同产品排期约束与单活跃冲刺约束。
3. 排期成功后将待办事项状态更新为 Scheduled 并绑定 sprintId。

## Implementation Steps

1. 扩展网关透传路径。
   - AC: AC-1
   - SOLID: SRP, DIP
2. 新增 ScheduleBacklogItem API 处理器。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, ISP
3. 新增领域排期用例并实施约束规则。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, DIP
4. 扩展持久化更新逻辑。
   - AC: AC-1, AC-3
   - SOLID: SRP, DIP
5. 补齐测试。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, OCP

## Unit Test Plan

1. ScheduleBacklogItem_success_updates_status_to_scheduled（AC-1）
2. ScheduleBacklogItem_cross_product_rejected（AC-2）
3. ScheduleBacklogItem_already_in_other_active_sprint_rejected（AC-3）

## Open Blockers

None
