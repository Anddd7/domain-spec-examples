# System Context

> Last updated: 2026-03-17
> Mode: initialize

## Diagram

```mermaid
graph TD
  ProductOwner["Product Owner"]
  TeamMember["Team Member"]
  TenantAdmin["Tenant Administrator"]

  subgraph ProjectOvation["ProjectOvation System Boundary"]
    APIGateway["API Gateway"]
    PBMService["Product Backlog Management Context"]
    TACService["Tenant Access Context"]
  end

  ProductOwner --> APIGateway
  TeamMember --> APIGateway
  TenantAdmin --> APIGateway

  APIGateway --> PBMService
  APIGateway --> TACService
  PBMService --> TACService
```

## External Actors

- Product Owner: creates Product, Backlog Item, Sprint, and schedules work.
- Team Member: commits to and completes Backlog Items.
- Tenant Administrator: registers Team Members under a Tenant.

## Internal Services

- Product Backlog Management Context: owns Product, Sprint, and Backlog Item lifecycle.
- Tenant Access Context: owns Tenant membership registration and access verification.

## Cross-Cutting Infrastructure

- API Gateway: required because external actors access multiple internal services and R8 requires centralized authentication before service-level authorization.

## Requirement Traceability

- R1-R7: fulfilled primarily by Product Backlog Management Context.
- R8: fulfilled by Tenant Access Context and enforced at gateway plus service-level checks.
