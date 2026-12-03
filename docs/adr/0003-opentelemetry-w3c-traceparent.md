# ADR-P-003: OpenTelemetry and W3C `traceparent`

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-03
- **Priority:** P1 (Wave 2, with OPF4-US-009)
- **Scope:** Direction recorded in `COPUR/COPUR` only

## Context

The observability guardrail is Micrometer plus OpenTelemetry. Trace context travels on HTTP and on Kafka headers as W3C `traceparent`. Liveness must not call an external system. Readiness is separate. Kafka listeners and templates keep observation enabled so a retry and a dead-letter hop stay on the same trace.

A collector configuration and dashboards exist as Wave 2 work (OPF4-US-009). This proposal does not claim they are live, and it records no latency figure.

## Decision (proposal)

1. Services propagate W3C `traceparent` and a correlation id. They do not invent a private trace header as the primary context.
2. JVM services use Micrometer with the OpenTelemetry bridge. Go services use the OpenTelemetry SDK already chosen for those codebases.
3. OPF4-US-009 remains the card for collector and dashboard rollout. Accepting this ADR does not close that card.

## Consequences

- Log lines may include trace and span ids. They must not include national ids, card numbers, or other direct identifiers.
- Sampling policy for production is undecided and belongs on a later card, not in this profile repository.

## Evidence

Public blueprint reference: [nine-pillar sync/async diagram](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/architecture/diagrams/nine-pillar-sync-async-blueprint.puml).
