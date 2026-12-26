---
id: sx-l-2.4
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.4]
lang: en
title: "Design enterprise access and identity flows"
summary: "Connect identity lifecycle, authentication, federation, access models, policy decisions, and certificate management to a clear authorization boundary."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "NIST SP 800-63-4, Digital Identity Guidelines"
    checked: 2026-12-19
    expect: ["Digital Identity Guidelines"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-12-19
    expect: ["Zero Trust Architecture"]
  - url: https://www.rfc-editor.org/rfc/rfc9700.html
    title: "RFC 9700, Best Current Practice for OAuth 2.0 Security"
    checked: 2026-12-19
    expect: ["Best Current Practice"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional insurer merges with another company and must give claims staff access to a shared claims platform. Some employees change roles, contractors need short-term access, and a partner service exchanges status updates. The identity team proposes a single role for everyone and a shared integration account. The security architect must define how identities are created, how each request is authorized, and how access ends when the business need changes.
:::

## What you need to know

### Model the full identity lifecycle

An identity represents a person, device, process, or service that may request access. Identity proofing establishes that a person or entity is the one it claims to be. Authentication verifies a presented identity during a session. Authorization decides which actions that identity may perform on a particular resource. Logging records relevant decisions and activity for review. These functions are related, but one does not replace another.

Provisioning begins with an approved business need and an accountable owner. The workflow records the identity, role, allowed resources, approver, start date, and any expiry. Self-service can reduce administration for low-risk tasks, but it should follow defined approval and verification rules. Deprovisioning removes access when employment, contract, role, or service need ends. Timely removal matters for both human and non-human identities.

Access reviews compare current grants with current duties. Review the resource owner, group membership, application role, service identity, and privileged access. Remove grants that no longer have a purpose. If a team cannot explain why an identity has access, pause and verify ownership before renewing it. Contractor access should have an owner and end date. Service identities should have a named service owner, a documented purpose, and a rotation or retirement process for their credentials.

### Separate authentication from authorization

Authentication may use one or more authenticators, such as a memorized secret, a device-bound key, or a hardware authenticator. Choose assurance that fits the consequence of misuse and the population served. Stronger authentication does not justify broad authorization. A user who signs in successfully should receive only the access needed for the approved task.

Federation lets one identity provider issue an assertion that another service can evaluate. The identity provider (IdP) authenticates the user and supplies claims under an agreed protocol. The service provider (SP) consumes those claims and applies its own access policy. Single sign-on (SSO) can reduce repeated sign-ins, but it also concentrates importance in the IdP, account lifecycle, session policy, and recovery process. Maintain a reliable way to revoke access and investigate a session across both sides.

OAuth is an authorization framework that can grant a client limited access to a resource through an access token. OpenID Connect adds an identity layer used for federated sign-in. Do not treat every token as proof of user identity. Scope, audience, issuer, lifetime, client, and resource should align with the intended use. Register integrations, limit requested permissions, protect client credentials, and review granted access. Follow current protocol guidance from the relevant standard and platform provider.

Conditional access evaluates context such as identity, device state, network, location, time, or risk signals before or during a session. A rule should be understandable, tested, and tied to a response. Avoid making a single weak signal decisive for a high-impact decision. Provide recovery and exception handling that is monitored and approved. Attestation can provide evidence about a device or system state, but it should be interpreted with the policy and evidence source in mind.

### Choose an access control model for the resource

Role-based access control (RBAC) assigns permissions to job or service roles. It is straightforward when duties are stable and fit a manageable set of roles. Poorly designed roles accumulate permissions and become difficult to review.

Attribute-based access control (ABAC) evaluates attributes of the subject, resource, action, and context. It can express rules such as allowing a claims adjuster to update a record only for an assigned region. The model is flexible but depends on correct, current attributes and clear policy ownership.

Rule-based access control applies explicit conditions, such as a network or time rule. Mandatory access control uses centrally enforced labels and clearance rules. Discretionary access control allows resource owners to grant access under a defined model. These terms describe different policy approaches. A system can combine them, but the decision should remain explainable and auditable.

The policy decision point evaluates whether to allow an action. A policy enforcement point applies the decision at the resource boundary. In a distributed design, those functions may be provided by several components. Log the subject, resource, action, relevant decision, and result at a level appropriate for the service. Avoid storing secrets or excessive personal data in access logs.

### Operate certificates as managed identities

Public key infrastructure (PKI) binds public keys to identities through certificates issued under a trust policy. A certificate authority (CA) issues certificates. A registration authority (RA) may perform validation tasks delegated by the CA. A template defines approved certificate attributes and intended use in systems that support templates. Document who can request, approve, issue, renew, revoke, and audit certificates.

Certificate extensions carry information such as key usage, extended key usage, subject alternative names, and constraints. The relying service must evaluate whether the certificate is appropriate for the requested purpose. A certificate being unexpired does not mean it is trusted for every service or action. Protect private keys, limit access to issuance systems, and track certificate ownership and renewal dates.

Online Certificate Status Protocol (OCSP) stapling allows a server to provide a recent signed certificate status response during a TLS connection, subject to client and server support. Revocation and status checking need an operational plan. Certificate expiration, revocation, template changes, CA availability, and renewal failures can interrupt service. Automate reminders or renewal where appropriate, but monitor the result and maintain a recovery path.

## How it works in practice

The insurer onboards a contractor and a claims status integration during the merger.

1. A claims manager requests access for the contractor, states the business purpose, identifies required records, and sets an end date.
2. The data owner approves a limited claims role. The identity team provisions a named identity and the required authentication method.
3. The claims platform evaluates the user's role and assigned region before allowing an update. The decision and result are recorded without placing secrets in the log.
4. The partner integration receives a separate service identity. Its owner documents the purpose, resource scope, token audience, expiry, and support contact.
5. The identity team reviews the federation claims and group mappings with the service owner before enabling SSO for the merged workforce.
6. When the contract ends or an employee changes role, the source workflow triggers access removal or a new access review. The integration identity is disabled if the partner relationship ends.
7. Certificates used for the integration are inventoried with owners, intended uses, renewal dates, and revocation contacts.

A compact access record could be:

```text
Subject: Named claims contractor
Resource: Claims platform, assigned region only
Action: Read and update assigned records
Approver: Claims data owner
Authentication: Organization-approved authenticator
Expiry: Contract end date
Evidence: Request, approval, role grant, review, removal event
```

This process keeps identity, authorization, and lifecycle evidence linked. It avoids shared accounts and provides a clear way to remove access when a relationship changes.

## Comparison table

| Mechanism | Main decision | Strength | Design concern |
|---|---|---|---|
| RBAC | Which permissions belong to a defined role? | Easier to explain for stable job duties | Roles can grow too broad |
| ABAC | Do subject, resource, action, and context attributes satisfy policy? | Supports precise contextual decisions | Attribute quality and ownership matter |
| Federation | Which trusted identity claims may a service accept? | Central sign-in and identity reuse | Claims, account lifecycle, and revocation cross service boundaries |
| Conditional access | Does current context meet session policy? | Adapts requirements to context | Signals can be stale or incorrectly treated as decisive |
| PKI certificate | Does a trusted issuer bind this key to an intended identity and use? | Supports service and device identity | Issuance, key protection, renewal, and revocation must be operated |

:::predict A claims contractor changed regions yesterday. The identity provider now sends the new region claim, but the claims application still grants the former regional role and its access review is due next month. Which control should happen now?
Have the claims resource owner review and correct the application authorization immediately, then verify effective permissions and retain change evidence. Fresh authentication and a current claim do not prove that the relying application updated its local grant. The scheduled review is not a reason to leave a known stale authorization in place.
:::

:::warning Common pitfalls
- Treating successful authentication as permission for every resource. Apply authorization at the service and resource boundary.
- Giving all users one broad role. Map permissions to duties and review the grants over time.
- Treating OAuth access tokens as universal identity proof. Validate the token's issuer, audience, scope, and intended use.
- Leaving contractor and service identities without owners or expiry. Make lifecycle removal an explicit workflow.
- Assuming SSO removes the need to deprovision each service. Confirm federation mappings and local grants are removed.
- Allowing certificates to renew without ownership or intended-use review. Maintain inventory, renewal, revocation, and recovery records.
:::

:::exam-lens Exam focus
- Separate proof of identity, authentication, authorization, and accounting.
- Select RBAC, ABAC, or other policy models based on duties, attributes, and resource requirements.
- Explain IdP and SP responsibilities in federation and SSO.
- Apply least privilege, conditional context, and lifecycle removal to human and service identities.
- Manage PKI roles, certificate purpose, status, expiry, and revocation as an operational process.
:::

## Summary

- Identity architecture includes people, devices, processes, and services.
- Provisioning and deprovisioning should follow approved lifecycle events.
- Authentication confirms a session; authorization limits what that session can do.
- Federation, tokens, and access models require clear scope, ownership, and logs.
- Certificates need protected keys, defined use, renewal, revocation, and accountable owners.
