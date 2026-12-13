---
id: lpiweb-l-005
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-031.3
lang: en
title: Reading HTTP exchanges during a service incident
summary: Follow methods, URLs, response codes, cache rules, cookies, TLS, and sessions through a practical
  delivery issue.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview
  title: Overview of HTTP (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - HTTP is stateless, but not sessionless
  - defines the operation the client wants to perform
- url: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status
  title: HTTP response status codes (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - HTTP response status codes indicate whether a specific HTTP request has been successfully completed
  - 304 Not Modified
- url: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Caching
  title: HTTP caching (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - The HTTP cache stores a response associated with a request
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A regional clinic reports that staff see yesterday's appointment list after a release, while a newly submitted booking appears twice when a user refreshes. The web team also finds that one browser is sent back to sign-in after a proxy change. You need to trace the HTTP exchange and separate caching, request semantics, transport protection, and session state.

## What you need to know

### A request is more than a URL

An HTTP request identifies an operation and a target resource. A URL has a scheme, host, optional port, path, and optional query. A fragment such as `#details` is processed by the client, not sent in the request target. Avoid secrets in query parameters because URLs can enter history, logs, analytics, and referrer data.

The method communicates the intended operation. `GET` retrieves a representation and should not cause a user-visible state change. `HEAD` asks for metadata without the body. `POST` submits data, often creating a resource or triggering an action. `PUT` replaces a representation, `PATCH` applies a partial modification, and `DELETE` requests removal. Semantics help operators reason about retries. If a `POST` times out, retrying blindly may create a duplicate.

### Responses and status codes

The response contains a status code, headers, and often a body. The first digit groups the outcome: 2xx indicates success, 3xx redirects or cache validation, 4xx indicates a client-side request problem, and 5xx indicates a server-side failure. Read headers and application logs to narrow the diagnosis.

Common outcomes include `200 OK`, `201 Created`, and `204 No Content` for success with a representation, resource creation, and success without a body. `301` and `302` redirect. `304 Not Modified` permits reuse of a validated copy. `400` indicates a request problem, `401` an authentication problem, `403` refusal, and `404` a missing or undisclosed target. `500` and `503` indicate server-side problems, with `503` signaling temporary unavailability.

### Caching and conditional requests

A cache stores a response and may reuse it for a later request. A browser cache is private to one user agent; a shared cache may serve responses to multiple users. `Cache-Control` directives define whether and how a response may be stored and reused. For personalized appointment data, an accidental shared-cache policy can disclose information across users. For public versioned assets, caching can reduce repeat transfer and origin load.

An `ETag` lets a client validate a copy by sending `If-None-Match`; an unchanged representation can receive `304 Not Modified` without the full body. `Last-Modified` and `If-Modified-Since` provide a time-based alternative. Policy controls reuse, while a validator allows revalidation. Stale HTML may result from a long freshness lifetime, a proxy cache, or a changed file served at an unchanged URL.

### Cookies, sessions, and TLS

HTTP does not automatically remember application state between independent requests. A server can maintain a session and associate each request with it using a cookie. The cookie commonly carries an opaque identifier, while the server stores the session data. Treat that identifier as a credential. `Secure` limits cookie transmission to secure connections, `HttpOnly` prevents ordinary script access, and `SameSite` controls when browsers attach cookies in cross-site contexts. Cookie scope and expiration also matter. Never place passwords or sensitive personal data directly in a cookie.

TLS protects the connection between endpoints by encrypting traffic and helping authenticate the server when certificates validate correctly. HTTPS is HTTP carried over TLS. TLS does not establish that a user is authorized to see a record, and it does not prevent an application from caching the record incorrectly. A reverse proxy must preserve the correct external scheme and host information through a trusted configuration. If an application thinks a secure request was plain HTTP, it may generate insecure redirects or omit secure-cookie behavior.

### Delivery path and diagnosis

A browser may communicate through a proxy, content delivery network, load balancer, and application server. Each layer can change headers, cache a response, or log request metadata. Compare browser developer tools with server and proxy logs. Check method, path, status, cache headers, cookie presence, and timing. Avoid recording cookie values or sensitive query data in diagnostic tickets.

| Concern | Useful evidence | Typical distinction |
|---|---|---|
| Stale representation | `Age`, `Cache-Control`, `ETag`, `304` | Cache reuse or revalidation versus an origin serving old data |
| Duplicate submission | Method, request body, application record ID | Retried state-changing request versus repeated safe retrieval |
| Lost sign-in | `Set-Cookie`, `Cookie`, scheme and cookie attributes | Session association versus TLS and proxy interpretation |
| Failed delivery | Status code, response headers, proxy and origin logs | Client request issue versus upstream service failure |

## How it works in practice

The clinic publishes a schedule page at `/appointments?clinic=west`. After a deployment, staff report stale data. Open browser developer tools, disable the browser cache for the diagnostic session, reload, and record the request and response headers. Compare a request through the proxy with one to the approved test origin. Do not copy a live session cookie into the ticket.

An illustrative exchange could be:

```http
GET /appointments?clinic=west HTTP/1.1
Host: portal.example.test
Accept: text/html
If-None-Match: "schedule-v18"

HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Cache-Control: private, no-cache
ETag: "schedule-v19"
Set-Cookie: session=opaque-value; Secure; HttpOnly; SameSite=Lax
```

The request is a retrieval, and the validator identifies the browser's stored version. A `200` with a new entity tag means the server returned a representation. `private, no-cache` allows private storage but requires revalidation before reuse; it does not mean “never store.” The response's cookie asks the browser to retain a session identifier with the listed protections. In an actual incident, redact that value before sharing the exchange.

Check whether a repeat request sends `If-None-Match` and receives `304`. If so, confirm the source representation is current. If the proxy returns an older body without reaching the origin, inspect its cache key and freshness policy. If the origin itself returns old data, investigate application data and release state instead of changing browser settings.

The duplicate booking is a separate path. The browser sent a `POST` that created a booking, but a delayed response made the user uncertain. Verify the record using an authorized administrative view and correlate the request ID with application logs. Do not solve this by turning the action into `GET`; retrieval requests may be repeated by browsers, crawlers, and caches. A production application should define safe retry behavior for state-changing operations, for example by accepting an idempotency key and associating retries with the original operation. That application design is distinct from HTTP itself.

For the lost sign-in, check whether the browser sends the session cookie on the next HTTPS request. Confirm the application sees the correct scheme after the trusted proxy, and that cookie domain, path, expiration, and security attributes match the deployment. TLS protects the connection, but the server must still recognize the returned identifier.

## Common pitfalls

- **Treating all 2xx responses alike.** Read whether the response created a resource, returned a body, or completed without content.
- **Assuming a `304` is a server error.** It is a cache validation result that relies on the client's stored representation.
- **Using `GET` for an action.** Keep state changes on methods intended for submission so retrieval can be safely repeated and cached according to policy.
- **Calling `no-cache` “do not store.”** It means revalidate before reuse. Use an appropriate directive when storage itself is disallowed.
- **Assuming HTTPS fixes session behavior.** Check cookie scope, attributes, proxy scheme handling, and server-side session lookup.
- **Sharing raw request captures.** Redact cookies, authorization headers, personal query values, and other credentials before escalation.

## Exam focus

- Identify the method's purpose and the risk of repeating a state-changing request.
- Interpret status code classes and common individual response codes.
- Distinguish freshness policy from validators and `304` revalidation.
- Explain how cookies connect otherwise stateless HTTP requests to a session.
- Describe what TLS protects and what it does not decide for the application.
- Trace a response through client, proxy, cache, and origin evidence.

## Summary

- HTTP exchanges pair a request method and target with a response status, headers, and optional body.
- Methods communicate operation semantics and influence safe retries and caching.
- Cache directives govern reuse, while validators support revalidation.
- Cookies can associate requests with server-side sessions; protect the identifier.
- HTTPS protects transport, but authorization, cache policy, and session logic remain application concerns.
- Compare browser, proxy, and origin evidence to isolate delivery faults.
A cache stores a response and may reuse it later. A browser cache is private; a shared cache may serve multiple users. `Cache-Control` defines storage and reuse. An unsafe shared-cache policy can expose personalized appointment data, while public versioned assets can benefit from caching.
