# Enterprise Product & Architecture Catalog

Canonical breakdown of `COPUR`'s **4 Executive Domains and 10 Product Suites**, generated deterministically from [`catalog/portfolio-catalog.json`](./catalog/portfolio-catalog.json).

---

## Featured work

Twelve original public repositories, grouped by domain. The six marked **Pin** are the recommended GitHub pin set (GitHub allows six pins).

### Enterprise architecture & agentic platforms

| Project | What it is | Stack | Link |
|---|---|---|---|
| **AGAP — Agentic Architecture Platform** **Pin** | TOGAF-to-DORA lifecycle: architecture decisions become a reversible product backlog with human-approved promotion, OpenTelemetry, and DORA evidence. Draft MVP — architecture pack; runnable PoC is next. | TOGAF ADM, Temporal, Kafka, C4, ADRs | [`AGAP-Agentic-Architecture-Platform`](https://github.com/COPUR/AGAP-Agentic-Architecture-Platform) |

### API & Open Finance

| Project | What it is | Stack | Link |
|---|---|---|---|
| **OPF V4 — Agentive Open Finance (BaaS)** **Pin** | Agentive translation layer between Open Finance channels and core-banking constraints: Temporal agents, model cascades, FAPI2, RFC 8594 Sunset, and OTel. | Java 26, Temporal, FAPI2, pgvector, OTel | [`OPF_Agentive_Platform_V4`](https://github.com/COPUR/OPF_Agentive_Platform_V4) |
| **OPF V2 — Public reference baseline** | Earlier public reference for the same Open Finance agentive platform (C4 context and contracts). | Java, Temporal, Open Finance APIs | [`OPF-Agentive-Platform`](https://github.com/COPUR/OPF-Agentive-Platform) |
| **OpenAPI catalog** | Single-source OpenAPI governance catalog for the FinTechBankX platform. | OpenAPI, contract governance | [`fintechbankx-governance-api-contracts-openapi-catalog`](https://github.com/COPUR/fintechbankx-governance-api-contracts-openapi-catalog) |

### Banking & lending

| Project | What it is | Stack | Link |
|---|---|---|---|
| **Enterprise Loan Management** **Pin** | Loan lifecycle platform with hexagonal / DDD bounded contexts, FAPI cache design, and 12-factor delivery. | Java 26, Spring Boot 4, PostgreSQL, Kafka, Kubernetes | [`enterprise-loan-management-system`](https://github.com/COPUR/enterprise-loan-management-system) |
| **MasruFi Framework** **Pin** | Sharia-compliant financing models (Istisna, Ijarah, Qard Hassan) with hexagonal architecture and regulatory controls. | Java, DDD, hexagonal architecture | [`MasruFi_Framework`](https://github.com/COPUR/MasruFi_Framework) |
| **Loan lifecycle core** | Contract-governed loan lifecycle service in the FinTechBankX lending bounded context. | Java, DDD/EDA | [`fintechbankx-lendingpayments-loan-lifecycle-core`](https://github.com/COPUR/fintechbankx-lendingpayments-loan-lifecycle-core) |
| **Instant payment orchestrator** | Camunda 8 on Kubernetes for instant payment exceptions: PII-free workflow state, idempotent ledger capture, per-provider OIDC. | Java, Camunda 8, Keycloak, Kubernetes | [`demo-camunda-k8s`](https://github.com/COPUR/demo-camunda-k8s) |

### EV charging, consent & roaming

| Project | What it is | Stack | Link |
|---|---|---|---|
| **PnC Consent contracts** **Pin** | Single source of truth for a regulator-sponsored Plug & Charge consent authority (OpenAPI, AsyncAPI, Avro). | OpenAPI, AsyncAPI, Avro, Java | [`EV_PnC_Consent_contracts`](https://github.com/COPUR/EV_PnC_Consent_contracts) |
| **PnC Consent testkit** | Conformance and end-to-end tests for the consent authority (RC-* suite). | Java, Testcontainers, k6 | [`EV_PnC_Consent_testkit`](https://github.com/COPUR/EV_PnC_Consent_testkit) |
| **Wallet PnC simulator** **Pin** | End-to-end harness: OCPI CPO, ISO 15118 EV/charger, hub mocks, failure injection, corridor trip replays. | Go, OCPI, ISO 15118, containers | [`EV_PNC_simulator`](https://github.com/COPUR/EV_PNC_simulator) |
| **Roaming hub gateway** | Roaming hub adapters behind canonical ports (Hubject OICP/OPCP, GIREVE OCPI). | Java, OCPI, OICP | [`EV_PNC_hub-gateway`](https://github.com/COPUR/EV_PNC_hub-gateway) |

Related public modules in the same programmes, including recently opened consent infrastructure and core-banking services, are listed in the [full catalog](./PROJECTS.md).

---

## Domain 1: Agentic AI-Driven Enterprise Architecture & Governance

> Turns non-deterministic LLMs/SLMs into governed, auditable enterprise architecture and engineering capacity via Agent = Model + Harness and local policy firewalls.

### Suite 1: Agentive Enterprise Architecture, Governance & Cloud Controls
- **Maturity Tier:** `Governed Private Enterprise Baseline`
- **Sponsor / Governance Scope:** Enterprise Architecture & AI Governance
- **Target Market:** Tier-1 Financial Institutions, Enterprise Architecture Boards (EAB)
- **Business Problem Solved:** Enables safe, auditable AI-assisted enterprise architecture and microservice scaffolding under CBUAE 3/2025 data residency and PCI-DSS v4 compliance constraints.
- **Value Proposition:** Autonomous TOGAF ADM & BDAT multi-agent architecture platforms (Java 26 JVM baseline) where governance and domain developer agents emit schema/Zod-validated JSON inside deterministic Java/TypeScript harnesses.
- **Enterprise Capabilities:**
  - **The Deterministic Sandwich (Agent = Model + Harness):** LLMs produce only schema/Zod-validated JSON; deterministic Spring Boot or Node.js/TypeScript harnesses execute every side effect.
  - **Zero-Trust Agentic Gateway & FAPI2 Standards:** DPoP-authenticated agent gateway, FAPI2 security controls, streaming DLP via Security SLMs, W3C Trace Context, and public AI governance/protocol baselines (ADK, MCP, A2A).
  - **Portfolio Governance & Supply-Chain Hygiene (47/47 Repos):** 47/47 governed COPUR/* repositories standardized with delete_branch_on_merge, allow_squash_merge, Dependabot vulnerability alerts & automated security fixes, and artifact guardrails.
- **Tech Stack:** Java 26 / Spring Boot, TypeScript, TOGAF ADM / BDAT, FAPI2 / DPoP, MCP / A2A / ADK, Architecture-as-Code
- **Applied Standards:** Deterministic Sandwich, Contract-First Governance, Zero-Trust & Residency
- **Canonical Public Repositories:** [`AGAP — Agentic Architecture Platform`](https://github.com/COPUR/AGAP-Agentic-Architecture-Platform)
- **Cross-Referenced Public Repositories:** [`fintechbankx-governance-architecture-enablement-adr-runbooks`](https://github.com/COPUR/fintechbankx-governance-architecture-enablement-adr-runbooks) *(via Suite 6)*
- **Private Enterprise Components:** `EA-Agentive-Platform-v3` *(Private)*, `X_Bank-Agentive-Architecture-Framework` *(Private)*, `AgentiveArchitectureFW_v3` *(Private)*, `redbank-agentive-framework` *(Private)*, `redbank-agentive-enterprise-architecture` *(Private)*, `fintechbankx-governance-architecture-enablement-enterprise-architecture` *(Private)*
- **Proof & Verification:**
  - [Contracts & Spec — AGAP Architecture Pack](https://github.com/COPUR/AGAP-Agentic-Architecture-Platform#readme): Public TOGAF-to-DORA architecture pack, ADRs, and MVP analysis for the agentic architecture platform.
  - [C4 Architecture Brief — Deterministic Sandwich C4 Brief](./briefs/suite-01-agentive-ea.md): Redacted C4 overview of Agent = Model + Harness across private EA frameworks.

### Suite 2: Jeff & Book-to-Skill — On-Prem AI Tool-Call Firewall & Knowledge Synthesis
- **Maturity Tier:** `Runnable K8s / CLI Demo`
- **Sponsor / Governance Scope:** On-Premise AI Control Plane & Knowledge Engineering
- **Target Market:** Security-Sensitive Engineering Teams, Air-Gapped AI Environments
- **Business Problem Solved:** Eliminates external data egress and third-party API dependency when enforcing deterministic tool-call policies and codifying engineering books into structured agent skills.
- **Value Proposition:** Self-hosted AI tool-call firewall (Jeff) gating coding-agent PreToolUse hooks on-prem via GLiFormer (400M) + local Qwen escalation, paired with automated book-to-skill synthesis.
- **Enterprise Capabilities:**
  - **Zero-Egress PreToolUse Classification:** Drop-in self-hosted replacement for TypeSafe's jev System One API backed by GLiFormer (400M) and local LM Studio Qwen escalation.
  - **TOGAF & Scrum Squad Skill Synthesis:** Transforms technical books into umbrella-and-vertical agent skills supporting a six-role enterprise engineering squad.
- **Tech Stack:** Python, uv, GLiFormer (400M), LM Studio (Qwen), PreToolUse Hooks
- **Applied Standards:** Deterministic Sandwich, Air-Gapped / On-Prem AI
- **Private Enterprise Components:** `book-to-skill` *(Private)*, `book-skills` *(Private)*
- **Proof & Verification:**
  - [Quickstart — Jeff study fork (upstream quickstart)](https://github.com/COPUR/jeff#readme): Study fork of logan-markewich/jeff; not a COPUR product. README covers the self-hosted GLiFormer / PreToolUse setup.

## Domain 2: Agentic Open Finance (BaaS) & Regulated Core Banking

> Combines Temporal-orchestrated Open Finance agent layers (FAPI2 PKCE/JARM/JWE, RFC 8594 Sunset, Developer Sandbox, OTel/Grafana), Camunda 8.10 instant payment orchestration, modular core banking/Islamic finance, and cloud API governance.

### Suite 3: OPF — Agentive Open Finance (BaaS) Platform
- **Maturity Tier:** `Public Reference Baseline`
- **Sponsor / Governance Scope:** Agentive Open Finance & BaaS Initiative
- **Target Market:** Open Finance / BaaS Platforms, Incumbent Core Banks
- **Business Problem Solved:** Replaces brittle static adapters and rigid state machines with durable stateful intent workflows, low-latency SLM routing, FAPI2-grade security, and semantic cache inference bypass.
- **Value Proposition:** Acts as an Agentive Translation Layer bridging Open Finance channels and legacy core-banking constraints via Temporal-orchestrated agents, Model Cascades, pgvector semantic caching, FAPI2 PKCE/JARM/JWE, RFC 8594 Sunset, and OTel observability.
- **Enterprise Capabilities:**
  - **Temporal Durable AI Workflows & Java 26 Baseline:** Long-running, stateful intent orchestration across V2 public reference and V3/V4 regulated enterprise baselines hardened on Java 26 JVM.
  - **Model Cascades (MoE) & pgvector Semantic Caching:** Routes simple requests to fast SLMs and uses vector intent embeddings to bypass redundant foundation-model inference.
  - **9-Pillar API Conformance (FAPI2, RFC 8594, OTel):** Wave 2–3 conformance delivering FAPI2 PKCE/JARM/JWE crypto, RFC 8594 Sunset/Deprecation filters, Developer Portal Sandbox, and OTel/Grafana telemetry.
- **Tech Stack:** Temporal.io, pgvector, Model Cascades (MoE), Java 26, FAPI2 / DPoP, OpenTelemetry / Grafana, RFC 8594 Sunset, PostgreSQL
- **Applied Standards:** Deterministic Sandwich, Zero-Trust & Residency, Air-Gapped / On-Prem AI
- **Canonical Public Repositories:** [`OPF-Agentive-Platform`](https://github.com/COPUR/OPF-Agentive-Platform) · [`OPF_Agentive_Platform_V4`](https://github.com/COPUR/OPF_Agentive_Platform_V4)
- **Private Enterprise Components:** `OPF-Agentive-Platform-V3` *(Private)*
- **Proof & Verification:**
  - [Contracts & Spec — OPF V2 Master Codex & C4 Context](https://github.com/COPUR/OPF-Agentive-Platform#readme): Public OPF architecture walkthrough, Temporal orchestration, and Model Cascades.
  - [C4 Architecture Brief — OPF Architecture & Semantic Cache Brief](./briefs/suite-03-opf-architecture.md): Summary of V2 public vs V3/V4 private Open Finance capabilities.

### Suite 4: Instant Payment Exception & BPO Orchestrator
- **Maturity Tier:** `Runnable K8s / CLI Demo`
- **Sponsor / Governance Scope:** Regulated Payment Operations Orchestration
- **Target Market:** Tier-1 Banks, PSPs, TR BKM FAST Operations
- **Business Problem Solved:** Eliminates manual handling of ambiguous instant payment exceptions (PDNG) while guaranteeing instructions are never re-submitted to the scheme.
- **Value Proposition:** Turnkey Camunda 8.10 BPMN/DMN orchestration for instant payment exceptions featuring PII-free workflow state, idempotent ledger capture, and per-provider OIDC audience isolation.
- **Enterprise Capabilities:**
  - **Zero-PII OutputVariables Guardrail:** Runtime guardrail rejects monetary amounts, IBANs, and personal data from entering Camunda process variables.
  - **Per-Provider Keycloak OIDC & Pod Security:** Enforces dedicated audience tokens per downstream provider, restricted Pod Security, default-deny NetworkPolicy, and one-command K8s install.
- **Tech Stack:** Camunda 8.10, Java 26, Gradle, Keycloak 26.7, Kubernetes / Helm, PostgreSQL 17.6
- **Applied Standards:** Contract-First Governance, Zero-Trust & Residency
- **Canonical Public Repositories:** [`demo-camunda-k8s`](https://github.com/COPUR/demo-camunda-k8s) · [`neo-fintechbankx-bpo-process-orchestration`](https://github.com/COPUR/neo-fintechbankx-bpo-process-orchestration)
- **Proof & Verification:**
  - [Quickstart — One-Command Kubernetes Install & UML](https://github.com/COPUR/demo-camunda-k8s#h%C4%B1zl%C4%B1-ba%C5%9Flang%C4%B1%C3%A7): Runnable Camunda 8.10 + Keycloak + Java 26 hexagonal worker demo via ./install.sh.

### Suite 5: FinTechBankX Core Lending, Ledger, KYC & MasruFi
- **Maturity Tier:** `Public Reference Baseline`
- **Sponsor / Governance Scope:** Core Banking, Lending & Islamic Finance
- **Target Market:** Retail, Corporate & Islamic Participation Banks
- **Business Problem Solved:** Replaces monolithic core banking modules with bounded-context microservices and auditable Islamic finance domain engines (Istisna, Ijarah, Qard Hassan).
- **Value Proposition:** Domain-driven banking core unifying loan lifecycle management, double-entry accounts/ledger, customer KYC profiles, and Sharia-compliant financing models (MasruFi).
- **Enterprise Capabilities:**
  - **Bounded-Context Core Isolation:** Separates Loan Lifecycle, Accounts/Ledger, and KYC Core into independent, contract-governed services.
  - **MasruFi Sharia Finance Engine (Private Baseline):** Encodes Istisna, Ijarah, and Qard Hassan contracts with crypto-banking primitives via DDD and Hexagonal Architecture.
- **Tech Stack:** Java, Spring Boot, MongoDB, PostgreSQL, DDD / Hexagonal
- **Applied Standards:** Contract-First Governance, Zero-Trust & Residency
- **Canonical Public Repositories:** [`fintechbankx-lendingpayments-loan-lifecycle-core`](https://github.com/COPUR/fintechbankx-lendingpayments-loan-lifecycle-core) · [`neo-fintechbankx-corebanking-accounts-ledger-service`](https://github.com/COPUR/neo-fintechbankx-corebanking-accounts-ledger-service) · [`fintechbankx-customer-profile-kyc-core`](https://github.com/COPUR/fintechbankx-customer-profile-kyc-core) · [`enterprise-loan-management-system`](https://github.com/COPUR/enterprise-loan-management-system) · [`MasruFi_Framework`](https://github.com/COPUR/MasruFi_Framework)
- **Proof & Verification:**
  - [Contracts & Spec — Loan Lifecycle Core Repository](https://github.com/COPUR/fintechbankx-lendingpayments-loan-lifecycle-core): Public core lending bounded-context microservice.
  - [C4 Architecture Brief — FinTechBankX Core & MasruFi Brief](./briefs/suite-05-masrufi-domain-model.md): Redacted domain summary covering MasruFi_Framework (PRIVATE) Islamic finance models.

### Suite 6: FinTechBankX Cloud Platform, IaC & API Governance
- **Maturity Tier:** `Public Reference Baseline`
- **Sponsor / Governance Scope:** Enterprise Platform & API Governance Guild
- **Target Market:** Platform Engineering Teams, API Governance Guilds
- **Business Problem Solved:** Standardizes infrastructure provisioning, security posture, event schemas, and architectural decision runbooks across dozens of banking microservices.
- **Value Proposition:** Multi-wave cloud platform backbone delivering Keycloak/LDAP IAM, Terraform IaC modules, CI/CD templates, Service Mesh security, Kafka event streaming, ADR runbooks, and OpenAPI/AsyncAPI/Schema catalogs.
- **Enterprise Capabilities:**
  - **Centralized Contract & Schema Governance:** Dedicated OpenAPI, AsyncAPI, and Schema Registry catalogs paired with Architecture Board ADR runbooks.
  - **Zero-Trust Infrastructure & Event Backbone:** Reusable Terraform modules, CI/CD templates, Service Mesh policies, Keycloak/LDAP IAM, and Kafka streaming infrastructure.
- **Tech Stack:** Terraform, Kubernetes, Keycloak / LDAP, Service Mesh, Kafka, OpenAPI / AsyncAPI
- **Applied Standards:** Contract-First Governance, Zero-Trust & Residency
- **Canonical Public Repositories:** [`fintechbankx-platform-identity-iam-keycloak-ldap`](https://github.com/COPUR/fintechbankx-platform-identity-iam-keycloak-ldap) · [`fintechbankx-platform-delivery-iac-terraform-modules`](https://github.com/COPUR/fintechbankx-platform-delivery-iac-terraform-modules) · [`fintechbankx-platform-delivery-iac-cicd-templates`](https://github.com/COPUR/fintechbankx-platform-delivery-iac-cicd-templates) · [`fintechbankx-platform-mesh-security-service-mesh`](https://github.com/COPUR/fintechbankx-platform-mesh-security-service-mesh) · [`fintechbankx-platform-event-streaming-kafka`](https://github.com/COPUR/fintechbankx-platform-event-streaming-kafka) · [`fintechbankx-governance-api-contracts-openapi-catalog`](https://github.com/COPUR/fintechbankx-governance-api-contracts-openapi-catalog) · [`fintechbankx-governance-api-contracts-asyncapi-catalog`](https://github.com/COPUR/fintechbankx-governance-api-contracts-asyncapi-catalog) · [`fintechbankx-governance-api-contracts-schema-registry`](https://github.com/COPUR/fintechbankx-governance-api-contracts-schema-registry) · [`fintechbankx-governance-architecture-enablement-adr-runbooks`](https://github.com/COPUR/fintechbankx-governance-architecture-enablement-adr-runbooks)
- **Private Enterprise Components:** `fintechbankx-platform-observability-sre-operations` *(Private)*
- **Proof & Verification:**
  - [Contracts & Spec — OpenAPI Governance Catalog](https://github.com/COPUR/fintechbankx-governance-api-contracts-openapi-catalog): Centralized OpenAPI contracts paired with AsyncAPI, Schema Registry, and ADR runbooks.

## Domain 3: EV Mobility — Consent Authority, Wallet & Telemetry

> Separately sponsored 20-repo Plug & Charge (PnC) regulator consent authority (Suite 7) and stakeholder wallet/commerce/loyalty/invoicing platform (Suite 8) on Türkiye dual-region K8s, alongside automotive CAN/telemetry engineering (Suite 9).
> **Boundary Rule:** Suite 7 (Centralized Regulator) and Suite 8 (Fintech/CPO Stakeholders) are independent, separately sponsored initiatives.

### Suite 7: Consent EV PnC — Centralized Regulator Consent Authority
- **Maturity Tier:** `Contract-First Ecosystem`
- **Sponsor / Governance Scope:** Sponsor: Centralized Regulator (Government / Neutral Trust Anchor)
- **Governance Boundary:** Neutral regulator-sponsored consent authority (6 repos); strictly independent from Stakeholder Wallet PnC EV (Suite 8).
- **Target Market:** Centralized Regulator, Government / Neutral Trust Anchor
- **Business Problem Solved:** Establishes a single, vendor-neutral consent trust anchor across EV roaming participants governed by verifiable contracts and KVKK Art. 9 safeguards.
- **Value Proposition:** Regulator-sponsored neutral Plug & Charge consent authority (6 repos) managing consent catalogues, notices, grants, WORM receipts, TR-05 fail-closed cross-border safeguards (RC-SFG-001..003), and <=15 min revocation propagation on Türkiye dual-region K8s.
- **Enterprise Capabilities:**
  - **Single-Source Contracts & Apicurio BACKWARD_TRANSITIVE:** OpenAPI, AsyncAPI, JSON Schema, and Apicurio BACKWARD_TRANSITIVE Avro schemas enforced by EV_PnC_Consent_testkit (31/31 RC-* conformance).
  - **TR-05 Fail-Closed Roaming PDP & WORM Audit:** Provisional engineering sign-off enforcing RC-SFG-001..003 cross-border safeguards in EV_PnC_Consent_decision with 400-day Türkiye WORM receipts.
  - **Private Consent IaC & Dual-Region DR (ADR-0020):** Redacted EV_PnC_Consent_infra targets Türkiye dual-region Managed K8s (tr-istanbul-1 + tr-ankara-1) with Strimzi Kafka 4.x KRaft and RPO <= 5 min.
- **Tech Stack:** OpenAPI / AsyncAPI, Apicurio Avro, Java 26 / Boot 4, Kafka 4.x KRaft, Türkiye Dual-Region K8s, TR-05 / RC-SFG
- **Applied Standards:** Contract-First Governance, Zero-Trust & Residency
- **Canonical Public Repositories:** [`EV_PnC_Consent_contracts`](https://github.com/COPUR/EV_PnC_Consent_contracts) · [`EV_PnC_Consent_registry`](https://github.com/COPUR/EV_PnC_Consent_registry) · [`EV_PnC_Consent_decision`](https://github.com/COPUR/EV_PnC_Consent_decision) · [`EV_PnC_Consent_testkit`](https://github.com/COPUR/EV_PnC_Consent_testkit) · [`EV_PnC_Consent_docs`](https://github.com/COPUR/EV_PnC_Consent_docs) · [`EV_PnC_Consent_infra`](https://github.com/COPUR/EV_PnC_Consent_infra)
- **Proof & Verification:**
  - [Contracts & Spec — Regulator Consent OpenAPI/AsyncAPI/Avro SSOT](https://github.com/COPUR/EV_PnC_Consent_contracts#readme): Authoritative interface contracts and Apicurio BACKWARD_TRANSITIVE Avro schemas for Consent EV PnC.
  - [Testkit / Simulator — Regulator Consent Conformance Testkit (31/31 RC-*)](https://github.com/COPUR/EV_PnC_Consent_testkit): Consumer-driven contract testkit verifying consent registry and RC-SFG conformance.
  - [ADR / Benchmark — TR-05 Cross-Border Safeguards Sign-Off](https://github.com/COPUR/EV_PnC_Consent_docs/blob/main/compliance/tr-05-governance-signoff-record.md): Provisional engineering sign-off enforcing fail-closed RC-SFG-001..003 cross-border PDP controls.
  - [C4 Architecture Brief — Consent Authority & TR-05 C4 Brief](./briefs/suite-07-consent-ev-pnc.md): Redacted architecture overview of the 6-repo Regulator Consent Authority and private EV_PnC_Consent_infra.

### Suite 8: Wallet PnC EV — Fintech & CPO Wallet + Loyalty Platform
- **Maturity Tier:** `Contract-First Ecosystem`
- **Sponsor / Governance Scope:** Sponsor: Ecosystem Stakeholders (Fintechs, CPOs, eMSPs)
- **Governance Boundary:** Commercial stakeholder-sponsored wallet & commerce platform (14 EV_PNC_* repos + ElectricCarPayment); strictly separate from Suite 7.
- **Target Market:** Fintechs, Charge Point Operators (CPOs), eMSPs
- **Business Problem Solved:** Accelerates Fintech and CPO onboarding into Plug & Charge roaming, payment orchestration, loyalty, invoicing, and corridor route planning on Türkiye dual-region K8s.
- **Value Proposition:** Stakeholder-sponsored Plug & Charge wallet & commerce platform (14 repos) uniting OCPI eMSP, hub gateway, telemetry, Go 1.27 layered-DAG DP route planner, and Java 26 + Boot 4.1.2 payments, loyalty, and GİB e-Fatura invoicing sagas under 9-Pillar Sync/Async governance.
- **Enterprise Capabilities:**
  - **Hub Contracts, OCPI eMSP & 9-Pillar Sync/Async:** Decouples EV_PNC_hub-contracts and EV_PNC_ocpi-model from hub-gateway and ocpi-emsp, aligned to 9-Pillar blueprint, RFC 8594 Sunset, and Apicurio BACKWARD_TRANSITIVE.
  - **Wave 2 Commercial Services (ADR-0012 rev 0.4, X-12):** Adds Go 1.27 layered-DAG DP planner (EV_PNC_planner) plus Java 26 + Spring Boot 4.1.2 zero-Kotlin sagas for payments, min-heap loyalty, and GİB invoicing.
  - **ADR-0020 Dual-Region Hosting, TR-17 Egress & Simulator:** Türkiye dual-region K8s (tr-istanbul-1 + tr-ankara-1), Strimzi Kafka 4.x KRaft, TR-17 static egress onboarding (EV_PNC_infra PRIVATE), and end-to-end simulator.
- **Tech Stack:** Java 26 / Boot 4.1.2, Go 1.27, OCPI 2.3 / Hub Gateway, Kafka 4.x KRaft, RFC 8594 / OTel, ADR-0020 K8s, Terraform / Helm
- **Applied Standards:** Contract-First Governance, Zero-Trust & Residency
- **Canonical Public Repositories:** [`EV_PNC_hub-gateway`](https://github.com/COPUR/EV_PNC_hub-gateway) · [`EV_PNC_hub-contracts`](https://github.com/COPUR/EV_PNC_hub-contracts) · [`EV_PNC_ocpi-emsp`](https://github.com/COPUR/EV_PNC_ocpi-emsp) · [`EV_PNC_ocpi-model`](https://github.com/COPUR/EV_PNC_ocpi-model) · [`EV_PNC_telemetry`](https://github.com/COPUR/EV_PNC_telemetry) · [`EV_PNC_pilot-analytics`](https://github.com/COPUR/EV_PNC_pilot-analytics) · [`EV_PNC_simulator`](https://github.com/COPUR/EV_PNC_simulator) · [`EV_PNC_infra-modules`](https://github.com/COPUR/EV_PNC_infra-modules) · [`EV_PNC_docs`](https://github.com/COPUR/EV_PNC_docs) · [`EV_PNC_planner`](https://github.com/COPUR/EV_PNC_planner) · [`EV_PNC_payments`](https://github.com/COPUR/EV_PNC_payments) · [`EV_PNC_loyalty`](https://github.com/COPUR/EV_PNC_loyalty) · [`EV_PNC_invoicing`](https://github.com/COPUR/EV_PNC_invoicing)
- **Private Enterprise Components:** `EV_PNC_infra` *(Private)*, `ElectricCarPayment` *(Private)*
- **Proof & Verification:**
  - [Contracts & Spec — Wallet PnC Hub Contracts](https://github.com/COPUR/EV_PNC_hub-contracts): Public Fintech/CPO wallet hub contracts paired with OCPI eMSP adapters.
  - [Testkit / Simulator — Wallet PnC EV Simulator](https://github.com/COPUR/EV_PNC_simulator): Executable simulator for Fintech/CPO charging and roaming workflows.
  - [ADR / Benchmark — ADR-0020 Türkiye Dual-Region K8s Hosting](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0020-turkiye-dual-region-managed-k8s-hosting.md): Accepted P1-02 decision for tr-istanbul-1 + tr-ankara-1 Managed Kubernetes and Strimzi Kafka 4.x KRaft.
  - [Contracts & Spec — 9-Pillar Sync/Async API Blueprint](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/architecture/diagrams/nine-pillar-sync-async-blueprint.puml): PlantUML blueprint covering FAPI2/DPoP, RFC 8594 Sunset, Apicurio BACKWARD_TRANSITIVE Avro, and OTel.
  - [C4 Architecture Brief — Wallet PnC EV & Wave 2 C4 Brief](./briefs/suite-08-wallet-pnc-ev.md): Architecture brief spanning 14 EV_PNC_* repos (X-12 Wave 2 Go 1.27 & Java 26/Boot 4.1.2) and redacted private infra.

### Suite 9: EV Telemetry, CAN & Driver Companion
- **Maturity Tier:** `Public Reference Baseline`
- **Sponsor / Governance Scope:** Automotive R&D & Driver Experience
- **Governance Boundary:** Dedicated automotive CAN bus, bench testing, and driver companion suite; decoupled from D4 Serverless News & Observability.
- **Target Market:** Automotive R&D, Vehicle Diagnostics & EV Driver Companion Apps
- **Business Problem Solved:** Supports safe offline CAN frame testing, structured EV delivery inspection, and weather-aware Fleet Telemetry charging/route planning.
- **Value Proposition:** Combines public CAN bus exploration/FSD mod tooling, Pre-Delivery Inspection mobile workflows (PreFlight_PDI), offline bench CAN simulation, and Fleet Telemetry driver intelligence (EV Geek Stats).
- **Enterprise Capabilities:**
  - **Controlled Offline CAN Bench Simulation:** Separates public CAN mod tooling from private offline bench replay and TDD rewrite verification.
  - **Delivery Inspection & Official Fleet Telemetry:** Pairs PreFlight_PDI cross-platform mobile inspection with the EV Geek Stats official Tesla Fleet Telemetry design.
- **Tech Stack:** CAN Bus, Python / pytest, iOS & Android, Prisma, Tesla Fleet Telemetry
- **Applied Standards:** Deterministic Sandwich, Zero-Trust & Residency
- **Canonical Public Repositories:** [`PreFlight_PDI`](https://github.com/COPUR/PreFlight_PDI)
- **Private Enterprise Components:** `tesla-can-explorer-testing-only` *(Private)*
- **In-Design / Roadmap Concepts:** `EV Geek Stats` *(IN_DESIGN)*
- **Proof & Verification:**
  - [Quickstart — PreFlight_PDI Mobile App README](https://github.com/COPUR/PreFlight_PDI#readme): Public Tesla Delivery Companion mobile app complementing CAN tools.

## Domain 4: Serverless Content & Operational Intelligence

> ADR-governed multi-tenant Go/AWS Serverless platform, local-first Node.js 20+ agents, and an independently deployable Prisma/Docker dashboard microservice.
> **Boundary Rule:** Separated from D3_EV_MOBILITY to keep clean domain boundaries between automotive R&D and multi-tenant serverless SaaS.

### Suite 10: Multi-Tenant Serverless News & Observability Platform
- **Maturity Tier:** `Governed Private Enterprise Baseline`
- **Sponsor / Governance Scope:** Multi-Tenant Serverless SaaS Platform
- **Target Market:** Digital Publishing Platforms, Event-Driven SaaS Engineering Teams
- **Business Problem Solved:** Guarantees multi-tenant isolation and idempotent workflow execution across serverless content pipelines while keeping the dashboard microservice independently deployable.
- **Value Proposition:** ADR-governed Go/AWS Serverless multi-tenant news workflow engine with idempotent replay guards, paired with Node.js 20+ local-first agents and a public standalone Prisma/Docker dashboard microservice.
- **Enterprise Capabilities:**
  - **ADR-Governed Idempotent Serverless Workflows:** Enforces tenant scope checks and idempotency-key replay validation in Go/AWS Serverless handlers.
  - **Decoupled Dashboard Microservice:** Exposes dashboard-service (Node.js, Prisma, Docker) as a public standalone repository decoupled from private ingestion agents.
- **Tech Stack:** Go, AWS Serverless, Node.js 20+, TypeScript, Prisma, Docker
- **Applied Standards:** Deterministic Sandwich, Contract-First Governance, Zero-Trust & Residency
- **Canonical Public Repositories:** [`dashboard-service`](https://github.com/COPUR/dashboard-service)
- **Private Enterprise Components:** `daily-ev-news-serverless-go` *(Private)*, `daily-ev-news-agent` *(Private)*, `daily-news-agent` *(Private)*
- **Proof & Verification:**
  - [Contracts & Spec — Dashboard Microservice Repository](https://github.com/COPUR/dashboard-service#readme): Public standalone Prisma/Docker dashboard microservice for the news platform.
  - [C4 Architecture Brief — Serverless Multi-Tenant C4 Brief](./briefs/suite-10-serverless-c4.md): Redacted architecture overview of Go/AWS Serverless workflows and idempotency guards.

## Contributions / forks I study

These are public forks of other authors' or foundations' repositories. I keep them for study and reference. They are **not** COPUR product suites.

- [`ai-governance-framework`](https://github.com/COPUR/ai-governance-framework) — fork of [finos/ai-governance-framework](https://github.com/finos/ai-governance-framework). Governance framework for onboarding, building, and operating compliant AI solutions in financial services.
- [`architecture-as-code`](https://github.com/COPUR/architecture-as-code) — fork of [finos/architecture-as-code](https://github.com/finos/architecture-as-code). Version-controlled, machine-readable software architecture models and governance automation.
- [`common-cloud-controls`](https://github.com/COPUR/common-cloud-controls) — fork of [finos/common-cloud-controls](https://github.com/finos/common-cloud-controls). Financial-sector cloud control mappings and regulatory baseline definitions.
- [`ai-agent-protocols`](https://github.com/COPUR/ai-agent-protocols) — fork of [glaforge/ai-agent-protocols](https://github.com/glaforge/ai-agent-protocols). Hands-on demonstrations of Google ADK, MCP, A2A, ACP, Quarkus, and LangChain4j interoperability.
- [`jeff`](https://github.com/COPUR/jeff) — fork of [logan-markewich/jeff](https://github.com/logan-markewich/jeff). Drop-in self-hosted implementation of TypeSafe's jev System One API powered by GLiFormer (400M) and local Qwen escalation.
- [`camunda8-banking-poc`](https://github.com/COPUR/camunda8-banking-poc) — fork of [cherro0125/camunda8-banking-poc](https://github.com/cherro0125/camunda8-banking-poc). Banking process orchestration proof-of-concept on Camunda 8.
- [`tesla-can-mod`](https://github.com/COPUR/tesla-can-mod) — fork of [tuncasoftbildik/tesla-can-mod](https://github.com/tuncasoftbildik/tesla-can-mod). Public CAN bus exploration and message decoding tooling.
- [`tesla-fsd-can-mod`](https://github.com/COPUR/tesla-fsd-can-mod) — fork of [jvanakker/tesla-fsd-can-mod](https://github.com/jvanakker/tesla-fsd-can-mod). Public FSD CAN analysis module.
- [`tesla-open-can-mod`](https://github.com/COPUR/tesla-open-can-mod) — fork of [1-v-1/tesla-open-can-mod](https://github.com/1-v-1/tesla-open-can-mod). Open CAN signal definitions and tooling.

---

## Enterprise Engineering Standards Matrix

| Order | Pillar | Implementation Standard |
|---|---|---|
| 1 | **Deterministic Sandwich** | Agent = Model + Harness — LLMs produce schema-validated JSON only; deterministic Java 26 / Spring Boot 4 & TypeScript / Go harnesses execute all side effects |
| 2 | **Contract-First Governance** | Single-source OpenAPI, AsyncAPI, JSON Schema & Apicurio BACKWARD_TRANSITIVE Avro registries with RFC 8594 Sunset headers and consumer-driven contract tests |
| 3 | **Zero-Trust & Residency** | Per-provider FAPI2/DPoP/PKCE+JARM/JWE scoping, restricted K8s Pod Security, KVKK Türkiye dual-region residency, WORM receipts, and standardized repo hygiene |
| 4 | **Air-Gapped / On-Prem AI** | Local SLM/LLM inference and policy gating (GLiFormer, local Qwen, pgvector semantic caching) with zero external egress |
