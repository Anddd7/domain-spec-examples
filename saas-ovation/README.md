# ProjectOvation

## Requirements

- [Core Requirements](backlogs/core.md)
- [Feature 1 Requirements](backlogs/feature1.md)
- [Feature 2 Requirements](backlogs/feature2.md)

## Initial Codebase

当前仓库已完成 STORY-001 所需的最小工程初始化：

- `src/api-gateway`：Node.js 最简 API 网关，当前仅透传 `POST /products`。
- `src/product-backlog-management`：Go 核心服务，当前仅实现创建产品。
- `spec/dev/plans/PLAN-STORY-001.md`：STORY-001 的实现计划。

## Local Run

1. 启动产品待办管理上下文服务：
   - 默认端口：`8080`
   - 可选环境变量：`DATABASE_PATH`
2. 启动 API 网关：
   - 默认端口：`3000`
   - 可选环境变量：`PBM_BASE_URL`
3. 通过 API 网关调用 `POST /products` 完成产品创建。

## Local Test

- `src/api-gateway` 使用 Node.js 内置 `node:test`。
- `src/product-backlog-management` 使用 Go 内置 `testing`。

当前持久化采用零外部依赖的单文件本地数据库适配器，以保证首个 Story 可在本地直接运行与测试。
