# Portfolio ADR index (proposed)

Revision `2026-12-02.1`. These records were **accepted** by the product owner on 2026-12-02. Acceptance records the direction. It does not claim that every owning repository has finished the work, and it does not publish a new count.

Suite 7 (Consent EV PnC, centralized regulator) and Suite 8 (Wallet PnC EV, fintech / CPO) stay separate sponsors. The catalog remains 4 domains × 10 suites.

| ADR | Card | Priority | Proposal | Status |
|---|---|---|---|---|
| [ADR-P-001](./0001-java26-spring-boot-41-virtual-threads-modulith-outbox.md) | PF-01 | P0 | Java 26, Spring Boot 4.2.0 MVC, virtual threads, Spring Modulith outbox. Includes OPF4-US-014. | Accepted |
| [ADR-P-002](./0002-jackson-3.md) | PF-02 | P1 | Jackson 3 (`tools.jackson`) as the JSON stack for JVM services. | Accepted |
| [ADR-P-003](./0003-opentelemetry-w3c-traceparent.md) | PF-03 | P1 | Micrometer + OpenTelemetry and W3C `traceparent`. | Accepted |
| [ADR-P-004](./0004-fapi2-dpop.md) | PF-04 | P1 | Keep FAPI 2 and DPoP; close the remaining live-flow gap as Wave 2 work. | Accepted |
| [ADR-P-005](./0005-kafka-43-kraft-strimzi.md) | PF-05 | P1 | Kafka 4.3.2 KRaft and Strimzi 1.3.1, at-least-once with idempotent effects. | Accepted |
| [ADR-P-006](./0006-supply-chain-sha-sbom-provenance.md) | PF-06 | P1 | SHA-pinned Actions, Dependabot pin updates, CycloneDX SBOM, provenance. | Accepted |
| [ADR-P-007](./0007-policy-as-code.md) | PF-07 | P2 | Policy-as-code for pins and workflow hygiene. Profile repo only in this change. | Accepted |
| [ADR-P-008](./0008-agentic-governance-hitl.md) | PF-08 | P2 | Model output is advisory. A person accepts sensitive changes and merges. | Accepted |
| [ADR-P-009](./0009-mongodb-8-2-pin.md) | PF-09 | P1 | MongoDB pin 8.2.12, with the official support dates and the data-volume path. | Accepted |

Programme gate **PF-00** (corridor pilot, 2026-12-07) is tracked in [BACKLOG.md](../../BACKLOG.md). It is not a new ADR. Public hosting context remains [ADR-0020](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0020-turkiye-dual-region-managed-k8s-hosting.md).

Open decisions that this index does not settle: [docs/decisions/OPEN.md](../decisions/OPEN.md).

Live counts are not written here. TODO: `enterprise-architecture-observer` `data/portfolio-status.json`. See [docs/metrics.md](../metrics.md).
