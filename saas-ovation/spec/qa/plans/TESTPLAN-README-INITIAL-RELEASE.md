# TESTPLAN-README-INITIAL-RELEASE

- Type: Story-level README validation
- Scope: `saas-ovation/README.md` Core Requirements R1-R8 and listed Domain Constraints
- Mode: Black-box
- Date: 2026-03-17
- Sources:
  - `saas-ovation/README.md`
  - `saas-ovation/spec/process/stories/STORY-001-minimal-api-gateway-forwarding.md`
  - `saas-ovation/spec/process/stories/STORY-002-tenant-access-service-bootstrap.md`
  - `saas-ovation/spec/process/stories/STORY-003-backlog-service-bootstrap.md`

## Test Environment

- API Gateway: `http://127.0.0.1:8080`
- Product Backlog service behind gateway
- Tenant Access service behind gateway
- Local single-node runtime

## Coverage Matrix

| TC ID     | Requirement / Constraint | Scenario                                                       | Expected Result                                |
| --------- | ------------------------ | -------------------------------------------------------------- | ---------------------------------------------- |
| TC-R1-001 | R1                       | Create Product with tenantId, name, description                | 200 and product payload with productId         |
| TC-R2-001 | R2                       | Add Backlog Item with summary, Fibonacci storyPoints, priority | 200 and item state `Planned`                   |
| TC-R3-001 | R3                       | State flow Planned -> Scheduled -> Committed -> Done           | Transition responses reflect each target state |
| TC-R3-002 | R3 (`Removed`)           | Verify capability to transition item to `Removed`              | API/contract supports and returns `Removed`    |
| TC-R4-001 | R4                       | Create Sprint with name, goal, startDate, endDate              | 200 and sprint payload                         |
| TC-R5-001 | R5                       | Schedule Backlog Item into Sprint                              | 200 and state `Scheduled`                      |
| TC-R6-001 | R6                       | Commit scheduled Backlog Item                                  | 200 and state `Committed`                      |
| TC-R7-001 | R7                       | Mark committed Backlog Item done                               | 200 and state `Done`                           |
| TC-R8-001 | R8                       | Registered same-tenant member performs protected op            | 200 success                                    |
| TC-R8-002 | R8                       | Unregistered member performs protected op                      | 403 with deterministic deny reason             |
| TC-DC-001 | Domain Constraint        | Schedule item into sprint of different product                 | Rejected (4xx)                                 |
| TC-DC-002 | Domain Constraint        | Schedule item already assigned to active sprint                | Rejected (409)                                 |
| TC-DC-003 | Domain Constraint        | Add item with non-Fibonacci storyPoints                        | Rejected (400)                                 |
| TC-DC-004 | Domain Constraint        | Create sprint where endDate <= startDate                       | Rejected (400)                                 |

## Supplementary Acceptance Conditions

- SAC-001: Gateway error behavior remains deterministic for unmatched route, timeout, and upstream connectivity failure.
- SAC-002: On authorization deny, no protected state transition is persisted.

## Completion Criteria

- All mandatory test cases pass.
- Any failing requirement-level case yields a Dev-layer bug CR.
- Story/release cannot be QA-approved if any requirement-level case fails.
