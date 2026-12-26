---
id: sx-l-3.1
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.1]
lang: en
title: "Troubleshooting enterprise federation, SAML, OIDC, Kerberos, and MFA"
summary: "Diagnose authentication failures across SAML 2.0 assertions, OpenID Connect flows, Kerberos tickets, and multifactor authentication systems."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "NIST SP 800-63-4, Digital Identity Guidelines"
    checked: 2026-12-22
    expect: ["Digital Identity Guidelines"]
  - url: https://www.rfc-editor.org/rfc/rfc4120.html
    title: "RFC 4120, The Kerberos Network Authentication Service (V5)"
    checked: 2026-12-22
    expect: ["Kerberos"]
  - url: https://www.rfc-editor.org/rfc/rfc7522.html
    title: "RFC 7522, Security Assertion Markup Language (SAML) 2.0 Profile for OAuth 2.0"
    checked: 2026-12-22
    expect: ["Security Assertion Markup Language"]
  - url: https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc
    title: "Microsoft Learn, OpenID Connect on the Microsoft identity platform"
    checked: 2026-12-22
    expect: ["OpenID Connect"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After a weekend certificate rotation and identity provider policy update, three urgent tickets arrive Monday morning. Finance analysts cannot sign in to a SaaS expense tool using SAML SSO. Developers receive redirect errors when signing in to an internal web portal via OpenID Connect (OIDC). Windows domain users in a branch office fail to access an internal file share over Kerberos while local accounts still work. The IAM engineer must isolate each protocol failure systematically rather than disabling security controls to restore access.
:::

## What you need to know

### Systematic authentication troubleshooting order

Identity outages look similar to end users ("login failed"), yet root causes sit at distinct protocol boundaries. Separate the problem by layer:

1. Time synchronization: Kerberos tickets, SAML `NotBefore`/`NotOnOrAfter` windows, OIDC JWT `exp`/`nbf` claims, and TOTP codes all fail when clocks drift past tolerance.
2. Transport and DNS: expired TLS certificates, broken OCSP checks, or stale DNS records prevent IdP metadata discovery and KDC contact.
3. Trust and cryptography: mismatched signing certificates, rotated JWKS keys not refreshed by the client, or wrong Service Principal Names (SPNs).
4. Policy and claims: missing attributes, malformed `NameID` format, unapproved redirect URI, or unsatisfied MFA assurance rules.

Always capture the exact correlation ID, HTTP status, protocol error code, and timestamp from both client and IdP logs before changing configuration.

### Troubleshooting SAML 2.0 federation

SAML 2.0 exchanges XML assertions signed by the identity provider (IdP) for consumption by the service provider (SP). Most enterprise failures trace to five exact mismatches:

- Certificate mismatch: the IdP rotated its token-signing certificate while the SP still holds the expired or previous public certificate in its metadata.
- Entity ID or ACS URL mismatch: the Assertion Consumer Service (ACS) URL or `Audience` restriction inside the assertion does not match what the SP expects character for character (including trailing slashes and scheme).
- Clock skew: the assertion `NotBefore` or `NotOnOrAfter` bounds fall outside the SP clock tolerance.
- Claim or `NameID` mismatch: the SP maps users by email address or immutable ID, while the IdP sends a transient identifier or an uppercase/domain-qualified mismatch.
- Encryption or binding errors: SP expects an encrypted assertion or HTTP-POST binding while the IdP sends plaintext assertions or uses a misconfigured relay state.

Avoid stripping assertion signatures or skipping audience validation to "test" a fix in production. Instead, compare the decoded assertion metadata against the SP configuration metadata side by side.

### Troubleshooting OpenID Connect (OIDC) and OAuth 2.0

OIDC builds an identity layer on top of OAuth 2.0 using JSON Web Tokens (JWTs) and REST endpoints. Typical operational failures include:

- Redirect URI mismatch: the authorization server rejects requests whose `redirect_uri` differs in scheme, host, port, path, or casing from the registered value.
- PKCE or state validation errors: public clients fail if `code_verifier` does not match the `code_challenge`, or when proxies/load balancers drop session cookies storing `state` and `nonce`.
- Issuer (`iss`) or audience (`aud`) mismatch: APIs reject ID tokens or access tokens issued for a different tenant, environment, or client application.
- Key rotation (`kid`) errors: the client caches an outdated JSON Web Key Set (JWKS) from the discovery endpoint and fails to verify newly signed JWTs.
- Scope and consent failures: missing required scopes (`openid`, `profile`, `email`) or blocked admin consent policies prevent token issuance.

Check the provider discovery document (`/.well-known/openid-configuration`) first to confirm issuer URLs, authorization endpoints, and JWKS URIs match application settings.

### Troubleshooting Kerberos authentication

Kerberos (RFC 4120) uses symmetric tickets brokered by a Key Distribution Center (KDC) without sending user passwords across the network. A client obtains a Ticket-Granting Ticket (TGT) from the Authentication Service (AS), then exchanges it at the Ticket-Granting Service (TGS) for a service ticket.

Common enterprise failures include:

- Clock skew: Kerberos enforces strict time skew limits (commonly five minutes by default in Active Directory and MIT Kerberos). Branch sites cut off from authoritative NTP servers break immediately.
- Missing or duplicate SPNs: if a service account lacks the proper `HTTP/host.example.com` or `cifs/files.example.com` SPN, or two accounts register the same SPN, the KDC cannot issue a valid ticket and clients fall back to legacy NTLM or fail outright.
- Encryption type mismatch: disabling legacy RC4 or older ciphers on the KDC breaks services whose keytabs or computer accounts only hold outdated keys.
- Constrained delegation and DNS issues: wrong PTR/CNAME canonicalization causes clients to request tickets for an unexpected hostname that does not match the registered SPN.

### Troubleshooting MFA and phishing-resistant authenticators

NIST SP 800-63-4 emphasizes phishing-resistant authenticators (such as FIDO2/WebAuthn hardware keys or passkeys) for higher assurance levels. MFA failures commonly arise from TOTP clock drift, blocked push-notification egress on corporate Wi-Fi, SMS delivery delays, or RP ID / origin mismatches in WebAuthn configurations. When WebAuthn fails after a domain rename, check the relying party identifier (`rpId`) and allowed origins first. Maintain documented break-glass recovery accounts protected with hardware keys and strict alerting rather than bypassing MFA globally during an outage.

### Authentication protocol troubleshooting comparison

| Protocol | Primary artifact | Frequent outage root cause | First diagnostic check |
|---|---|---|---|
| SAML 2.0 | Signed XML assertion | Expired/mismatched IdP signing cert, ACS or `Audience` mismatch | Compare IdP signing cert thumbprint and SP metadata |
| OIDC / OAuth 2.0 | JWT (`id_token`, `access_token`) | Redirect URI mismatch, stale JWKS cache, wrong `iss`/`aud` | Inspect discovery JSON, `kid` header, and token claims |
| Kerberos V5 | Encrypted tickets (TGT, service ticket) | Clock skew, duplicate/missing SPN, enctype mismatch | Verify NTP skew, `klist` tickets, and SPN registrations |
| MFA (TOTP / FIDO2) | OTP code or WebAuthn assertion | Clock drift, blocked push egress, WebAuthn `rpId` mismatch | Check client time sync, egress firewall, and RP origin |

## How it works in practice

The IAM engineer isolates all three Monday morning tickets using read-only checks. First, they verify time synchronization and Kerberos tickets on the affected branch workstation:

```sh
# Check NTP sync status on Linux admin host or equivalent w32tm /query /status on Windows
chronyc tracking

# Inspect current Kerberos tickets and encryption types
klist -e

# Verify whether a service ticket can be acquired cleanly
kvno cifs/files01.corp.example.com
```

On the domain controller, the engineer checks for duplicate SPNs that break ticket issuance:

```text
setspn -X
setspn -Q cifs/files01.corp.example.com
```

Second, to diagnose the OIDC redirect and signing-key issue, the engineer inspects the provider's discovery document and decodes the JWT header (without exposing secrets in public logs) to confirm the `kid` exists in the live JWKS:

```sh
curl -sS https://idp.corp.example.com/.well-known/openid-configuration \
  | jq '{issuer, authorization_endpoint, token_endpoint, jwks_uri}'

curl -sS https://idp.corp.example.com/.well-known/jwks.json \
  | jq '.keys[] | {kid, kty, use, alg}'
```

The JWKS contains the new `kid` from Sunday's rotation, while the internal portal still caches the old key set. Clearing the portal's JWKS cache and configuring automatic refresh on unknown `kid` resolves the OIDC outage immediately.

Third, comparing the SAML metadata XML from the finance SaaS tool against the IdP shows the SaaS tenant still holds the old token-signing certificate thumbprint. Uploading the new IdP certificate alongside the old one (staged rollover) restores SSO for finance without disabling signature verification.

:::predict The federation trace shows a SAML response received at 10:14:08 UTC, but its assertion expires at 10:14:00 UTC. DNS and application health checks pass, and the user can sign in to other services. What is the leading cause?
The assertion is expired when the service provider evaluates it, most likely because of clock skew or an incorrect validity window. Compare identity provider and service provider time, then inspect assertion timestamps and skew policy before changing signing certificates or disabling MFA.
:::

:::warning Common pitfalls
- Disabling SAML signature verification, OIDC issuer checks, or MFA policies to troubleshoot quickly. Never weaken production verification to isolate a bug.
- Rotating IdP signing certificates in a hard cutover instead of staging both old and new certificates across relying parties first.
- Overlooking NTP drift at remote branch offices. A few minutes of clock skew breaks Kerberos, TOTP, and tight SAML/JWT lifetimes simultaneously.
- Registering duplicate SPNs when migrating a service between accounts, causing silent Kerberos failures or unwanted fallback to NTLM.
- Hardcoding a static JWKS file inside an application instead of dynamically fetching keys via the discovery endpoint with bounded caching.
- Passing secrets, refresh tokens, or full SAML assertions into unsecured ticketing systems or public online decoders during troubleshooting.
:::

:::exam-lens Exam focus
- Diagnose SAML failures involving signing certificate rotation, ACS URLs, `Audience` restrictions, clock skew, and `NameID` claims.
- Troubleshoot OIDC/OAuth issues including `redirect_uri`, PKCE, `state`/`nonce`, `iss`/`aud`, and stale JWKS caches.
- Resolve Kerberos outages caused by clock skew, missing or duplicate SPNs, DNS canonicalization, and encryption type mismatches.
- Differentiate MFA failure modes across TOTP, push notifications, and FIDO2/WebAuthn relying party constraints.
- Apply safe troubleshooting practices that preserve cryptographic verification and protect sensitive tokens in logs and tickets.
:::

## Summary

- Start authentication troubleshooting by checking time sync, DNS/TLS, cryptographic trust material, and claim/policy rules in order.
- SAML relies on exact metadata alignment for Entity ID, ACS URL, signing certificates, and attribute mappings.
- OIDC relies on matching discovery endpoints, redirect URIs, PKCE parameters, token claims, and dynamic JWKS rotation.
- Kerberos requires tight clock synchronization, unique SPNs, compatible encryption types, and reliable DNS resolution.
- Troubleshoot with staged certificate rollovers, offline inspection tools, and protected break-glass procedures rather than bypassing controls.
