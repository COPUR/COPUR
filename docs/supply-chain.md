# Supply chain in this repository

This repository ships Markdown, a JSON catalog, and GitHub Actions. It does not ship a container or a Terraform module.

| Control | Where | Human review |
|---|---|---|
| Actions pinned to a 40-character commit | `.github/workflows/*.yml` | Yes. Workflow files are sensitive. |
| Pin check | `scripts/check-action-pins.sh` in the hygiene workflow | The workflow change is sensitive. The script is not a workflow file. |
| Dependabot pin updates | `.github/dependabot.yml` (`github-actions`, weekly) | Those update pull requests are labeled `needs-human`. |
| CycloneDX 1.6 SBOM of direct Action pins | `scripts/write-actions-sbom.sh` | Generated in CI under `dist/`. Not committed. |
| Build provenance for that SBOM | `.github/workflows/supply-chain.yml` | Yes. The job requests `id-token: write` and `attestations: write`. |
| Secret scanner config | `.gitleaks.toml` (default rules, no allowlist) | Yes. |

The SBOM lists only Actions named directly in this repository's workflows. Nested actions inside a composite action are not expanded. See [ADR-P-006](adr/0006-supply-chain-sha-sbom-provenance.md) and [ADR-P-007](adr/0007-policy-as-code.md). Both were accepted on 2026-12-02. The compiler that checks this catalog is Go 1.27.

No container CVE scan applies until a manifest exists. That gate is SKIPPED for this repository, not passed.
