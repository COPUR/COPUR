# Ali Çopur (`@COPUR`)

**Enterprise Software Architect & Product Engineering Leader**

Building **enterprise-grade software products and platforms** across **Agentic AI-Driven Enterprise Architecture**, **Agentic Open Finance (BaaS)**, **Regulated Core Banking & Process Orchestration**, **EV Roaming & Mobility**, and **Multi-Tenant Serverless Intelligence**. Every suite is governed by a Single Source of Truth (SSOT), deterministic harnesses, contract-first interfaces, and zero-trust security boundaries.

- **Interactive Showcase:** [https://copur.github.io/](https://copur.github.io/)
- **Full Product & Architecture Catalog:** [PROJECTS.md](./PROJECTS.md)
- **TOGAF ADM BDAT Specification & Backlog:** [TOGAF_ADM_PLAN.md](./TOGAF_ADM_PLAN.md) · [BACKLOG.md](./BACKLOG.md)
- **Discussions & Contact:** [GitHub Discussions](https://github.com/COPUR/COPUR/discussions)

---

## Enterprise Product Suites (4 Executive Domains · 10 Canonical Suites)

### 1. Agentic AI-Driven Enterprise Architecture & Governance
*Target: Tier-1 Financial Institutions, Enterprise Architecture Boards, Regulated Engineering Organizations*

#### Suite 1: Agentive Enterprise Architecture, Governance & Cloud Controls
- **Maturity Tier:** `Governed Private Enterprise Baseline` · **Sponsor / Scope:** Enterprise Architecture & AI Governance
- **Product Value:** Autonomous TOGAF ADM & BDAT multi-agent architecture platforms (Java 26 JVM baseline) where governance and domain developer agents emit schema/Zod-validated JSON inside deterministic Java/TypeScript harnesses. Model output stays advisory until a person accepts the side effect.
- **The Deterministic Sandwich (Agent = Model + Harness):** LLMs produce only schema/Zod-validated JSON; deterministic Spring Boot or Node.js/TypeScript harnesses execute every side effect.
- **Zero-Trust Agentic Gateway & FAPI2 Standards:** DPoP-authenticated agent gateway, FAPI2 security controls, streaming DLP via Security SLMs, W3C Trace Context, and public AI governance/protocol baselines (ADK, MCP, A2A).
- **Portfolio Governance & Supply-Chain Hygiene:** Squash-only merge, delete-branch-on-merge, Dependabot alerts and security fixes, and artifact guardrails. Live repository counts are not refreshed in this revision. TODO: enterprise-architecture-observer data/portfolio-status.json.
- **Public Repositories:** [`ai-governance-framework`](https://github.com/COPUR/ai-governance-framework) · [`architecture-as-code`](https://github.com/COPUR/architecture-as-code) · [`common-cloud-controls`](https://github.com/COPUR/common-cloud-controls) · [`ai-agent-protocols`](https://github.com/COPUR/ai-agent-protocols)
- **Cross-Referenced Public Modules:** [`fintechbankx-governance-architecture-enablement-adr-runbooks`](https://github.com/COPUR/fintechbankx-governance-architecture-enablement-adr-runbooks) *(Cross-Ref: Suite 6)*
- **Private Enterprise Repositories (No Public Link):** `EA-Agentive-Platform-v3`, `X_Bank-Agentive-Architecture-Framework`, `AgentiveArchitectureFW_v3`, `redbank-agentive-framework`, `redbank-agentive-enterprise-architecture`, `fintechbankx-governance-architecture-enablement-enterprise-architecture`
- **Verifiable Proof & Briefs:** [Contracts & Spec: AI Governance Framework Baseline](https://github.com/COPUR/ai-governance-framework#readme) · [C4 Architecture Brief: Deterministic Sandwich C4 Brief](./briefs/suite-01-agentive-ea.md)

#### Suite 2: Jeff & Book-to-Skill — On-Prem AI Tool-Call Firewall & Knowledge Synthesis
- **Maturity Tier:** `Runnable K8s / CLI Demo` · **Sponsor / Scope:** On-Premise AI Control Plane & Knowledge Engineering
- **Product Value:** Self-hosted AI tool-call firewall (Jeff) gating coding-agent PreToolUse hooks on-prem via GLiFormer (400M) + local Qwen escalation, paired with automated book-to-skill synthesis.
- **Zero-Egress PreToolUse Classification:** Drop-in self-hosted replacement for TypeSafe's jev System One API backed by GLiFormer (400M) and local LM Studio Qwen escalation.
- **TOGAF & Scrum Squad Skill Synthesis:** Transforms technical books into umbrella-and-vertical agent skills supporting a six-role enterprise engineering squad.
- **Public Repositories:** [`jeff`](https://github.com/COPUR/jeff)
- **Private Enterprise Repositories (No Public Link):** `book-to-skill`, `book-skills`
- **Verifiable Proof & Briefs:** [Quickstart: Jeff Self-Hosted GLiFormer Quickstart](https://github.com/COPUR/jeff#readme)

---

### 2. Agentic Open Finance (BaaS) & Regulated Core Banking
*Target: Open Finance Ecosystems, Tier-1 Banks, PSPs, Digital & Islamic Banks*

#### Suite 3: OPF — Agentive Open Finance (BaaS) Platform
- **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Agentive Open Finance & BaaS Initiative
- **Product Value:** Acts as an Agentive Translation Layer bridging Open Finance channels and legacy core-banking constraints via Temporal-orchestrated agents, Model Cascades, pgvector semantic caching, FAPI2 PKCE/JARM/JWE, RFC 8594 Sunset, and OTel observability.
- **Temporal Durable AI Workflows & Java 26 Baseline:** Long-running, stateful intent orchestration across V2 public reference and V3/V4 regulated enterprise baselines hardened on Java 26 JVM.
- **Model Cascades (MoE) & pgvector Semantic Caching:** Routes simple requests to fast SLMs and uses vector intent embeddings to bypass redundant foundation-model inference.
- **9-Pillar API Conformance (FAPI2, RFC 8594, OTel):** Wave 2–3 target: FAPI2 PKCE/JARM/JWE, RFC 8594 Sunset, a developer sandbox, and OTel/Grafana. Boot 3.2 to 4.1 (OPF4-US-014) is open and is not claimed done.
- **Public Repositories:** [`OPF-Agentive-Platform`](https://github.com/COPUR/OPF-Agentive-Platform)
- **Cross-Referenced Public Modules:** [`ai-agent-protocols`](https://github.com/COPUR/ai-agent-protocols) *(Cross-Ref: Suite 1)*
- **Private Enterprise Repositories (No Public Link):** `OPF_Agentive_Platform_V4`, `OPF-Agentive-Platform-V3`
- **Verifiable Proof & Briefs:** [Contracts & Spec: OPF V2 Master Codex & C4 Context](https://github.com/COPUR/OPF-Agentive-Platform#readme) · [C4 Architecture Brief: OPF Architecture & Semantic Cache Brief](./briefs/suite-03-opf-architecture.md)

#### Suite 4: Instant Payment Exception & BPO Orchestrator
- **Maturity Tier:** `Runnable K8s / CLI Demo` · **Sponsor / Scope:** Regulated Payment Operations Orchestration
- **Product Value:** Turnkey Camunda 8.10 BPMN/DMN orchestration for instant payment exceptions featuring PII-free workflow state, idempotent ledger capture, and per-provider OIDC audience isolation.
- **Zero-PII OutputVariables Guardrail:** Runtime guardrail rejects monetary amounts, IBANs, and personal data from entering Camunda process variables.
- **Per-Provider Keycloak OIDC & Pod Security:** Enforces dedicated audience tokens per downstream provider, restricted Pod Security, default-deny NetworkPolicy, and one-command K8s install.
- **Public Repositories:** [`demo-camunda-k8s`](https://github.com/COPUR/demo-camunda-k8s) · [`neo-fintechbankx-bpo-process-orchestration`](https://github.com/COPUR/neo-fintechbankx-bpo-process-orchestration) · [`camunda8-banking-poc`](https://github.com/COPUR/camunda8-banking-poc)
- **Verifiable Proof & Briefs:** [Quickstart: One-Command Kubernetes Install & UML](https://github.com/COPUR/demo-camunda-k8s#h%C4%B1zl%C4%B1-ba%C5%9Flang%C4%B1%C3%A7)

#### Suite 5: FinTechBankX Core Lending, Ledger, KYC & MasruFi
- **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Core Banking, Lending & Islamic Finance
- **Product Value:** Domain-driven banking core unifying loan lifecycle management, double-entry accounts/ledger, customer KYC profiles, and Sharia-compliant financing models (MasruFi).
- **Bounded-Context Core Isolation:** Separates Loan Lifecycle, Accounts/Ledger, and KYC Core into independent, contract-governed services.
- **MasruFi Sharia Finance Engine (Private Baseline):** Encodes Istisna, Ijarah, and Qard Hassan contracts with crypto-banking primitives via DDD and Hexagonal Architecture.
- **Public Repositories:** [`fintechbankx-lendingpayments-loan-lifecycle-core`](https://github.com/COPUR/fintechbankx-lendingpayments-loan-lifecycle-core) · [`neo-fintechbankx-corebanking-accounts-ledger-service`](https://github.com/COPUR/neo-fintechbankx-corebanking-accounts-ledger-service) · [`fintechbankx-customer-profile-kyc-core`](https://github.com/COPUR/fintechbankx-customer-profile-kyc-core)
- **Private Enterprise Repositories (No Public Link):** `enterprise-loan-management-system`, `MasruFi_Framework`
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
- **Private Consent IaC & Dual-Region DR (ADR-0020):** Redacted EV_PnC_Consent_infra targets Türkiye dual-region Managed K8s (tr-istanbul-1 + tr-ankara-1) with Strimzi 1.3.1 / Kafka 4.3.2 KRaft and RPO <= 5 min.
- **Public Repositories:** [`EV_PnC_Consent_contracts`](https://github.com/COPUR/EV_PnC_Consent_contracts) · [`EV_PnC_Consent_registry`](https://github.com/COPUR/EV_PnC_Consent_registry) · [`EV_PnC_Consent_decision`](https://github.com/COPUR/EV_PnC_Consent_decision) · [`EV_PnC_Consent_testkit`](https://github.com/COPUR/EV_PnC_Consent_testkit) · [`EV_PnC_Consent_docs`](https://github.com/COPUR/EV_PnC_Consent_docs)
- **Private Enterprise Repositories (No Public Link):** `EV_PnC_Consent_infra`
- **Verifiable Proof & Briefs:** [Contracts & Spec: Regulator Consent OpenAPI/AsyncAPI/Avro SSOT](https://github.com/COPUR/EV_PnC_Consent_contracts#readme) · [Testkit / Simulator: Regulator Consent Conformance Testkit (31/31 RC-*)](https://github.com/COPUR/EV_PnC_Consent_testkit) · [ADR / Benchmark: TR-05 Cross-Border Safeguards Sign-Off](https://github.com/COPUR/EV_PnC_Consent_docs/blob/main/compliance/tr-05-governance-signoff-record.md) · [C4 Architecture Brief: Consent Authority & TR-05 C4 Brief](./briefs/suite-07-consent-ev-pnc.md)

#### Suite 8: Wallet PnC EV — Fintech & CPO Wallet + Loyalty Platform
- **Maturity Tier:** `Contract-First Ecosystem` · **Sponsor / Scope:** Sponsor: Ecosystem Stakeholders (Fintechs, CPOs, eMSPs)
- **Product Value:** Stakeholder-sponsored Plug & Charge wallet & commerce platform (14 repos) uniting OCPI eMSP, hub gateway, telemetry, Go 1.27 layered-DAG DP route planner, and Java 26 + Boot 4.1.2 payments, loyalty, and GİB e-Fatura invoicing sagas under 9-Pillar Sync/Async governance.
- **Hub Contracts, OCPI eMSP & 9-Pillar Sync/Async:** Decouples EV_PNC_hub-contracts and EV_PNC_ocpi-model from hub-gateway and ocpi-emsp, aligned to 9-Pillar blueprint, RFC 8594 Sunset, and Apicurio BACKWARD_TRANSITIVE.
- **Wave 2 Commercial Services (ADR-0012 rev 0.5, X-12):** Adds Go 1.27 layered-DAG DP planner (EV_PNC_planner) plus Java 26 + Spring Boot 4.1.2 zero-Kotlin sagas for payments, min-heap loyalty, and GİB invoicing. Exact Boot line remains an open decision.
- **ADR-0020 Dual-Region Hosting, TR-17 Egress & Simulator:** Türkiye dual-region K8s (tr-istanbul-1 + tr-ankara-1), Strimzi 1.3.1 / Kafka 4.3.2 KRaft, TR-17 static egress onboarding (EV_PNC_infra PRIVATE), and end-to-end simulator.
- **Public Repositories:** [`EV_PNC_hub-gateway`](https://github.com/COPUR/EV_PNC_hub-gateway) · [`EV_PNC_hub-contracts`](https://github.com/COPUR/EV_PNC_hub-contracts) · [`EV_PNC_ocpi-emsp`](https://github.com/COPUR/EV_PNC_ocpi-emsp) · [`EV_PNC_ocpi-model`](https://github.com/COPUR/EV_PNC_ocpi-model) · [`EV_PNC_telemetry`](https://github.com/COPUR/EV_PNC_telemetry) · [`EV_PNC_pilot-analytics`](https://github.com/COPUR/EV_PNC_pilot-analytics) · [`EV_PNC_simulator`](https://github.com/COPUR/EV_PNC_simulator) · [`EV_PNC_infra-modules`](https://github.com/COPUR/EV_PNC_infra-modules) · [`EV_PNC_docs`](https://github.com/COPUR/EV_PNC_docs) · [`EV_PNC_planner`](https://github.com/COPUR/EV_PNC_planner) · [`EV_PNC_payments`](https://github.com/COPUR/EV_PNC_payments) · [`EV_PNC_loyalty`](https://github.com/COPUR/EV_PNC_loyalty) · [`EV_PNC_invoicing`](https://github.com/COPUR/EV_PNC_invoicing)
- **Private Enterprise Repositories (No Public Link):** `EV_PNC_infra`, `ElectricCarPayment`
- **Verifiable Proof & Briefs:** [Contracts & Spec: Wallet PnC Hub Contracts](https://github.com/COPUR/EV_PNC_hub-contracts) · [Testkit / Simulator: Wallet PnC EV Simulator](https://github.com/COPUR/EV_PNC_simulator) · [ADR / Benchmark: ADR-0020 Türkiye Dual-Region K8s Hosting](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0020-turkiye-dual-region-managed-k8s-hosting.md) · [Contracts & Spec: 9-Pillar Sync/Async API Blueprint](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/architecture/diagrams/nine-pillar-sync-async-blueprint.puml) · [C4 Architecture Brief: Wallet PnC EV & Wave 2 C4 Brief](./briefs/suite-08-wallet-pnc-ev.md)

#### Suite 9: EV Telemetry, CAN & Driver Companion
- **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Automotive R&D & Driver Experience
- **Product Value:** Combines public CAN bus exploration/FSD mod tooling, Pre-Delivery Inspection mobile workflows (PreFlight_PDI), offline bench CAN simulation, and Fleet Telemetry driver intelligence (EV Geek Stats).
- **Controlled Offline CAN Bench Simulation:** Separates public CAN mod tooling from private offline bench replay and TDD rewrite verification.
- **Delivery Inspection & Official Fleet Telemetry:** Pairs PreFlight_PDI cross-platform mobile inspection with the EV Geek Stats official Tesla Fleet Telemetry design.
- **Public Repositories:** [`tesla-can-mod`](https://github.com/COPUR/tesla-can-mod) · [`tesla-fsd-can-mod`](https://github.com/COPUR/tesla-fsd-can-mod) · [`tesla-open-can-mod`](https://github.com/COPUR/tesla-open-can-mod) · [`PreFlight_PDI`](https://github.com/COPUR/PreFlight_PDI)
- **Private Enterprise Repositories (No Public Link):** `tesla-can-explorer-testing-only`
- **In Design / Roadmap:** `EV Geek Stats` (IN_DESIGN)
- **Verifiable Proof & Briefs:** [Quickstart: PreFlight_PDI Mobile App README](https://github.com/COPUR/PreFlight_PDI#readme)

---

### 4. Serverless Content & Operational Intelligence
*Target: Digital Media Platforms, Event-Driven SaaS Engineering Teams*
> Separated from D3_EV_MOBILITY to keep clean domain boundaries between automotive R&D and multi-tenant serverless SaaS.

#### Suite 10: Multi-Tenant Serverless News & Observability Platform
- **Maturity Tier:** `Governed Private Enterprise Baseline` · **Sponsor / Scope:** Multi-Tenant Serverless SaaS Platform
- **Product Value:** ADR-governed Go/AWS Serverless multi-tenant news workflow engine with idempotent at-least-once replay guards, paired with Node.js 24.22.1 local-first agents and a public standalone Prisma/Docker dashboard microservice.
- **ADR-Governed Idempotent Serverless Workflows:** Enforces tenant scope checks and idempotency-key replay validation in Go/AWS Serverless handlers.
- **Decoupled Dashboard Microservice:** Exposes dashboard-service (Node.js, Prisma, Docker) as a public standalone repository decoupled from private ingestion agents.
- **Public Repositories:** [`dashboard-service`](https://github.com/COPUR/dashboard-service)
- **Private Enterprise Repositories (No Public Link):** `daily-ev-news-serverless-go`, `daily-ev-news-agent`, `daily-news-agent`
- **Verifiable Proof & Briefs:** [Contracts & Spec: Dashboard Microservice Repository](https://github.com/COPUR/dashboard-service#readme) · [C4 Architecture Brief: Serverless Multi-Tenant C4 Brief](./briefs/suite-10-serverless-c4.md)

---

## Enterprise Engineering Standards Across All Products

| Pillar | Implementation Standard |
|---|---|
| **Deterministic Sandwich** | Agent = Model + Harness. Models emit schema-validated JSON only and stay advisory until a person accepts the effect (HITL). Java 26, Spring Boot 4.1.x MVC with virtual threads, Go 1.27, and TypeScript execute side effects. Proposals: docs/adr/README.md. |
| **Contract-First Governance** | OpenAPI 3.1, AsyncAPI, JSON Schema, and Apicurio BACKWARD_TRANSITIVE Avro, with RFC 8594 Sunset, RFC 9457 errors, consumer-driven contracts, and at-least-once delivery with idempotent effects. |
| **Zero-Trust & Residency** | FAPI 2, DPoP, PKCE, JARM, and JWE with Spring Security 7 JWT resource servers. KVKK residency on tr-istanbul-1 and tr-ankara-1, WORM receipts, and SHA-pinned Actions. |
| **Air-Gapped / On-Prem AI** | Local SLM/LLM inference and policy gating (GLiFormer, local Qwen, pgvector semantic caching) with zero external egress. Policy-as-code checks the harness; model output does not bypass it. |

---

Generated deterministically from [`catalog/portfolio-catalog.json`](./catalog/portfolio-catalog.json). See [PROJECTS.md](./PROJECTS.md) or visit [https://copur.github.io/](https://copur.github.io/).
