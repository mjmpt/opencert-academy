---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: en
title: Configure Front Door routes, origins, TLS, caching, and rules
summary: Build a Front Door request path from endpoint and domain through routes and
  origin groups, then apply TLS, caching, acceleration, and URL rules.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional media company is moving its customer portal behind Azure Front Door. The change ticket asks for one global hostname, two web origins in separate regions, HTTPS for customers, and a redirect from the old host name. The release manager also wants static assets cached close to users while API calls continue to reach the application. You must build the request path from endpoint through route to origin group, then set TLS and rules without confusing edge behavior with application behavior.
:::

## What you need to know

### Front Door's place in the request path

Azure Front Door is a global application delivery service at the HTTP layer. A client resolves a Front Door endpoint and connects to an edge point of presence. Front Door evaluates the request against its configured domains, routes, rules, and origin configuration, then forwards it to an origin when the request is not served from cache. The user sees the public hostname. The backend sees a request forwarded through the Front Door service. This is different from a regional Layer 4 load balancer, which distributes TCP or UDP flows without evaluating URL paths or HTTP hostnames.

Treat the configuration as a chain. An endpoint gives the deployment a globally reachable name. A custom domain lets the service answer for a hostname that your organization controls. A route binds one or more domains and path patterns to an origin group and defines protocol, forwarding, and cache behavior. A rule set can change selected requests before or during routing behavior. An origin is an actual backend address. An origin group collects origins and controls health-based selection. Missing one link can make a healthy backend unreachable through the expected hostname.

Front Door is not an application server. It does not repair an application response, make a private backend public by magic, or make a stateful service stateless. The application still owns authentication, authorization, session design, and correct response codes. Front Door can improve entry, global distribution, acceleration, and edge policy. Keep those responsibilities separate when drawing the architecture and debugging a failed request.

### Select the tier from required capabilities

The study guide expects you to choose a tier from requirements. Compare the requested features rather than choosing by habit. Standard is intended for common content delivery and application acceleration needs. Premium adds security and private connectivity capabilities, including origin access through Private Link where supported. The premium tier is relevant when the origin must not accept direct public ingress and the request path must use a managed private connection. Confirm origin type and region support before promising that a specific private origin combination is available.

A tier decision affects more than price. It controls which features can be configured and which security boundary can be enforced. A public origin can be restricted to accept Front Door traffic using supported origin protection controls, but that is not equivalent to a private endpoint. Private Link gives a private network path to a supported origin. If policy says the service must have no public network exposure, document that exact requirement and select a supported Premium design. If the origin is already private behind an internal load balancer or a supported platform service, verify the specific origin integration before building the route.

### Origins and origin groups

An origin is the destination Front Door contacts. Depending on the supported origin type, it may be a hostname or address for an application service, storage endpoint, or other backend. The origin hostname, certificate name, HTTP host header, and backend listener name have related but distinct roles. For HTTPS, the certificate presented by the origin must be valid for the name Front Door uses to validate the backend connection. The host header sent to the application must also match how the application routes requests. A mismatch can produce a TLS failure, a default site, or an application error even when DNS and network reachability work.

An origin group is a logical set of backends. It can have health probes and load balancing settings. Health checks help Front Door avoid sending new requests to an unhealthy origin. They do not prove that every customer transaction works. A probe that requests `/health` may pass while a database-dependent checkout route fails. Choose a lightweight path that reflects meaningful readiness without making one transient dependency failure eject all origins. Configure the probe protocol, path, interval, and expected response deliberately, then observe the backend logs during a controlled test.

Priorities and weights solve different distribution problems. Priority expresses failover order. Weight influences traffic distribution among eligible origins at the same priority. If two origins are intended to share normal load, give them the intended priority and relative weights. If one is a standby, use a lower preference through the supported priority configuration. Health status remains part of eligibility. Do not rely on weight to make an unhealthy primary receive traffic.

### Routes match requests

A route associates a domain with path patterns and an origin group. A request must match the configured domain and path behavior to be forwarded as intended. A route for `/images/*` can direct image requests to a storage origin group, while `/api/*` can target the application group. Route order and overlapping patterns deserve review because a broad match can capture requests intended for a more specific behavior. Test representative URLs, including the root path, a nested path, query strings, and an unknown path.

A route also controls protocol handling. Decide whether HTTP requests redirect to HTTPS or are accepted, and decide the forwarding protocol to the origin. Edge HTTPS termination means the client-to-Front-Door connection is encrypted. End-to-end TLS additionally encrypts the Front-Door-to-origin connection. For customer credentials or sensitive data, enable HTTPS on both legs. TLS termination at the edge does not mean the backend connection is automatically encrypted.

Custom domains require proof of control and DNS configuration. The public DNS record directs the custom name to the Front Door endpoint using the supported record arrangement. The domain must be associated with the relevant endpoint and route. Certificate provisioning and domain validation have their own status. A DNS change can take time to appear through caches, so check the authoritative record and Front Door domain state instead of repeatedly changing unrelated route settings.

### Rules, caching, and acceleration

A rule set handles request or response transformations based on conditions. Typical uses include redirects, URL rewrites, header changes, and selectively changing route behavior. A redirect tells the client to make a new request to another URL. A rewrite changes the URL used for origin routing while keeping the client-facing URL stable. Choose between them based on whether the browser should show and request the new address. A redirect can affect bookmarks and client caches. A rewrite is useful when the backend path differs from the public path.

Caching is appropriate when a response can safely be reused for later requests. Static images, versioned scripts, and public downloads are common candidates. Personalized account responses and rapidly changing transactional data generally should not be cached without a carefully designed cache key and response policy. Cache behavior interacts with origin response headers and route settings. A cache hit can hide an origin deployment or configuration issue during a test. Use a unique test object or controlled purge when validating a changed response, and never assume that a successful edge response proves a fresh origin fetch occurred.

Traffic acceleration reduces the distance or network cost between a user and the application through the global edge network. Acceleration does not reduce the application's own processing time or fix a slow database query. Measure the complete path, including client DNS, edge response, origin time, and application dependencies. Avoid describing acceleration as a guarantee of lower latency for every user or every request.

### Compare the decisions

| Requirement | Configuration choice | Reason |
| --- | --- | --- |
| One public application entry across regions | Front Door endpoint with a route | Global HTTP entry and origin selection |
| URL path sends requests to different backends | Separate routes or rule behavior | Front Door can evaluate HTTP request properties |
| Browser address should change to a replacement URL | Redirect rule | The client receives a redirect response |
| Backend path changes while public URL stays | Rewrite rule | The client continues using the original URL |
| Origin must not expose public ingress | Supported Premium Private Link origin | Uses a private connection for supported origin types |
| Immutable public script can be reused | Route caching configured for that content | Repeated requests may be served at the edge |
| Customer-specific API response | Disable or tightly control caching | Avoid serving one user's response to another |

## How it works in practice

Assume `portal.contoso.example` serves the customer interface. The application has two origins, `portal-east.azurewebsites.net` and `portal-west.azurewebsites.net`. A storage origin serves versioned assets under `/assets/`. The public route sends `/assets/*` to a storage origin group and other paths to the application origin group. Both application origins use HTTPS. The east origin is primary, and west is intended for failover.

First create the Front Door profile at the tier that satisfies the origin security and delivery requirements. Create an endpoint, then define the two origin groups. Add each application origin with the correct origin hostname and backend host header. Set HTTPS for the origin protocol and validate the certificate name. Configure the east and west origin priorities to represent primary and failover behavior. Add a health probe path such as `/ready` only after the application team confirms that it reflects readiness for customer traffic.

Next add the custom domain. Complete the domain validation requested by the service, create the DNS record using the endpoint value, and wait until the domain is accepted. Bind the domain to the appropriate route. Do not use a production DNS cutover as the first probe. Test with the generated endpoint or a staging hostname, inspect the Front Door domain and route state, then use a client to request both the root and a nested API path.

Create route behavior as a reviewable mapping. The application route includes the custom domain, the application origin group, and the intended path patterns. The asset route includes `/assets/*`, the storage origin group, and cache behavior suitable for immutable versioned files. Turn on HTTPS redirection if plain HTTP should always move to the secure URL. Create a separate rule set for the old hostname redirect, and confirm the target URL is absolute and uses HTTPS.

A useful validation sequence is to test response headers, status, and backend logs rather than relying on a page rendering once:

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

The first response should reach the application route. The API response should not be unexpectedly cached. The versioned asset may show cache-related headers after repeated requests, depending on configured cache behavior and the response. In the application logs, check the forwarded host and path. In Front Door monitoring, compare origin health and request outcomes. If the origin returns a certificate error, check the origin hostname, TLS certificate subject, and backend host header. If the wrong origin receives traffic, inspect route matching and origin group priority before changing DNS.

For the legacy hostname, test the redirect separately. A permanent redirect may be remembered by browsers, so begin with a temporary test domain or use a client that does not retain redirect state. Confirm the `Location` value, then verify the destination route. If a rewrite is used instead, confirm the browser address remains unchanged and that the origin receives the rewritten path expected by the app.

:::predict A media portal route serves `/assets/*` from a storage origin group and `/api/*` from two regional application origins. Users report stale assets after a deployment, while API responses remain current. What should the team inspect first?
Inspect the asset route's cache behavior and the response headers for the exact versioned asset, then determine whether the test is receiving an edge cache hit. Front Door can serve a cached response without a fresh origin fetch, so a successful response alone does not establish that the storage origin has the new object. Compare a unique versioned asset or use the team's controlled cache purge procedure, and confirm the route sends `/assets/*` to the intended storage origin group. Check API behavior separately because those responses should not inherit static asset caching assumptions. If the origin itself returns stale content on a direct controlled check, investigate the deployment. If only the edge response is stale, review cacheability and route settings before changing origin priorities or DNS.
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "Trace a stale asset response",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "After a portal deployment, `/assets/app.js` appears old at the Front Door endpoint. The storage origin has a new build. What should the engineer inspect first?",
      "choices": [
        {
          "label": "Change origin priority before checking the asset route.",
          "verdict": "avoid",
          "outcome": "Failover preference is changed without evidence of an origin health issue.",
          "explain": "The symptom concerns cached asset content, not origin eligibility."
        },
        {
          "label": "Check route cache behavior, response headers, and whether the test is an edge cache hit.",
          "verdict": "best",
          "outcome": "The team can separate cached delivery from an origin deployment issue.",
          "explain": "A cache hit can return content without a fresh origin fetch.",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "The same release has current API responses. How should the team validate the API route while investigating the asset cache?",
      "choices": [
        {
          "label": "Test an API path and inspect its route, response headers, and backend logs separately.",
          "verdict": "best",
          "outcome": "API routing is checked without assuming static asset cache behavior.",
          "explain": "Different routes and response semantics can have different cache settings."
        },
        {
          "label": "Assume the API response proves the asset request reached storage freshly.",
          "verdict": "avoid",
          "outcome": "Evidence from one route is applied to another route.",
          "explain": "The asset and API paths use different route and cache behavior."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating Front Door like a Layer 4 load balancer. Use it for HTTP-level routing and use a Layer 4 service when the requirement is raw TCP or UDP distribution.
- Selecting a tier before writing down required origin security. Check whether Private Link is required and whether the chosen origin type is supported.
- Setting an origin hostname but leaving the application host header inconsistent. Verify TLS name validation and app virtual-host routing separately.
- Using a shallow health probe that reports process existence while the application cannot serve requests. Pick and test a readiness endpoint with the app owner.
- Caching personalized or transactional responses. Define cacheability by response semantics and verify headers and cache key behavior.
- Confusing redirect with rewrite. A redirect changes the client request destination; a rewrite changes what Front Door sends toward the origin.
:::

:::exam-lens Exam focus
- Map global HTTP delivery requirements to Front Door and distinguish it from regional Layer 4 balancing.
- Select a tier from required security and delivery features, including supported private origin connectivity.
- Trace endpoint, custom domain, route, origin group, and origin as separate configuration objects.
- Choose origin health, priority, and weight behavior to meet normal distribution and failover needs.
- Distinguish edge TLS from end-to-end TLS and select redirect versus rewrite based on client-visible behavior.
- Decide which responses may be cached and recognize that acceleration does not repair slow application processing.
:::

## Summary

- Front Door provides global HTTP application delivery through endpoints, domains, routes, origin groups, and origins.
- Routes match requests and select origin groups; origin groups define backend health and selection behavior.
- Priority represents failover preference, while weight controls relative distribution among eligible origins.
- HTTPS from the client to the edge does not by itself encrypt the edge-to-origin connection.
- Redirects change the client destination, while rewrites change the origin request path.
- Cache only content whose reuse is safe for the application's users and response semantics.
