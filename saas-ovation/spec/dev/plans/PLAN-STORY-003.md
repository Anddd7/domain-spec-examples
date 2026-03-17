# PLAN-STORY-003: 为产品创建冲刺

**Story:** STORY-003
**Version:** 1.0.0
**Status:** Confirmed

## Technical Decisions

1. API 网关扩展 `POST /products/{productId}/sprints` 透传。
2. 核心服务新增 Sprint 领域对象与创建用例。
3. 冲刺日期规则在领域层执行：`endDate > startDate`。
4. 本地数据库扩展 `sprints` 集合。

## Implementation Steps

1. 扩展网关透传路径。
   - AC: AC-1
   - SOLID: SRP, DIP
2. 新增 CreateSprint API 处理器。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, ISP
3. 新增 CreateSprint 领域用例，校验产品存在和日期约束。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, DIP
4. 扩展持久化层 Sprint 读写能力。
   - AC: AC-1, AC-3
   - SOLID: SRP, DIP
5. 补齐测试覆盖。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, OCP

## Unit Test Plan

1. CreateSprint_success_returns_sprint（AC-1）
2. CreateSprint_invalid_date_rejected（AC-2）
3. CreateSprint_product_not_found_rejected（AC-3）

## Open Blockers

None
