---
id: az700-l-delivery-1b
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-delivery-1]
lang: en
title: "Use Traffic Manager and Gateway Load Balancer for distinct delivery paths"
summary: "Choose DNS endpoint selection for global applications and transparent appliance chaining for inline inspection, then plan health and failover behavior."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/traffic-manager/traffic-manager-routing-methods
    title: "Traffic Manager routing methods (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["Each Traffic Manager profile applies one routing method", "determines which endpoint to return in the DNS response", "Priority routing when you want to use", "Weighted traffic-routing method allows you to distribute traffic evenly"]
  - url: https://learn.microsoft.com/en-us/azure/load-balancer/gateway-overview
    title: "Gateway Load Balancer (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["designed for high performance and high availability scenarios", "high availability scenarios with third-party Network Virtual Appliances", "provides the bump-in-the-wire technology you need to", "maintains flow stickiness to a specific instance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A media company operates two regional web platforms and wants a controlled migration from its datacenter to Azure. Separately, its security team must inspect traffic to a public application through a vendor firewall appliance without changing application routes. These requests sound like load balancing, but they need two different mechanisms: DNS response selection and transparent network appliance chaining.

## What you need to know

### Traffic Manager returns DNS answers

Azure Traffic Manager is a DNS based traffic distribution service. A client resolves a profile name, and the DNS response identifies an endpoint. Traffic Manager does not sit in the packet path and does not proxy the subsequent HTTP or TCP session. Once the client has the endpoint address, it connects directly to that service. This distinction matters for private endpoints, TLS, caching, and failover expectations. A DNS decision can influence a new connection, but it cannot move an established TCP session to another region.

A profile uses one routing method at a time. Priority returns the highest priority healthy endpoint, making it suitable for active-passive failover. Weighted selection returns endpoints according to configured weights and supports gradual rollout or traffic shifting. Performance chooses an endpoint based on the location of the DNS query and configured Azure regions. Geographic maps query locations to endpoints for localization or data residency requirements. Multivalue returns multiple healthy IP endpoints, while Subnet maps source IP ranges to selected endpoints. Nested profiles can compose methods when a single method is insufficient.

DNS caching influences observed distribution. Recursive resolvers and client devices cache answers according to DNS TTL behavior. A weighted profile does not mean each HTTP request is independently sampled. A small population behind one recursive resolver can therefore see a distribution that differs from the configured weights. Plan measurement around DNS responses and actual client behavior, and avoid promising a precise request percentage when caches and long-lived connections affect results.

Endpoint monitoring checks a configured protocol, port, and, for HTTP or HTTPS, path. A degraded endpoint is excluded from responses and an available alternative is returned according to the profile's method. HTTPS monitoring checks that a certificate is present, but does not validate its trust chain or hostname. A successful health probe does not prove that the complete user workflow succeeds. Pick a lightweight endpoint that represents service readiness and ensure firewall rules permit the monitoring source.

### Gateway Load Balancer chains appliances

Gateway Load Balancer integrates supported third-party Network Virtual Appliances into a traffic path. Typical roles include firewall inspection, intrusion prevention, packet analytics, or traffic mirroring. The consumer resource references a Gateway Load Balancer frontend. That chain sends traffic through the appliance layer without requiring application teams to add a user-defined route for the Gateway Load Balancer itself.

The service preserves flow symmetry by keeping a flow associated with a specific appliance instance. This matters because many stateful firewalls expect both directions of a conversation to traverse the same instance. Gateway Load Balancer uses VXLAN encapsulation between the service and appliance pool. The NVA must be designed for the tunnel interfaces and supported traffic behavior. Chaining is not simply another frontend load-balancing rule, and it does not inspect application content by itself. The selected NVA supplies the inspection function.

Gateway Load Balancer is different from a regional or cross-region Load Balancer. Its role is service insertion for NVAs. It is also different from Application Gateway, which is an HTTP-aware reverse proxy that can route by host or path. Do not select Gateway Load Balancer to distribute a web workload across regions, and do not select Traffic Manager to force every packet through a transparent inline appliance.

### Compare the services

| Need | Service | Decision point |
| --- | --- | --- |
| Select a regional endpoint for a DNS client | Traffic Manager | Routing method and endpoint health |
| Spread TCP or UDP flows across regional backends | Load Balancer | Frontend, rule, pool, and probe |
| Insert a supported third-party NVA inline | Gateway Load Balancer | Consumer chaining and appliance tunnel support |
| Route HTTPS by hostname or URL path | Application Gateway | Listener and request routing rule |
| Move new users during regional failure | Traffic Manager or cross-region LB | DNS selection versus Layer 4 global frontend |

## How it works in practice

The company has `east.contoso.example` and `west.contoso.example` as public web endpoints. During migration, it wants 10 percent of DNS responses to direct users to the Azure endpoint, with the rest directed to the existing datacenter. The operator creates a weighted profile with both endpoints enabled and verified, assigns weights that represent the intended response preference, and sets health checks to a stable readiness path. The team then compares actual DNS answers from multiple recursive resolvers before increasing the Azure share.

For planned maintenance, the team can use a priority profile instead. The production endpoint receives the highest priority and the backup receives the next priority. Endpoint monitoring is enabled so a degraded primary is not returned for new DNS queries. The change plan accounts for cached answers: users may continue connecting to a previously returned endpoint until their resolver refreshes the record. Lowering a TTL can help future transitions, but changes must be made early enough for existing cached values to age out.

The security platform team deploys an NVA scale set and a Gateway Load Balancer. The public application frontend is configured to chain to the Gateway Load Balancer frontend. The appliance team validates that its instances handle the required encapsulated traffic, preserve the expected source information, and pass both directions through the same appliance instance. A controlled test sends a known flow, confirms inspection in appliance telemetry, and verifies that the application response returns through the symmetric path.

The operational handoff identifies who owns each health signal. The application owner maintains the readiness endpoint. The network team controls DNS profile configuration and endpoint monitoring. The security team manages appliance capacity, signature updates, and fail-open or fail-closed policy decisions in the vendor product. These boundaries prevent a DNS health check from being mistaken for proof that an inline firewall is healthy.

## Common pitfalls

- Treating Traffic Manager as a reverse proxy. It returns DNS answers; clients connect to endpoints directly.
- Expecting weighted routing to control every request. DNS caching and persistent sessions affect observed shares.
- Using HTTPS monitoring as certificate validation. Microsoft documents that the probe checks certificate presence, not validity.
- Assuming DNS failover moves active connections. It affects endpoint selection for later DNS queries and connections.
- Selecting Gateway Load Balancer for generic regional distribution instead of transparent NVA insertion.
- Routing one direction around a stateful appliance. Validate symmetric flow handling and appliance health before production chaining.

## Exam focus

- Distinguish DNS based endpoint selection from packet proxying and Layer 4 distribution.
- Match priority, weighted, performance, geographic, multivalue, and subnet routing to requirements.
- Account for endpoint monitoring and DNS caching when describing failover.
- Identify Gateway Load Balancer as a transparent insertion service for third-party NVAs.
- Recognize the appliance symmetry and VXLAN tunnel considerations in a Gateway Load Balancer design.

## Summary

- Traffic Manager chooses which endpoint appears in DNS responses.
- A profile has one routing method, with nested profiles available for composed behavior.
- Health monitoring and DNS caching shape failover timing and observed distribution.
- Gateway Load Balancer chains supported appliances into the traffic path.
- Stateful inspection requires symmetric flows and appliance-aware tunnel configuration.
- Choose the service based on where the decision occurs: DNS, Layer 4, HTTP, or inline appliance path.
