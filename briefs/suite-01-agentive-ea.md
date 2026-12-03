# Suite 1 Architecture Brief — The Deterministic Sandwich (Agent = Model + Harness)

> **Suite 1:** Agentive Enterprise Architecture, Governance & Cloud Controls  
> **Maturity Tier:** `Governed Private Enterprise Baseline` · **Sponsor / Scope:** Enterprise Architecture & AI Governance

*Redacted enterprise architecture summary across EA-Agentive-Platform-v3, AgentiveArchitectureFW_v3, X_Bank, and RedBank*

## Context & Architectural Intent

Financial institutions cannot let raw LLMs execute unvalidated core-banking mutations. These private frameworks wrap locally hosted or governed models inside deterministic Java 26 JVM and TypeScript harnesses where models emit schema/Zod-validated JSON only and deterministic code enforces every policy, FAPI2 control, and side effect.

## Architecture Highlights

- Five governance agents + seven domain developer agents aligned with TOGAF ADM and BDAT enterprise layering.
- DPoP-authenticated agent gateway paired with FAPI2 controls, W3C Trace Context (traceparent/tracestate), and streaming DLP via Security SLMs.
- Java 26 JVM baseline (AgentiveArchitectureFW_v3 80/80 tests, historical catalog figure). Live hygiene recount is TODO: enterprise-architecture-observer data/portfolio-status.json.

## Guardrails & Compliance

- Regulatory alignment mapped against CBUAE 3/2025 data residency controls and PCI-DSS v4 requirements.
- Public governance anchors verified in COPUR/ai-governance-framework, COPUR/architecture-as-code, COPUR/common-cloud-controls, and COPUR/ai-agent-protocols.

## Architecture Diagram

```mermaid
flowchart LR
  U[Architect / Intent] --> GW[DPoP + FAPI2 Gateway + DLP]
  GW --> H[Deterministic Harness: Java 26 / TS]
  H -->|Schema/Zod Prompt| M[Local LLM / SLM]
  M -->|Strict JSON Only| H
  H -->|Policy + Side Effects| CB[Core Banking / ADR Backlog]
```

---
[← Back to Full Catalog](../PROJECTS.md) · [← Back to Profile README](../README.md)
