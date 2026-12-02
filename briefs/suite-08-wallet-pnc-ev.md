# Suite 8 Architecture Brief — Wallet PnC EV, Wave 2 X-12 Services & 9-Pillar Blueprint

> **Suite 8:** Wallet PnC EV — Fintech & CPO Wallet + Loyalty Platform  
> **Maturity Tier:** `Contract-First Ecosystem` · **Sponsor / Scope:** Sponsor: Ecosystem Stakeholders (Fintechs, CPOs, eMSPs)

*14 EV_PNC_* repositories spanning Go 1.27, Java 26 + Spring Boot 4.1.2, ADR-0020 Türkiye K8s, and TR-17 static egress*

## Context & Architectural Intent

Suite 8 delivers the stakeholder-sponsored Fintech & CPO Plug & Charge wallet platform across 13 public repositories (9 core + 4 X-12 Wave 2 commercial repos: EV_PNC_planner, EV_PNC_payments, EV_PNC_loyalty, EV_PNC_invoicing), private EV_PNC_infra, and the adjacent private ElectricCarPayment service origin.

## Architecture Highlights

- ADR-0012 rev 0.5 header: Java 26 + Spring Boot 4.1.2 on the X-12 sagas and Go 1.27 for planner and telemetry. The numbered decision still says Java 25; the exact Boot line is open.
- 9-Pillar Sync/Async blueprint: mTLS/FAPI2/DPoP gateway, RFC 8594 Sunset headers, L1 Caffeine + Valkey cache, transactional outbox, and Apicurio BACKWARD_TRANSITIVE Avro.
- ADR-0020 P1-02 hosting on Türkiye dual-region Managed K8s (tr-istanbul-1 active + tr-ankara-1 standby) with TR-17 static egress allow-list onboarding.

## Guardrails & Compliance

- EV_PNC_infra and ElectricCarPayment are verified PRIVATE; zero internal endpoints, CSR secrets, or public IP literals appear in public outputs.
- Strictly independent from Centralized Regulator Consent Authority (Suite 7) per VAL-06 sponsor-boundary enforcement.

## Architecture Diagram

```mermaid
flowchart LR
  APP[Mobile / OCPI / Hubs] --> GW[9-Pillar Gateway + EV_PNC_hub-gateway]
  GW --> OCPI[EV_PNC_ocpi-emsp + EV_PNC_telemetry Go 1.27]
  GW --> PLN[EV_PNC_planner Go 1.27 Layered-DAG DP]
  OCPI --> K[Strimzi 1.3.1 / Kafka 4.3.2 KRaft + Apicurio BACKWARD_TRANSITIVE]
  K --> PAY[EV_PNC_payments Java 26 / Boot 4.1.2]
  K --> LOY[EV_PNC_loyalty Min-Heap]
  K --> INV[EV_PNC_invoicing GİB e-Fatura]
```

---
[← Back to Full Catalog](../PROJECTS.md) · [← Back to Profile README](../README.md)
