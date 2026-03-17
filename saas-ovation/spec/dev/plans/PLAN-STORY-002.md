# PLAN-STORY-002: 向产品待办列表添加待办事项

**Story:** STORY-002
**Version:** 1.0.0
**Status:** Confirmed

## Technical Decisions

1. API 网关扩展 `POST /products/{productId}/backlog-items` 透传，不承载业务规则。
2. 核心服务新增 Backlog Item 领域对象与独立用例服务，避免将待办事项逻辑耦合到产品创建逻辑。
3. 本地数据库扩展 `backlogItems` 集合，保留现有单文件存储机制。
4. Story Points 规则严格限定为斐波那契集合：1、2、3、5、8、13、20。

## Implementation Steps

1. 扩展网关路由匹配，支持 AddBacklogItem 命令透传。
   - AC: AC-1
   - SOLID: SRP, DIP
2. 在 API Layer 新增 AddBacklogItem 请求处理器，解析 productId 路径参数并执行请求体校验。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, ISP
3. 在 Domain Logic Layer 新增 AddBacklogItem 用例，执行产品存在性校验、Story Points 校验并设置初始状态 Planned。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, DIP
4. 在 Persistence Layer 增加 backlog item 持久化与查询接口。
   - AC: AC-1, AC-3
   - SOLID: SRP, DIP
5. 补齐网关、API、领域与持久化测试。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP, OCP

## Unit Test Plan

1. AddBacklogItem_success_returns_planned_backlog_item（AC-1）
2. AddBacklogItem_invalid_story_points_rejected（AC-2）
3. AddBacklogItem_product_not_found_rejected（AC-3）
4. AddBacklogItem_persists_backlog_item_in_local_database（AC-1）
5. Gateway_forwards_post_backlog_items_request_and_response（AC-1）

## Open Blockers

None
