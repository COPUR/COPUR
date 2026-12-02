# ADR-P-008: Agentic governance and human-in-the-loop

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-08
- **Priority:** P2
- **Scope:** How this portfolio repository is changed. It does not claim a live squad board.

## Context

Agents propose. A deterministic harness and a person decide. Model output is schema-constrained JSON or a reviewed diff. It is advisory until a person accepts the side effect. Legal, money, contract, production, and ADR acceptance stay in Decision Needed until the product owner accepts them.

For this repository the side effects that always wait for a person are: workflow files, CODEOWNERS, the secret-scanner configuration, Terraform, and Dockerfiles. Merging to the default branch is not an agent action. A draft pull request is the handoff. The agent does not approve and merge its own pull request, and it does not push the default branch.

Suite 7 and Suite 8 keep separate sponsors. An agent must not collapse those boundaries in the catalog.

## Decision (proposal)

1. Treat model-written architecture text as a proposal. Status stays Proposed until the product owner accepts the card.
2. Keep one draft pull request for a sensitive change, labeled for human review, and leave it unmerged.
3. Do not publish a live team-board status, a throughput number, or a model score from this repository. Those figures wait on `enterprise-architecture-observer` `data/portfolio-status.json`.

## Consequences

- Catalog prose can name the harness (Java, Go, TypeScript) and still say the model does not execute the side effect.
- This record does not install an agent runtime, a chat tool, or a board.

## Evidence

The pull request that adds this file is the control: draft, human review requested, default branch untouched by the change itself.
