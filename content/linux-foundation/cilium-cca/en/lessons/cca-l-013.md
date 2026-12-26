---
id: cca-l-013
exam: cilium-cca
objective_ids:
- cilium-cca-service-mesh-2
lang: en
title: Service mesh responsibilities and sidecarless design
summary: Choose where service connectivity, application-aware handling, and identity controls belong in a Cilium-managed
  cluster.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/servicemesh/
  title: Service Mesh (Cilium)
  checked: '2026-12-13'
  expect:
  - Resilient Connectivity
  - Identity-based Security
  - eBPF as the highly efficient in-kernel datapath
- url: https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/
  title: Gateway API Support (Cilium)
  checked: '2026-12-13'
  expect:
  - role-oriented, portable, expressive, and extensible
  - HTTPRoute
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A regional online retailer runs checkout, inventory, and payment workloads in a Kubernetes cluster. An audit finds that teams have copied retry logic into several services, while operators cannot explain which workload may call the payment API. The platform team must decide which behavior belongs in the network layer, which needs application protocol awareness, and whether every workload needs a proxy container.
:::

## What you need to know

### What a service mesh provides

A service mesh moves selected communication functions out of individual application code and into shared infrastructure. The application still sends requests, but the platform can provide connectivity controls, traffic handling, identity mechanisms, and observation consistently. This matters when many teams would otherwise implement the same retry or telemetry behavior differently. It does not remove the need to design safe application behavior. A retry policy can multiply load during an outage, and a mesh cannot infer whether a payment request is safe to repeat.

The service mesh idea covers several related capabilities. Resilient connectivity helps services communicate across nodes or clusters. Layer 7 traffic management can interpret protocols such as HTTP or gRPC for actions such as routing or rate controls. Identity based security makes authorization depend on the communicating workload identity rather than only an IP address. Observability provides evidence about traffic and request behavior. These capabilities are related, but they are not one indivisible feature switch. A team should identify the specific operational requirement before enabling a proxy or encryption mode.

### Cilium’s division of work

Cilium uses eBPF in the kernel for core packet processing, including IP, TCP, and UDP handling. When a feature needs application protocol parsing, Cilium can use Envoy as a proxy. This division lets ordinary network processing remain in the datapath while an L7 function is handled by a component that understands application protocols. For example, a policy decision based on an HTTP method requires visibility into the HTTP request, while a basic IP connectivity decision does not.

This is the basis for describing Cilium’s architecture as sidecarless for many network and security functions. A sidecar design adds a proxy container alongside each workload container. Sidecarless means the platform can provide relevant datapath behavior without requiring that per-pod proxy container pattern. It does not mean that no proxy exists anywhere. Cilium uses Envoy for supported L7 functions, and the proxy can be deployed and managed as platform infrastructure rather than duplicated in every application pod.

Sidecarless is an architectural placement choice, not a promise of zero resource use or universal feature parity with every mesh. It can reduce the number of per-pod proxy processes and the operational work of injecting, upgrading, and troubleshooting them. Central or node-level proxy components still consume resources, require configuration, and can affect traffic. Proxy placement also changes the failure and scaling boundaries. Operators should understand where the proxy runs, what traffic is redirected to it, and how the deployment handles its availability.

### Choosing between sidecar and sidecarless patterns

A sidecar places a proxy close to each workload. That gives the proxy a local boundary and can support per-workload configuration or application-specific extensions. The cost is repeated containers, resource overhead across replicas, and a lifecycle relationship between each application pod and its proxy. A rollout that changes injection or proxy versions can affect many workloads.

A sidecarless design uses the node datapath and shared proxy infrastructure for relevant operations. This can simplify workload manifests because teams do not need to add a proxy container to each pod. The tradeoff is that operators must understand shared components and their blast radius. A problem in a shared proxy path can affect multiple workloads, and a policy or routing change needs careful scoping. The design is particularly useful when the primary goal is consistent Kubernetes networking and policy enforcement with selective L7 processing.

Neither pattern automatically provides every service mesh capability. A network policy that allows one workload identity to connect to another is different from an L7 rule that allows only a particular HTTP method. Encryption in transit is different again: it protects packet contents on a network path but does not itself decide whether a caller is authorized to invoke an application operation. Separate these requirements in a design review.

| Design question | Sidecar pattern | Cilium sidecarless pattern |
|---|---|---|
| Where is proxy logic placed? | With each application pod | In shared platform components for supported proxy functions, with eBPF handling core networking |
| Workload deployment change | Often needs injection or a proxy container | Usually avoids a per-pod proxy container |
| Main operational concern | Per-workload proxy lifecycle and resource use | Shared datapath and proxy scope, capacity, and blast radius |
| Useful decision cue | Need a local proxy boundary or proxy-specific workload behavior | Need platform-managed networking and selective L7 features without per-pod proxies |

### Matching controls to requirements

Start with the exact behavior requested. If the requirement is to connect pods and enforce identity-aware L3/L4 policy, Cilium’s datapath and policy model may be sufficient. If the requirement depends on HTTP path, method, or another supported application protocol property, an L7 proxy is involved. If the requirement is confidentiality between nodes, consider transparent encryption. If the requirement is mutual workload authentication, evaluate the separate authentication capability and its documented maturity and limitations.

This decomposition prevents a common design error: describing every security improvement as “turn on the mesh.” A useful design record names the source and destination, the layer of the decision, the identity source, the encryption boundary, and the expected evidence. For example, “inventory may call payment over TCP” is incomplete if the actual need is “only the inventory service identity may call the payment authorization endpoint using an encrypted transport.” The latter describes distinct connectivity, authorization, protocol, and confidentiality requirements.

## How it works in practice

The retailer’s first change request asks for checkout to call inventory and payment, while preventing unrelated namespaces from reaching payment. The platform engineer records the desired flows before changing policy:

```text
checkout -> inventory: service connectivity required
checkout -> payment: service connectivity required
other namespaces -> payment: deny unless an explicit exception exists
HTTP path and method controls: only if required by the application risk review
transport encryption: assessed separately for the node-to-node threat boundary
```

The engineer then checks whether the existing Cilium policy expresses the workload selection and allowed traffic. That is a network authorization task. If the policy requirement includes an HTTP path or method, the engineer verifies that the relevant L7 proxy functionality is enabled and supported for the protocol. They test with a staging request and inspect the resulting policy and proxy behavior. They avoid adding an L7 condition merely because the service mesh supports L7 features; extra parsing can increase complexity and create a dependency on proxy configuration.

For deployment planning, the team compares the current pod specifications with the desired architecture. Under a sidecar model, it would inspect injection labels, resource requests, container health, and proxy version rollout. Under the Cilium sidecarless approach, it inspects Cilium configuration, the relevant policy, and shared proxy health for the selected L7 path. A controlled rollout starts with a noncritical service pair, records baseline latency and error rates, then expands only after policy and application tests pass.

### Worked diagnostic: locate where application-aware handling occurs

A service pair can pass a basic connectivity check while an HTTP method restriction remains unenforced. First identify the required decision layer: endpoint identity and port, HTTP method or path, peer authentication, or traffic confidentiality. For an HTTP rule, confirm the relevant Cilium L7 proxy capability is enabled and supported for the protocol. Then inspect the policy and shared proxy path for the selected workloads. Sidecarless architecture avoids a proxy container per pod, but it does not mean that no proxy component participates.

If the observed request is forwarded at the network layer but the application operation is still allowed, verify which component performs the HTTP decision and whether the rule is attached to the intended endpoints. If the requirement is only workload connectivity, keep the policy at L3/L4. Record the source identity, destination, policy layer, and test result so that a later change does not confuse connectivity, application authorization, and encryption.

:::predict A staging test shows TCP connectivity between two services, but an HTTP `DELETE` request is still accepted even though the requirement allows only `GET`. The pods have no per-pod proxy containers. Does the sidecarless design prove that the Layer 7 rule is active?
No. Sidecarless describes proxy placement, not the absence of shared proxy processing. Confirm the supported Cilium L7 proxy path, inspect the policy selecting the destination, and test both methods against the effective configuration. A successful TCP check alone does not demonstrate HTTP method enforcement.
:::

:::warning Common pitfalls
- **Assuming sidecarless means proxyless.** Cilium can use Envoy for L7 processing. Identify the proxy path for each selected feature.
- **Using an IP address as durable workload identity.** Pod addresses change. Base security intent on the supported identity and policy model.
- **Treating encryption as authorization.** Encryption protects traffic contents on a path; it does not decide which application operation a caller may invoke.
- **Adding L7 policy without an L7 requirement.** Keep policy at the simplest layer that satisfies the stated control objective.
- **Ignoring shared component scope.** A centralized or node-level proxy can create a larger operational blast radius than one proxy per pod.
- **Copying application retry behavior into infrastructure without review.** Retry safety depends on operation semantics and can amplify outages.
:::

:::exam-lens Exam focus
- Distinguish shared mesh responsibilities from behavior embedded in application code.
- Explain why Cilium combines eBPF datapath processing with a proxy for application-layer features.
- Compare the operational placement and tradeoffs of sidecar and sidecarless designs.
- Match network policy, L7 processing, observability, and encryption to separate requirements.
- Recognize that sidecarless architecture can still use shared proxy components.
:::

## Summary

- A service mesh can centralize connectivity, application-aware traffic handling, identity controls, and observation.
- Cilium uses eBPF for core network processing and Envoy for supported application-layer parsing.
- Sidecarless describes avoiding a proxy container per workload pod, not eliminating every proxy.
- Sidecars offer a local proxy boundary, while shared components require careful scope and capacity management.
- Network authorization, L7 decisions, authentication, and transport encryption solve different problems.
