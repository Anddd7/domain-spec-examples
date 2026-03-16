# PLAN-STORY-001: 创建产品

**Story:** STORY-001
**Version:** 1.0.0
**Status:** Confirmed
**Reason:** 当前工作区无法解析外部 SQLite 驱动依赖，持久化实现调整为零外部依赖的单文件本地数据库适配器，以保持 STORY-001 可编译、可测试且仍满足本地数据库目标。

## Technical Decisions

1. 采用单仓多目录的最小代码布局，在 `src/api-gateway` 放置 Node.js 透传网关，在 `src/product-backlog-management` 放置 Go 核心服务。
   - 理由：保持与系统架构、服务拆分和 ADR-004/ADR-005 一致，同时控制 STORY-001 的初始化复杂度。
2. API 网关仅实现 `POST /products` 的同步转发，不承担鉴权、规则校验和业务映射。
   - 理由：遵守 PROC-001 与 ADR-004 的职责边界。
3. Go 核心服务按 API Layer / Domain Logic Layer / Persistence Layer 划分最小代码边界，并通过仓储接口隔离 SQLite 实现。
   - 理由：遵守组件图约束，并通过依赖反转保持领域逻辑与持久化解耦。
4. 本地数据库适配器启动时自动初始化单文件存储，产品唯一性以 `tenant_id + name` 组合约束表达，作为 STORY-001 的冲突判定基线。
   - 理由：当前接口未暴露客户端自定义产品标识，使用租户内产品名唯一可满足首个冲突场景并保持实现最小化，同时避免外部依赖阻塞首个 Story 落地。

## Implementation Steps

1. 初始化 STORY-001 所需的最小代码库结构与运行配置，补充 `.gitignore` 以忽略 Node.js 依赖和 SQLite 文件。
   - AC: AC-1, AC-3
   - SOLID: SRP，通过目录分离网关、核心服务和规范工件；OCP，为后续 Story 扩展预留独立模块边界。
2. 实现 Node.js API 网关的 `POST /products` 透传入口，将请求体、必要请求头和下游响应原样转发。
   - AC: AC-1
   - SOLID: SRP，网关仅负责接入和透传；DIP，下游地址由配置提供而不是硬编码到调用方。
3. 实现 Go 核心服务的 CreateProduct HTTP 处理器，完成请求解析、字段校验、响应映射和错误码翻译。
   - AC: AC-1, AC-2
   - SOLID: SRP，API 层只做协议处理；ISP，仅暴露创建产品所需最小接口。
4. 实现产品创建领域服务，负责生成产品标识、执行业务校验并调用仓储完成冲突检测。
   - AC: AC-1, AC-2
   - SOLID: SRP，领域服务仅处理创建产品规则；DIP，依赖仓储抽象而非具体 SQLite 实现。
5. 实现本地数据库仓储与启动初始化，确保成功创建后的产品记录可被测试直接验证。
   - AC: AC-2, AC-3
   - SOLID: SRP，持久化层仅负责 schema 初始化与数据读写；DIP，作为仓储接口实现注入到领域服务。
6. 补齐 Node.js 与 Go 的最小测试，覆盖成功创建、冲突拒绝、持久化落库和网关透传行为。
   - AC: AC-1, AC-2, AC-3
   - SOLID: SRP，测试分别验证接入层与核心服务职责；OCP，为后续 Story 新增测试场景提供基础夹具。

## Unit Test Plan

1. `CreateProduct_success_returns_created_product`
   - AC: AC-1
   - 验证：合法 `tenantId`、`name`、`description` 可成功创建并返回完整字段。
2. `CreateProduct_conflict_rejected_without_duplicate_write`
   - AC: AC-2
   - 验证：同租户下重复产品名创建返回冲突错误，且数据库内不产生重复记录。
3. `CreateProduct_persists_product_in_local_database`
   - AC: AC-3
   - 验证：创建成功后可从单文件本地数据库读取出对应产品记录。
4. `CreateProduct_invalid_payload_rejected`
   - AC: AC-1
   - 验证：缺少必填字段时返回请求错误语义且不写库。
5. `Gateway_forwards_post_products_request_and_response`
   - AC: AC-1
   - 验证：`POST /products` 经网关转发到下游并保留下游响应状态码和响应体。

## Open Blockers

None
