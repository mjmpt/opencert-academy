---
id: ica-l-018
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-5
lang: en
title: Connect legacy workloads through service and workload entries
summary: Represent VM endpoints in the mesh and choose when to route egress through
  a gateway.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/networking/workload-entry/
  title: Workload Entry
  checked: '2026-12-13'
  expect:
  - address
- url: https://istio.io/latest/docs/tasks/traffic-management/egress/egress-gateway/
  title: Egress Gateways
  checked: '2026-12-13'
  expect:
  - edition.cnn.com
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
A logistics company is moving its dispatch API into Kubernetes, but a warehouse scheduler must remain on two managed virtual machines for another quarter. The scheduler needs to call the API by the same service identity as other clients, and an audit requires outbound calls from the mesh to a tax provider to use a known egress point. The team must represent the VM endpoints accurately without confusing service discovery with the gateway path.
:::

## What you need to know

### Model the service and its instances

Kubernetes service discovery naturally describes pods and services in the cluster. A virtual machine outside Kubernetes does not appear there automatically. Istio's `WorkloadEntry` represents an individual non-Kubernetes workload. It can carry an address, labels, and workload attributes. A `ServiceEntry` can define the service identity and select matching workload entries. Together, they let mesh configuration treat non-Kubernetes endpoints as instances of a logical service.

The relationship matters. A workload entry is endpoint data, not a complete service by itself for every use. The service entry defines the hosts and ports clients use. Its selector identifies which workload entries contribute endpoints. Labels must match exactly, and endpoint addresses must be reachable from the data plane. A typo in the selector can leave the service visible but without usable endpoints. A stale IP can produce intermittent or total failures after a VM replacement.

Istio also supports automatic registration patterns for workloads through other integration mechanisms. In a static learning example, an administrator owns endpoint lifecycle and updates the manifest when addresses change. In production, define who owns address changes, health, certificates, and labels. A control-plane object cannot validate that a VM is listening or that a route exists. Use workload and network monitoring to check those responsibilities.

### External traffic and gateways

An egress gateway is a dedicated Envoy proxy used as an exit point for traffic leaving the mesh. It can provide a stable source point for external firewall rules, centralize observation, and support a controlled outbound route. The gateway is not automatically used just because an external service has been registered. Route configuration must send the desired traffic to the gateway, and the gateway itself must be able to reach the external destination.

For a direct external workload service, a service entry and workload entries provide service and endpoint data. For an external SaaS host, a service entry can represent the host using DNS resolution. For either case, a gateway is an additional path control, not a replacement for the service identity. The design often uses a `VirtualService` to send traffic through a gateway and then onward to the external host. Firewall rules should allow the gateway's egress while restricting direct workload paths if centralization is a security requirement.

TLS handling needs particular care. Routing encrypted traffic by host name does not mean Istio terminates or originates TLS automatically. The application may establish TLS end to end, or gateway configuration may intentionally originate TLS. Keep certificate validation and trust responsibilities clear. Verify the chosen mode in documentation and inspect the actual destination protocol before changing a production route.

### Comparison

| Pattern | Endpoint information | Typical use | Main verification |
|---|---|---|---|
| Service entry with DNS | Host name resolved by proxy | Public API with changing addresses | DNS and external reachability from the proxy path |
| Service entry plus workload entries | Explicit VM or external endpoint addresses | Legacy application instances | Selector labels, endpoint addresses, and VM health |
| Direct egress | Workload proxy connects to destination | Small mesh with no central exit requirement | Workload network policy and outbound telemetry |
| Egress gateway | Dedicated proxy is selected as exit | Audited or centrally controlled external traffic | Route match, gateway logs, and firewall source path |

## How it works in practice

Assume two scheduler VMs serve a service identity `dispatch.internal.example`. Give each VM a distinct workload entry with the same service label. The service entry's selector then groups them as endpoints. The manifest below illustrates the relationship; replace documentation addresses with reachable addresses assigned to the actual VMs:

```yaml
apiVersion: networking.istio.io/v1
kind: WorkloadEntry
metadata:
  name: dispatch-vm-a
  namespace: logistics
  labels:
    app: dispatch
spec:
  address: 192.0.2.41
  ports:
    http: 8080
---
apiVersion: networking.istio.io/v1
kind: WorkloadEntry
metadata:
  name: dispatch-vm-b
  namespace: logistics
  labels:
    app: dispatch
spec:
  address: 192.0.2.42
  ports:
    http: 8080
---
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: dispatch-legacy
  namespace: logistics
spec:
  hosts:
  - dispatch.internal.example
  location: MESH_INTERNAL
  ports:
  - number: 80
    name: http
    protocol: HTTP
  resolution: STATIC
  workloadSelector:
    labels:
      app: dispatch
```

The example's port mapping allows the service port to map to the workload port named `http`. Review port naming and mapping against the chosen Istio API version before rollout. Apply the resources in a controlled namespace and inspect them:

```sh
kubectl apply -f dispatch-endpoints.yaml
kubectl -n logistics get serviceentry,workloadentry
istioctl proxy-config endpoints deploy/scheduler.logistics
```

Check that the client proxy receives the expected endpoint addresses, then make a health request from the meshed scheduler. If endpoints are missing, compare the service selector with workload labels and confirm visibility and namespace scope. If endpoints appear but fail, test routing, host firewall, process listener, and protocol. A successful Kubernetes API apply confirms object acceptance, not service health.

For the tax provider, first register its DNS hostname as a separate external service. If audit policy requires a central exit, configure a gateway route for the specific host and port. Test the positive case from an authorized client and a negative case from a workload that should not bypass the gateway. Confirm network controls prevent a direct path when that is part of the requirement. Gateway logs should show the destination, while application-level checks establish that TLS and HTTP behavior remain correct.

During migration, preserve a clear ownership boundary. The platform team can own the service entry and route, while the VM team owns endpoint changes and service health. A change to a VM address should update the workload entry before traffic is shifted. If the API migrates fully to Kubernetes, remove the external endpoint records only after clients resolve the intended service and tests confirm the new endpoints. This staged approach avoids having a stale VM compete with healthy pods or deleting endpoint data while a dependent client still uses it.

```oca-lab
{
  "id": "istio-ica-018-vm-visibility",
  "type": "branch",
  "title": "Trace VM endpoint visibility",
  "prompt": "A legacy VM works for one mesh namespace but not another. Follow the evidence to locate the scope boundary.",
  "start": "caller",
  "nodes": {
    "caller": {
      "prompt": "Only one namespace fails to reach the VM. Another still receives HTTP 200. Which comparison isolates the difference?",
      "choices": [
        {
          "label": "Restart the VM because any mesh connection failure means the process is down.",
          "verdict": "avoid",
          "outcome": "The healthy caller loses service during the restart.",
          "explain": "Restarting a VM that already serves another namespace can interrupt a healthy service while leaving the failing caller scope unchanged."
        },
        {
          "label": "Compare effective ServiceEntry visibility and the failing proxy endpoint list.",
          "verdict": "best",
          "outcome": "You establish whether the caller can discover the VM.",
          "explain": "Namespace-specific success points to scope or selection. Compare the failing proxy endpoint list with the ServiceEntry export and visibility settings.",
          "next": "scope"
        }
      ]
    },
    "scope": {
      "prompt": "The VM is absent from the failing proxy. The ServiceEntry is exported only to the working namespace. Both callers are approved. What should change?",
      "choices": [
        {
          "label": "Adjust export or registration scope narrowly, then verify the failing proxy endpoint list.",
          "verdict": "best",
          "outcome": "The second caller can discover the approved service.",
          "explain": "The endpoint absence and namespace restriction identify visibility as the issue. Grant only the required scope and confirm endpoint discovery."
        },
        {
          "label": "Replace the VM address and export every service to all namespaces.",
          "verdict": "avoid",
          "outcome": "Unrelated services become visible across the mesh.",
          "explain": "Changing the address is unsupported by the evidence, and exporting every service is broader than necessary. Preserve the known endpoint."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming a VM endpoint is discovered from Kubernetes.** Register it explicitly or use the documented integration that owns its discovery.
- **Writing a selector that matches no workload labels.** Compare labels literally and inspect proxy endpoints after applying.
- **Treating an accepted manifest as an online service.** Test the VM listener and network path from a real mesh client.
- **Believing an egress gateway is selected automatically.** Add and verify route configuration for the required host.
- **Allowing direct egress when policy requires centralization.** Pair route configuration with network controls that make bypass impossible.
:::

:::predict A VM service appears in endpoint inventory, but calls from one namespace fail while another namespace succeeds. The VM health check is green. Which evidence should guide the first correction?
Compare the ServiceEntry and WorkloadEntry visibility, namespace export settings, selectors, and the failing caller’s effective route and endpoint list. A green VM health check argues against a general process outage, and success from another namespace points toward scope or selection differences. Do not change the VM address until you establish that the failing proxy has the intended endpoint and can reach it.
:::

:::exam-lens Exam focus
- Use `WorkloadEntry` for a concrete VM or other non-Kubernetes endpoint.
- Combine workload endpoint data with a service identity that clients address.
- Distinguish external host registration from routing through an egress gateway.
- Verify endpoint selection, reachability, and gateway path as separate checks.
:::

## Summary

- `WorkloadEntry` describes an individual external workload and its address.
- A service entry can select matching workload entries to form a logical service.
- Selectors, labels, ports, addresses, and network reachability must agree.
- An egress gateway is a dedicated exit proxy that requires explicit routing.
- Service discovery, path control, and endpoint health are separate operational concerns.
