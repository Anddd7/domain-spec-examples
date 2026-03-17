# CR-PROC-001: Formalize Runtime and Local Embedded Database Constraints in Architecture

**Type:** architecture-constraint
**From Layer:** process
**To Layer:** architecture
**Status:** Open
**Date:** 2026-03-17

## Trigger

Process-level planning requires explicit technology constraints for initial implementation:

- API Gateway runtime: Node.js
- Service runtime: Go
- Local development persistence: embedded binary database

## Conflict

Current architecture artifacts define service boundaries and contracts but do not explicitly record runtime/persistence technology constraints for initial delivery scope.

## Chesterton Context

Existing architecture intentionally remained technology-agnostic to keep system and service boundaries stable. Process planning now needs explicit constraints to avoid divergent implementation choices during Dev execution.

## Impact Scope

- spec/architecture/system/adr/
- spec/architecture/services/product-backlog-management-context/
- spec/architecture/services/tenant-access-context/
- spec/process/stories/STORY-001-minimal-api-gateway-forwarding.md
- spec/process/stories/STORY-002-tenant-access-service-bootstrap.md
- spec/process/stories/STORY-003-backlog-service-bootstrap.md

## Options

1. Add one architecture ADR defining initial runtime and local persistence constraints as implementation-boundary guidance.
2. Add service-level architecture notes per service to capture runtime and local persistence constraints.
3. Keep architecture technology-agnostic and move all constraints to Dev plans only.

## Recommendation

Adopt option 1 plus concise service-level notes: preserve architecture coherence while giving Dev clear initial constraints.
