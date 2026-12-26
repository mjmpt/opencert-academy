---
id: ica-l-010
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-1
lang: en
title: Control workload access to external services
summary: Register external destinations and choose when direct egress or an egress gateway fits policy.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/egress/egress-control/
  title: Accessing External Services
  checked: '2026-12-13'
  expect:
  - external services
  - ServiceEntry
- url: https://istio.io/latest/docs/tasks/traffic-management/egress/egress-gateway/
  title: Egress Gateways
  checked: '2026-12-13'
  expect:
  - egress gateway
  - route traffic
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
A logistics company runs a shipment service in a Kubernetes mesh. The service calls a licensed geocoding API and a public package repository. Security approves those destinations but wants an inventory of external dependencies and a stable source address for partner allowlisting. Today, pods can make arbitrary outbound connections, and the network team cannot tell an approved API call from an accidental dependency.
:::

## What you need to know

### External names and service discovery

A mesh workload can call a destination outside the Kubernetes service registry. Istio's egress behavior determines how those connections are handled. A `ServiceEntry` adds an external service to the mesh registry. It gives Istio a host and port description, protocol and resolution behavior, and can associate the destination with a location outside the mesh. This lets mesh traffic management recognize a hostname that Kubernetes does not own. It does not create an external API account, authorize a caller at the vendor, or open a firewall that blocks the connection.

A `ServiceEntry` is useful when teams need explicit service identity for policy, telemetry, or routing. It is not, by itself, a universal outbound firewall. The mesh's outbound traffic policy and the cluster's network controls affect what happens to destinations that have no matching registry entry. Review the configured policy rather than assuming that adding one ServiceEntry means all other hosts are denied. Egress enforcement can involve sidecar configuration, gateway routing, Kubernetes NetworkPolicy, cloud firewalls, and DNS controls, each with a separate scope.

For an HTTPS API, a client typically establishes TLS directly to the external host. Istio can observe the connection and route by service identity, but the application remains responsible for ordinary server certificate validation unless a different documented TLS arrangement is configured. A ServiceEntry's host should match the DNS name the application uses. Avoid routing a hostname to a fixed IP unless the provider's address behavior and resolution requirements are understood. External services often use changing address pools.

### Direct egress and egress gateways

With direct egress, the workload's proxy forwards an outbound connection toward the external destination. This can be operationally simple and may suit clusters whose network layer already provides the required policy and source address behavior. The final source address seen by a partner may be a node, NAT gateway, or another network device. Confirm that path with the network team instead of assuming it is the pod or proxy address.

An egress gateway is a dedicated mesh proxy through which selected outbound traffic is routed. It provides a central point for controls that should apply to those flows, such as a known network exit and separately managed policy. Routing to it requires configuration that first identifies the external host and then sends matching traffic to the egress gateway service. The gateway must itself be able to reach the destination, and cluster-level firewalls must permit the path. Centralization adds a component to operate and can create a bottleneck or availability dependency if sized or monitored poorly.

The egress gateway does not make every workload destination safe. Select the hosts and ports that should use it, and verify that workloads cannot bypass required network controls through another route. If a partner allowlists a static address, that address is commonly provided by the surrounding network egress or NAT design, not magically assigned by the Istio route. Confirm the full packet path and source address at the network boundary.

### DNS, protocol, and TLS concerns

DNS resolution behavior matters because an external service name may map to multiple changing addresses. Istio's service entry resolution modes affect how endpoints are obtained; choose a mode consistent with the real destination and the feature used. For HTTP and TLS, host information can help identify requests. For opaque TCP, routing options are more limited because the proxy cannot inspect HTTP paths. Do not configure an HTTP prefix match for an encrypted connection whose path remains inside TLS.

Egress gateway examples often separate the ServiceEntry, a DestinationRule selecting a gateway subset, and a VirtualService that routes the external host through the gateway. These resources have distinct roles. The ServiceEntry registers the host, the DestinationRule describes connection policy for a destination subset, and the VirtualService selects where requests travel. A gateway workload and Service must also exist. Missing any link can lead to successful resource creation but a broken connection.

| Approach | Path | Useful when | Main check |
|---|---|---|---|
| Direct egress | Workload proxy to external host | Existing network controls handle policy and source identity | Confirm actual NAT address and allowed destinations |
| Egress gateway | Workload proxy through mesh gateway, then external host | Selected flows need a central mesh exit point | Confirm route selection, gateway health, and network reachability |
| Network firewall only | Cluster or node network to external host | Policy is enforced below the mesh | Confirm DNS, IP range changes, and workload-level attribution |

## How it works in practice

Start with a change request that names the exact host, port, protocol, owning service, and business purpose. Ask whether the external provider requires a stable source address. Then document the existing outbound mode and network path. Use a test namespace first, because changing mesh-wide outbound behavior can affect services that were not part of the ticket.

A simple registry entry for an HTTPS hostname can look like this:

```yaml
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: geocoder-api
  namespace: shipping
spec:
  hosts:
  - api.geo.example.test
  ports:
  - number: 443
    name: tls
    protocol: TLS
  resolution: DNS
  location: MESH_EXTERNAL
```

The namespace and policy scope should reflect the platform's ownership model. Validate the resource and inspect proxy configuration using the diagnostic commands supported by the installed Istio release. Then test from the actual application workload, not only from an administrator's laptop. A successful `curl` from a debug pod proves only that this pod and its current network path can connect. It does not prove that the intended service identity, namespace policy, or egress gateway route is in effect.

For a centralized exit, define the egress gateway deployment and service according to the cluster's installation. Add routing that matches `api.geo.example.test` and directs the selected traffic to that gateway, then configure the gateway's outbound route. Verify both legs: workload to gateway and gateway to external provider. Inspect gateway access logs and the network firewall's observed source. If the gateway receives the request but its external connection fails, investigate DNS resolution, firewall policy, provider allowlisting, and TLS behavior at the gateway boundary.

Use a staged rollout. First deploy the registry and verify the service's connection remains successful. Next route only the selected host through the gateway. Finally verify the destination sees the expected source address and that unrelated hosts retain the intended policy. Keep a rollback manifest or revision ready. Avoid broad wildcard hosts unless the requirement truly covers that namespace of destinations, since a wildcard can expand access beyond the named API.

A useful operational record includes the service account or workload labels, external hostname, protocol, owner, approval reference, network path, and test evidence. When the partner changes its hostname or allowlist, update the registration and network rule as one coordinated change. Periodically review whether the dependency remains required. An obsolete ServiceEntry may not itself allow a connection, but it can preserve routing and policy assumptions that confuse later reviews.

:::predict A shipment pod resolves geocode.vendor.example and its ServiceEntry exists, but requests time out; the approved egress gateway has no matching access-log entry, while direct pod egress is blocked by the cluster firewall. What should the operator verify before changing the firewall?
Verify the workload route actually sends that host and port through the egress gateway, then inspect gateway service endpoints, listener and destination configuration, and the ServiceEntry resolution and port. A ServiceEntry makes the external host known to the mesh but does not route traffic to a gateway or authorize the vendor account. Since the gateway has no matching entry and direct egress is blocked, the strongest explanation is a missing or mismatched mesh route. Preserve the firewall boundary until the intended path is demonstrated.
:::

:::warning Common pitfalls
- **Treating ServiceEntry as a firewall rule.** Confirm outbound policy and network enforcement separately.
- **Assuming a gateway provides a static IP.** Verify the NAT or external load balancing path that determines source identity.
- **Sending every destination through one gateway.** Match only approved hosts and monitor gateway capacity.
- **Using an HTTP route for opaque TLS paths.** Match the hostname and protocol features visible to the proxy.
- **Testing only from a laptop.** Test from the real workload and verify both gateway legs.
- **Ignoring DNS behavior.** External providers can change addresses; use a suitable resolution mode and keep firewall rules current.
:::

:::exam-lens Exam focus
- Explain how ServiceEntry represents an external destination in the mesh registry.
- Choose direct egress or a gateway based on control, source identity, and operational needs.
- Trace the route from workload through an egress gateway to the external endpoint.
- Separate mesh routing from firewall, DNS, and provider allowlisting responsibilities.
:::

## Summary

- ServiceEntry registers external service details for mesh-aware routing.
- Direct egress and gateway egress have different control and operational tradeoffs.
- A gateway centralizes selected traffic but requires explicit routing and network reachability.
- Verify DNS, TLS, firewall policy, and the observed source address end to end.
- Test from the actual workload and scope egress changes to approved destinations.
