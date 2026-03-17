# PLAN-STORY-005: 团队成员承诺待办事项

**Story:** STORY-005
**Version:** 1.0.0
**Status:** Confirmed

## Technical Decisions

1. API 网关扩展 `POST /products/{productId}/sprints/{sprintId}/backlog-items/{backlogItemId}/commit`。
2. 领域层执行同租户成员约束与状态校验（Scheduled -> Committed）。
3. 承诺成功后记录承诺成员。

## Implementation Steps

1. 扩展网关透传路径。
   - AC: AC-1
   - SOLID: SRP, DIP
2. 新增 CommitBacklogItem API 处理器。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, ISP
3. 新增领域承诺用例并实施同租户规则与状态规则。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, DIP
4. 扩展持久化更新逻辑。
   - AC: AC-1
   - SOLID: SRP, DIP
5. 补齐测试。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, OCP

## Unit Test Plan

1. CommitBacklogItem_success_updates_status_to_committed（AC-1）
2. CommitBacklogItem_non_tenant_member_rejected（AC-2）
3. CommitBacklogItem_invalid_status_rejected（AC-3）

## Open Blockers

None
