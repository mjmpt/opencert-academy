---
id: sp8-l-4.5
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.5]
lang: en
title: "\"Identity and access management: provisioning, identity proofing, federation, SSO and MFA\""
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

## Scenario

A marketing agency with 300 staff uses 45 cloud applications. Each one has its own login. When a designer left last month, IT disabled her email but forgot the file sharing and social media tools, and she posted from a client's account a week later. New hires wait three days for access. The managing director asks IT to fix both problems with single sign-on and automated provisioning, and to add MFA that resists phishing.

## What you need to know

### The account life cycle

- **Provisioning**: create accounts and grant access when someone joins. Automated provisioning from the HR system means accounts appear on day one with the right groups.
- **Permission assignment**: give rights by role rather than one by one, so a move between teams changes rights cleanly.
- **Deprovisioning**: disable and remove access when someone leaves, everywhere at once. This is where the agency failed.
- **Identity proofing**: confirm that a person is who they claim before issuing credentials. NIST SP 800-63-4 sets identity assurance levels that describe how strongly identity was proved, for example by checking documents in person or remotely.
- **Attestation**: managers periodically confirm that their staff still need the access they have.

### Directory and protocols

- **LDAP**: Lightweight Directory Access Protocol, a standard way to query and update directories such as Active Directory. Use LDAP over TLS (LDAPS) to protect credentials in transit.
- **Single sign-on (SSO)**: one authentication gives access to many applications.
- **Federation**: trust between separate identity systems, so users from one organization or identity provider can use another's services without a new account.
- **SAML**: Security Assertion Markup Language. The **identity provider (IdP)** authenticates the user and sends a signed XML assertion to the **service provider (SP)**. Common for enterprise web SSO.
- **OAuth 2.0**: RFC 6749 defines a framework that lets an application get limited access to a resource on behalf of a user, with an access token issued by an authorization server. It is about **authorization**, not about proving who the user is.
- **OpenID Connect (OIDC)**: an identity layer on top of OAuth 2.0 that adds an ID token, so apps can authenticate users.
- **Interoperability**: choose apps and IdPs that support the same standards, or SSO and provisioning will not work.

| Protocol | Main job | Token or format | Typical use |
|---|---|---|---|
| LDAP | Directory queries | Directory entries | Apps checking group membership |
| SAML 2.0 | Web SSO, authentication | Signed XML assertion | Enterprise SaaS sign-in |
| OAuth 2.0 | Delegated authorization | Access token | App calling an API for a user |
| OpenID Connect | Authentication on OAuth | ID token (JWT) | Modern web and mobile sign-in |

### Multifactor authentication

MFA combines factors from different categories:

- **Something you know**: password, PIN.
- **Something you have**: phone app, hardware token, smart card, security key.
- **Something you are**: fingerprint, face.
- **Somewhere you are**: location, used as a signal rather than a full factor.

Two passwords are still one factor.

Methods:

- **Hard tokens**: dedicated devices that show codes or hold keys.
- **Soft tokens**: authenticator apps generating time-based codes.
- **Push notifications**: approve on the phone. Vulnerable to fatigue attacks where users approve to stop repeated prompts; number matching helps.
- **SMS codes**: better than nothing, but open to SIM swapping and interception.
- **Security keys and passkeys**: FIDO2 credentials bound to the site's origin. A fake site cannot get a valid response, so they resist phishing. Windows supports passkeys stored on the device, protected by Windows Hello.
- **Biometrics**: convenient, usually releasing a local key rather than being sent over the network.

### Single sign-on risks

SSO concentrates risk as well as convenience. If an attacker takes over one IdP account, every connected application is open. Protect the IdP accordingly: phishing-resistant MFA, conditional access rules based on device health and location, short session lifetimes for sensitive apps, and alerts on unusual sign-ins. Keep a small number of emergency access accounts that do not depend on the normal MFA path, store their credentials securely, and monitor every use. Review which apps are connected and remove those no longer used, since each trust relationship is a path into the organization.

### Identity for workloads

Not every identity is a person. Applications, scripts and cloud services also authenticate. Give each workload its own identity, such as a managed identity or a service principal with a certificate, instead of sharing a human account or storing a password in code. The same life cycle applies: create it with a purpose, give it least privilege, review it and remove it when the workload is retired.

## How it works in practice

The IT lead's plan:

```text
Phase 1 (weeks 1-3): SSO
  IdP: cloud identity provider, HR system as source of truth
  Apps: 38 of 45 support SAML or OIDC -> connect them
        7 without SSO -> password vault with shared access logging
Phase 2 (weeks 3-5): Provisioning
  SCIM provisioning to apps that support it (31 of 38)
  Joiner: HR hire date -> account + role groups on day one
  Leaver: HR end date -> IdP account disabled at 17:00 -> SSO apps blocked
          -> SCIM deprovisions app accounts within 1 hour
Phase 3 (weeks 4-8): MFA
  All staff: passkeys or security keys; authenticator app with number
  matching as fallback; SMS disabled
  Admins: security keys only
Quarterly: manager attestation of app access
```

### How SAML sign-in flows

```text
1. User opens files.example-saas.com (SP)
2. SP redirects browser to the agency IdP with a SAML request
3. IdP authenticates user (passkey) and checks policy
4. IdP returns a signed SAML assertion to the browser
5. Browser posts the assertion to the SP; SP verifies the signature and logs user in
```

### Why disabling at the IdP matters

With SSO, the IdP is the front door. Disabling the account there blocks every connected app at once. SCIM provisioning then removes the app-side accounts too, so nothing is left behind for a former employee to use.

## Common pitfalls

- **Disabling email only at offboarding.** Disable at the IdP and deprovision every app.
- **Treating OAuth as authentication.** OAuth delegates authorization. Use OpenID Connect to sign users in.
- **Counting two passwords as MFA.** Factors must come from different categories.
- **Relying on SMS or simple push for admins.** Use phishing-resistant methods such as security keys or passkeys.
- **Skipping attestation.** Access grows silently without regular review.

## Exam focus

- Describe provisioning, deprovisioning, identity proofing and attestation.
- Compare LDAP, SAML, OAuth 2.0 and OpenID Connect, and explain SSO and federation.
- Classify MFA factors and choose methods by phishing resistance.
- Identify the fix for an offboarding gap in a scenario.

## Summary

- Automate joiner and leaver steps from the HR source of truth.
- Identity proofing confirms who someone is before credentials are issued.
- SAML and OIDC give SSO. OAuth 2.0 delegates authorization.
- Federation lets separate identity systems trust each other.
- MFA needs different factor categories. Passkeys and security keys resist phishing.
