---
id: cca-l-025
exam: cilium-cca
objective_ids:
- cilium-cca-ebpf-1
lang: en
title: eBPF as Cilium's in-kernel networking foundation
summary: Trace how Cilium uses eBPF hooks, maps, and workload identity to enforce policy and observe traffic without
  changing applications.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/overview/intro/
  title: Introduction to Cilium & Hubble (Cilium)
  checked: '2026-12-13'
  expect:
  - eBPF runs inside the Linux kernel
  - security policies can be applied and updated without any changes to the application code
- url: https://docs.cilium.io/en/stable/network/ebpf/
  title: eBPF Datapath (Cilium)
  checked: '2026-12-13'
  expect:
  - eBPF Datapath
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
A platform team supports a Kubernetes cluster where a checkout service scales from a few replicas to dozens during business hours. An outage review finds that one replica could reach an internal reporting endpoint even though the team intended to allow that traffic only from a billing workload. The security team also asks why an IP address in an old packet capture no longer identifies the same application after a rollout.

The team needs to understand the network enforcement point, how Cilium can associate traffic with workload attributes, and where telemetry comes from. It does not need an application rewrite or a manually updated firewall rule every time a Pod changes address. The platform operator uses Cilium's eBPF-based datapath, Kubernetes labels, and Hubble flow records to trace the traffic and validate the policy.
:::

## What you need to know

### eBPF's place in the Linux networking path

eBPF is a Linux kernel technology for running verified programs at defined hooks in the kernel. A networking program can inspect or act on packets and connection events at the point where it is attached. Cilium uses eBPF to implement parts of its networking, load balancing, policy enforcement, and observability behavior. The exact work performed depends on the configured features and the hook involved. eBPF is not a separate network, a packet format, or a replacement for IP; it is a programmable mechanism used by software such as Cilium.

Running logic in the kernel can avoid sending every decision through a user-space proxy. A kernel hook can apply a decision close to the packet's path, while user-space Cilium agents manage configuration, identities, and program lifecycle. This does not mean every packet skips all kernel networking code or every Cilium installation has identical performance. Host routing, tunneling, encryption, kernel support, NIC capability, and configuration influence the path. Measure a real workload and inspect the active configuration before making a performance claim.

### Programs, hooks, and maps

A BPF program is attached to a supported event or networking hook. It can parse relevant metadata, consult data structures, and take an allowed action such as forwarding, redirecting, accounting for, or dropping traffic. A BPF map is a kernel data structure that programs use to share data with each other or with user-space control components. Maps can hold items such as service backend information, policy-related state, or counters. They are data structures, not a second policy language, and their capacity and lifecycle matter operationally.

Cilium agents coordinate the control plane work: they observe Kubernetes objects and endpoints, calculate identities and policy state, and program the datapath. The kernel executes the attached programs for relevant traffic. This division helps explain an important incident pattern: a policy object can exist in the Kubernetes API while an endpoint's programmed state is still converging. When troubleshooting, compare desired policy, endpoint identity, agent status, and observed flows instead of assuming that a YAML object alone proves enforcement at a specific endpoint.

### Identity reduces dependence on changing addresses

Kubernetes Pods are replaceable. A restarted Pod can receive a different IP address, and many replicas can share the same application role. Cilium assigns security identities to groups of endpoints that share relevant labels and policy context. The datapath can use this identity when making policy decisions. An operator can then describe access in terms of workload selectors and ports rather than maintaining an address list for each ephemeral replica.

Identity does not make IP addressing irrelevant. Packets still use addresses for routing, and some policy use cases involve CIDRs or external destinations. Identity also depends on the labels and policy model actually configured. A label typo can select no endpoints or the wrong endpoints. For an access issue, check labels and endpoint identity alongside source and destination IPs. The identity model makes policy more stable under address churn; it does not excuse verifying the selector's scope.

### Visibility and application context

Cilium's Hubble observability platform is built on Cilium and eBPF. It can report communication behavior with endpoint and identity context, and can expose protocol-specific information when the relevant visibility and policy features are in use. For example, an operator may distinguish a connection failure at TCP from an HTTP request denied by an L7 rule. L7 visibility requires the relevant protocol handling and configuration. Do not promise HTTP method or path details from a packet capture that only exposes L3/L4 facts, or from encrypted application data that the datapath cannot inspect in that configuration.

### What eBPF does and does not guarantee

eBPF gives Cilium a flexible in-kernel datapath, but the platform remains dependent on supported kernel features, correct agent configuration, Kubernetes state, and the surrounding network. A program can only act at the hooks and with the information available to it. An eBPF-based policy does not automatically secure traffic that bypasses the relevant datapath or an external route. It also does not replace operational controls such as reviewing policy changes, checking node health, or validating connectivity after upgrades.

### Comparison

| Concern | Conventional address-centered rule handling | Cilium with eBPF |
|---|---|---|
| Workload selection | Often maintained as changing IP and port entries | Can use endpoint identity derived from labels, plus ports and protocols |
| Enforcement location | Depends on the firewall or host mechanism | Kernel programs act at configured datapath hooks |
| Scaling concern | Address churn can require frequent rule updates | Identity decouples policy intent from individual Pod addresses |
| Troubleshooting signal | Address and connection counters may lack workload context | Hubble can add endpoint, identity, and flow verdict context |
| Operational caveat | Stale address rules can misidentify a replacement workload | Selectors, kernel support, and programmed state still require validation |

## How it works in practice

The operator starts with a read-only investigation. They list the affected Pods, inspect namespace and workload labels, and use the Cilium CLI to examine endpoint state and policy status. The exact CLI options can vary by release, so the operator checks the installed CLI help rather than pasting an unverified command from an old runbook. They then query Hubble for flows between the checkout identity and reporting endpoint, narrowing by namespace or endpoint as appropriate. The goal is to correlate a denied or allowed flow with the endpoint identity and the policy that selected it.

The change request says only the billing workload should access reporting over TCP port 8443. The policy author writes a narrow selector-based rule and validates its selected endpoints before rollout. A simplified intent example is:

```yaml
spec:
  endpointSelector:
    matchLabels:
      app: reporting
  ingress:
  - fromEndpoints:
    - matchLabels:
        app: billing
    toPorts:
    - ports:
      - port: "8443"
        protocol: TCP
```

This fragment communicates the selection intent; a complete policy must use the correct API version, namespace scope, and surrounding resource structure for the cluster. The reviewer confirms that the labels are present on the expected Pods and absent from checkout. They apply through the cluster's reviewed deployment process, then inspect policy status and generate a controlled connection attempt from billing and checkout. Hubble evidence should show the allowed billing flow and the blocked or absent unauthorized flow, depending on how the test is run and what telemetry is enabled.

For an incident report, capture the policy revision, selected endpoint labels, observed source and destination identities, and the flow verdict. If the verdict conflicts with the expected rule, verify whether the traffic traverses the Cilium-managed path, whether policy state reached the endpoint, and whether the selector matched the intended labels. Avoid manually editing kernel state. Correct the declarative policy or supported configuration, then let the agent reconcile the datapath.

### Worked diagnostic: compare selector intent with endpoint identity

A policy object selects `app=reporting`, but Hubble records a flow from a checkout endpoint that the change owner expected to be excluded. Start by reading the actual labels on the source and destination Pods and the identities reported for the observed flow. Compare those values with the policy selector and namespace scope. Then inspect whether the endpoint's policy state has converged and whether the traffic traverses the Cilium-managed path. Do not edit kernel maps or infer that the YAML object alone proves the datapath decision. If the selector is too broad or a label is misplaced, correct the declarative policy through the reviewed deployment process, then test one authorized connection from each intended source class. Record the selected endpoints and observed verdicts.

:::predict A policy is intended to allow `app=billing` to reach reporting, but a Hubble event shows a checkout source identity reaching the reporting endpoint. What should be checked before revising the policy?
Compare the actual Pod labels, namespace scope, and Cilium identities with the policy selector. Confirm endpoint policy state has converged and the flow used the Cilium-managed path. Only then correct the reviewed declarative policy or its labels and validate representative allowed and denied connections.
:::

:::warning Common pitfalls
- **Treating eBPF as a standalone network protocol.** It is a kernel program mechanism used by Cilium and other software.
- **Writing policies against ephemeral Pod IPs by habit.** Prefer stable workload selectors where the policy model supports them.
- **Assuming the policy object proves the datapath is ready.** Check endpoint and agent state and validate a representative flow.
- **Expecting L7 details from every flow record.** Confirm the protocol visibility and relevant configuration first.
- **Assuming eBPF removes all host networking dependencies.** Routing mode, hooks, kernel features, and external infrastructure remain relevant.
:::

:::exam-lens Exam focus
- Describe how eBPF lets Cilium place networking and security logic in the Linux kernel.
- Relate agent-managed policy and identity state to kernel datapath decisions.
- Explain why identity-based selection handles Pod address churn better than fixed per-Pod IP rules.
- Connect Hubble flow visibility to observed behavior without confusing telemetry with policy intent.
:::

## Summary

- eBPF is a Linux kernel technology that Cilium uses for datapath functions.
- Programs run at supported hooks and use maps to work with shared datapath state.
- Cilium identities let policy target groups of workloads instead of individual changing Pod IPs.
- Hubble adds observed flow context, while policy expresses intended access.
- Kernel support, routing configuration, selectors, and programmed state still need operational checks.
