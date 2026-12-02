# Decisions

Recorded 2026-12-02. These three items are decided. They are not reopened by this repository.

## DEC-01 — Portfolio compiler is Go 1.27

**Decision:** Port the compiler to Go 1.27. No ADR-0021 exemption.

The Go compiler lives in `cmd/build-portfolio` and `internal/portfolio`. It matched the previous Python renderer byte for byte on revision `2026-12-02.1` before the catalog text moved to `2026-12-02.2`. The tests are `go test ./internal/portfolio/`. The Python compiler and its tests are removed.

The toolchain used to compile and test here is Go **1.27.4** ([go.dev/dl](https://go.dev/dl/), checksum `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840` for `go1.27.4.linux-amd64.tar.gz`). The language line in `go.mod` is `go 1.27`.

## DEC-02 — Java 26 and Spring Boot 4.2.0

**Decision:** Align ADR-0012 to Java 26. Spring Boot 4.2 is allowed. The standard line is the latest stable 4.x release, pinned.

The latest stable 4.x release on 2026-12-02 is **4.2.0** (Maven Central, 2026-11-19). Older 4.0 and 4.1 patch releases are not the standard line. See [ADR-P-001](../adr/0001-java26-spring-boot-41-virtual-threads-modulith-outbox.md). The ADR file inside `EV_PNC_docs` is not edited by this pull request.

## DEC-03 — MongoDB 8.2.x pin, with the support check recorded

**Decision:** Keep the 8.2 line as the standard pin. The latest 8.2 patch in the official release notes checked for this record is **8.2.12** (22 July 2026).

Official support status, checked 2026-12-02:

- [MongoDB Software Support Policy](https://www.mongodb.com/legal/support-policy/software) (updated 18 November 2026) defines a minor release as 8.2 or higher.
- [Lifecycle schedules](https://www.mongodb.com/legal/support-policy/lifecycles) list MongoDB 8.2 with end of life **31 July 2026** for both Atlas and Enterprise Advanced. That date is before this record.
- The same schedule lists MongoDB 8.3 (Enterprise end of life 31 October 2029) and MongoDB 9.0 (Enterprise end of life 31 October 2031).

The pin stays 8.2.12 because that is the decision. The lifecycle dates are the verification result, not a silent change of pin. The data-volume path is [the runbook](../runbooks/mongodb-data-volume-upgrade.md). This repository has no MongoDB manifest.
