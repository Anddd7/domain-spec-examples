# Inter-Service Communication Map

> Last updated: 2026-03-17
> Mode: initialize

## Diagram

```mermaid
graph LR
  ProductOwner["Product Owner"]
  TeamMember["Team Member"]
  TenantAdmin["Tenant Administrator"]

  APIGateway["API Gateway"]
  PBMService["Product Backlog Management Context"]
  TACService["Tenant Access Context"]

  ProductOwner -->|REST| APIGateway
  TeamMember -->|REST| APIGateway
  TenantAdmin -->|REST| APIGateway

  APIGateway -->|REST| PBMService
  APIGateway -->|REST| TACService
  PBMService -->|REST| TACService
```

## Dependencies

| From                               | To                                 | Style | Trigger                                                       | Notes                                                                 |
| ---------------------------------- | ---------------------------------- | ----- | ------------------------------------------------------------- | --------------------------------------------------------------------- |
| Product Owner                      | API Gateway                        | REST  | Product Owner operations (R1, R2, R4, R5)                     | External traffic enters through gateway.                              |
| Team Member                        | API Gateway                        | REST  | Team Member operations (R6, R7, I1-R1, I1-R2, I1-R3, I1-R5)   | External traffic enters through gateway.                              |
| Tenant Administrator               | API Gateway                        | REST  | Team Member registration under Tenant (R8)                    | Registration endpoint is gateway-routed.                              |
| API Gateway                        | Product Backlog Management Context | REST  | Product and backlog lifecycle requests                        | Gateway performs authentication before routing.                       |
| API Gateway                        | Tenant Access Context              | REST  | Membership registration and access inquiry                    | Gateway centralizes entry and authentication.                         |
| Product Backlog Management Context | Tenant Access Context              | REST  | Pre-operation Tenant access verification (R8, Task mutations) | Synchronous decision is required before protected operations proceed. |

## Communication Decision

- Product Backlog Management Context uses synchronous REST to Tenant Access Context because backlog operations must be accepted or rejected immediately based on membership.
- No message broker is introduced in this release because no requirement currently mandates asynchronous inter-service processing.
