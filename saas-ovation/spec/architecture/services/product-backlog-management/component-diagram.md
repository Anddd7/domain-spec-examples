# 产品待办管理上下文服务组件图

## 服务定位

该服务是首版唯一核心服务，负责承载产品、产品待办列表、待办事项、冲刺及其相关规则。
服务运行时采用 Go，实现上保持单进程、单数据库连接的最简形态，便于本地测试。

```mermaid
graph TD
  GW[API 网关]
  DB[(SQLite 本地数据库)]

  subgraph API[API Layer]
    APILayer[API Layer]
  end

  subgraph DOMAIN[Domain Logic Layer]
    DomainLayer[Domain Logic Layer]
  end

  subgraph PERSIST[Persistence Layer]
    PersistenceLayer[Persistence Layer]
  end

  subgraph ADAPTER[External Adapter Layer]
    AdapterLayer[External Adapter Layer]
  end

  GW --> AdapterLayer
  AdapterLayer --> APILayer
  APILayer --> DomainLayer
  DomainLayer --> PersistenceLayer
  PersistenceLayer --> DB
```

## 组件说明

- API Layer：接收来自 API 网关的 REST 命令，执行请求格式校验、路径变量解析与响应映射。
- Domain Logic Layer：承载租户访问约束、故事点规则、冲刺日期规则、待办事项状态流转与排期约束。
- Persistence Layer：负责将产品、待办事项、冲刺及其状态变更持久化到 SQLite。
- External Adapter Layer：负责与 API 网关进行 HTTP 交互，并透传必要的租户与调用上下文。

## 架构引用

- 系统上下文：[../../system/system-context.md](../../system/system-context.md)
- 服务拆分：[../../system/service-decomposition.md](../../system/service-decomposition.md)
- 通信清单：[../../system/communication-map.md](../../system/communication-map.md)
- ADR：ADR-001、ADR-005、ADR-006

## 低置信度标记

- ⚠️ 由于尚未定义显式查询负载与并发目标，当前组件图未拆分独立读模型或缓存层。
