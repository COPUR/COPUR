# ADR-P-007: Policy-as-code for workflow pins

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-07
- **Priority:** P2
- **Scope:** The enforceable check in this pull request is `COPUR/COPUR` only

## Context

A written rule that Actions are pinned does not hold unless a check fails the pull request. This repository can enforce that with a shell policy because the rule is a syntax constraint on `uses:`. A general policy engine (Rego, a cluster admission policy, infrastructure policy) is the right follow-up for repositories that ship manifests. It is not added here, and no new language runtime is added to satisfy it.

The same human-review rule covers workflow files, CODEOWNERS, the secret-scanner config, Terraform, and Dockerfiles. This repository has no Terraform and no Dockerfile.

## Decision (proposal)

1. `scripts/check-action-pins.sh` is the policy for this repository. The hygiene workflow runs it.
2. Do not weaken the secret scanner with an allow rule unless the pull request states the reason and a person reviews that rule.
3. A later card may add a policy engine where manifests exist. That card names the engine and the packages. This ADR does not.

## Consequences

- The pin check is intentionally narrow. It does not scan containers, Helm charts, or Terraform, because those files are not in this repository.
- Duplicating the check inside the compiler would mean editing the Python compiler. That waits on the open Python decision.

## Evidence

Local run of the pin check is recorded on the pull request. A green run means every direct `uses:` is pinned. It does not mean another repository was scanned.
