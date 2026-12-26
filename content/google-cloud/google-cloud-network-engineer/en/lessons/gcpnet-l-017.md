---
id: gcpnet-l-017
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-3.1
lang: en
title: Choose a load balancer for the client path
summary: Match load-balancer scope and proxy behavior to a service's client and backend requirements.
origin: ai-draft
sources:
- url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
  title: Google Cloud load balancing overview
  checked: '2026-12-13'
  expect:
  - global external Application Load Balancer
  - regional external Application Load Balancer
- url: https://cloud.google.com/load-balancing/docs/https
  title: Set up a global external Application Load Balancer
  checked: '2026-12-13'
  expect:
  - backend services
  - URL map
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
A retail platform is opening a global customer portal. Its security team requires HTTPS termination at Google Cloud, while application teams run web backends in two regions. The change ticket asks for one global frontend and a controlled regional failover plan. You must select a load-balancing architecture that fits the client protocol and the intended failure boundary.
:::

## What you need to know

### Start with the traffic contract

A load balancer is not selected by brand name alone. Establish whether clients are on the public internet or inside a VPC, whether the protocol is HTTP(S) or a transport protocol such as TCP, and whether the frontend must be global or regional. Then identify where backends run, how health is measured, what address clients use, and which component makes the routing decision. These details constrain the product family before you choose a deployment mode.

Google Cloud load balancers differ along several axes. Some are proxy based, which means the frontend accepts a client connection and a proxy establishes a separate backend connection. Others use passthrough behavior, preserving the client connection path more directly. Application load balancers operate at HTTP-aware layers and can route based on host or path information through a URL map. Network load balancers serve transport traffic where HTTP request attributes are not available. Do not select an HTTP feature for a raw TCP service.

### Global and regional scope

A global external Application Load Balancer is appropriate when internet clients need a globally reachable frontend and HTTP(S) traffic should be distributed to eligible backends across regions. A regional external Application Load Balancer keeps its frontend and backend service deployment within a region. This is useful when residency, regional isolation, or a regional application footprint is the controlling requirement. Global scope does not mean every backend is healthy or that every request should reach every region. Health checks, backend configuration, URL maps, and service design still determine actual behavior.

Internal load balancers serve private clients and should be considered when callers are in VPC networks or connected networks. An external frontend is not made private merely by placing backends on private addresses. Conversely, an internal frontend does not automatically provide internet access to a service. Check the client source and required reachability explicitly.

| Requirement | Candidate direction | Design question |
|---|---|---|
| Global public HTTP(S) entry point | Global external Application Load Balancer | Are backends available in the required regions? |
| Public HTTP(S) isolated to one region | Regional external Application Load Balancer | Must the frontend remain region-bound? |
| Private HTTP(S) for VPC clients | Internal Application Load Balancer | Which networks and producers must reach it? |
| Non-HTTP transport | Network load-balancing family | Is proxy or passthrough behavior required? |

### Backend services and health

A backend service groups backend capacity and provides a place to configure balancing behavior and health checks. Backends can represent supported instance groups, network endpoint groups, or other documented backend types. The supported combinations depend on the load balancer. Confirm compatibility in the product documentation before selecting a backend representation, especially when using serverless or hybrid endpoints.

A health check answers whether a backend can serve traffic according to the configured probe. It does not prove that the entire user application workflow works. A TCP connection can succeed while an application returns errors. An HTTP probe can validate a response path, but an overly narrow probe can mark a healthy service unhealthy during a harmless application change. Coordinate the probe path, protocol, port, firewall reachability, and response expectation with the application owner. Health checks originate from Google-managed ranges documented for the relevant product, so firewall policy must allow the documented probes.

Backend capacity and balancing settings affect how traffic is distributed. A backend can be healthy and still have no available capacity. Review capacity settings and autoscaling behavior together. Autoscaling does not instantly create capacity, and it cannot compensate for a backend that fails health checks or has a broken dependency. A practical rollout starts with a small traffic share or a controlled test, observes latency and errors, and increases traffic only when the service remains stable.

### URL maps and application behavior

For HTTP(S) load balancing, a URL map associates incoming requests with backend services. Host rules and path matchers let a team route `shop.example` and `api.example` differently, or send `/images/` requests to a distinct service. URL maps can also support redirects and other documented traffic actions. A URL map is not a DNS record, and changing it does not change domain registration. DNS directs clients to the frontend address; the URL map decides how an HTTP request arriving there is handled.

TLS configuration also belongs in the client path design. The frontend can terminate HTTPS, while the backend connection has its own protocol and security choices. Avoid assuming that client-side HTTPS automatically encrypts every hop. State whether backend traffic uses HTTP or HTTPS and whether the application needs the original client address or forwarding headers. Test redirects, host preservation, certificate coverage, and health probes before the production cutover.

## How it works in practice

For the retail portal, document the request path before changing resources:

```text
Customer browser -> DNS name -> global frontend address
  -> HTTPS target proxy and URL map
  -> backend service -> healthy regional web backends
```

First, check that the portal really needs global public HTTP(S) service. The ticket states global users and regional backends, so a global external Application Load Balancer is a plausible fit. If legal policy instead required a single region, revisit the regional option rather than using global scope by habit.

Second, create or confirm the global address, certificate, forwarding rule, target HTTPS proxy, and URL map in the selected architecture. Use the current product setup guide because exact resource relationships vary by load balancer generation. Keep the DNS TTL and cutover plan in the change record. A lower TTL can reduce some client caching delay, but it does not guarantee immediate worldwide convergence.

Third, define the backend service and health check. For example, an application team might expose `/healthz` on the serving port and return a success response only when the process can handle requests. Confirm that the health check protocol and firewall access match the implementation. Add both regional backend groups and verify their health before routing customer traffic.

Fourth, configure host and path rules. Route `shop.example` to the storefront backend and `api.example` to the API backend only if those services have separate operational ownership and health behavior. Keep the default backend intentional. An unmatched request should reach a documented service or return a controlled response, not an accidental administrative endpoint.

Finally, validate using a staged procedure. Resolve the public name, connect with the expected host name, inspect the certificate, request representative paths, and observe backend health and load-balancer metrics. Exercise a controlled backend failure in a test window to confirm the intended failover. Record rollback steps, which may include restoring the previous URL map or DNS target, depending on what changed.

```oca-lab
{
  "id": "gcpnet-l-017-regional-client-path",
  "type": "branch",
  "title": "Match scope to the service dependency",
  "prompt": "Use the supplied operational evidence to select and verify a safe administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Clients are global, but the service depends on a regional system and requires a regional frontend. What controls the candidate?",
      "choices": [
        {
          "label": "Choose global scope from client geography alone.",
          "verdict": "avoid",
          "outcome": "The selected scope may exclude the required regional design.",
          "explain": "That ignores a hard service dependency."
        },
        {
          "label": "The regional dependency, followed by protocol and proxy compatibility checks.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "The shortlist respects the regional service requirement.",
          "explain": "The ticket states a regional constraint that client geography does not remove."
        }
      ]
    },
    "resolution": {
      "prompt": "The regional candidate supports the protocol and its health check passes. What precedes broad traffic movement?",
      "choices": [
        {
          "label": "Validate a canary path and application behavior, then shift traffic under the change plan while monitoring health.",
          "verdict": "best",
          "outcome": "A small client sample exercises the application before expansion.",
          "explain": "A canary tests the client path beyond the health probe."
        },
        {
          "label": "Move all traffic because the health check is green.",
          "verdict": "avoid",
          "outcome": "All users encounter any failure the probe missed.",
          "explain": "The probe does not establish full client behavior."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google LLC."
}
```

:::warning Common pitfalls
- Choosing a global frontend when regional isolation is a hard requirement. Map scope to policy before building resources.
- Treating a healthy probe as proof that the full customer application workflow works. Test application dependencies separately.
- Confusing DNS routing with URL-map routing. DNS reaches the frontend; the URL map handles HTTP request routing.
- Assuming HTTPS at the frontend guarantees HTTPS to the backend. Document and validate both legs.
- Opening firewall access broadly for probes. Allow the documented health-check sources and required serving ports.
:::

:::predict Clients are global, but the service requires its frontend and backends in one region. Which requirement should settle the initial choice?
The regional dependency. Select a supported regional design that matches the required protocol and proxy behavior. Global client distribution alone does not override the explicit regional constraint.
:::

:::exam-lens Exam focus
- Select a load-balancer family from client reachability, protocol, and scope requirements.
- Distinguish external and internal service paths.
- Explain how backend services and health checks influence eligible capacity.
- Identify the role of URL maps in host and path routing.
:::

## Summary

- Begin with client location, protocol, and global or regional scope.
- Application load balancing supports HTTP-aware routing through URL maps.
- Backend health, capacity, and application dependencies are related but distinct checks.
- DNS points clients at a frontend, while URL maps direct HTTP requests after arrival.
- Validate both TLS legs, health, representative paths, and rollback behavior.
