---
id: cca-l-001
exam: cilium-cca
exam_version: Not stated on the current public exam page or exam-language guide
objective_ids:
- cilium-cca-architecture-1
lang: en
title: Cilium's role in the Kubernetes network path
summary: Trace how Cilium supplies pod connectivity and network controls within Kubernetes.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/overview/intro/
  title: Introduction to Cilium and Hubble
  checked: '2026-12-13'
  expect:
  - Cilium is open source software
  - Cilium as a CNI plugin
- url: https://kubernetes.io/docs/concepts/services-networking/
  title: Services, Load Balancing, and Networking (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The Kubernetes network model is built out of several pieces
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
A regional software company moves a payment API from virtual machines to Kubernetes. Pods receive addresses, but the operations team needs a clear owner for pod-to-pod connectivity, service traffic, and network policy. The team must explain where Cilium fits without confusing it with the Kubernetes control plane or the application itself.
:::

## What you need to know

### Kubernetes defines the workload and networking contract

Kubernetes schedules Pods and exposes abstractions such as Services. Its networking model expects Pods to communicate across nodes without requiring application teams to know each Pod's current address. A Service gives clients a stable way to reach a changing set of backends. Kubernetes documents the model and API objects, while a cluster networking implementation provides the packet handling that makes Pod communication work.

The Container Network Interface, or CNI, is a plugin integration used by Kubernetes distributions to configure networking for containers. Cilium can act as that network plugin. It supplies connectivity and can enforce network controls close to workloads. It does not replace the Kubernetes API server, scheduler, or controllers. Those components still decide which Pods exist and where they run. Cilium responds to the cluster state needed to provide networking for those endpoints.

This division matters in an incident. A Pending Pod may have a scheduling or resource problem before Cilium has an endpoint to connect. A Running Pod with a failed connection may involve name resolution, service selection, routing, or policy. Start with the failed path and identify which component owns each step. A vague label such as “the network is down” hides useful distinctions.

### Cilium combines connectivity and enforcement

Cilium uses eBPF programs in the Linux kernel to implement datapath functions. In practical terms, the datapath is the part that processes packets as they enter, leave, or move through a node. Cilium also has an agent on each node that watches relevant Kubernetes state and configures local networking behavior. The exact deployment details depend on the cluster setup, but the key responsibility remains: translate endpoint and policy information into working network behavior.

Traditional packet filters often use addresses and ports. Kubernetes workloads can be replaced, rescheduled, and assigned different addresses, so an address alone is a fragile identity for policy intent. Cilium associates security identity with groups of endpoints that share labels and policy. This lets a rule describe which workload may communicate, while the implementation tracks changing addresses behind that identity.

Cilium can enforce at multiple layers. Layer 3 and Layer 4 decisions use network addresses, protocols, and ports. Layer 7 decisions can inspect supported application protocol information, such as HTTP methods or paths, when the policy and proxy path support it. Layer 7 control adds useful precision, but it does not mean every packet is decoded as application data. Use the narrowest control needed and verify the protocol support and policy behavior for the deployed version.

### Cilium and Hubble have different jobs

Cilium enforces connectivity and policy. Hubble is the observability layer built on Cilium and eBPF. It exposes flow information that helps operators see communication, drops, and service dependencies. Observability can help determine whether a connection was observed and whether policy enforcement rejected it. Hubble does not replace application logs, Kubernetes events, or a full packet capture in every investigation.

Keep the responsibility boundaries in mind. Kubernetes APIs describe desired workloads and services. Cilium provides the cluster networking implementation and policy enforcement. Hubble helps operators inspect observed network flows. An application remains responsible for its own protocol behavior and health. These layers cooperate, but one layer's success does not prove that the next one is healthy.

| Concern | Primary responsibility | Useful first check |
|---|---|---|
| Pod placement | Kubernetes scheduler | Pod status and events |
| Stable workload access | Kubernetes Service plus networking implementation | Service selectors and endpoints |
| Pod connectivity and network policy | Cilium in a Cilium-managed cluster | Cilium status and policy state |
| Flow visibility | Hubble | Flow events around the source and destination |
| Request correctness | Application | Application logs and health endpoint |

## How it works in practice

Consider a frontend Pod that calls a billing Service. The operator traces the request in small steps rather than changing policy immediately.

1. Confirm that the frontend Pod is Running and note its namespace and labels. If it is not scheduled, investigate Kubernetes placement first.
2. Inspect the billing Service selector and its endpoints. A Service with no matching ready backends cannot forward a request to a billing Pod.
3. Check name resolution from the frontend. A DNS failure occurs before a TCP connection reaches the billing endpoint.
4. Inspect the Cilium agent and policy state for the relevant nodes and endpoint identities. Determine whether the intended source identity is allowed to reach the destination on the required protocol and port.
5. Use Hubble flow observations to distinguish an observed drop from traffic that never reached the expected node or endpoint. Correlate timestamps with application and Kubernetes logs.
6. If a policy change is justified, update the declared policy through the team's review process. Recheck the intended source and destination labels, then verify both allowed and denied paths.

The source and destination labels are important because policy intent should follow workload role, not a transient Pod address. For example, a rule might allow a frontend identity to reach billing on TCP port 8443. That statement still requires validation against the actual Service port and target port. A Service can map one client-facing port to a different backend port. Reading only the policy YAML can miss that mapping.

During a migration, keep a known-good baseline and change one variable at a time. First confirm that the target Pod is healthy and selected by the Service. Then check whether the flow is denied by policy. Do not widen a policy to all namespaces as a diagnostic shortcut on a production cluster. A temporary broad allowance can become permanent and conceal a selector error. If a controlled test is needed, use a test namespace or narrowly scoped identity and remove the test rule after evidence is collected.

### Diagnostic follow-up: distinguish service selection from policy

A frontend Pod resolves the billing Service name, but the request times out. The Service has a ready endpoint and maps client TCP 443 to backend TCP 8443. A Hubble observation for the frontend identity and billing identity shows a policy drop on TCP 8443. These facts point to a policy or identity mismatch after service resolution, not to an absent endpoint or failed DNS lookup. Compare the observed identities and destination port with the rule, then change only the reviewed selector or port if the evidence supports it.

If Hubble shows no matching flow, do not conclude that policy allowed or dropped the request. Confirm the query's time range and identities, then check whether the request reached the expected node and whether the client used the Service address and port in the ticket. After a scoped change, retest the permitted frontend-to-billing flow and a deliberately unapproved source. Confirm that the permitted flow succeeds and the unapproved flow remains denied. Record the two results with the policy revision and endpoint labels so a later operator can repeat the check.

:::predict The Service has a ready backend and DNS succeeds, but Hubble reports a policy drop for the frontend identity to billing on TCP 8443. Which part should be compared first, and what should remain unchanged until the evidence supports a change?
Compare the observed source and destination identities and backend port with the policy selector and rule. Do not widen unrelated namespaces or change routing while the evidence points to policy evaluation.
:::

:::warning Common pitfalls
- **Treating Cilium as the Kubernetes control plane.** It supplies networking behavior, while Kubernetes schedules and manages API objects.
- **Assuming a running Pod proves connectivity.** Readiness, DNS, Service endpoints, routes, and policy can still fail.
- **Writing policy around Pod IPs.** Prefer stable workload identity and labels where the policy model supports them.
- **Using Hubble as an application health check.** Flow evidence shows network events, not whether the application returned the correct result.
- **Opening broad access to troubleshoot.** Narrow the source, destination, protocol, and scope before testing a policy change.
:::

:::exam-lens Exam focus
- Explain why a Kubernetes cluster needs a networking implementation in addition to workload APIs.
- Identify Cilium's role as a CNI and network policy implementation.
- Distinguish Kubernetes control-plane responsibilities from Cilium datapath behavior.
- Explain how Hubble supports network observation without replacing enforcement.
:::

## Summary

- Kubernetes provides workload and Service abstractions; a networking implementation realizes Pod connectivity.
- Cilium supplies networking and policy enforcement using eBPF-based datapath components.
- Workload identity helps policy remain meaningful as Pod addresses change.
- Hubble exposes flow evidence for troubleshooting and service visibility.
- Diagnose placement, service selection, DNS, routing, policy, and application health as separate steps.
