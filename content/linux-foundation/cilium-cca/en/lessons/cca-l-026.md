---
id: cca-l-026
exam: cilium-cca
objective_ids:
- cilium-cca-ebpf-2
lang: en
title: Comparing eBPF and iptables datapaths
summary: Compare how Cilium's eBPF datapath and iptables-based packet handling scale, integrate, and behave during
  an operational change.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/overview/intro/
  title: Introduction to Cilium & Hubble (Cilium)
  checked: '2026-12-13'
  expect:
  - Traditional Linux network security approaches (e.g., iptables) filter on IP address and TCP/UDP ports
  - highly volatile life cycle of containers
- url: https://docs.cilium.io/en/stable/operations/performance/tuning/
  title: Tuning Guide (Cilium)
  checked: '2026-12-13'
  expect:
  - maximum compatibility rather than most optimal performance
  - Host Routing
- url: https://docs.cilium.io/en/stable/network/ebpf/
  title: eBPF Datapath (Cilium)
  checked: '2026-12-13'
  expect:
  - Iptables Usage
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
A media company runs thousands of short-lived Kubernetes Pods across several worker pools. During a traffic spike, the operations team sees connection delays and frequent updates to host networking rules as replicas scale. A change proposal recommends enabling Cilium's eBPF host-routing and removing an iptables dependency used by a node-local security product. The security team asks whether the proposal is simply a faster replacement, while the platform team wants a safe migration plan.

The right review compares the mechanisms and their integration points. iptables is a mature Linux packet filtering and NAT framework. Cilium's eBPF datapath uses kernel programs and maps for functions such as policy and service handling. Moving traffic handling into eBPF can reduce dependence on particular iptables paths, but it can also bypass netfilter hooks that another component expects. The operator must establish which features rely on those hooks, inspect the active Cilium mode, and test the actual workload before changing production.
:::

## What you need to know

### How iptables-based handling works

iptables configures packet-filtering and translation rules through Linux netfilter. Rules commonly match properties such as addresses, protocol, and ports, then take an action. Kubernetes networking components have historically used iptables rules for service forwarding and related behavior. This model is familiar to many administrators and has broad ecosystem support. It also provides explicit integration points for tools that add, inspect, or depend on netfilter rules.

A large, changing cluster places pressure on address-centered rule management. Pods are created and removed, addresses change, and service endpoints change as readiness and scaling change. A control plane must keep relevant rules aligned with the current endpoints. Large rule sets and frequent updates can increase operational complexity and can make debugging less direct. These are design pressures, not proof that every iptables deployment is slow or unsuitable. Cluster size, kernel, rule structure, hardware, and workload all matter.

### How Cilium uses eBPF

Cilium uses eBPF programs at kernel networking hooks and stores datapath information in maps. Its security model can associate packets with Cilium identities derived from workload labels, rather than relying only on a list of changing Pod addresses. The eBPF datapath also supports Cilium service load balancing and other networking capabilities. With supported configuration, Cilium can replace kube-proxy service handling and use eBPF host-routing. Those are configurable capabilities, not an automatic consequence of installing any Cilium version in any environment.

The key architectural difference is where the decision is made and which data structures represent the current state. iptables expresses rules through netfilter chains. eBPF runs attached programs in the kernel and consults maps. Neither mechanism eliminates the need for a control plane to program changes. Cilium's agents still reconcile Kubernetes intent and update datapath state. If an endpoint changes, the system must still propagate the new service or policy state, regardless of the low-level mechanism.

### Performance and compatibility are separate questions

An eBPF datapath can reduce certain overheads and scale well for dynamic workloads, but “eBPF is always faster” is not a sound change justification. Cilium's tuning guide says the default deployment prioritizes compatibility over the most optimized performance profile. Some performance-oriented settings have kernel, network interface, routing, or migration requirements. The same guide notes that host-routing changes which packet path components are traversed. Check the exact release documentation and current node status before applying a tuning profile.

Compatibility is often the harder migration question. Some security, observability, or cloud integrations rely on netfilter hooks. Cilium's documented eBPF host-routing behavior means host-internal packets no longer hit netfilter tables in the host namespace. A component that depends on a skipped hook may stop observing or filtering that traffic. The compatibility review should inventory those consumers, identify which traffic paths they cover, and confirm whether a supported workaround or alternative integration exists. Never infer compatibility from a successful Cilium installation alone.

### A practical comparison

| Dimension | iptables-based datapath | Cilium eBPF datapath |
|---|---|---|
| Main mechanism | Netfilter chains and rules | Attached kernel programs and BPF maps |
| Common matching context | Addresses, protocol, ports, and rule order | Cilium identity, labels, protocol, ports, and configured datapath data |
| Dynamic endpoint handling | Rules must reflect changing endpoints | Agents update identity and map state as endpoints change |
| Integration strength | Existing tools may hook into netfilter | Can avoid some netfilter processing, which may affect tools depending on those hooks |
| Service handling | Often implemented with iptables rules in kube-proxy-based designs | Cilium can implement distributed load balancing in eBPF when configured |
| Operational check | Inspect chains, counters, and rule ownership | Inspect Cilium status, configuration, policy, and relevant BPF datapath state |
| Performance conclusion | Depends on rule set and environment | Depends on kernel, mode, workload, and enabled features; benchmark locally |

### Coexistence and migration thinking

Treat migration as a sequence of evidence-based steps. Establish a baseline with representative traffic, record current latency and failure rates, and identify expected changes in packet visibility. Apply the change to a controlled node pool or test cluster. Verify service access, policy outcomes, host-level controls, and telemetry. A rollback should restore a known configuration, not just toggle a flag while leaving incompatible state behind. For datapath mode changes that affect existing Pods or node behavior, follow the version-specific upgrade guidance and restart or drain only as the documented procedure requires.

### Selecting the right design

Choose based on required capabilities, supported kernel features, integration needs, and operational skill. An environment that depends on netfilter hooks may retain legacy host routing or select an explicitly supported alternative. A dynamic cluster seeking identity-aware policy and eBPF service handling may benefit from Cilium's integrated datapath. A team with strict performance goals should benchmark representative east-west and north-south traffic, including policy and observability overhead. Include failure cases such as endpoint churn and node replacement, not only a steady-state throughput test.

## How it works in practice

The operator reviews the proposal to move a worker pool to eBPF host-routing. They first gather the Cilium version, kernel versions, routing mode, kube-proxy replacement setting, and whether eBPF-based masquerading is enabled. They inspect the Cilium status output on nodes and compare it with the deployed Helm values. They also ask the security and platform teams to identify any host agent that expects to see traffic at netfilter hooks. The review records a dependency matrix by traffic path, such as Pod-to-Pod, Pod-to-service, and node-originated traffic.

In staging, they deploy the intended configuration on a disposable pool with the documented prerequisites. They run the same connectivity checks used before the change, then generate representative traffic while observing service health, policy verdicts, and monitoring-agent events. A missing event from a netfilter-based host sensor is treated as a compatibility finding even if the application request succeeds. The test is repeated while endpoints scale and a node is replaced, because steady state does not expose every reconciliation issue.

They compare the results with the baseline. If p95 latency improves but a required host firewall no longer sees a class of traffic, the change is not ready. They can evaluate a documented compatibility setting, revise the security design, or keep the current routing mode. Any alternative must be tested for its security and performance effect. The final change record names the supported Cilium and kernel configuration, expected packet paths, validation signals, and rollback steps. This allows on-call staff to recognize whether a later symptom reflects an application issue, policy decision, or datapath change.

### Worked diagnostic: treat a missing host signal as a compatibility finding

After a controlled host-routing change, application latency improves in the test pool, but a node-local security product no longer reports a class of host-originated traffic. The successful application test is not enough to accept the change. Compare the traffic path before and after the change, establish whether the component depends on a host-namespace netfilter hook, and check the active Cilium routing configuration. Preserve both performance measurements and the missing telemetry as separate findings. If the dependency is confirmed, evaluate a documented compatible configuration or keep the current mode while the security design is reviewed. Do not claim that eBPF is universally faster or universally replaces iptables; measure the representative workload and validate every required enforcement and monitoring integration.

:::predict In a test pool, p95 latency improves after enabling eBPF host-routing, but the host security agent stops observing a traffic class it previously monitored. Is the change ready for production based on latency alone?
No. The missing host signal is a compatibility finding. Confirm whether the agent depends on netfilter hooks that the new path bypasses, then test a supported alternative or retain the existing mode. Compare performance and required security telemetry before approval.
:::

:::warning Common pitfalls
- **Calling eBPF a universal replacement for iptables.** Compare required features and hook dependencies in the actual deployment.
- **Assuming lower latency without measurement.** Benchmark the target kernel, traffic pattern, and enabled policy set.
- **Ignoring netfilter consumers.** Host-routing can bypass host-namespace netfilter tables for relevant traffic.
- **Changing datapath settings without a migration plan.** Check version requirements and effects on existing Pods and nodes.
- **Treating a healthy status as proof of application connectivity.** Run end-to-end checks and validate policy and telemetry behavior.
:::

:::exam-lens Exam focus
- Contrast netfilter rules with eBPF programs and maps at a high level.
- Explain why dynamic Pod addresses can make address-centered rule updates operationally demanding.
- Identify compatibility risks when a datapath bypasses netfilter hooks.
- Choose evidence needed to compare performance and validate a migration safely.
:::

## Summary

- iptables uses netfilter rules; Cilium's eBPF datapath uses kernel programs and maps.
- Cilium can use workload identity to reduce policy dependence on changing Pod IPs.
- eBPF capabilities and performance depend on configuration, kernel support, and workload.
- Host-routing can affect components that expect packets to pass through netfilter hooks.
- Review integrations, test representative traffic, and document rollback before changing datapath behavior.
