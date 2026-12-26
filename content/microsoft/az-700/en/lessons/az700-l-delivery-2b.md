---
id: az700-l-delivery-2b
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-delivery-2]
lang: en
title: "Configure Application Gateway TLS and rewrite behavior"
summary: "Choose where TLS terminates, preserve secure backend encryption when required, and apply rewrite rules at the correct point in request processing."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
    title: "Azure Application Gateway HTTP settings configuration (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["for layer 7 proxy configurations that support HTTP and HTTPS protocols", "for layer 4 proxy (preview) configurations that support TLS", "host name application gateway allows for the connection", "pick host name from backend address"]
  - url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
    title: "Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["add, remove, or update HTTP request and response headers", "rewrite the host name, path, and query string of the request URL", "routing rule can have only one rewrite associated with it", "application gateway evaluates the contents of the http(s) requests and responses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare portal has moved its public TLS endpoint to Application Gateway. A compliance review finds that traffic from the gateway to the patient-record service still uses HTTP, and a legacy application also needs a response header added and an old URL path mapped to a new route. The network engineer must correct transport security while keeping rewrites narrow enough to avoid changing unrelated requests.
:::

## What you need to know

### TLS is configured on both sides of the gateway

An HTTPS listener accepts encrypted client traffic and uses a certificate to terminate TLS at Application Gateway. Termination lets the gateway inspect HTTP request attributes for routing and policy decisions. The backend connection is configured independently in backend settings. If the backend also uses HTTPS, encryption continues from the gateway to the server. This is end-to-end TLS across two separate TLS sessions, not one uninterrupted handshake from client to backend.

The listener certificate must match the public hostname and be valid for client trust. Backend HTTPS requires that Application Gateway can establish and validate the backend connection according to its configuration and platform requirements. Host name handling matters because the backend may select a site based on TLS SNI or the HTTP Host header. Use a deliberate backend hostname setting when the pool address is an IP or an internal name that differs from the public site name. Do not solve a certificate mismatch by disabling validation without an approved security design.

HTTP settings also define the backend port, request timeout, affinity, connection draining, and other connection behavior. The frontend port and backend port do not have to match. For example, a public listener may accept 443 and connect to a backend on 8443, provided the service and network security rules support it. Document the two legs separately to prevent an assumption that listener TLS automatically encrypts backend traffic.

### Rewrite sets change HTTP data

Rewrite rules can add, remove, or update request and response headers, and can rewrite URL path or query string values. A rewrite rule set is associated with a routing rule. Conditions inspect request or response data and determine whether an action runs. This is useful for adding a correlation header, removing a server-identifying header, or mapping a legacy path to a backend route without changing the client-facing URL.

Rewrites should not be confused with redirects. A rewrite changes what Application Gateway sends within the request flow. A redirect returns a response that tells the client to make a new request to a different URL. This affects browser address bars, caches, relative links, and application behavior. URL rewrite expressions and conditions must be tested with encoded paths, query strings, and headers that may be absent. Avoid broad patterns that rewrite static files or health checks unexpectedly.

The order of operations affects the result. A condition should evaluate the intended original or current value, and the destination backend must accept the rewritten path. A response header rewrite cannot repair a backend TLS handshake because it happens after a backend response exists. Likewise, a URL rewrite does not change DNS resolution or create an endpoint. Keep each transformation tied to a specific routing rule and use a test matrix for matching and nonmatching requests.

### Compare TLS and URL actions

| Requirement | Configuration | Effect |
| --- | --- | --- |
| Encrypt browser to gateway | HTTPS listener with certificate | TLS ends at the gateway |
| Encrypt gateway to backend | HTTPS backend setting | A separate TLS connection protects the backend leg |
| Backend site needs a specific host | Backend host name behavior | Aligns connection identity and application host handling |
| Change a header before forwarding | Request header rewrite | Backend receives the modified header |
| Change a header sent to the client | Response header rewrite | Client sees the modified response header |
| Change the backend URL without browser navigation | URL rewrite | Gateway forwards a changed path or query |
| Send the browser to another URL | Redirect action | Client makes a new request to the destination |

## How it works in practice

The portal's listener accepts HTTPS for `records.fabrikam.example` on port 443. The certificate is bound to the listener. The backend service listens on HTTPS 8443 and presents a certificate for `records.internal.fabrikam.example`. The operator configures backend HTTPS on port 8443 and sets the backend host behavior to the internal hostname expected by that service. The network security group permits the gateway subnet to reach port 8443, and the probe uses the same protocol and host requirements.

The gateway will not be considered healthy merely because the VM responds to ping. The engineer validates the backend certificate chain and name, checks the configured host value, and confirms the health probe reaches the intended readiness endpoint. If the service uses a private certificate authority, the team follows the supported trust configuration for its gateway generation and SKU. It does not silently fall back to cleartext HTTP to make the probe green.

The legacy application receives `/member/records/v1?id=42` from older clients, but the backend now serves `/records?id=42`. A URL rewrite condition matches the old path prefix and changes only the path component. The query string is preserved. The routing rule remains associated with the same backend pool and backend setting. The engineer tests the old path, a modern path, a query string with multiple parameters, and a request without the optional parameter.

An additional response header is added to support a downstream monitoring system. The rule checks the response status or another relevant condition before setting the header. The team verifies that the action does not overwrite an existing security header unintentionally. Header names are case-insensitive in HTTP semantics, but the configured rule should still use a consistent spelling for review. The portal's rewrite rule set editor exposes conditions and actions; deployment templates can encode the same resource relationships for repeatable rollout.

The validation matrix includes an external TLS handshake, certificate hostname and expiry inspection, a backend probe status, one matching rewrite, one nonmatching request, and the application's access log showing the final backend path. During rollout, a canary hostname uses the new rule set. If a rewrite sends valid traffic to a missing route, remove the rewrite association or restore the previous set while preserving the listener and backend pool. This limits rollback to the changed behavior.

:::predict The `records.fabrikam.example` listener completes client TLS, but requests to the records service fail after the gateway-to-backend connection changed to HTTPS on port 8443. The backend certificate names `records.internal.fabrikam.example`. Which checks separate a TLS identity issue from a rewrite issue?
First inspect backend TLS evidence: verify the backend setting uses HTTPS on 8443, the configured backend host behavior matches the certificate and service expectation, and the probe uses the required host and readiness path. Confirm that the gateway subnet can reach that port. Then inspect the application log for the backend path and compare a legacy request with a nonmatching request. A rewrite only affects requests that meet its condition, and a response header action cannot repair a handshake that failed before a backend response existed. Preserve the query string if the rule changes only the path. This sequence establishes whether the failure occurs during backend connection setup or after a request reaches the application.
:::

:::warning Common pitfalls
- Assuming an HTTPS listener encrypts the gateway-to-backend leg automatically.
- Configuring backend HTTPS without matching hostname, certificate, port, and probe expectations.
- Using a URL rewrite when the requirement is to make the client navigate to a new address.
- Changing a response header to address a failure that occurs before a backend response exists.
- Rewriting a broad path pattern that also captures health checks or static assets.
- Forgetting to preserve or intentionally transform query parameters during a URL rewrite.
:::

:::exam-lens Exam focus
- Treat listener TLS and backend TLS as independent configuration decisions.
- Match backend host name and port behavior to the backend certificate and application.
- Distinguish an internal URL rewrite from a client-visible redirect.
- Identify request and response header rewrite use cases and conditions.
- Validate rewrites against both matching and nonmatching traffic.
:::

## Summary

- An HTTPS listener terminates the client TLS session at Application Gateway.
- HTTPS backend settings create a separate encrypted gateway-to-server connection.
- Hostname, certificate, port, and probe settings must align for healthy TLS backends.
- Rewrite sets can modify headers and URL components within a routing rule.
- Redirects ask the client to make a new request; rewrites do not.
- Narrow conditions and a focused test matrix reduce unintended transformations.
