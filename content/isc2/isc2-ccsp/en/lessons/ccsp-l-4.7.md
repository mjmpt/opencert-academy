---
id: ccsp-l-4.7
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.7]
lang: en
title: "Identity and access management for cloud applications: federation, SSO and MFA"
summary: "How to design IAM for cloud applications: identity providers and federation with SAML and OpenID Connect, single sign-on, multifactor authentication including phishing-resistant methods, and cloud access security brokers."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "NIST SP 800-63-4, Digital Identity Guidelines"
    checked: 2026-11-24
    expect: ["digital identity"]
  - url: https://www.rfc-editor.org/rfc/rfc6749
    title: "RFC 6749, OAuth 2.0"
    checked: 2026-11-24
    expect: ["oauth"]
  - url: https://www.rfc-editor.org/rfc/rfc7519
    title: "RFC 7519, JSON Web Token"
    checked: 2026-11-24
    expect: ["json web token"]
  - url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
    title: "Multi-factor authentication (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["authentication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A university uses 60 SaaS applications, three cloud providers and its own student portal. Students and staff have separate passwords for many services, alumni accounts are never removed, researchers share accounts on lab cloud subscriptions, and a phishing campaign compromised 40 staff mailboxes last term despite SMS codes. The new identity architect is asked to design IAM that gives one identity per person, strong authentication, and visibility of SaaS use.
:::

## What you need to know

### Identity providers and federation

An **identity provider (IdP)** authenticates users and issues assertions or tokens to **service providers (SPs)** or **relying parties**. **Federation** lets one organization's identities be trusted by another's services, so users do not need separate accounts. Common protocols:

| Protocol | Purpose | Typical use |
|---|---|---|
| SAML 2.0 | XML-based assertions for web SSO | Enterprise SaaS |
| OpenID Connect (OIDC) | Identity layer on OAuth 2.0, JSON tokens (JWT) | Modern web and mobile apps |
| OAuth 2.0 | Delegated authorization (access tokens for APIs) | API access, app permissions |
| SCIM | Provisioning and deprovisioning of users and groups | Creating and removing SaaS accounts automatically |
| WS-Federation | Older federation protocol | Legacy Microsoft-based apps |

**JSON Web Tokens (RFC 7519)** carry claims signed by the issuer; relying parties must validate signature, issuer, audience and expiry.

### Single sign-on

**SSO** lets users authenticate once at the IdP and access many applications. Benefits: fewer passwords, central policy (MFA, conditional access), central deprovisioning, and better logs. Risks: the IdP becomes a high-value target and a single point of failure, so it needs strong protection, monitoring and high availability.

### Multifactor authentication

MFA combines factors: knowledge (password, PIN), possession (phone, security key, smart card), inherence (biometrics). Strength varies:

- **SMS and voice codes**: better than passwords alone but vulnerable to SIM swapping and phishing.
- **Authenticator app codes and push**: stronger, but push can be abused through fatigue attacks; number matching helps.
- **Phishing-resistant MFA**: FIDO2 / WebAuthn security keys and platform authenticators (passkeys), and smart cards (PIV). They bind authentication to the legitimate site, so phished credentials do not work elsewhere.

NIST SP 800-63 defines authenticator assurance levels; higher levels require phishing-resistant authenticators.

### Cloud access security brokers

A **CASB** sits between users and cloud services (through proxies or API connections) to give visibility of SaaS use (including unsanctioned "shadow IT"), enforce policies (block uploads of sensitive data, restrict unmanaged devices), detect threats (unusual downloads, compromised accounts) and check SaaS configurations.

### Identity life cycle

**Joiner, mover, leaver** processes driven by authoritative sources (HR, student records) with automated provisioning (SCIM) ensure people get the right access on day one and lose it promptly when they leave or change role. Periodic **access reviews** catch what automation misses.

### Federation with partners and external users

Many cloud applications serve people outside the organization: partners, contractors, customers, alumni. Options include business-to-business federation (trusting the partner's IdP), guest accounts in your directory, and customer identity platforms (CIAM) for large consumer populations. For each, decide who vouches for the identity, which MFA is required, how long access lasts, and how it ends. Partner federation is convenient but means you rely on the partner's joiner and leaver processes; contracts should require them to remove access promptly, and access reviews should include external users. Consumer identity platforms add features such as self-registration, social sign-in, consent management and bot protection.

### Session management

Authentication is only the start of a session. Set sensible session lifetimes, require re-authentication for sensitive actions (changing payment details, exporting data), revoke sessions when risk is detected or a password is reset, and protect tokens from theft (short-lived access tokens, secure storage, binding to devices where supported).

## How it works in practice

The architect's design:

1. **One IdP** for staff, students and alumni, with separate populations and policies; authoritative feeds from HR and the student system.
2. **Federation**: all SaaS applications connected through SAML or OIDC; SCIM provisioning for those that support it; local passwords disabled in federated apps.
3. **MFA**: phishing-resistant passkeys or security keys required for staff and administrators; authenticator app with number matching for students; SMS removed except as a recovery option with extra checks.
4. **Conditional access**: administrators only from managed devices; risky sign-ins (impossible travel, anonymizing networks) require re-authentication or are blocked.
5. **Life cycle**: leavers disabled within one hour of the HR status change; alumni accounts limited to alumni services and removed after 12 months of inactivity.
6. **CASB**: discovery of unsanctioned SaaS through proxy logs; API connections to the main collaboration suites to detect mass downloads and external sharing of research data.
7. **Research cloud subscriptions**: shared accounts replaced by individual federated identities with roles per project.

Token validation checklist for the student portal's API:

```
Validate JWT access token:
- signature with IdP published keys (JWKS), algorithm RS256 or ES256 only
- iss = https://login.university.example
- aud = api://student-portal
- exp and nbf within allowed clock skew (2 minutes)
- scope includes "grades.read" for GET /grades
```

The next phishing campaign gets credentials from a few users, but the passkey requirement stops attackers from signing in.

### Protecting the identity provider

Because the IdP controls access to everything, protect it like critical infrastructure: few administrators with phishing-resistant MFA and just-in-time elevation, monitoring of configuration changes (new federation trusts, MFA policy changes), break-glass accounts stored offline, and a tested plan for IdP outages.

:::predict A security review sees a new federation trust and a changed MFA policy in the identity provider, but no linked change record. What should the response team do?
Treat the events as high-priority configuration changes and verify them against an approved change record and the administrators who made them. If authorization cannot be established promptly, follow the incident process to contain the affected trust or policy safely, preserving logs and avoiding an unreviewed change that could lock out legitimate users. Review sign-in and administrative activity for the period, assess which applications relied on the trust, and confirm whether session revocation is needed. The identity provider is a control point for many services, so its own monitoring, protected break-glass access and outage plan matter. Record the decision, evidence and owner, then test alert routing so future changes reach responders while there is time to act.
:::

:::warning Common pitfalls
- **Local accounts alongside SSO.** They bypass MFA and deprovisioning. Disable them in federated apps.
- **SMS as the main MFA for staff.** It is phishable and vulnerable to SIM swaps. Move to phishing-resistant methods.
- **Accepting tokens without validating audience and issuer.** Tokens for other apps are accepted. Validate all claims.
- **No deprovisioning automation.** Leavers keep access. Drive life cycle from authoritative sources with SCIM.
- **Shared accounts.** No accountability. Use individual identities with roles.
- **Ignoring shadow IT.** Data flows to unknown SaaS. Use CASB discovery and policies.

- **Long sessions without re-authentication.** A stolen session token works for days. Limit session lifetime and step up for sensitive actions.
:::

:::exam-lens Exam focus
- Explain identity providers, federation and protocols (SAML, OIDC, OAuth 2.0, SCIM).
- Design SSO and protect the IdP.
- Choose MFA methods and recognize phishing-resistant options.
- Use CASBs for SaaS visibility and control, and manage the identity life cycle.
:::

## Summary

- Federation gives one identity per person across cloud services.
- SSO centralizes policy and deprovisioning but concentrates risk in the IdP.
- Phishing-resistant MFA stops most credential phishing.
- CASBs show and control SaaS use.
- Automate joiner, mover and leaver processes and review access.
