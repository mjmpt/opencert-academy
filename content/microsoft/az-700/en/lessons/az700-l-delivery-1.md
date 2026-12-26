---
id: az700-l-delivery-1
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-delivery-1]
lang: en
title: "Choose and configure Azure Load Balancer for regional traffic"
summary: "Match Load Balancer scope and SKU to a workload, then build frontend, backend, probe, load-balancing and outbound behavior deliberately."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
    title: "What is Azure Load Balancer? (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["distribute Layer 4 TCP or UDP traffic", "single point of contact for clients", "flows are distributed according to configured", "backend pool instances can be Azure virtual machines"]
  - url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
    title: "Health probes in Azure Load Balancer (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["detects the health status of your application instances", "sends a request to the instances to check", "health probes support multiple protocols", "the interval value determines how frequently the health probe checks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional ticketing platform runs its API on a Virtual Machine Scale Set. A deployment has to keep the service reachable while instances are replaced, and the operations team needs a stable outbound address for a payment partner allowlist. The network engineer must select the right load-balancing scope and define health, inbound distribution, and outbound translation as separate decisions.
:::

## What you need to know

### The service boundary

Azure Load Balancer distributes TCP or UDP flows at Layer 4. It does not inspect HTTP paths, terminate TLS, or make decisions from a hostname. A client reaches a frontend IP and port. A load-balancing rule maps that frontend tuple to a backend pool and backend port. The service uses a health probe to decide which pool members should receive new flows. Existing flow behavior and connection persistence are separate from application session management, so a design that needs path routing or cookie affinity belongs at an application proxy such as Application Gateway.

The data path has four pieces: frontend IP configuration, backend pool, health probe, and rule. A rule without a healthy backend cannot serve traffic. A backend pool without a rule receives no client flows through that frontend. Keep the listener port and backend port explicit in change records. A frontend on TCP 443 can map to a different backend port if the service actually listens there, but it does not decrypt or re-encrypt TLS itself.

### Scope and SKU choices

Use a regional Load Balancer when the backend instances are in one Azure region and you need a Layer 4 virtual IP for that region. A cross-region Load Balancer provides a global frontend that distributes traffic to regional Load Balancers. It does not replace the regional data plane: each participating region still needs a suitable regional deployment and healthy capacity. Cross-region distribution is useful for regional resiliency or global ingress at Layer 4. It is not a substitute for DNS based endpoint selection when clients must resolve to different endpoints based on geographic or performance policy.

Public and internal describe the frontend reachability. A public frontend accepts traffic from public networks subject to the design's other controls. An internal frontend uses a private address in a virtual network and serves callers with private connectivity. Internal does not mean that no routing or access controls are required. The subnet, peerings, routes, and network security rules still determine whether a caller can reach the frontend.

The Standard SKU is the appropriate default for new designs. It supports the modern feature set and secure-by-default behavior. Basic SKU public IP and Load Balancer resources were retired in 2025, so a new deployment should not plan around Basic. SKU selection also affects supported features, backend types, zone behavior, and configuration compatibility. Confirm the current regional and service constraints before changing a production frontend, because a SKU migration can require replacement rather than an in-place toggle.

### Rules, probes, and flow behavior

A load-balancing rule defines the frontend protocol and port, backend port, backend pool, probe, and distribution behavior. The distribution setting controls how new flows are assigned. A five-tuple hash uses source IP, source port, destination IP, destination port, and protocol. A source-IP affinity mode uses fewer fields and can keep a client directed to one backend, but it can distribute unevenly when many clients share a source address. Neither mode guarantees application-level session state. Store session state in a shared service or use an application layer feature when the application requires it.

The health probe is an availability signal, not a full synthetic test. TCP checks whether a connection can be established. HTTP or HTTPS probes request a path and evaluate the response. The application should expose a path that reflects readiness for this traffic. If a probe only checks that a process accepts TCP, it can mark an instance healthy while its dependencies are unavailable. Conversely, an overly strict dependency check can remove every backend during a shared downstream incident. Select the probe protocol, port, path, interval, and unhealthy threshold to match the service's recovery behavior.

Inbound NAT rules are different from load-balancing rules. A NAT rule maps a particular frontend port to a particular backend instance and port. It is useful for direct management or troubleshooting paths, though management access should normally use a controlled service such as Bastion. NAT rules do not spread requests across a pool. Avoid assigning the same frontend protocol and port to conflicting rules.

Outbound connectivity is also a separate design. Explicit outbound rules define how backend instances use a public frontend for SNAT. This makes the outbound source address and allocated port capacity more predictable than relying on implicit behavior. Estimate concurrent outbound connections and SNAT port demand. If the workload needs large-scale predictable outbound connectivity, compare NAT Gateway with Load Balancer outbound rules rather than assuming an inbound rule also provides egress.

### Compare the decisions

| Requirement | Load Balancer choice | Why it fits |
| --- | --- | --- |
| Private clients need a regional TCP endpoint | Internal regional frontend | The frontend is reachable through private routing |
| Internet clients need a regional TCP endpoint | Public regional frontend | The frontend is publicly addressable |
| One Layer 4 entry point spans regions | Cross-region Load Balancer | Regional load balancers remain the regional backends |
| Client requests need URL or host routing | Application Gateway | Load Balancer does not inspect HTTP application data |
| One backend needs a fixed inbound port mapping | Inbound NAT rule | NAT maps a frontend port to a specific instance |
| Backends need stable, explicit SNAT behavior | Explicit outbound rule or NAT Gateway | Egress is configured separately from inbound distribution |

## How it works in practice

The ticketing platform has two API instances in a scale set in East US. The API listens on TCP 8443, while clients connect to TCP 443. A readiness endpoint returns HTTP 200 only after the process has loaded its configuration and can serve requests. A Standard public frontend is required for customer traffic, and the payment partner requires a known outbound source address.

The operator first creates a backend pool from the scale set, then creates the probe on the API's actual listening port and readiness path. A rule connects frontend TCP 443 to backend TCP 8443. The explicit mapping is valuable: it prevents a reviewer from assuming the VM listens on 443. In the portal, the equivalent sequence is Load balancers, the selected resource, Backend pools, Health probes, and Load balancing rules. The frontend is created under Frontend IP configuration. Names should identify environment and purpose, such as `fe-public-prod` and `probe-api-ready`.

An illustrative Azure CLI configuration for the rule is:

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

The command assumes that the Load Balancer, frontend, pool, and probe already exist. Before applying it, the engineer verifies that the frontend is Standard, the pool contains the intended scale set, and the probe path is reachable from the Load Balancer. The backend subnet's network security rules must allow the probe and application flows. A rule can be syntactically valid and still have no healthy members if the probe is blocked or the application returns an unexpected status.

For partner egress, the engineer documents whether the same public address is appropriate for SNAT and whether port capacity meets connection demand. If using an outbound rule, its backend pool must be the intended pool and the frontend public address must be the approved partner address. If NAT Gateway is selected instead, its association is made at the subnet level and its address capacity and routing implications are reviewed. The partner should allowlist the address actually used on the outbound path, not merely the inbound customer frontend by assumption.

The rollout is staged. First, deploy the health endpoint and confirm its response from a permitted network. Next, add one backend and verify the probe state. Then add the rule and test both the public listener and partner egress. Finally, scale the pool and observe health and connection distribution. During rollback, remove or disable the new rule before changing the existing frontend; do not delete a shared public IP that another service still uses.

:::predict The ticketing API accepts customer traffic on frontend TCP 443, listens on backend TCP 8443, and shows all pool members unhealthy after a new probe was added. Which checks best isolate the likely cause before changing the load-balancing rule?
Check the probe protocol, backend port, readiness path, expected response, and network security rules from the Load Balancer subnet first. The frontend-to-backend port mapping can remain correct while a probe aimed at the wrong port or path marks every instance unavailable. Confirm the application returns its documented healthy response at the configured path and that the backend pool contains the intended scale set. Then inspect probe status and the rule association. Do not infer backend readiness from VM power state, and do not change outbound SNAT to address an inbound health result. Once a member becomes healthy, test the customer listener and partner egress as separate paths because inbound distribution and outbound source translation have distinct configuration.
:::

:::warning Common pitfalls
- Choosing Load Balancer for URL routing. It sees transport tuples, so use an HTTP-aware service when routing depends on host or path.
- Treating a probe as a complete user transaction. A probe should indicate backend readiness without making an external dependency outage eject every instance.
- Assuming an inbound rule gives instances outbound access. Configure and verify SNAT separately.
- Using source-IP affinity as a substitute for shared session state. NAT, proxies, or carrier networks can concentrate many users behind one address.
- Selecting a cross-region frontend without regional Load Balancers and healthy regional capacity behind it.
- Reusing a production frontend port in an inbound NAT rule. Check protocol and port uniqueness before deployment.
:::

:::exam-lens Exam focus
- Match Layer 4 TCP or UDP distribution to the appropriate Load Balancer scope.
- Distinguish public from internal frontends and regional from cross-region designs.
- Identify the role of a backend pool, rule, frontend, and health probe.
- Separate load balancing, inbound NAT, and outbound SNAT requirements.
- Recognize when HTTP-aware routing requires Application Gateway instead.
:::

## Summary

- Load Balancer distributes TCP and UDP flows at Layer 4.
- The frontend, backend pool, probe, and rule must agree on ports and protocols.
- Public, internal, regional, and cross-region choices answer different reachability and resiliency needs.
- Probes decide backend eligibility; they should measure useful readiness without overfitting dependencies.
- Inbound NAT maps a port to one instance, while outbound SNAT requires its own design.
- Standard is the current choice for new Load Balancer deployments.
