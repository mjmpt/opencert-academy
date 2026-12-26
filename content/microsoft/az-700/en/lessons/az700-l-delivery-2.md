---
id: az700-l-delivery-2
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-delivery-2]
lang: en
title: "Build Application Gateway listeners, pools, probes, and routing rules"
summary: "Connect client-facing listeners to HTTP settings and healthy backend pools through basic or path-based rules, with deliberate scaling and probe design."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/application-gateway/how-application-gateway-works
    title: "How an application gateway works (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["application gateway accepts incoming traffic on one or more listeners", "request routing rule that's associated with the listener", "route requests to different backend pools based on the URL path", "health of the server is determined by a health probe"]
  - url: https://learn.microsoft.com/en-us/azure/application-gateway/application-gateway-probe-overview
    title: "Health monitoring overview for Azure Application Gateway (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["monitors the health of all the servers", "automatically stops sending traffic to any server", "default probe uses the port number", "Custom Probes to configure them your way"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional insurance portal is moving its customer site and claims API behind one Application Gateway. The public hostname should serve the site, `/claims/*` should reach a separate API pool, and unhealthy instances must stop receiving new requests. A capacity review also asks whether to size fixed instances manually or let the gateway autoscale as claims volume changes.
:::

## What you need to know

### Application Gateway is an HTTP-aware entry point

Application Gateway operates at the application layer for HTTP and HTTPS traffic. It accepts a client connection on a frontend IP and listener, evaluates the request routing rule, and forwards the request to a backend pool using backend settings. It can select a pool based on the listener alone or, for path-based routing, on the request URL path. Unlike Azure Load Balancer, the gateway understands HTTP host and path information. It is regional, so a global multi-region architecture needs an additional global routing layer.

The request path can be described as: client, frontend IP, listener, routing rule, backend pool, backend setting, and backend server. Health probes determine which servers are eligible. A mismatch anywhere can appear as a generic gateway error. For example, a listener may accept the expected hostname while the backend setting sends a different host header, causing the application to reject the request. Diagnose each hop instead of changing the backend pool blindly.

### Listeners and rules

A listener binds the frontend IP, port, protocol, and, for host-based listeners, a hostname. A basic listener accepts traffic without matching a specific host name. A multi-site listener supports host-based sites on shared frontend addresses and ports. HTTPS listeners also bind a certificate for TLS termination. Ensure DNS resolves the intended hostname to the gateway frontend and the certificate names cover the host presented by clients.

A basic routing rule sends all requests associated with its listener to one backend pool. A path-based rule maps URL path patterns to different pools, such as `/claims/*` to an API and `/` to a web tier. Path matching uses the URL path rather than query parameters. Rule priority and listener matching should be planned so a broad listener or path does not capture traffic intended for a more specific route. Redirects and rewrites are separate actions with their own configuration.

### Backend pools, settings, and probes

Backend pools identify targets such as virtual machines, scale sets, or supported service endpoints. Backend settings describe how Application Gateway connects to those targets, including protocol, port, cookie-based affinity behavior, connection draining, request timeout, and host name behavior. A backend can be healthy at the transport level while the application returns an error, so use a custom probe when the default check does not represent readiness.

The default probe uses the port and preset behavior associated with backend settings. A custom probe lets you specify protocol, path, host, interval, timeout, unhealthy threshold, and accepted status range. The path should return a response that means the server is ready for the routed workload. If the application hosts several sites, the probe host should be set so the intended site answers. Application Gateway stops sending traffic to a server it considers unhealthy and resumes when probes find it healthy again.

### Capacity choices

Manual capacity uses a chosen instance count. It provides a fixed planned footprint, but the team must estimate peak demand and scale before traffic grows. Autoscale adjusts instance capacity within configured minimum and maximum values. It reduces the need to predict every traffic spike, but the subnet still needs sufficient address capacity and scaling takes time. Zone support, region availability, gateway SKU, and capacity settings must be checked together. Autoscale does not remove the need for capacity planning or backend scaling.

| Design option | Useful when | Operational concern |
| --- | --- | --- |
| Basic listener and rule | One site and one backend behavior | All requests use the associated pool and settings |
| Multi-site listener | Several hostnames share a frontend | Host matching and certificate names must align |
| Path-based routing | One hostname serves multiple application tiers | Patterns must not overlap unexpectedly |
| Default probe | Backend uses the expected default response | May not represent application readiness |
| Custom probe | Host, path, or response behavior needs control | Network rules must permit probe traffic |
| Manual capacity | Demand is stable and deliberately fixed | Operators own scale changes and headroom |
| Autoscale | Demand varies and bounded elasticity is required | Subnet space and scale limits still constrain growth |

## How it works in practice

The portal uses `portal.fabrikam.example` for the customer site and `api.fabrikam.example` for claims. Both resolve to a public frontend, but the team chooses host-based listeners because certificates and request behavior differ. The portal listener routes `/claims/*` to `pool-claims`; other portal paths go to `pool-web`. The API hostname uses a separate listener and a basic rule to `pool-claims`.

The claims service listens on HTTPS 443 and requires the original host name. The backend setting uses HTTPS and configures the correct host behavior. The team installs the certificate chain expected by the backend and verifies that the gateway can resolve the pool targets. A custom probe requests `/ready` with the claims hostname. It accepts only the documented healthy response range for the service, and the backend subnet rules allow traffic from the Application Gateway subnet.

The configuration model looks like this:

```text
frontend:      public IP, TCP 443
listener:      HTTPS, host api.fabrikam.example, certificate api-cert
rule:          basic, listener api-listener
backend pool:  pool-claims, claims service instances
backend:       HTTPS 443, host api.fabrikam.example
probe:         HTTPS /ready, host api.fabrikam.example
```

This is a review diagram, not a deployable CLI transcript. Before changing the live gateway, the engineer confirms the listener hostname, frontend port, certificate binding, backend protocol, probe host, and pool membership in the portal or deployment template. They test from an external client and inspect backend health in the gateway's monitoring view. A TLS handshake failure points toward listener certificate or protocol configuration. A healthy listener with all backends unhealthy points toward probe path, host, port, certificate, name resolution, or network access.

The web tier has predictable weekday demand, while claims traffic peaks sharply after major weather events. The team selects autoscale within a reviewed minimum and maximum rather than assigning a fixed count based on the average. They reserve subnet capacity for the maximum gateway footprint and verify that the backend can scale at a compatible rate. A load test validates the complete route and records latency, healthy backend count, and scale behavior.

For deployment, the team adds a new listener and rule in parallel with the existing route. After the new hostname passes certificate and health checks, DNS is changed during the approved window. Rollback returns DNS to the existing endpoint and removes the new rule only after connection and log review. Changing backend settings shared by old and new rules is avoided during the cutover because it could alter both paths.

:::predict A new `api.fabrikam.example` listener has a valid certificate and accepts external HTTPS, but the claims backend is marked unhealthy while its VM is running. Which settings should the engineer compare before scaling the gateway?
Compare the backend setting and custom probe for protocol, port, host name, path, and expected response, then confirm name resolution and network access from the Application Gateway subnet. The backend listens on HTTPS 443 and requires the API host name, so a probe using a default host or an unrelated root path can fail even when the process is running. Check the backend certificate and the service response at `/ready`, along with subnet rules that permit probe traffic. Scaling adds gateway capacity but does not fix a mismatched host, certificate, or readiness test. After correcting the specific mismatch, verify backend health and a real request through the listener before adjusting capacity limits.
:::

:::warning Common pitfalls
- Using Load Balancer when the requirement depends on HTTP host or URL path.
- Creating a listener without checking that DNS and the certificate hostname match.
- Assuming a backend pool member is healthy because its VM is running.
- Probing the root page when the backend requires a host header or a readiness path.
- Letting a broad path pattern shadow a more specific application route.
- Enabling autoscale without enough subnet address space or backend capacity.
:::

:::exam-lens Exam focus
- Trace the relationship between frontend, listener, routing rule, backend settings, pool, and probe.
- Choose basic versus multi-site listeners and basic versus path-based routing.
- Diagnose unhealthy backends by checking probe protocol, host, port, path, and network access.
- Compare manual instance count with autoscale under capacity and subnet constraints.
- Separate regional Application Gateway responsibilities from global traffic selection.
:::

## Summary

- Application Gateway routes HTTP and HTTPS requests using listeners and routing rules.
- A listener matches frontend traffic, while a rule selects backend behavior.
- Path-based rules select pools by URL path, not by query string.
- Backend settings and probes must reflect how the application actually responds.
- Manual and autoscale choices both require headroom and subnet planning.
- Troubleshoot the request chain one component at a time.
