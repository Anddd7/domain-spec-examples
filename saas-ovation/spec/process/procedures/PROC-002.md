# PROC-002: 核心领域命令处理工序

**Version:** 1.0.0
**Status:** Active
**Applies to:** 产品待办管理上下文

## When to Use

当产品待办管理上下文内部新增或调整会改变产品、待办事项、冲刺状态的业务命令时使用。
前置条件：该命令已具备入站接口契约，并且目标状态变化属于产品、待办事项或冲刺生命周期的一部分。

## Modules and Architecture References

1. API Layer
   - 参考：[../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
   - 参考：[../../architecture/services/product-backlog-management/interface-contracts.md](../../architecture/services/product-backlog-management/interface-contracts.md)
2. Domain Logic Layer
   - 参考：[../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
   - 参考：ADR-005
3. Persistence Layer
   - 参考：[../../architecture/services/product-backlog-management/component-diagram.md](../../architecture/services/product-backlog-management/component-diagram.md)
   - 参考：ADR-006

## Steps

1. API Layer 接收命令后，按接口契约提取租户标识、资源标识和业务参数。
2. Domain Logic Layer 读取当前产品、待办事项或冲刺状态，并确定本次命令涉及的领域规则集合。
3. Domain Logic Layer 按命令语义执行规则校验。
4. 若命令属于创建类操作，则生成新的业务实体并建立与租户、产品的归属关系。
5. 若命令属于状态变更类操作，则验证当前状态到目标状态的迁移是否合法，并确认相关冲刺或产品边界仍然成立。
6. Persistence Layer 将通过校验后的状态变化一次性持久化，并确保返回结果与最终存储状态一致。
7. API Layer 将领域结果映射为统一响应；若校验失败，则返回与契约一致的错误语义。

## Verification

- 创建类验证：确认创建产品、创建冲刺、添加待办事项后，返回结果与存储状态一致。
- 规则验证：确认故事点、冲刺日期、同租户访问、同产品排期、单活跃冲刺排期等规则均在 Domain Logic Layer 生效。
- 状态流转验证：确认 Planned -> Scheduled -> Committed -> Done 的合法流转可执行，非法流转被拒绝。
- 错误语义验证：确认 400、403、404、409、422 等错误返回与接口契约一致。

## Related Procedures

- PROC-001
