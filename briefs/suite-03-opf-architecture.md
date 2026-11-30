# Suite 3 Architecture Brief — OPF Agentive Open Finance (BaaS) & 9-Pillar Conformance

> **Suite 3:** OPF — Agentive Open Finance (BaaS) Platform  
> **Maturity Tier:** `Public Reference Baseline` · **Sponsor / Scope:** Agentive Open Finance & BaaS Initiative

*Bridging Open Finance channels and incumbent core banking via Temporal, pgvector, FAPI2 PKCE/JARM/JWE, RFC 8594 Sunset, and OTel*

## Context & Architectural Intent

OPF acts as an Agentive Translation Layer between Open Finance / BaaS channels and incumbent core-banking constraints. Public V2 reference documentation (OPF-Agentive-Platform, 85/85 tests) is complemented by private V3 (117/117 tests) and V4 Wave 2–3 baselines hardened on Java 26 with 9-Pillar synchronous & asynchronous API conformance.

## Architecture Highlights

- Temporal-orchestrated stateful agent workflows with Model Cascades (MoE) and pgvector semantic caching to bypass redundant LLM inference.
- Wave 2–3 9-Pillar API conformance: FAPI2 PKCE/JARM/JWE crypto, RFC 8594 Sunset/Deprecation filters, and React/Vite Developer Portal Sandbox.
- End-to-end OpenTelemetry Collector -> Tempo/Loki/Prometheus + Grafana API Gateway observability pack across service boundaries.

## Guardrails & Compliance

- Cross-references COPUR/ai-agent-protocols (Google ADK, MCP, A2A, Quarkus, LangChain4j) without duplicating canonical ownership.
- V3/V4 private baselines keep production credentials redacted while V2 codex and architecture diagrams remain publicly inspectable.

## Architecture Diagram

```mermaid
flowchart LR
  CH[TPP / Developer Sandbox] --> GW[Kong + FAPI2 PKCE/JARM/JWE + RFC 8594]
  GW --> SC[pgvector Semantic Cache]
  SC -->|Cache Miss| MC[Model Cascade Router]
  MC --> WF[Temporal Durable Workflow]
  WF --> CORE[Incumbent Core Banking / ACL]
  GW --> OTEL[OTel Collector -> Grafana]
```

---
[← Back to Full Catalog](../PROJECTS.md) · [← Back to Profile README](../README.md)
