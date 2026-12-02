# ADR-P-009: MongoDB 8.2.12 pin and data-volume upgrade path

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-09
- **Scope:** Portfolio standard. This repository does not ship a MongoDB manifest.

## Context

Image tags in other repositories were moved toward `mongo:8.2.4` from 6.0 and from 8.0 with a CVE-feed check only. An existing data volume cannot jump major releases. The product owner prefers the latest MongoDB line and, in the same decision, keeps **8.2.x** as the standard pin, after a check of the official support documents.

## What the official documents say

Checked 2026-12-02:

| Source | What it says |
|---|---|
| [Support policy](https://www.mongodb.com/legal/support-policy/software), updated 18 November 2026 | A minor release is MongoDB Server 8.2 or higher. Support for each minor release ends on the lifecycle date. |
| [Lifecycle schedules](https://www.mongodb.com/legal/support-policy/lifecycles) | 8.2 was released September 2025 and reached end of life on **31 July 2026** (Atlas and Enterprise Advanced). 8.3 ends 31 October 2029 for Enterprise. 9.0 ends 31 October 2031 for Enterprise. |
| [8.2 release notes](https://www.mongodb.com/docs/manual/release-notes/8.2/) | 8.2 is a minor release for Atlas and self-managed deployments. The newest patch heading on that page is **8.2.12** (22 July 2026). |
| [Upgrade a standalone to 8.0](https://www.mongodb.com/docs/manual/release-notes/8.0-upgrade-standalone/) | To reach 8.0 the deployment must already be a 7.0-series release. Earlier majors are upgraded one at a time. |
| [setFeatureCompatibilityVersion](https://www.mongodb.com/docs/manual/reference/command/setfeaturecompatibilityversion/) | FCV `"8.0"` is the 7.0-incompatible set. FCV `"8.2"` is available on 8.2 and 8.3 binaries. `confirm: true` is required. |

## Decision

1. The standard image pin is `mongo:8.2.12`.
2. A data volume moves one major release at a time, with a backup and an FCV step at each major. The procedure is the [runbook](../runbooks/mongodb-data-volume-upgrade.md).
3. 8.2 is past the published end-of-life date. That fact is recorded here and does not change the pin. Moving the pin to 8.3 or 9.0 is a later decision.

## Consequences

- A volume still on 6.0 does not receive an 8.2 tag in one change.
- This portfolio does not claim a startup test or a migration was executed.
