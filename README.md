# Ali Çopur (`@COPUR`)

**Enterprise Software Architect & Product Engineering Leader**

I design and build governed enterprise platforms across agentic architecture, Open Finance (BaaS), regulated lending, and EV roaming. Work is contract-first, harness-deterministic (agents emit schema-validated JSON; Java, TypeScript, or Go executes side effects), and bounded by zero-trust and data-residency controls.

- **Interactive Showcase:** [https://copur.github.io/](https://copur.github.io/)
- **Full Product & Architecture Catalog:** [PROJECTS.md](./PROJECTS.md)
- **TOGAF ADM BDAT Specification & Backlog:** [TOGAF_ADM_PLAN.md](./TOGAF_ADM_PLAN.md) · [BACKLOG.md](./BACKLOG.md)
- **Discussions & Contact:** [GitHub Discussions](https://github.com/COPUR/COPUR/discussions)

> Some public repositories are brownfield reference baselines. They document real architecture and contracts; they are not always drop-in runnable in a fresh environment.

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

## Enterprise Product Suites (4 Executive Domains · 10 Canonical Suites)

### 1. Agentic AI-Driven Enterprise Architecture & Governance
*Target: Tier-1 Financial Institutions, Enterprise Architecture Boards, Regulated Engineering Organizations*

#### Suite 1: Agentive Enterprise Architecture, Governance & Cloud Controls
- **Maturity Tier:** `Governed Private Enterprise Baseline` · **Sponsor / Scope:** Enterprise Architecture & AI Governance
- **Product Value:** Autonomous TOGAF ADM & BDAT multi-agent architecture platforms (Java 26 JVM baseline) where governance and domain developer agents emit schema/Zod-validated JSON inside deterministic Java/TypeScript harnesses.
- **The Deterministic Sandwich (Agent = Model + Harness):** LLMs produce only schema/Zod-validated JSON; deterministic Spring Boot or Node.js/TypeScript harnesses execute every side effect.
- **Zero-Trust Agentic Gateway & FAPI2 Standards:** DPoP-authenticated agent gateway, FAPI2 security controls, streaming DLP via Security SLMs, W3C Trace Context, and public AI governance/protocol baselines (ADK, MCP, A2A).
- **Portfolio Governance & Supply-Chain Hygiene (47/47 Repos):** 47/47 governed COPUR/* repositories standardized with delete_branch_on_merge, allow_squash_merge, Dependabot vulnerability alerts & automated security fixes, and artifact guardrails.
- **Public Repositories:** [`AGAP — Agentic Architecture Platform`](https://github.com/COPUR/AGAP-Agentic-Architecture-Platform)
- **Cross-Referenced Public Modules:** [`fintechbankx-governance-architecture-enablement-adr-runbooks`](https://github.com/COPUR/fintechbankx-governance-architecture-enablement-adr-runbooks) *(Cross-Ref: Suite 6)*
- **Private Enterprise Repositories (No Public Link):** `EA-Agentive-Platform-v3`, `X_Bank-Agentive-Architecture-Framework`, `AgentiveArchitectureFW_v3`, `redbank-agentive-framework`, `redbank-agentive-enterprise-architecture`, `fintechbankx-governance-architecture-enablement-enterprise-architecture`
- **Verifiable Proof & Briefs:** [Contracts & Spec: AGAP Architecture Pack](https://github.com/COPUR/AGAP-Agentic-Architecture-Platform#readme) · [C4 Architecture Brief: Deterministic Sandwich C4 Brief](./briefs/suite-01-agentive-ea.md)

#### Suite 2: Jeff & Book-to-Skill — On-Prem AI Tool-Call Firewall & Knowledge Synthesis
- **Maturity Tier:** `Runnable K8s / CLI Demo` · **Sponsor / Scope:** On-Premise AI Control Plane & Knowledge Engineering
- **Product Value:** Self-hosted AI tool-call firewall (Jeff) gating coding-agent PreToolUse hooks on-prem via GLiFormer (400M) + local Qwen escalation, paired with automated book-to-skill synthesis.
- **Zero-Egress PreToolUse Classification:** Drop-in self-hosted replacement for TypeSafe's jev System One API backed by GLiFormer (400M) and local LM Studio Qwen escalation.
- **TOGAF & Scrum Squad Skill Synthesis:** Transforms technical books into umbrella-and-vertical agent skills supporting a six-role enterprise engineering squad.
- **Private Enterprise Repositories (No Public Link):** `book-to-skill`, `book-skills`
- **Verifiable Proof & Briefs:** [Quickstart: Jeff study fork (upstream quickstart)](https://github.com/COPUR/jeff#readme)

---

### 2. Agentic Open Finance (BaaS) & Regulated Core Banking
*Target: Open Finance Ecosystems, Tier-1 Banks, PSPs, Digital & Islamic Banks*

#### Suite 3: OPF — Agentive Open Finance (BaaS) Platform
- **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Agentive Open Finance & BaaS Initiative
- **Product Value:** Acts as an Agentive Translation Layer bridging Open Finance channels and legacy core-banking constraints via Temporal-orchestrated agents, Model Cascades, pgvector semantic caching, FAPI2 PKCE/JARM/JWE, RFC 8594 Sunset, and OTel observability.
- **Temporal Durable AI Workflows & Java 26 Baseline:** Long-running, stateful intent orchestration across V2 public reference and V3/V4 regulated enterprise baselines hardened on Java 26 JVM.
- **Model Cascades (MoE) & pgvector Semantic Caching:** Routes simple requests to fast SLMs and uses vector intent embeddings to bypass redundant foundation-model inference.
- **9-Pillar API Conformance (FAPI2, RFC 8594, OTel):** Wave 2–3 conformance delivering FAPI2 PKCE/JARM/JWE crypto, RFC 8594 Sunset/Deprecation filters, Developer Portal Sandbox, and OTel/Grafana telemetry.
- **Public Repositories:** [`OPF-Agentive-Platform`](https://github.com/COPUR/OPF-Agentive-Platform) · [`OPF_Agentive_Platform_V4`](https://github.com/COPUR/OPF_Agentive_Platform_V4)
- **Private Enterprise Repositories (No Public Link):** `OPF-Agentive-Platform-V3`
- **Verifiable Proof & Briefs:** [Contracts & Spec: OPF V2 Master Codex & C4 Context](https://github.com/COPUR/OPF-Agentive-Platform#readme) · [C4 Architecture Brief: OPF Architecture & Semantic Cache Brief](./briefs/suite-03-opf-architecture.md)

#### Suite 4: Instant Payment Exception & BPO Orchestrator
- **Maturity Tier:** `Runnable K8s / CLI Demo` · **Sponsor / Scope:** Regulated Payment Operations Orchestration
- **Product Value:** Turnkey Camunda 8.10 BPMN/DMN orchestration for instant payment exceptions featuring PII-free workflow state, idempotent ledger capture, and per-provider OIDC audience isolation.
- **Zero-PII OutputVariables Guardrail:** Runtime guardrail rejects monetary amounts, IBANs, and personal data from entering Camunda process variables.
- **Per-Provider Keycloak OIDC & Pod Security:** Enforces dedicated audience tokens per downstream provider, restricted Pod Security, default-deny NetworkPolicy, and one-command K8s install.
- **Public Repositories:** [`demo-camunda-k8s`](https://github.com/COPUR/demo-camunda-k8s) · [`neo-fintechbankx-bpo-process-orchestration`](https://github.com/COPUR/neo-fintechbankx-bpo-process-orchestration)
- **Verifiable Proof & Briefs:** [Quickstart: One-Command Kubernetes Install & UML](https://github.com/COPUR/demo-camunda-k8s#h%C4%B1zl%C4%B1-ba%C5%9Flang%C4%B1%C3%A7)

#### Suite 5: FinTechBankX Core Lending, Ledger, KYC & MasruFi
- **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Core Banking, Lending & Islamic Finance
- **Product Value:** Domain-driven banking core unifying loan lifecycle management, double-entry accounts/ledger, customer KYC profiles, and Sharia-compliant financing models (MasruFi).
- **Bounded-Context Core Isolation:** Separates Loan Lifecycle, Accounts/Ledger, and KYC Core into independent, contract-governed services.
- **MasruFi Sharia Finance Engine (Private Baseline):** Encodes Istisna, Ijarah, and Qard Hassan contracts with crypto-banking primitives via DDD and Hexagonal Architecture.
- **Public Repositories:** [`fintechbankx-lendingpayments-loan-lifecycle-core`](https://github.com/COPUR/fintechbankx-lendingpayments-loan-lifecycle-core) · [`neo-fintechbankx-corebanking-accounts-ledger-service`](https://github.com/COPUR/neo-fintechbankx-corebanking-accounts-ledger-service) · [`fintechbankx-customer-profile-kyc-core`](https://github.com/COPUR/fintechbankx-customer-profile-kyc-core) · [`enterprise-loan-management-system`](https://github.com/COPUR/enterprise-loan-management-system) · [`MasruFi_Framework`](https://github.com/COPUR/MasruFi_Framework)
- **Verifiable Proof & Briefs:** [Contracts & Spec: Loan Lifecycle Core Repository](https://github.com/COPUR/fintechbankx-lendingpayments-loan-lifecycle-core) · [C4 Architecture Brief: FinTechBankX Core & MasruFi Brief](./briefs/suite-05-masrufi-domain-model.md)

#### Suite 6: FinTechBankX Cloud Platform, IaC & API Governance
- **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Enterprise Platform & API Governance Guild
- **Product Value:** Multi-wave cloud platform backbone delivering Keycloak/LDAP IAM, Terraform IaC modules, CI/CD templates, Service Mesh security, Kafka event streaming, ADR runbooks, and OpenAPI/AsyncAPI/Schema catalogs.
- **Centralized Contract & Schema Governance:** Dedicated OpenAPI, AsyncAPI, and Schema Registry catalogs paired with Architecture Board ADR runbooks.
- **Zero-Trust Infrastructure & Event Backbone:** Reusable Terraform modules, CI/CD templates, Service Mesh policies, Keycloak/LDAP IAM, and Kafka streaming infrastructure.
- **Public Repositories:** [`fintechbankx-platform-identity-iam-keycloak-ldap`](https://github.com/COPUR/fintechbankx-platform-identity-iam-keycloak-ldap) · [`fintechbankx-platform-delivery-iac-terraform-modules`](https://github.com/COPUR/fintechbankx-platform-delivery-iac-terraform-modules) · [`fintechbankx-platform-delivery-iac-cicd-templates`](https://github.com/COPUR/fintechbankx-platform-delivery-iac-cicd-templates) · [`fintechbankx-platform-mesh-security-service-mesh`](https://github.com/COPUR/fintechbankx-platform-mesh-security-service-mesh) · [`fintechbankx-platform-event-streaming-kafka`](https://github.com/COPUR/fintechbankx-platform-event-streaming-kafka) · [`fintechbankx-governance-api-contracts-openapi-catalog`](https://github.com/COPUR/fintechbankx-governance-api-contracts-openapi-catalog) · [`fintechbankx-governance-api-contracts-asyncapi-catalog`](https://github.com/COPUR/fintechbankx-governance-api-contracts-asyncapi-catalog) · [`fintechbankx-governance-api-contracts-schema-registry`](https://github.com/COPUR/fintechbankx-governance-api-contracts-schema-registry) · [`fintechbankx-governance-architecture-enablement-adr-runbooks`](https://github.com/COPUR/fintechbankx-governance-architecture-enablement-adr-runbooks)
- **Private Enterprise Repositories (No Public Link):** `fintechbankx-platform-observability-sre-operations`
- **Verifiable Proof & Briefs:** [Contracts & Spec: OpenAPI Governance Catalog](https://github.com/COPUR/fintechbankx-governance-api-contracts-openapi-catalog)

---

### 3. EV Mobility — Consent Authority, Wallet & Telemetry
*Target: Centralized Regulators, Fintechs, CPOs, eMSPs, Automotive R&D & Driver Experience*
> Suite 7 (Centralized Regulator) and Suite 8 (Fintech/CPO Stakeholders) are independent, separately sponsored initiatives.

#### Suite 7: Consent EV PnC — Centralized Regulator Consent Authority
- **Maturity Tier:** `Contract-First Ecosystem` · **Sponsor / Scope:** Sponsor: Centralized Regulator (Government / Neutral Trust Anchor)
- **Product Value:** Regulator-sponsored neutral Plug & Charge consent authority (6 repos) managing consent catalogues, notices, grants, WORM receipts, TR-05 fail-closed cross-border safeguards (RC-SFG-001..003), and <=15 min revocation propagation on Türkiye dual-region K8s.
- **Single-Source Contracts & Apicurio BACKWARD_TRANSITIVE:** OpenAPI, AsyncAPI, JSON Schema, and Apicurio BACKWARD_TRANSITIVE Avro schemas enforced by EV_PnC_Consent_testkit (31/31 RC-* conformance).
- **TR-05 Fail-Closed Roaming PDP & WORM Audit:** Provisional engineering sign-off enforcing RC-SFG-001..003 cross-border safeguards in EV_PnC_Consent_decision with 400-day Türkiye WORM receipts.
- **Private Consent IaC & Dual-Region DR (ADR-0020):** Redacted EV_PnC_Consent_infra targets Türkiye dual-region Managed K8s (tr-istanbul-1 + tr-ankara-1) with Strimzi Kafka 4.x KRaft and RPO <= 5 min.
- **Public Repositories:** [`EV_PnC_Consent_contracts`](https://github.com/COPUR/EV_PnC_Consent_contracts) · [`EV_PnC_Consent_registry`](https://github.com/COPUR/EV_PnC_Consent_registry) · [`EV_PnC_Consent_decision`](https://github.com/COPUR/EV_PnC_Consent_decision) · [`EV_PnC_Consent_testkit`](https://github.com/COPUR/EV_PnC_Consent_testkit) · [`EV_PnC_Consent_docs`](https://github.com/COPUR/EV_PnC_Consent_docs) · [`EV_PnC_Consent_infra`](https://github.com/COPUR/EV_PnC_Consent_infra)
- **Verifiable Proof & Briefs:** [Contracts & Spec: Regulator Consent OpenAPI/AsyncAPI/Avro SSOT](https://github.com/COPUR/EV_PnC_Consent_contracts#readme) · [Testkit / Simulator: Regulator Consent Conformance Testkit (31/31 RC-*)](https://github.com/COPUR/EV_PnC_Consent_testkit) · [ADR / Benchmark: TR-05 Cross-Border Safeguards Sign-Off](https://github.com/COPUR/EV_PnC_Consent_docs/blob/main/compliance/tr-05-governance-signoff-record.md) · [C4 Architecture Brief: Consent Authority & TR-05 C4 Brief](./briefs/suite-07-consent-ev-pnc.md)

#### Suite 8: Wallet PnC EV — Fintech & CPO Wallet + Loyalty Platform
- **Maturity Tier:** `Contract-First Ecosystem` · **Sponsor / Scope:** Sponsor: Ecosystem Stakeholders (Fintechs, CPOs, eMSPs)
- **Product Value:** Stakeholder-sponsored Plug & Charge wallet & commerce platform (14 repos) uniting OCPI eMSP, hub gateway, telemetry, Go 1.27 layered-DAG DP route planner, and Java 26 + Boot 4.1.2 payments, loyalty, and GİB e-Fatura invoicing sagas under 9-Pillar Sync/Async governance.
- **Hub Contracts, OCPI eMSP & 9-Pillar Sync/Async:** Decouples EV_PNC_hub-contracts and EV_PNC_ocpi-model from hub-gateway and ocpi-emsp, aligned to 9-Pillar blueprint, RFC 8594 Sunset, and Apicurio BACKWARD_TRANSITIVE.
- **Wave 2 Commercial Services (ADR-0012 rev 0.4, X-12):** Adds Go 1.27 layered-DAG DP planner (EV_PNC_planner) plus Java 26 + Spring Boot 4.1.2 zero-Kotlin sagas for payments, min-heap loyalty, and GİB invoicing.
- **ADR-0020 Dual-Region Hosting, TR-17 Egress & Simulator:** Türkiye dual-region K8s (tr-istanbul-1 + tr-ankara-1), Strimzi Kafka 4.x KRaft, TR-17 static egress onboarding (EV_PNC_infra PRIVATE), and end-to-end simulator.
- **Public Repositories:** [`EV_PNC_hub-gateway`](https://github.com/COPUR/EV_PNC_hub-gateway) · [`EV_PNC_hub-contracts`](https://github.com/COPUR/EV_PNC_hub-contracts) · [`EV_PNC_ocpi-emsp`](https://github.com/COPUR/EV_PNC_ocpi-emsp) · [`EV_PNC_ocpi-model`](https://github.com/COPUR/EV_PNC_ocpi-model) · [`EV_PNC_telemetry`](https://github.com/COPUR/EV_PNC_telemetry) · [`EV_PNC_pilot-analytics`](https://github.com/COPUR/EV_PNC_pilot-analytics) · [`EV_PNC_simulator`](https://github.com/COPUR/EV_PNC_simulator) · [`EV_PNC_infra-modules`](https://github.com/COPUR/EV_PNC_infra-modules) · [`EV_PNC_docs`](https://github.com/COPUR/EV_PNC_docs) · [`EV_PNC_planner`](https://github.com/COPUR/EV_PNC_planner) · [`EV_PNC_payments`](https://github.com/COPUR/EV_PNC_payments) · [`EV_PNC_loyalty`](https://github.com/COPUR/EV_PNC_loyalty) · [`EV_PNC_invoicing`](https://github.com/COPUR/EV_PNC_invoicing)
- **Private Enterprise Repositories (No Public Link):** `EV_PNC_infra`, `ElectricCarPayment`
- **Verifiable Proof & Briefs:** [Contracts & Spec: Wallet PnC Hub Contracts](https://github.com/COPUR/EV_PNC_hub-contracts) · [Testkit / Simulator: Wallet PnC EV Simulator](https://github.com/COPUR/EV_PNC_simulator) · [ADR / Benchmark: ADR-0020 Türkiye Dual-Region K8s Hosting](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0020-turkiye-dual-region-managed-k8s-hosting.md) · [Contracts & Spec: 9-Pillar Sync/Async API Blueprint](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/architecture/diagrams/nine-pillar-sync-async-blueprint.puml) · [C4 Architecture Brief: Wallet PnC EV & Wave 2 C4 Brief](./briefs/suite-08-wallet-pnc-ev.md)

#### Suite 9: EV Telemetry, CAN & Driver Companion
- **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Automotive R&D & Driver Experience
- **Product Value:** Combines public CAN bus exploration/FSD mod tooling, Pre-Delivery Inspection mobile workflows (PreFlight_PDI), offline bench CAN simulation, and Fleet Telemetry driver intelligence (EV Geek Stats).
- **Controlled Offline CAN Bench Simulation:** Separates public CAN mod tooling from private offline bench replay and TDD rewrite verification.
- **Delivery Inspection & Official Fleet Telemetry:** Pairs PreFlight_PDI cross-platform mobile inspection with the EV Geek Stats official Tesla Fleet Telemetry design.
- **Public Repositories:** [`PreFlight_PDI`](https://github.com/COPUR/PreFlight_PDI)
- **Private Enterprise Repositories (No Public Link):** `tesla-can-explorer-testing-only`
- **In Design / Roadmap:** `EV Geek Stats` (IN_DESIGN)
- **Verifiable Proof & Briefs:** [Quickstart: PreFlight_PDI Mobile App README](https://github.com/COPUR/PreFlight_PDI#readme)

---

### 4. Serverless Content & Operational Intelligence
*Target: Digital Media Platforms, Event-Driven SaaS Engineering Teams*
> Separated from D3_EV_MOBILITY to keep clean domain boundaries between automotive R&D and multi-tenant serverless SaaS.

#### Suite 10: Multi-Tenant Serverless News & Observability Platform
- **Maturity Tier:** `Governed Private Enterprise Baseline` · **Sponsor / Scope:** Multi-Tenant Serverless SaaS Platform
- **Product Value:** ADR-governed Go/AWS Serverless multi-tenant news workflow engine with idempotent replay guards, paired with Node.js 20+ local-first agents and a public standalone Prisma/Docker dashboard microservice.
- **ADR-Governed Idempotent Serverless Workflows:** Enforces tenant scope checks and idempotency-key replay validation in Go/AWS Serverless handlers.
- **Decoupled Dashboard Microservice:** Exposes dashboard-service (Node.js, Prisma, Docker) as a public standalone repository decoupled from private ingestion agents.
- **Public Repositories:** [`dashboard-service`](https://github.com/COPUR/dashboard-service)
- **Private Enterprise Repositories (No Public Link):** `daily-ev-news-serverless-go`, `daily-ev-news-agent`, `daily-news-agent`
- **Verifiable Proof & Briefs:** [Contracts & Spec: Dashboard Microservice Repository](https://github.com/COPUR/dashboard-service#readme) · [C4 Architecture Brief: Serverless Multi-Tenant C4 Brief](./briefs/suite-10-serverless-c4.md)

---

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

## Enterprise Engineering Standards Across All Products

| Pillar | Implementation Standard |
|---|---|
| **Deterministic Sandwich** | Agent = Model + Harness — LLMs produce schema-validated JSON only; deterministic Java 26 / Spring Boot 4 & TypeScript / Go harnesses execute all side effects |
| **Contract-First Governance** | Single-source OpenAPI, AsyncAPI, JSON Schema & Apicurio BACKWARD_TRANSITIVE Avro registries with RFC 8594 Sunset headers and consumer-driven contract tests |
| **Zero-Trust & Residency** | Per-provider FAPI2/DPoP/PKCE+JARM/JWE scoping, restricted K8s Pod Security, KVKK Türkiye dual-region residency, WORM receipts, and standardized repo hygiene |
| **Air-Gapped / On-Prem AI** | Local SLM/LLM inference and policy gating (GLiFormer, local Qwen, pgvector semantic caching) with zero external egress |

---

Generated deterministically from [`catalog/portfolio-catalog.json`](./catalog/portfolio-catalog.json) (revision 2026-12-07.1). See [PROJECTS.md](./PROJECTS.md) or visit [https://copur.github.io/](https://copur.github.io/).
