# Open decisions

Status: **Decision Needed**. This change does not choose an answer. Each item stays open until the product owner accepts one option on its own card.

## DEC-01 — Portfolio compiler: Go port, or an ADR-0021 exemption

ADR-0021 forbids Python on the EV PnC and Consent repositories. This profile repository still compiles the catalog with the Python 3 standard library (`scripts/build-portfolio.py`, `scripts/portfolio_compiler/`, `tests/test_*.py`). The hygiene workflow still runs that compiler.

This revision adds no Python file and does not delete the compiler. Deleting it without a replacement would stop publication. Porting it without a decision would start the Go option as if it were accepted.

| Option | What it means |
|---|---|
| A. Port the compiler and tests to Go 1.27 | Python leaves this repository after the port matches today's checks (`VAL-01`–`VAL-09`, hygiene scan, byte-exact output). |
| B. ADR-0021 exemption for this repository only | A written exemption, accepted by the product owner, that names this compiler and does not extend to EV PnC or Consent services. |

Until one option is accepted, the guardrail for this repository is: no new Python.

## DEC-02 — ADR-0012 Java 25 wording and the Spring Boot line

ADR-0012 revision 0.5 header says Java 26 and Spring Boot 4.1.2. The numbered decision still says Java 25 (LTS) and "pin the exact line in infra-modules". Dependency updates on some modules have also moved Boot to 4.2.

| Option | What it means |
|---|---|
| A. Align the numbered decision with the header | Java 26 and one Boot 4.1.x patch, named in the ADR. |
| B. Keep Java 25 in the decision | The header and the public catalog would be corrected back. This portfolio does not do that on its own. |
| C. Accept a Boot 4.2 line | Only with the support window written down, the same way the ADR already required for the pinned line. |

Wave 2 services are described in the catalog at Boot 4.1.2 because that is the line those entries already recorded. That sentence is not a new measurement and does not close this decision. ADR-P-001 stays Proposed.

## DEC-03 — MongoDB 8.2.4 upgrade path

Image tags were moved toward `mongo:8.2.4` from 6.0 and from 8.0 in other repositories, with a CVE-feed check only. This profile repository has no MongoDB manifest, and this pull request does not change one.

MongoDB allows an in-place upgrade of an existing data volume one major release at a time, with `featureCompatibilityVersion` stepped and a backup taken first. A jump from 6.0 to 8.x is not a single change. Whether 8.2 is the support line to standardize, or whether 8.0 should remain the pin, was **not** re-checked against MongoDB's documentation in this run (SKIPPED).

Needed before any data-volume upgrade:

1. A backup and rollback note.
2. The major steps (6.0 → 7.0 → 8.0) where a 6.0 volume exists, each with `featureCompatibilityVersion`.
3. A written support-policy check for 8.2 versus 8.0, from current MongoDB documentation, before 8.2.4 is the standard pin.
4. A start-up test against a copy of the data. A CVE-feed match is not that test.

No option is selected here.
