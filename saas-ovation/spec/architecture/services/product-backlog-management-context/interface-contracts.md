# Interface Contracts - Product Backlog Management Context

> Last updated: 2026-03-17
> Mode: initialize

## Inbound Interfaces

### CreateProduct

| Field           | Content                                                                                                                                    |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| Name            | CreateProduct                                                                                                                              |
| Direction       | Inbound                                                                                                                                    |
| Protocol        | REST                                                                                                                                       |
| Method          | POST                                                                                                                                       |
| Path            | /products                                                                                                                                  |
| Request Schema  | tenantId:string (required) - Tenant identifier; name:string (required) - Product name; description:string (required) - Product description |
| Response Schema | productId:string - Created Product identifier; tenantId:string; name:string; description:string                                            |
| Error Codes     | 400 invalid-request; 401 unauthenticated; 403 forbidden                                                                                    |
| SLA             | p95 <= 300 ms                                                                                                                              |

### AddBacklogItem

| Field           | Content                                                                                                                  |
| --------------- | ------------------------------------------------------------------------------------------------------------------------ |
| Name            | AddBacklogItem                                                                                                           |
| Direction       | Inbound                                                                                                                  |
| Protocol        | REST                                                                                                                     |
| Method          | POST                                                                                                                     |
| Path            | /products/{productId}/backlog-items                                                                                      |
| Request Schema  | tenantId:string (required); summary:string (required); storyPoints:int (required, Fibonacci); priority:string (required) |
| Response Schema | backlogItemId:string; productId:string; state:string (Planned); storyPoints:int; priority:string                         |
| Error Codes     | 400 invalid-request; 401 unauthenticated; 403 forbidden; 404 product-not-found                                           |
| SLA             | p95 <= 300 ms                                                                                                            |

### CreateSprint

| Field           | Content                                                                                                                        |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Name            | CreateSprint                                                                                                                   |
| Direction       | Inbound                                                                                                                        |
| Protocol        | REST                                                                                                                           |
| Method          | POST                                                                                                                           |
| Path            | /products/{productId}/sprints                                                                                                  |
| Request Schema  | tenantId:string (required); name:string (required); goal:string (required); startDate:date (required); endDate:date (required) |
| Response Schema | sprintId:string; productId:string; name:string; goal:string; startDate:date; endDate:date                                      |
| Error Codes     | 400 invalid-request; 401 unauthenticated; 403 forbidden; 404 product-not-found                                                 |
| SLA             | p95 <= 300 ms                                                                                                                  |

### ScheduleBacklogItem

| Field           | Content                                                                                          |
| --------------- | ------------------------------------------------------------------------------------------------ |
| Name            | ScheduleBacklogItem                                                                              |
| Direction       | Inbound                                                                                          |
| Protocol        | REST                                                                                             |
| Method          | POST                                                                                             |
| Path            | /products/{productId}/sprints/{sprintId}/backlog-items/{backlogItemId}/schedule                  |
| Request Schema  | tenantId:string (required); actorId:string (required)                                            |
| Response Schema | backlogItemId:string; sprintId:string; state:string (Scheduled)                                  |
| Error Codes     | 400 invalid-transition; 401 unauthenticated; 403 forbidden; 404 not-found; 409 already-scheduled |
| SLA             | p95 <= 350 ms                                                                                    |

### CommitBacklogItem

| Field           | Content                                                                       |
| --------------- | ----------------------------------------------------------------------------- |
| Name            | CommitBacklogItem                                                             |
| Direction       | Inbound                                                                       |
| Protocol        | REST                                                                          |
| Method          | POST                                                                          |
| Path            | /products/{productId}/sprints/{sprintId}/backlog-items/{backlogItemId}/commit |
| Request Schema  | tenantId:string (required); actorId:string (required)                         |
| Response Schema | backlogItemId:string; sprintId:string; state:string (Committed)               |
| Error Codes     | 400 invalid-transition; 401 unauthenticated; 403 forbidden; 404 not-found     |
| SLA             | p95 <= 350 ms                                                                 |

### MarkBacklogItemDone

| Field           | Content                                                                     |
| --------------- | --------------------------------------------------------------------------- |
| Name            | MarkBacklogItemDone                                                         |
| Direction       | Inbound                                                                     |
| Protocol        | REST                                                                        |
| Method          | POST                                                                        |
| Path            | /products/{productId}/sprints/{sprintId}/backlog-items/{backlogItemId}/done |
| Request Schema  | tenantId:string (required); actorId:string (required)                       |
| Response Schema | backlogItemId:string; sprintId:string; state:string (Done)                  |
| Error Codes     | 400 invalid-transition; 401 unauthenticated; 403 forbidden; 404 not-found   |
| SLA             | p95 <= 350 ms                                                               |

## Outbound Interfaces

### VerifyTeamMemberAccess

| Field           | Content                                                                                                         |
| --------------- | --------------------------------------------------------------------------------------------------------------- |
| Name            | VerifyTeamMemberAccess                                                                                          |
| Direction       | Outbound                                                                                                        |
| Protocol        | REST                                                                                                            |
| Method          | POST                                                                                                            |
| Path            | /tenant-access/verify                                                                                           |
| Request Schema  | tenantId:string (required); actorId:string (required); resourceType:string (required); action:string (required) |
| Response Schema | allowed:boolean; reason:string                                                                                  |
| Error Codes     | 400 invalid-request; 401 unauthenticated; 403 forbidden                                                         |
| SLA             | p95 <= 120 ms                                                                                                   |
