# 产品待办管理上下文服务接口契约

## Inbound Interfaces

### CreateProduct

| Field           | Content                                                                                                |
| --------------- | ------------------------------------------------------------------------------------------------------ |
| Name            | CreateProduct                                                                                          |
| Direction       | Inbound                                                                                                |
| Protocol        | REST                                                                                                   |
| Method          | POST                                                                                                   |
| Path            | /products                                                                                              |
| Request Schema  | tenantId:string:required:租户标识；name:string:required:产品名称；description:string:required:产品描述 |
| Response Schema | productId:string:产品标识；name:string:产品名称；description:string:产品描述；tenantId:string:租户标识 |
| Error Codes     | 400:请求字段缺失或格式错误；409:同租户下产品标识冲突；422:业务规则不满足                               |
| SLA             | 本地测试环境 p95 < 250ms                                                                               |

### AddBacklogItem

| Field           | Content                                                                                                                                |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Name            | AddBacklogItem                                                                                                                         |
| Direction       | Inbound                                                                                                                                |
| Protocol        | REST                                                                                                                                   |
| Method          | POST                                                                                                                                   |
| Path            | /products/{productId}/backlog-items                                                                                                    |
| Request Schema  | tenantId:string:required:租户标识；summary:string:required:待办事项摘要；storyPoints:int:required:故事点；priority:int:required:优先级 |
| Response Schema | backlogItemId:string:待办事项标识；productId:string:产品标识；status:string:当前状态                                                   |
| Error Codes     | 400:请求字段缺失或格式错误；404:产品不存在；422:故事点或优先级不满足规则                                                               |
| SLA             | 本地测试环境 p95 < 250ms                                                                                                               |

### CreateSprint

| Field           | Content                                                                                                                                                               |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Name            | CreateSprint                                                                                                                                                          |
| Direction       | Inbound                                                                                                                                                               |
| Protocol        | REST                                                                                                                                                                  |
| Method          | POST                                                                                                                                                                  |
| Path            | /products/{productId}/sprints                                                                                                                                         |
| Request Schema  | tenantId:string:required:租户标识；name:string:required:冲刺名称；goal:string:required:冲刺目标；startDate:string:required:开始日期；endDate:string:required:结束日期 |
| Response Schema | sprintId:string:冲刺标识；productId:string:产品标识；name:string:冲刺名称                                                                                             |
| Error Codes     | 400:请求字段缺失或格式错误；404:产品不存在；422:冲刺日期约束不满足                                                                                                    |
| SLA             | 本地测试环境 p95 < 250ms                                                                                                                                              |

### ScheduleBacklogItem

| Field           | Content                                                                                                              |
| --------------- | -------------------------------------------------------------------------------------------------------------------- |
| Name            | ScheduleBacklogItem                                                                                                  |
| Direction       | Inbound                                                                                                              |
| Protocol        | REST                                                                                                                 |
| Method          | POST                                                                                                                 |
| Path            | /products/{productId}/backlog-items/{backlogItemId}/schedule                                                         |
| Request Schema  | tenantId:string:required:租户标识；sprintId:string:required:冲刺标识                                                 |
| Response Schema | backlogItemId:string:待办事项标识；sprintId:string:冲刺标识；status:string:当前状态                                  |
| Error Codes     | 400:请求字段缺失或格式错误；404:产品或待办事项或冲刺不存在；409:待办事项已在其他活跃冲刺中；422:同产品排期约束不满足 |
| SLA             | 本地测试环境 p95 < 250ms                                                                                             |

### CommitBacklogItem

| Field           | Content                                                                                |
| --------------- | -------------------------------------------------------------------------------------- |
| Name            | CommitBacklogItem                                                                      |
| Direction       | Inbound                                                                                |
| Protocol        | REST                                                                                   |
| Method          | POST                                                                                   |
| Path            | /products/{productId}/sprints/{sprintId}/backlog-items/{backlogItemId}/commit          |
| Request Schema  | tenantId:string:required:租户标识；memberId:string:required:团队成员标识               |
| Response Schema | backlogItemId:string:待办事项标识；sprintId:string:冲刺标识；status:string:当前状态    |
| Error Codes     | 400:请求字段缺失或格式错误；403:非同租户团队成员；404:资源不存在；422:当前状态不可承诺 |
| SLA             | 本地测试环境 p95 < 250ms                                                               |

### CompleteBacklogItem

| Field           | Content                                                                                |
| --------------- | -------------------------------------------------------------------------------------- |
| Name            | CompleteBacklogItem                                                                    |
| Direction       | Inbound                                                                                |
| Protocol        | REST                                                                                   |
| Method          | POST                                                                                   |
| Path            | /products/{productId}/backlog-items/{backlogItemId}/complete                           |
| Request Schema  | tenantId:string:required:租户标识；memberId:string:required:团队成员标识               |
| Response Schema | backlogItemId:string:待办事项标识；status:string:当前状态                              |
| Error Codes     | 400:请求字段缺失或格式错误；403:非同租户团队成员；404:资源不存在；422:当前状态不可完成 |
| SLA             | 本地测试环境 p95 < 250ms                                                               |

## Outbound Interfaces

当前版本无跨服务出站接口；所有领域事件均在服务内处理。
