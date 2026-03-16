# STORY-002: 向产品待办列表添加待办事项

**Status:** Draft
**Service:** 产品待办管理上下文

## User Value

As a 产品负责人, I want 向产品待办列表添加待办事项, so that 我可以形成可排序、可排期的产品工作单元。

## Acceptance Criteria

1. 给定已存在的产品和合法的 summary、storyPoints、priority，当调用 AddBacklogItem 接口时，那么系统返回新的 backlogItemId，且状态为 Planned。
2. 给定 storyPoints 不在允许的斐波那契集合中，当调用 AddBacklogItem 接口时，那么系统返回规则校验失败语义，且不写入待办事项。
3. 给定 productId 不存在，当调用 AddBacklogItem 接口时，那么系统返回资源不存在语义。

## Architecture References

- [../../architecture/system/communication-map.md](../../architecture/system/communication-map.md)
- [../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
- [../../architecture/services/product-backlog-management/interface-contracts.md](../../architecture/services/product-backlog-management/interface-contracts.md)
- [../../architecture/services/product-backlog-management/runtime-profile.md](../../architecture/services/product-backlog-management/runtime-profile.md)
- ADR-005
- ADR-006

## Procedure References

- PROC-001
- PROC-002

## Dependencies

- STORY-001

## Out of Scope

- 待办事项重排与批量导入。
- 待办事项删除或移除状态流转。
- 待办事项详情查询接口。
