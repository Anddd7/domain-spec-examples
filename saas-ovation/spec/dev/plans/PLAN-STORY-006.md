# PLAN-STORY-006: 团队成员完成待办事项

**Story:** STORY-006
**Version:** 1.0.0
**Status:** Confirmed

## Technical Decisions

1. API 网关扩展 `POST /products/{productId}/backlog-items/{backlogItemId}/complete`。
2. 领域层执行同租户成员约束与状态校验（Committed -> Done）。
3. 完成后仅更新状态，不新增额外统计行为。

## Implementation Steps

1. 扩展网关透传路径。
   - AC: AC-1
   - SOLID: SRP, DIP
2. 新增 CompleteBacklogItem API 处理器。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, ISP
3. 新增领域完成用例并实施同租户规则与状态规则。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, DIP
4. 扩展持久化更新逻辑。
   - AC: AC-1
   - SOLID: SRP, DIP
5. 补齐测试。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, OCP

## Unit Test Plan

1. CompleteBacklogItem_success_updates_status_to_done（AC-1）
2. CompleteBacklogItem_non_tenant_member_rejected（AC-2）
3. CompleteBacklogItem_invalid_status_rejected（AC-3）

## Open Blockers

None
