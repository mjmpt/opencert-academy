---
id: cissp-l-5.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-5.3]
lang: en
title: "Federated identity with a third-party service"
summary: "How federation works between an identity provider and a relying party, how SAML, OAuth 2.0 and OpenID Connect differ, on-premises, cloud and hybrid deployment, provisioning with SCIM, and the risks to manage."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/c/4/final
    title: "SP 800-63C-4, Federation and Assertions (NIST)"
    checked: 2026-11-25
    expect: ["federation"]
  - url: https://csrc.nist.gov/glossary/term/security_assertion_markup_language
    title: "Security Assertion Markup Language (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["assertion"]
  - url: https://datatracker.ietf.org/doc/html/rfc6749
    title: "RFC 6749, The OAuth 2.0 Authorization Framework (IETF)"
    checked: 2026-11-25
    expect: ["oauth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing company moves its HR system to a SaaS provider. The vendor offers local usernames and passwords by default. The HR director likes the idea because "it works on day one". The CISO does not: 4,000 employees would get another password, the SaaS would not see MFA from the corporate identity provider, and when someone leaves, their HR SaaS account would stay active until someone remembers to delete it. The decision paper must explain federation, pick the right protocol, and describe how accounts will be created and removed automatically.
:::

## What you need to know

### What federation is

**Federated identity** is a trust relationship between organizations or systems. One party, the **identity provider (IdP)**, authenticates the user. The other party, the **service provider (SP)** or **relying party (RP)**, accepts a statement from the IdP, called an **assertion** or token, instead of authenticating the user itself. NIST SP 800-63C-4 describes federation and assertions, including **federation assurance levels (FAL)** that grow with stronger protection of the assertion.

Benefits: one set of credentials, the IdP's MFA applies everywhere, and disabling the account at the IdP blocks new sign-ins to every federated service. Costs: dependence on the IdP and careful configuration of the trust.

### The trust relationship

Before any user signs in, the IdP and the SP exchange **metadata**: entity identifiers, endpoints and signing certificates. The SP will only accept assertions signed with the IdP's key. When a certificate expires or is rotated, both sides must update, or sign-ins fail.

### SAML 2.0

The **Security Assertion Markup Language** uses XML assertions signed by the IdP. In the common browser flow, the user goes to the SP, is redirected to the IdP, signs in, and returns with a signed assertion that the SP validates. SAML is widespread for enterprise web applications and SaaS. It is a mature standard but less suited to mobile apps and APIs.

### OAuth 2.0

**OAuth 2.0** (RFC 6749) is an **authorization** framework. It lets a client application obtain an **access token** to call an API on behalf of a resource owner, without receiving the owner's password. Roles are the resource owner, the client, the authorization server and the resource server. **Scopes** limit what a token allows. OAuth on its own does not tell the client who the user is; using it as a sign-in mechanism without an identity layer leads to security mistakes.

### OpenID Connect

**OpenID Connect (OIDC)** adds an identity layer to OAuth 2.0. The authorization server, acting as an OpenID provider, issues an **ID token** that states who the user is and how they authenticated. OIDC is common for modern web, mobile and cloud applications.

| Protocol | Main purpose | Token format | Typical use |
|---|---|---|---|
| SAML 2.0 | Authentication and attribute exchange (SSO) | Signed XML assertion | Enterprise web SSO to SaaS |
| OAuth 2.0 | Delegated authorization for APIs | Access token (format not fixed by the framework) | Apps calling APIs for a user |
| OpenID Connect | Authentication on top of OAuth 2.0 | ID token (JWT) plus access token | Modern web and mobile sign-in |

### Deployment models

- **On-premises**: the IdP runs in the organization's data center, often linked to the internal directory, and federates outward to cloud services.
- **Cloud**: the IdP is a cloud identity service; the directory and federation are managed as a service.
- **Hybrid**: the internal directory synchronizes with a cloud IdP, or both run in parallel during migration. Hybrid is common and needs careful control of the synchronization link, because it connects two trust domains.

### Provisioning with SCIM

Federation handles sign-in, but many SaaS applications still need an account record. **SCIM** (System for Cross-domain Identity Management) automates account creation, updates and deactivation from the IdP to the SaaS. **Just-in-time provisioning** creates the account at first sign-in from assertion attributes, but usually cannot delete it later. SCIM closes that gap.

### Risks

- A compromised IdP opens every connected service; protect it with phishing-resistant MFA for admins, monitoring and strict change control.
- Stolen tokens or session cookies can be replayed; use short token lifetimes and bind tokens where supported.
- Misconfigured trust, such as accepting unsigned assertions or the wrong audience, lets attackers forge sign-ins.
- Consent phishing in OAuth: users grant a malicious app broad scopes; restrict which apps users can approve.

### Choosing between SAML and OIDC

When a vendor supports both, the choice usually follows the application type. Browser-based enterprise applications work well with either, and SAML is often the default in older SaaS products. Mobile apps, single-page applications and services that also call APIs fit OIDC better, because the same authorization server issues ID tokens for sign-in and access tokens for the API calls. Whatever the protocol, the security checks are the same: signed tokens, a correct audience, short lifetimes and a protected identity provider.

## How it works in practice

### The HR SaaS decision

```text
Protocol:     SAML 2.0 (vendor supports it; OIDC not available in this product)
IdP:          corporate cloud IdP with phishing-resistant MFA
Attributes:   employee ID, email, department (no more than the SaaS needs)
Provisioning: SCIM from the IdP; HR SaaS local passwords disabled
Leavers:      account disabled at IdP -> SCIM deactivates SaaS account within minutes
Emergency:    one break-glass local admin in the SaaS, password in the vault, alerting on use
Review:       signing certificate expiry tracked; annual review of the trust settings
```

### A sign-in step by step

1. An employee opens the HR SaaS URL.
2. The SaaS redirects the browser to the corporate IdP with a SAML request.
3. The IdP authenticates the employee with MFA and applies conditional access rules.
4. The IdP returns a signed assertion for the HR SaaS audience.
5. The SaaS validates the signature, audience and time, then starts a session.

:::predict A SaaS provider changes its SAML integration after a product update, and the first test sign-in presents a signed assertion for a different application audience. Should the service accept the assertion?
No. The service must reject it because the audience does not identify this SaaS application, even though the assertion has a valid signature. The application owner should pause rollout, compare the configured entity identifiers and the provider’s documented integration values, and test with an account without administrative permissions. Verify signature validation, issuer, audience, destination, timestamps, and the intended subject identifier before enabling the change for staff. Confirm that the assertion contains only attributes the application needs. A test that merely reaches a landing page is insufficient if it does not verify the identity and access outcome. Keep the prior configuration available for controlled rollback and record who approved the change. After rollout, review sign-in failures and unexpected account creation. Federation moves authentication to the identity provider, but the relying application still has to validate the assertion correctly and apply its own authorization rules.
:::

```oca-lab
{
  "id": "cissp-5-3-fed-branch-v1",
  "type": "branch",
  "title": "Review a federation change",
  "start": "audience",
  "nodes": {
    "audience": {
      "prompt": "A signed SAML assertion names a different SaaS audience after an update. What should the application owner do?",
      "choices": [
        {
          "label": "Reject the assertion and verify the configured audience before rollout.",
          "verdict": "best",
          "outcome": "The mismatched sign-in is blocked pending validation.",
          "explain": "A valid signature does not make an assertion intended for another service acceptable.",
          "next": "attributes"
        },
        {
          "label": "Accept it because the signature is valid.",
          "verdict": "avoid",
          "outcome": "The service may accept an assertion meant for another audience.",
          "explain": "Signature validation and audience validation serve different purposes."
        }
      ]
    },
    "attributes": {
      "prompt": "The audience is corrected. The assertion also includes payroll and home address fields that the SaaS does not use. What is the next review action?",
      "choices": [
        {
          "label": "Remove unneeded attributes and test sign-in with a low-privilege account.",
          "verdict": "best",
          "outcome": "The integration uses less data and confirms the intended access result.",
          "explain": "A controlled test checks both identity mapping and data minimization."
        },
        {
          "label": "Keep the extra fields for possible future features.",
          "verdict": "avoid",
          "outcome": "Unneeded personal data continues to cross the trust boundary.",
          "explain": "Attributes should be limited to the application's documented need."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using OAuth alone as authentication.** OAuth is for authorization; use OIDC for sign-in.
- **Federating sign-in but not deprovisioning.** Without SCIM or another process, accounts linger in the SaaS.
- **Leaving local passwords enabled after federation.** Users and attackers bypass the IdP.
- **Sending too many attributes.** Share only what the service needs.
- **Forgetting certificate rotation.** Expired signing certificates break sign-in for everyone.
- **Under-protecting the IdP.** It becomes the key to every connected service.
:::

:::exam-lens Exam focus
- Explain the roles of identity provider and relying party in federation.
- Compare SAML, OAuth 2.0 and OpenID Connect and pick one for a scenario.
- Describe on-premises, cloud and hybrid federation models.
- Explain how SCIM provisioning complements federated sign-in.
- Identify federation risks and their controls.
:::

## Summary

- Federation lets a relying party trust an identity provider's signed assertion.
- SAML is XML-based enterprise SSO; OAuth 2.0 delegates authorization; OIDC adds authentication.
- Federation can be on-premises, cloud or hybrid; hybrid links two trust domains.
- SCIM automates account creation and removal in the service.
- Disable local passwords and keep one monitored break-glass account.
- Protect the IdP and its signing keys as critical assets.
