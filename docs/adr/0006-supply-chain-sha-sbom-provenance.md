# ADR-P-006: Supply chain — SHA-pinned Actions, SBOM, provenance

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-06
- **Priority:** P1
- **Scope:** `COPUR/COPUR` profile repository. Other repositories are follow-up cards, not this pull request.

## Context

GitHub Actions must be pinned to a full 40-character commit SHA. A version tag comment may sit beside the pin. A floating tag, a branch, or `:latest` is not a pin. Dependabot opens the pin updates so a person reviews them. This repository publishes documentation, not a container image, so the applicable SBOM is the set of Actions referenced directly by its workflows. Provenance is a build attestation for that SBOM. Transitive actions inside a composite action are outside this SBOM on purpose.

There is no Dockerfile and no Terraform in this repository. Container CVE scanning has nothing to scan here.

## Decision (proposal)

1. Every `uses:` entry in `.github/workflows/` is a 40-character SHA or a local `./` action. `scripts/check-action-pins.sh` enforces that.
2. Dependabot updates the `github-actions` ecosystem weekly and labels those pull requests `needs-human`.
3. `scripts/write-actions-sbom.sh` writes a CycloneDX 1.6 document. The supply-chain workflow attests that file with `actions/attest-build-provenance`.
4. Workflow, CODEOWNERS, and secret-scanner changes stay on a pull request marked for a person. They do not merge themselves.

## Consequences

- The attestation job asks for `id-token: write` and `attestations: write`. That permission change is part of the human review.
- A composite action's own nested pin is reviewed when the direct pin moves, not hidden inside this SBOM.
- The portfolio compiler is Go 1.27 (toolchain 1.27.4). The Python compiler was removed after the Go renderer matched its output byte for byte.

## Evidence

Pins in this revision, resolved from each Action's release tag to a commit:

| Action | Release tag | Commit |
|---|---|---|
| `actions/checkout` | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| `actions/setup-go` | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `actions/attest-build-provenance` | v4.2.2 | `4d101475d8b20a2381f78447822ac1eab6504dd8` |

`actions/attest-build-provenance` at that commit calls `actions/attest@508db95dd578ae2727ebd6217d5ba78e4fbda05d`. That nested pin is not restated as if this repository had chosen it independently.
