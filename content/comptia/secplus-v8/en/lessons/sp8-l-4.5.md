---
id: sp8-l-4.5
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.5]
lang: en
title: "Identity and access management: provisioning, identity proofing, federation, SSO and MFA"
summary: "The account life cycle, identity proofing and attestation, how SAML, OAuth, OpenID Connect and LDAP fit together, and how MFA factors and methods compare."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "SP 800-63-4, Digital Identity Guidelines (NIST)"
    checked: 2026-11-24
    expect: ["identity"]
  - url: https://www.rfc-editor.org/rfc/rfc6749
    title: "RFC 6749, The OAuth 2.0 Authorization Framework (IETF)"
    checked: 2026-11-24
    expect: ["OAuth 2.0"]
  - url: https://learn.microsoft.com/en-us/windows/security/identity-protection/passkeys/
    title: "Support for passkeys in Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["passkey"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Forty-five cloud apps and one missed offboarding
A 300-person marketing agency uses 45 separate SaaS applications, each managing its own standalone username and password. When a designer departed last month, IT disabled her corporate email inbox yet overlooked the file-sharing portal and social media scheduler; one week later she posted unauthorized content from a client account. Meanwhile, new hires wait three full days for manual account setup. Leadership tasks IT with deploying single sign-on (SSO), automated HR-driven provisioning, and phishing-resistant MFA.
:::

## Account lifecycle, proofing, and attestation

Healthy identity management links HR records directly to IT access:

- **Provisioning**: automates account creation and role-based group assignment the moment HR records a start date.
- **Permission assignment**: binds entitlements to business roles rather than copying a peer's ad-hoc permissions.
- **Deprovisioning**: disables the central identity and revokes connected SaaS sessions immediately upon departure.
- **Identity proofing**: verifies an individual really is who they claim before issuing credentials, mapped to assurance levels in **NIST SP 800-63-4**.
- **Attestation**: recurring manager certifications confirming every direct report still requires their assigned access.

Non-human **workload identities** (scripts, containers, cloud services) deserve identical rigor: use managed identities or certificate-backed service principals instead of embedded passwords or shared human accounts.

## Directory services, federation, SSO, and protocols

| Protocol | Primary purpose | Credential / token format | Common deployment |
|---|---|---|---|
| **LDAP / LDAPS** | Query and update directories | Directory objects over TLS | Internal Active Directory lookups |
| **SAML 2.0** | Federated web SSO (authentication) | Signed XML assertion | Enterprise SaaS sign-in |
| **OAuth 2.0** (**RFC 6749**) | Delegated API **authorization** | Opaque or JWT access token | App calling APIs on user's behalf |
| **OpenID Connect (OIDC)** | Modern **authentication** over OAuth 2.0 | Signed ID token (JWT) | Web, SPA, and mobile sign-in |

**Federation** establishes cryptographic trust between separate identity domains so users sign in once at their **Identity Provider (IdP)** and access external **Service Providers (SPs)** without maintaining duplicate passwords.

```oca-walkthrough
{
  "id": "sp8-4-5-saml-oauth-flow",
  "mode": "flow",
  "title": "Federated SSO: SAML 2.0 and OIDC sign-in flow",
  "caption": "Trace how a user accesses a SaaS application through a central Identity Provider (IdP) with phishing-resistant MFA.",
  "trademark": "Illustrative federated identity flow aligned with SAML 2.0, IETF RFC 6749 (OAuth 2.0), and OpenID Connect concepts. OpenCert Academy is independent and not affiliated with CompTIA or the IETF.",
  "nodes": [
    { "id": "user", "label": "User Browser" },
    { "id": "sp", "label": "SaaS App (SP / RP)" },
    { "id": "idp", "label": "Central IdP" },
    { "id": "api", "label": "Protected API" }
  ],
  "steps": [
    {
      "label": "1. User accesses SaaS app",
      "note": "The browser visits files.example-saas.com. Having no active app session, the SP prepares an authentication request.",
      "activeNodes": ["user", "sp"],
      "activeEdge": "user->sp",
      "badge": "No local pwd"
    },
    {
      "label": "2. Redirect to central IdP",
      "note": "The SP redirects the browser to the corporate IdP, concentrating login enforcement and offboarding control at one door.",
      "activeNodes": ["user", "idp"],
      "activeEdge": "user->idp",
      "badge": "Federation"
    },
    {
      "label": "3. Authenticate with MFA & policy",
      "note": "The IdP verifies the user with a FIDO2 passkey or security key, evaluates device health, and signs a SAML assertion or OIDC ID token.",
      "activeNodes": ["idp", "user"],
      "activeEdge": "idp->user",
      "badge": "FIDO2 MFA"
    },
    {
      "label": "4. Assertion / code exchanged",
      "note": "The browser returns the signed assertion (SAML) or authorization code (OIDC) to the SP, which validates signature and logs the user in.",
      "activeNodes": ["user", "sp"],
      "activeEdge": "user->sp",
      "badge": "SSO established"
    },
    {
      "label": "5. Scoped API access (OAuth 2.0)",
      "note": "When the app needs external data, it presents a least-privilege OAuth 2.0 access token (RFC 6749) to the resource API.",
      "activeNodes": ["sp", "api"],
      "activeEdge": "sp->api",
      "badge": "RFC 6749"
    }
  ]
}
```

## Multifactor authentication factors and phishing resistance

True **MFA** combines factors from **different** categories (two passwords count as one factor):

- **Something you know**: password, passphrase, PIN.
- **Something you have**: hardware security key, smart card, authenticator app, phone.
- **Something you are**: fingerprint, facial recognition, iris scan (typically releasing a local cryptographic key securely).
- **Somewhere you are**: geographic location or network signal used as risk context.

Not all "have" factors resist phishing equally. **SMS codes** face SIM-swapping and interception. Simple **push notifications** suffer from MFA fatigue attacks (mitigated partly with number matching). **FIDO2 security keys and passkeys** (supported natively on platforms like Windows Hello) cryptographically bind authentication to the legitimate site origin, stopping credential phishing even on convincing fake pages.

## Designing lifecycle automation, SCIM, and interoperability

Connecting an **HR system of record** directly to the central Identity Provider eliminates the two most expensive IAM failures: delayed onboarding and forgotten offboarding. Modern SaaS providers expose **SCIM** (System for Cross-domain Identity Management) APIs enabling automated **joiner, mover, and leaver** updates:

- **Joiner**: the moment HR sets an employee's start date and department, the IdP creates the account, maps department attributes into RBAC groups, and triggers SCIM provisioning across every approved application.
- **Mover**: when an engineer transfers from Finance to Marketing, automated rules revoke Finance entitlements immediately and grant Marketing access, preventing slow **privilege creep**.
- **Leaver**: on termination (or involuntary immediate offboarding), disabling one IdP record revokes active SSO refresh tokens instantaneously and instructs SCIM connectors to suspend or remove downstream app accounts within minutes.

**Interoperability** should be a hard procurement gate: before signing a contract for any new SaaS application, verify native support for **SAML 2.0** or **OIDC**, **SCIM** automated deprovisioning, and audit-log export to your SIEM. Apps demanding separate local passwords or charging extra "SSO taxes" increase both breach exposure and manual help desk load.

## Identity proofing, assurance levels, and break-glass accounts

Strong MFA means little if an attacker tricks the help desk into enrolling a new phone on someone else's account. **NIST SP 800-63-4** defines **Identity Assurance Levels (IAL)** describing how rigorously identity must be proved before credentials are issued or reset (ranging from self-asserted accounts to verified government photo IDs or live biometric matching). Enforcing strict out-of-band proofing during password and MFA resets stops social-engineering account takeovers directly.

Because SSO concentrates power at the IdP, maintain two dedicated **emergency (break-glass) cloud-only administrator accounts** excluded from routine conditional access policies that could accidentally lock everyone out during an IdP misconfiguration. Protect them with long random passwords vaulted physically or in hardware security keys, monitor **every single login attempt** with a highest-severity SIEM alert, and test them twice yearly during scheduled drills.

## Comparing LDAP, Kerberos, SAML, OAuth 2.0, and OIDC trade-offs

Legacy on-premises applications still depend heavily on **LDAP** (or encrypted **LDAPS** over TCP `636`) to query directory attributes, validate group memberships, and bind credentials. Never run plaintext LDAP (`TCP 389`) across untrusted links because passwords travel exposed unless wrapped in TLS or StartTLS.

Modern cloud and SaaS estates migrate toward token-based **federation** protocols because browsers and mobile apps struggle with corporate VPN dependencies. Choose **SAML 2.0** when integrating enterprise web portals that expect signed XML assertions from an existing IdP. Choose **OAuth 2.0** whenever a third-party app or mobile client needs narrow delegated API access (for instance, reading a calendar without storing the user's password). Layer **OpenID Connect (OIDC)** directly atop OAuth 2.0 whenever the client must authenticate the user's identity cleanly using a signed JSON Web Token (JWT) ID token.

Regularly audit **OAuth consent grants and connected enterprise apps**: unused third-party integrations left authorized after pilots create forgotten lateral tokens capable of reading corporate email or cloud files long after employee passwords change. Requiring administrator approval before non-verified third-party apps can request directory scopes stops accidental shadow-app data exposure cleanly without blocking legitimate productivity tools. Periodic access attestation completes the identity loop.

## Phased rollout plan for the marketing agency

```text
Phase 1 (Weeks 1-3): Central SSO
  Connect 38 of 45 SaaS apps via SAML 2.0 or OIDC to corporate IdP.
  Place remaining 7 legacy apps inside an audited enterprise password vault.

Phase 2 (Weeks 3-5): Automated provisioning (SCIM)
  HR system acts as source of truth.
  Joiner -> account + role groups active on day one.
  Leaver -> IdP disabled at 17:00 -> instant SSO block + SCIM removal < 1 hour.

Phase 3 (Weeks 4-8): Phishing-resistant MFA & attestation
  Staff: passkeys or FIDO2 keys (number-matching authenticator fallback; SMS off).
  Admins: FIDO2 hardware keys only + tightly monitored break-glass accounts.
  Quarterly: manager attestation across all SaaS roles.
```

:::predict A developer builds mobile sign-in using bare OAuth 2.0 access tokens without OpenID Connect. What security gap can follow?
**OAuth 2.0 handles delegated authorization**, not user authentication. Misusing raw access tokens for sign-in invites token-confusion bugs where an app accepts a token issued for another audience. Add **OpenID Connect (OIDC)** so the app validates a signed **ID token** specifically identifying the user and intended audience.
:::

:::warning SSO concentrates blast radius at the IdP
If an attacker compromises one SSO account, every connected SaaS application opens simultaneously. Protect the IdP with **phishing-resistant MFA**, conditional access checks (device posture and location), short privileged session lifetimes, and tightly audited emergency **break-glass** accounts.
:::

:::exam-lens What SY0-801 tests on sp8-4.5
Distinguish **SAML** (signed XML assertion, enterprise SSO), **OAuth 2.0** (delegated authorization, access tokens), **OIDC** (authentication layer adding JWT ID tokens), and **LDAPS**. Classify **MFA factor categories** and rank **SMS**, **push**, **TOTP**, and **FIDO2 passkeys/keys** by phishing resistance.
:::
