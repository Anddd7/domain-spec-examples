# 四色建模（Four-Color Model）

## 对象分类表

| 名称           | 颜色                       | 定义                                                   | 置信度 | 说明                            |
| -------------- | -------------------------- | ------------------------------------------------------ | ------ | ------------------------------- |
| 创建产品       | 🔴 时刻-区间（MI）         | 租户发起并完成产品创建的业务行为。                     | 高     | 直接来自 R1。                   |
| 添加待办事项   | 🔴 时刻-区间（MI）         | 产品负责人向产品待办列表新增待办事项的业务行为。       | 高     | 直接来自 R2。                   |
| 创建冲刺       | 🔴 时刻-区间（MI）         | 产品负责人为产品创建冲刺的业务行为。                   | 高     | 直接来自 R4。                   |
| 排期待办事项   | 🔴 时刻-区间（MI）         | 产品负责人将待办事项排入冲刺并触发状态变更的业务行为。 | 高     | 直接来自 R5。                   |
| 承诺待办事项   | 🔴 时刻-区间（MI）         | 团队成员在冲刺内承诺待办事项的业务行为。               | 高     | 直接来自 R6。                   |
| 完成待办事项   | 🔴 时刻-区间（MI）         | 团队成员将待办事项标记为完成的业务行为。               | 高     | 直接来自 R7。                   |
| 产品负责人     | 🟡 角色（Role）            | 执行待办列表管理、冲刺创建与排期职责的参与角色。       | 高     | 直接来自业务上下文与 R2/R4/R5。 |
| 团队成员       | 🟡 角色（Role）            | 执行承诺与完成职责的参与角色。                         | 高     | 直接来自 R6/R7。                |
| 租户           | 🟢 参与方/地点/事物（PPT） | 多租户边界实体，约束成员、产品和冲刺的交互范围。       | 高     | 直接来自 R1/R8。                |
| 产品           | 🟢 参与方/地点/事物（PPT） | 组织待办事项与冲刺的核心业务实体。                     | 高     | 直接来自业务上下文。            |
| 产品待办列表   | 🟢 参与方/地点/事物（PPT） | 产品下待办事项集合。                                   | 高     | 直接来自业务上下文。            |
| 待办事项       | 🟢 参与方/地点/事物（PPT） | 可被估算、排期、承诺与完成的工作实体。                 | 高     | 直接来自 R2-R7。                |
| 冲刺           | 🟢 参与方/地点/事物（PPT） | 承载排期待办事项的时间盒实体。                         | 高     | 直接来自 R4-R6。                |
| 待办事项状态   | 🔵 描述（Desc）            | 描述待办事项生命周期取值集合及其状态语义。             | 高     | 直接来自 R3。                   |
| 故事点规则     | 🔵 描述（Desc）            | 描述故事点取值范围与斐波那契约束。                     | 高     | 直接来自领域约束。              |
| 排期约束规则   | 🔵 描述（Desc）            | 描述同产品排期与单活跃冲刺排期约束。                   | 高     | 直接来自领域约束。              |
| 冲刺日期规则   | 🔵 描述（Desc）            | 描述冲刺开始与结束日期的先后约束。                     | 高     | 直接来自领域约束。              |
| 同租户访问规则 | 🔵 描述（Desc）            | 描述团队成员与产品、冲刺交互的租户隔离规则。           | 高     | 直接来自 R8。                   |

## Mermaid 类图

```mermaid
classDiagram

  class CreateProduct:::mi {
    <<MI>>
  }
  class AddBacklogItem:::mi {
    <<MI>>
  }
  class CreateSprint:::mi {
    <<MI>>
  }
  class ScheduleBacklogItem:::mi {
    <<MI>>
  }
  class CommitBacklogItem:::mi {
    <<MI>>
  }
  class CompleteBacklogItem:::mi {
    <<MI>>
  }

  class ProductOwner:::role {
    <<Role>>
  }
  class TeamMember:::role {
    <<Role>>
  }

  class Tenant:::ppt {
    <<PPT>>
  }
  class Product:::ppt {
    <<PPT>>
  }
  class ProductBacklog:::ppt {
    <<PPT>>
  }
  class BacklogItem:::ppt {
    <<PPT>>
  }
  class Sprint:::ppt {
    <<PPT>>
  }

  class BacklogItemStatus:::desc {
    <<Desc>>
  }
  class StoryPointRule:::desc {
    <<Desc>>
  }
  class SchedulingRule:::desc {
    <<Desc>>
  }
  class SprintDateRule:::desc {
    <<Desc>>
  }
  class TenantAccessRule:::desc {
    <<Desc>>
  }

  CreateProduct --> ProductOwner : involves
  AddBacklogItem --> ProductOwner : involves
  CreateSprint --> ProductOwner : involves
  ScheduleBacklogItem --> ProductOwner : involves
  CommitBacklogItem --> TeamMember : involves
  CompleteBacklogItem --> TeamMember : involves

  ProductOwner --> Tenant : played by tenant member
  TeamMember --> Tenant : played by tenant member

  AddBacklogItem --> BacklogItem : creates
  AddBacklogItem --> ProductBacklog : appends to
  CreateSprint --> Sprint : creates
  ScheduleBacklogItem --> Sprint : schedules into
  ScheduleBacklogItem --> BacklogItem : changes state
  CommitBacklogItem --> BacklogItem : changes state
  CompleteBacklogItem --> BacklogItem : changes state

  ScheduleBacklogItem --> BacklogItemStatus : follows
  CommitBacklogItem --> BacklogItemStatus : follows
  CompleteBacklogItem --> BacklogItemStatus : follows
  AddBacklogItem --> StoryPointRule : follows
  ScheduleBacklogItem --> SchedulingRule : follows
  CreateSprint --> SprintDateRule : follows
  ScheduleBacklogItem --> TenantAccessRule : follows
  CommitBacklogItem --> TenantAccessRule : follows
  CompleteBacklogItem --> TenantAccessRule : follows

  Product --> ProductBacklog : contains
  Product --> Sprint : contains
  ProductBacklog --> BacklogItem : includes

  classDef mi fill:#ffe5e5,stroke:#cc0000,stroke-width:1.5px,color:#111
  classDef role fill:#fff6cc,stroke:#c9a300,stroke-width:1.5px,color:#111
  classDef desc fill:#e5f1ff,stroke:#1f6fb2,stroke-width:1.5px,color:#111
  classDef ppt fill:#e7f8e7,stroke:#2e8b57,stroke-width:1.5px,color:#111
```
