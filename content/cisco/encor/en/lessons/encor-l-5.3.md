---
id: encor-l-5.3
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-5.3]
lang: en
title: "REST API security: transport, tokens and authorization for network APIs"
summary: "HTTPS with certificate validation protects API credentials and payloads. Bearer tokens carry scoped delegated permission with limited lifetime. Basic authentication repeats full credentials and offers no scope model. Authorization decides method and resource access after authentication succeeds. Audit logs and secret hygiene make API access accountable in operations."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc6750.txt
    title: "RFC 6750, OAuth 2.0 Bearer Token Usage (IETF)"
    checked: 2026-12-10
    expect: ["Bearer Token"]
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "RFC 8446, The Transport Layer Security Protocol Version 1.3 (IETF)"
    checked: 2026-12-10
    expect: ["Transport Layer Security"]
  - url: https://www.rfc-editor.org/rfc/rfc6749.txt
    title: "RFC 6749, The OAuth 2.0 Authorization Framework (IETF)"
    checked: 2026-12-10
    expect: ["OAuth 2.0 Authorization Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A cloud operations team exposes a small REST API that reads interface state from branch routers for a dashboard. The first version relies on a long lived administrator password sent over basic authentication and a shared API key embedded in scripts. A security review requires HTTPS everywhere, short lived bearer tokens, least privilege scopes and an audit trail per client. The engineer must describe how transport security, token issuance and authorization checks combine before any API design details matter.
:::

## What you need to know

### Transport security protects credentials and payloads in transit

REST APIs run over HTTPS so TLS encrypts requests and responses and authenticates the server through certificates. Without TLS, bearer tokens, basic credentials and configuration payloads cross networks in readable form. Certificate validation on clients prevents man in the middle substitution, while server authentication of clients can use mutual TLS in tightly controlled machine designs. Exam answers treat HTTPS as a precondition for token based APIs rather than an optional enhancement. TLS versions and cipher choices follow platform policy, with modern guidance favoring current TLS versions and strong suites. The objective level expectation is conceptual: confidentiality, integrity and peer authentication for the API channel. A stem that sends credentials over plain HTTP to an API endpoint fails on transport grounds before token lifetime is considered. A stem that presents a valid token over HTTPS to the correct server passes the transport layer and moves the decision to authorization scope and token validity. Keeping those layers separate prevents answers that fix token expiry by adding encryption, or fix encryption by shortening tokens

### Bearer tokens carry delegated authorization

OAuth 2.0 frameworks issue access tokens that a client presents in the Authorization header using the Bearer scheme. The token represents permission granted for a defined scope and lifetime, often after a user or client authentication flow at an authorization server. Short lived access tokens limit damage when a token leaks from a script or log. Refresh patterns renew access without asking users for passwords repeatedly. Token introspection or signature validation lets APIs check validity, audience and scope fields. JSON Web Tokens can carry signed claims that the API verifies locally, although revocation and key rotation design must be stated. Exam vocabulary distinguishes access token from password and from API key. A password proves an identity at each login. An API key often identifies a client application and may be long lived. A scoped bearer token proves delegated permission for specific resources until expiry. A stem that needs per client audit and least privilege scopes points toward token issuance with scopes tied to the dashboard read role

### Basic authentication and API keys have narrow safe roles

HTTP Basic authentication sends a username and password, conventionally base64 encoded rather than encrypted, on each request. Over validated HTTPS it can serve simple machine integrations, yet it repeats the full credential on every call and offers no scope, expiry or delegation model. Static API keys improve client identification and can be rotated, yet a leaked key in source code grants the same access until rotation. Neither mechanism is automatically forbidden by the blueprint. The secure design question is exposure context. Internal lab APIs behind mutual TLS and network controls may accept basic patterns with strong passwords and rotation. Internet facing or multi tenant APIs require token frameworks with scopes, expiry and revocation. Exam options that call base64 encoding encryption fail a factual check. Options that present an API key as scoped authorization fail a conceptual check unless the API explicitly binds scopes to keys. Students should name what each credential proves: identity, client identity or delegated permission. That naming predicts the next requirement the stem will impose

### Authorization, input validation and audit complete the design

Authentication establishes the caller. Authorization decides whether that caller may perform the requested operation on the addressed resource. A read only dashboard token must not approve a PUT request that changes interface configuration, even over HTTPS with a valid token. APIs should enforce least privilege scopes per resource and method, validate input against the data model, reject oversized or malformed payloads and return errors without leaking internal detail. Rate limiting protects availability and slows credential guessing. Audit logging records client identity, operation, resource and outcome for investigations. Secrets handling rules complete the operational picture: tokens are not committed to repositories, scripts retrieve short lived tokens at runtime and rotation is tested before expiry in production. Exam stems compress those controls into scenario cues such as a token leaked in a script, an overprivileged dashboard key or errors that expose stack traces. Each cue maps to one control layer. Naming the layer and the corrective control is the descriptive skill this objective expects

## How it works in practice

The dashboard integration requests a read scoped bearer token over HTTPS, calls a RESTCONF style read and records denied write attempts. The HTTP fragments below show the request shape and the authorization outcome.

```text
GET /restconf/data/ietf-interfaces:interfaces/interface=GigabitEthernet0/0/1 HTTP/1.1
Host: router.example.net
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.example
Accept: application/yang-data+json

HTTP/1.1 200 OK
Content-Type: application/yang-data+json
{
  "ietf-interfaces:interface": {
    "name": "GigabitEthernet0/0/1",
    "admin-status": "up",
    "oper-status": "up"
  }
}
PUT attempt with the same read scoped token returns approval denied by scope policy
```

The paired outcome demonstrates the layer separation. Transport over HTTPS protects the bearer token and the interface payload in transit. The bearer token authenticates the dashboard client for the requested read. Authorization then approves a GET on interface state because the token scope covers read operations, and returns the modeled resource with a success status. The same token presented for a PUT configuration change fails at authorization because write scopes were never granted to the dashboard role. Authentication success and authorization denial coexist in that result, which is exactly the distinction the review required.

The remediation record also removes the long lived password from scripts. Automation retrieves short lived tokens at runtime, stores no reusable secret in the repository and alerts before token expiry blocks the dashboard. Audit logs tie each request to the dashboard client identity and outcome code. The API remains simple for its stated purpose, yet every security layer now has a named control and a test. That structure is the descriptive answer the objective expects students to produce from a scenario cue list

### Comparison

| Control layer | Question answered | Failure symptom |
| --- | --- | --- |
| TLS transport | Is the channel encrypted and server authenticated | Credentials readable or endpoint impersonated |
| Bearer token | Which client holds what delegated permission until expiry | Valid login with unlimited lifetime access |
| Authorization scope | May this caller perform this method on this resource | Read token accepted for a configuration PUT |
| Audit logging | Who requested what with which outcome | Incident review cannot attribute API calls |

:::warning Common pitfalls
- Calling base64 encoded basic credentials encrypted when HTTPS is absent.
- Embedding a long lived token in scripts that are committed to source control.
- Granting write scopes to a dashboard that only needs interface reads.
- Treating a valid token as approval for every method on every resource.
- Returning detailed internal errors that help an attacker map the API surface.
:::

:::exam-lens Exam focus
- Require validated HTTPS before discussing tokens, keys or basic credentials.
- Separate credential proof, client identity and delegated scoped permission.
- Enforce least privilege authorization per method and resource with denial tests.
- State secret handling, rotation, rate limiting and audit logging expectations.
:::

:::predict An HTTPS API request gets 401. Certificate validation succeeds and the token is unexpired, but its audience names another service. What is the next action?
Request a token for the intended API audience, then test the required read scope with a harmless GET.
:::

## Case review and decision evidence

A monitoring client receives HTTP 401 after its script was moved to a new host. The request uses HTTPS and the server certificate validates, but the API audit record says the bearer token audience does not match this service. A competing explanation is an expired token; checking expiry shows it remains valid. A second possibility is insufficient scope, but the request is rejected before the required read scope is evaluated. Obtain a token for the intended API audience through the approved client flow, then verify the read scope and retry a harmless GET. Do not copy a long-lived administrator token into the new script as a shortcut. Keep TLS certificate validation enabled; successful encryption cannot make a token intended for another service acceptable. Confirm that logs omit token values while retaining client identity, requested resource, outcome, and timestamp. If the same client later attempts a write, authorization should deny it even when the token is valid for read access. This sequence distinguishes transport trust, token validity, and resource authorization, and provides a minimal test for each layer.

A valid, unexpired token can still be rejected because it was issued for a different audience. Fix token issuance context first, then evaluate scope and method authorization independently.

## Summary

- HTTPS with certificate validation protects API credentials and payloads.
- Bearer tokens carry scoped delegated permission with limited lifetime.
- Basic authentication repeats full credentials and offers no scope model.
- Authorization decides method and resource access after authentication succeeds.
- Audit logs and secret hygiene make API access accountable in operations.
