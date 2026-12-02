# ADR-P-001: Java 26, Spring Boot 4.2.0 MVC, virtual threads, Spring Modulith outbox

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-01
- **Priority:** P0, with programme gate PF-00 (corridor pilot, 2026-12-07) still ahead of feature work
- **Scope:** Direction recorded in `COPUR/COPUR` only

## Context

The runtime guardrail is Java on Spring Boot 4, Spring MVC with virtual threads, and reactive code only in the API gateway. Go remains where the product owner already chose it (planner, telemetry, CLIs, simulator, infra checkers). Mobile is React Native (TypeScript). Kotlin is excluded. PostgreSQL, Flyway, and Spring Data JDBC stay the persistence default. JPA needs a written reason. Production does not use `ddl-auto`. Resilience4j order is time limiter, then circuit breaker, then retry, with rate limiting first. Spring Security 7 is the JWT resource-server line.

On 2026-12-02 the product owner aligned ADR-0012 to Java 26 and allowed Spring Boot 4.2. The standard line is the latest stable 4.x release. That release is **4.2.0**, published to Maven Central on 2026-11-19 ([Spring blog](https://spring.io/blog/2026/11/19/spring-boot-4-2-0-available-now/), [GitHub release v4.2.0](https://github.com/spring-projects/spring-boot/releases/tag/v4.2.0)). The source ADR file in `EV_PNC_docs` is outside this repository; this record is the accepted portfolio wording.

OPF4-US-014 (Spring Boot 3.2 to 4.2.0 on the OPF and Agentive lines) is still open work. This catalog does not describe that upgrade as finished. Wave 2 still includes wiring a transactional outbox relay to Kafka. That wiring is not claimed done.

## Decision

1. JVM services target Java 26 and Spring Boot 4.2.0, on Spring MVC with virtual threads.
2. Domain events use a transactional outbox. Spring Modulith is the JVM relay. The Go services keep the shared outbox contract rather than a second framework.
3. The first adoption card is OPF4-US-014, retargeted to 4.2.0. Corridor-pilot evidence on 2026-12-07 is a separate gate (PF-00) and is not produced by this acceptance.

## Consequences

- Virtual-thread pinning still needs the existing non-pinning check. No new measurement is recorded here.
- A later 4.2 patch replaces 4.2.0 only when it is the latest stable 4.x release and the pin is updated in the same way.
- A service that needs WebFlux still needs its own ADR and an end-to-end reactive path.

## Evidence

Public documentation home: [EV_PNC_docs](https://github.com/COPUR/EV_PNC_docs). No new test count is claimed.
