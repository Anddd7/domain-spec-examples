# TESTREPORT-README-INITIAL-RELEASE-20260317-qa

- test_plan: TESTPLAN-README-INITIAL-RELEASE
- scope: README core requirements and domain constraints
- executor: Validator
- execution_date: 2026-03-17
- environment: local linux, gateway at `http://127.0.0.1:8080`

## Summary

- Total cases: 14
- Passed: 13
- Failed: 1
- QA decision: Not approved

## Case Results

| TC ID     | Status | Evidence                                                               |
| --------- | ------ | ---------------------------------------------------------------------- |
| TC-R1-001 | Pass   | `POST /products` returned 200 with `productId`                         |
| TC-R2-001 | Pass   | `POST /products/{id}/backlog-items` returned 200 with state `Planned`  |
| TC-R3-001 | Pass   | Observed state progression `Planned -> Scheduled -> Committed -> Done` |
| TC-R3-002 | Fail   | No observable public operation for transition to `Removed`             |
| TC-R4-001 | Pass   | `POST /products/{id}/sprints` returned 200 with sprint payload         |
| TC-R5-001 | Pass   | Schedule call returned 200 with state `Scheduled`                      |
| TC-R6-001 | Pass   | Commit call returned 200 with state `Committed`                        |
| TC-R7-001 | Pass   | Done call returned 200 with state `Done`                               |
| TC-R8-001 | Pass   | Registered member allowed for protected operation                      |
| TC-R8-002 | Pass   | Unregistered member denied with 403 and deterministic reason           |
| TC-DC-001 | Pass   | Cross-product scheduling rejected with 400                             |
| TC-DC-002 | Pass   | Second scheduling attempt rejected with 409                            |
| TC-DC-003 | Pass   | Non-Fibonacci story points rejected with 400                           |
| TC-DC-004 | Pass   | Sprint end date before start rejected with 400                         |

## Supplementary Conditions

| Condition                                    | Status | Evidence                                                                |
| -------------------------------------------- | ------ | ----------------------------------------------------------------------- |
| SAC-001 deterministic gateway error behavior | Pass   | Gateway tests passed for unmatched route, timeout, connectivity failure |
| SAC-002 deny does not persist transition     | Pass   | Product backlog test `TestDeniedAccessDoesNotPersistTransition` passed  |

## Issued Change Requests

- `CR-DEV-001-missing-removed-state-transition`

## Delivery Decision

Release/readme scope is not QA-approved due to failing requirement case TC-R3-002.
