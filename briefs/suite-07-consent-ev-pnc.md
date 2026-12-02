# Suite 7 Architecture Brief — Centralized Regulator Consent Authority (TR-05 & ADR-0020)

> **Suite 7:** Consent EV PnC — Centralized Regulator Consent Authority  
> **Maturity Tier:** `Contract-First Ecosystem` · **Sponsor / Scope:** Sponsor: Centralized Regulator (Government / Neutral Trust Anchor)

*Neutral 6-repo EV Plug & Charge consent authority with fail-closed KVKK Art. 9 safeguards and Türkiye dual-region hosting*

## Context & Architectural Intent

Suite 7 establishes a regulator-sponsored, vendor-neutral EV Plug & Charge consent authority across 5 public repositories and 1 private infrastructure repository (EV_PnC_Consent_infra). Contracts are governed in EV_PnC_Consent_contracts using OpenAPI, AsyncAPI, JSON Schema, and Apicurio BACKWARD_TRANSITIVE Avro schemas.

## Architecture Highlights

- TR-05 Provisional Engineering Sign-Off: EV_PnC_Consent_decision enforces fail-closed RC-SFG-001..003 cross-border safeguards before any external hub token push.
- 31/31 RC-* requirements verified end-to-end in EV_PnC_Consent_testkit with <= 15 min cross-ecosystem revocation propagation.
- ADR-0020 Türkiye dual-region Managed Kubernetes (tr-istanbul-1 + tr-ankara-1) with Strimzi 1.3.1 / Kafka 4.3.2 KRaft and 400-day COMPLIANCE WORM audit storage.

## Guardrails & Compliance

- EV_PnC_Consent_infra is verified PRIVATE; zero cluster coordinates, HSM partition credentials, or static egress IPs are exposed.
- Strictly isolated from Stakeholder Wallet PnC EV (Suite 8) with zero cross-suite ownership overlap.

## Architecture Diagram

```mermaid
flowchart LR
  REG[Driver / Roaming Consent API] --> REGSVC[EV_PnC_Consent_registry]
  REGSVC -->|CQRS + Outbox| K[Strimzi 1.3.1 / Kafka 4.3.2 KRaft + Apicurio]
  K --> PDP[EV_PnC_Consent_decision: TR-05 Fail-Closed PDP]
  PDP --> WORM[400-day Türkiye WORM Audit]
  INFRA[EV_PnC_Consent_infra PRIVATE: tr-istanbul-1 + tr-ankara-1]
```

---
[← Back to Full Catalog](../PROJECTS.md) · [← Back to Profile README](../README.md)
