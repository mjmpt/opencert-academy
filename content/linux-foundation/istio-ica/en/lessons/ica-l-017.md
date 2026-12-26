---
id: ica-l-017
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-5
lang: en
title: Model a SaaS endpoint as an Istio service
summary: Register an external API with ServiceEntry, then route and verify in-mesh
  calls.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/egress/egress-control/
  title: Accessing External Services
  checked: '2026-12-13'
  expect:
  - ServiceEntry
  - external services
- url: https://istio.io/latest/docs/reference/config/networking/service-entry/
  title: Service Entry
  checked: '2026-12-13'
  expect:
  - ServiceEntry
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
A claims platform in a regional insurer calls a vendor-hosted fraud scoring API at `risk.example.net`. The call works from a developer laptop but times out from a meshed production namespace after a mesh policy change. The platform team needs a stable service name that mesh routing and telemetry can recognize, while keeping the vendor endpoint outside Kubernetes.
:::

## What you need to know

### The registry boundary

Istio maintains a service registry assembled from Kubernetes services and configured service entries. A `ServiceEntry` adds a service that is not otherwise discovered by the mesh. It does not install the external application, create a Kubernetes pod, or make an unreachable network path reachable. DNS resolution, firewall rules, proxy environment, and remote service health remain separate concerns. Treat it as service identity and traffic configuration, not as a tunnel.

In sidecar mode, outbound behavior depends on the mesh's outbound traffic policy. Under the default `ALLOW_ANY` behavior, Envoy can pass through requests to unknown destinations. An explicit service entry is still valuable because it gives Istio a known host and port to which routing and policy can attach. Under `REGISTRY_ONLY`, unknown destinations are blocked, so the external service must be registered before callers can use it. Do not infer the mode from a successful laptop test. Check the installed mesh configuration and the workload's proxy configuration.

A service entry's `hosts` field identifies the destination name. Clients must use a name that matches the configured host, typically the DNS name in the URL or a deliberately configured alias. Its `ports` describe service ports and protocols. `resolution` determines how Istio obtains destination addresses. `DNS` lets the proxy resolve the host name. `STATIC` uses addresses supplied in the entry or associated workload entries. For a public SaaS hostname whose addresses can change, DNS resolution is generally a better fit than pinning a transient address.

### External service versus external workload

A remote API with a stable DNS name can be represented as a service entry without adding Kubernetes endpoints. A service running on a virtual machine or a legacy host may need explicit workload endpoints. `WorkloadEntry` describes an individual workload instance, including its address and labels. A service entry can select those workload entries, allowing mesh traffic policies to treat Kubernetes and non-Kubernetes instances as endpoints of one logical service. Choose based on what exists: do not create workload records for a SaaS API merely because the service entry is external.

The `location` field distinguishes mesh-internal from external service semantics. A service entry can also use `resolution: NONE` when the client-side destination address should be preserved rather than resolved by the proxy. This has specific use cases and should not be chosen as a generic workaround for DNS failures. First establish which component resolves the hostname and what address the proxy receives.

### Routing and egress controls

Once the host is known to Istio, a `VirtualService` can match requests and apply routing behavior, and a `DestinationRule` can define policies for the destination. A `ServiceEntry` by itself does not direct traffic through a dedicated egress gateway. A gateway design adds a controlled path and commonly combines gateway selection with routing rules. Network firewall controls still determine which nodes or gateway pods can reach the internet.

The traffic path depends on the selected data plane mode. Sidecar mode intercepts outbound traffic at the workload proxy. Ambient mode uses its own traffic capture and waypoint features, and not every sidecar assumption applies. Confirm the deployment mode before relying on proxy-specific behavior. For an objective-level task, distinguish registration of an external service from enforcement of a particular egress path.

### Comparison

| Need | Istio resource or setting | What it provides | What it does not provide |
|---|---|---|---|
| Name a DNS-hosted external API | `ServiceEntry` with DNS resolution | Registry identity and a known host for mesh configuration | Remote reachability or application health |
| Represent a VM instance | `WorkloadEntry`, usually selected by a service entry | Address and labels for a non-Kubernetes endpoint | VM provisioning or agent installation |
| Route a known host to a gateway | `VirtualService` and gateway configuration | A selected mesh route | Cloud firewall authorization |
| Permit unknown outbound hosts | Outbound policy `ALLOW_ANY` | Pass-through for destinations absent from registry in applicable mode | Fine-grained service identity or audit controls |

## How it works in practice

The claims team owns the API name `risk.example.net` on TCP port 443. Begin by confirming that DNS resolution and network egress work from the node or gateway path. Then register the external host. This example declares an external DNS service and makes port 443 visible to Istio:

```yaml
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: fraud-api
  namespace: claims
spec:
  hosts:
  - risk.example.net
  location: MESH_EXTERNAL
  ports:
  - number: 443
    name: tls
    protocol: TLS
  resolution: DNS
```

Apply the manifest through the team's normal change process. Confirm the resource was accepted, then inspect the service and the caller's proxy configuration. Use the actual workload namespace and pod labels in commands:

```sh
kubectl apply -f fraud-api.yaml
kubectl -n claims get serviceentry fraud-api
istioctl proxy-config clusters deploy/claims-api.claims
```

A cluster name or displayed service may vary with the installed version and proxy configuration. The important check is whether the proxy has a destination corresponding to the configured host and port. Then issue a controlled request from the meshed caller, inspect application logs, and compare proxy access logs or telemetry. If the service is absent, check namespace visibility, host spelling, port, and whether the correct control plane observed the object. If present but calls fail, test DNS and network reachability independently.

The team should avoid using a raw IP when the vendor publishes a DNS endpoint that can change. If an external workload instead has fixed addresses, model the endpoint deliberately and verify address lifecycle ownership. A stale static address can leave configuration syntactically valid while sending traffic to an obsolete host. Use labels consistently where workload selection depends on them, and keep endpoint updates in the same operational change record as service ownership.

For tighter egress, the security team may require all vendor traffic to traverse a dedicated egress gateway. That is a separate design: install or select the gateway, define routing to it, and confirm the gateway's outbound network path. A service entry names the external destination; gateway routing selects the path. Validate both with a test request and evidence from gateway telemetry. Do not claim that a service entry alone creates an egress allowlist.

:::warning Common pitfalls
- **Treating a service entry as a firewall rule.** It registers service identity. Check Kubernetes network policy, cloud firewall, and external routing separately.
- **Assuming unknown hosts are always blocked.** Inspect the mesh outbound traffic policy and data plane mode.
- **Using an IP that changes behind a vendor hostname.** Prefer DNS resolution for a dynamic public endpoint and verify proxy resolution behavior.
- **Creating a workload entry for a SaaS service.** Use explicit workload endpoints for actual external instances such as VMs, not as a generic external-service requirement.
- **Testing only from outside the mesh.** Run a controlled test from the affected workload because capture and proxy configuration alter the path.
:::

:::predict A registered SaaS hostname resolves from a workstation but requests from an in-mesh workload fail, and proxy telemetry shows no upstream connection attempt. Is the vendor endpoint necessarily unavailable?
No. First verify the ServiceEntry host, resolution mode, ports, export scope, and the calling workload’s sidecar visibility. Workstation DNS success does not establish that the mesh has a registry entry or that the proxy can resolve and route the destination. If the registry and outbound policy are correct, then compare proxy DNS and connection evidence with a controlled request before assigning the fault to the SaaS provider.
:::

:::exam-lens Exam focus
- Decide when an external host needs a `ServiceEntry` to become a known mesh service.
- Distinguish a DNS-backed external service from a specific non-Kubernetes workload endpoint.
- Separate registry configuration from DNS, network reachability, and firewall controls.
- Recognize that gateway routing is additional configuration when centralized egress is required.
:::

## Summary

- `ServiceEntry` extends Istio's registry to a host not discovered from Kubernetes.
- DNS resolution fits external services whose addresses may change.
- `WorkloadEntry` describes concrete external workload endpoints such as VMs.
- A known service can be routed and observed, but registration alone does not ensure reachability.
- Centralized egress requires gateway and route design in addition to service registration.
