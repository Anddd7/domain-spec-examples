# CR-DEV-001 Missing Removed State Transition Support

- type: bug
- from_layer: qa
- to_layer: dev
- related_test_plan: TESTPLAN-README-INITIAL-RELEASE
- related_test_case: TC-R3-002
- severity: medium
- date: 2026-03-17

## Summary

README requirement R3 declares Backlog Item states include `Removed`, but black-box validation found no observable transition path or endpoint to set an item to `Removed`.

## Expected Behavior

System provides contract-compatible capability to transition a Backlog Item to `Removed` and returns corresponding response state.

## Observed Behavior

No `remove` operation is exposed through current gateway-routed Product Backlog API surface.

## Reproduction Steps

1. Create product.
2. Add backlog item.
3. Attempt to discover/execute remove transition via public API route.
4. Observe no supported route/operation for `Removed` transition.

## Impact

- README R3 is only partially implemented.
- QA cannot mark full README requirement set as approved.

## Notes

This may be intentional bootstrap scope from process stories; if so, upstream README/process alignment is required. Dev decides whether to implement behavior or escalate spec correction.
