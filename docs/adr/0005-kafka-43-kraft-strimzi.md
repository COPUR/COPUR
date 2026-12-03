# ADR-P-005: Kafka 4.3.2 KRaft and Strimzi 1.3.1

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-05
- **Priority:** P1 (Wave 2 outbox relay)
- **Scope:** Direction recorded in `COPUR/COPUR` only

## Context

The messaging guardrail is Apache Kafka 4.3.2 in KRaft mode on Strimzi 1.3.1. ZooKeeper is not a target. Outside local labs, controllers and brokers are separate pools. Replication factor is 3 and `min.insync.replicas` is 2. Business topics are not single-partition. Producers use `acks=all` and idempotence. Consumer assignment is cooperative-sticky, auto-commit is off, and the consumer acknowledges only after the database transaction commits. Delivery is at-least-once with idempotent effects. This portfolio does not claim exactly-once. Partition keys are pseudonymous. Retry and dead-letter topics are explicit. Schema changes go through Apicurio with `BACKWARD_TRANSITIVE` compatibility. Trace context is W3C `traceparent` (ADR-P-003).

Live broker cutover and the Debezium or Modulith relay are Wave 2 work. They are not claimed done. ADR-P-001 proposes the JVM outbox relay.

## Decision (proposal)

1. New event-driven work targets Kafka 4.3.2 KRaft and Strimzi 1.3.1, with the durability and ack rules above.
2. A lab image may differ only when it is labeled as a lab and is not described as the production pin.
3. The corridor pilot gate (PF-00, 2026-12-07) is the near-term proof point for the running platform. This ADR does not store pilot results.

## Consequences

- Combined controller/broker pools stay limited to ephemeral labs.
- Idempotency keys are stored in the same database transaction as the business write.

## Evidence

Public ADR-0020 (dual-region hosting): [0020](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0020-turkiye-dual-region-managed-k8s-hosting.md). No cluster coordinate and no throughput figure is added here.
