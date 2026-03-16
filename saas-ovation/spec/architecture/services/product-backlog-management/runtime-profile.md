# 产品待办管理上下文服务运行时画像

## 运行时选择

- 实现语言：Go
- 部署形态：单进程 HTTP 服务
- 存储：SQLite
- 目标场景：本地测试、开发联调、最小可运行验证

## 选择理由

- Go 适合作为单体核心服务的最简实现，便于将租户规则、状态流转和排期约束收敛在同一进程内。
- SQLite 无需独立数据库服务，适用于本地测试初始化与快速回归。
- 当前 API 网关仅做透传，核心业务复杂度集中在本服务，更利于后续按上下文演进。

## 约束

- 不引入独立缓存。
- 不引入消息代理。
- 不做跨服务分布式事务。
- 仅保证单服务与单数据库的本地一致性。

## 关联架构文档

- [../../system/system-context.md](../../system/system-context.md)
- [../../system/service-decomposition.md](../../system/service-decomposition.md)
- [../../system/communication-map.md](../../system/communication-map.md)
