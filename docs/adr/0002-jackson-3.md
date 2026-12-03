# ADR-P-002: Jackson 3 (`tools.jackson`)

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-02
- **Priority:** P1
- **Scope:** Direction recorded in `COPUR/COPUR` only

## Context

JVM JSON binding is moving from the `com.fasterxml.jackson` packages to Jackson 3 (`tools.jackson`), including `asString()` on the JSON node API. One public analytics service is the known starting point. Portfolio-wide adoption is not claimed, and this record does not name internal types.

Boot 4.1 manages a Jackson generation. Mixing Jackson 2 and Jackson 3 annotations on the same classpath is a defect, not a transition plan.

## Decision (proposal)

1. New and migrated JVM modules bind JSON with Jackson 3 (`tools.jackson`) only.
2. A module stays on Jackson 2 only with a written exception on its own card, until OPF4-US-014 and the Wave 2 services share one generation.
3. Contract tests assert the public JSON shape. They do not assert a private class name.

## Consequences

- `ObjectMapper` construction, Java Time modules, and unknown-property handling need a module-by-module check during Boot 4.1 adoption. This ADR does not perform that check.
- No coverage percentage is stated. TODO: `enterprise-architecture-observer` `data/portfolio-status.json` if a later score is published.

## Evidence

Suite 8 public services are listed in [PROJECTS.md](../../PROJECTS.md). No new benchmark is claimed.
