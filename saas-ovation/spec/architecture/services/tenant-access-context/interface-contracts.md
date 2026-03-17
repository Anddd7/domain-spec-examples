# Interface Contracts - Tenant Access Context

> Last updated: 2026-03-17
> Mode: initialize

## Inbound Interfaces

### RegisterTeamMemberUnderTenant

| Field           | Content                                                                         |
| --------------- | ------------------------------------------------------------------------------- |
| Name            | RegisterTeamMemberUnderTenant                                                   |
| Direction       | Inbound                                                                         |
| Protocol        | REST                                                                            |
| Method          | POST                                                                            |
| Path            | /tenants/{tenantId}/team-members                                                |
| Request Schema  | tenantId:string (required); teamMemberId:string (required)                      |
| Response Schema | tenantId:string; teamMemberId:string; registrationStatus:string                 |
| Error Codes     | 400 invalid-request; 401 unauthenticated; 403 forbidden; 409 already-registered |
| SLA             | p95 <= 250 ms                                                                   |

### VerifyTeamMemberAccess

| Field           | Content                                                                                                         |
| --------------- | --------------------------------------------------------------------------------------------------------------- |
| Name            | VerifyTeamMemberAccess                                                                                          |
| Direction       | Inbound                                                                                                         |
| Protocol        | REST                                                                                                            |
| Method          | POST                                                                                                            |
| Path            | /tenant-access/verify                                                                                           |
| Request Schema  | tenantId:string (required); actorId:string (required); resourceType:string (required); action:string (required) |
| Response Schema | allowed:boolean; reason:string                                                                                  |
| Error Codes     | 400 invalid-request; 401 unauthenticated; 403 forbidden                                                         |
| SLA             | p95 <= 120 ms                                                                                                   |

## Outbound Interfaces

No outbound inter-service interface in initial release.
