# ADR-P-004: FAPI 2 and DPoP

- **Status:** Accepted
- **Accepted:** 2026-12-02 by the product owner
- **Date:** 2026-12-02
- **Card:** PF-04
- **Priority:** P1 (Wave 2)
- **Scope:** Direction recorded in `COPUR/COPUR` only

## Context

External financial and consent APIs use OAuth 2.1 with FAPI 2 security profile controls: DPoP (RFC 9449), PKCE, JARM, and JWE where the profile requires confidentiality. Sender-constrained tokens are the default for those edges. A bearer token without a proof is not an acceptable substitute on those routes.

Spring Security 7 is the resource-server implementation on the JVM. Public client authentication on mobile uses PKCE. Payment-provider secrets do not ship in the app.

Live authorization-server flows (PKCE + JARM) and JWE on external legs remain Wave 2 work. This proposal does not mark that work complete.

## Decision (proposal)

1. Keep FAPI 2 and DPoP as the edge standard for Open Finance and for agent-gateway calls that cross a trust boundary.
2. Do not add a parallel token style for the same edge.
3. The Wave 2 card that wires the live flow stays open until that flow has its own evidence in the owning repository.

## Consequences

- Suite 7 and Suite 8 do not share a sponsor, a token audience, or a client registry because they share this standard.
- mTLS at the gateway stays an additional control, not a replacement for DPoP, where the profile requires both.

## Evidence

Public consent contracts: [EV_PnC_Consent_contracts](https://github.com/COPUR/EV_PnC_Consent_contracts). Public wallet hub contracts: [EV_PNC_hub-contracts](https://github.com/COPUR/EV_PNC_hub-contracts).
