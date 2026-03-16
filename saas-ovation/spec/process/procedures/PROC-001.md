# PROC-001: 外部命令接入与透传工序

**Version:** 1.0.0
**Status:** Active
**Applies to:** cross-service

## When to Use

当新增或调整面向产品负责人、团队成员的命令型接口时使用。
前置条件：命令入口已在系统通信图中定义为“外部角色 -> API 网关 -> 产品待办管理上下文”的同步 REST 交互。

## Modules and Architecture References

1. API 网关
   - 参考：[../../architecture/system/system-context.md](../../architecture/system/system-context.md)
   - 参考：[../../architecture/system/communication-map.md](../../architecture/system/communication-map.md)
   - 参考：ADR-004
2. External Adapter Layer
   - 参考：[../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
3. API Layer
   - 参考：[../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
   - 参考：[../../architecture/services/product-backlog-management/interface-contracts.md](../../architecture/services/product-backlog-management/interface-contracts.md)
4. Domain Logic Layer
   - 参考：[../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
5. Persistence Layer
   - 参考：[../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
   - 参考：[../../architecture/services/product-backlog-management/runtime-profile.md](../../architecture/services/product-backlog-management/runtime-profile.md)

## Steps

1. 外部角色向 API 网关发起命令请求，路径、方法和载荷应符合既定接口契约。
2. API 网关仅执行路由匹配、上下文透传与下游转发，不在此处实施产品待办领域规则。
3. 产品待办管理上下文服务的 External Adapter Layer 接收转发请求，并将其标准化为 API Layer 可处理的入站命令。
4. API Layer 完成请求格式校验、必填字段检查与错误映射，再将合法命令交由 Domain Logic Layer。
5. Domain Logic Layer 执行租户访问约束、状态流转约束、故事点规则或冲刺日期规则等领域校验。
6. Persistence Layer 在单次持久化边界内保存状态变化，并向上游返回成功或失败结果。
7. 响应沿原路径回传至 API 网关，再由 API 网关透传给调用方。

## Verification

- 接口契约验证：确认网关入口与核心服务入站接口路径、方法、字段保持一致。
- 透传验证：确认租户上下文和资源标识在 API 网关与核心服务之间未丢失。
- 业务校验验证：确认非法故事点、非法日期、非法状态流转会被核心服务拒绝，而非由网关拦截。
- 持久化验证：确认成功命令会在 SQLite 中形成对应状态变化，失败命令不会留下部分写入结果。

## Related Procedures

- PROC-002
