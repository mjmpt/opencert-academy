---
id: aiio-l-2.10
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.10]
lang: en
title: "Purpose and benefits of a DPU in a data center"
summary: "Explain BlueField DPU offload of networking, storage, and security, plus benefits for host CPU, isolation, and virtualization."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/networking/
    title: "NVIDIA Networking Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["data center", "dpu", "bluefield"]
  - url: https://www.nvidia.com/en-us/networking/
    title: "NVIDIA Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "infiniband", "ethernet", "data center"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Host CPUs spend a growing share of cycles moving packets, encrypting storage traffic, and enforcing tenant rules, leaving less capacity for application work. A vendor proposes data processing units in every node, and sceptics ask what a second computer per server buys. Your note must assign each offloaded function to the DPU, state the isolation benefit, and name the operational cost that comes with the extra device.
:::

## What you need to know

### Core ideas for this decision

**Networking offload**: A DPU such as BlueField terminates network traffic, virtual switching, and encryption off the host CPU, freeing cores for the workload and keeping packet processing off the accelerator feeding path. The benefit appears as host headroom at high connection rates rather than as a benchmark headline. Offload packet work that scales with connections.

**Storage offload**: DPUs can present and manage storage services, accelerate data movement, and isolate tenant storage paths from host compromise or misconfiguration. Storage critical jobs gain a steadier path when the data service does not compete with application threads for the same cores. Place storage services where isolation helps.

**Security functions**: Encryption, authentication, and policy enforcement can run on the DPU trust boundary, separating the host operating system from infrastructure secrets. That separation supports multi tenant and regulated placements, where the host and the infrastructure need different trust levels. Use the DPU as a trust boundary device.

| Function | Normally on | With DPU |
|---|---|---|
| Packet processing | Host CPU | DPU data plane |
| Storage services | Host or external | DPU managed paths |
| Encryption and policy | Host software | DPU trust boundary |
| Node lifecycle | Host agents | DPU platform services |

### How the pieces fit together

**Infrastructure services and programmability**: DPUs run their own operating environment and services for telemetry, provisioning, and lifecycle control of the node. Programmability turns the device into a managed platform component, at the cost of another system to patch and monitor. Manage DPUs as first class platform nodes.

**Trade offs and fit**: A DPU earns its place when offloaded work, isolation, or virtualization density measurably costs host capacity today. In a small single purpose appliance with idle host cores, the extra complexity may buy little, so fit should be argued from measured host load. Justify DPUs from measured host pressure.

### Reading evidence and choosing safely

#### Case review: DPU proposal for a consolidated host fleet

A platform team runs virtualized storage and tenant networking on hosts that also serve AI jobs. During business peaks, host CPU use rises as packet rates and storage encryption increase. The AI team reports variable data-loader performance and requests more accelerator capacity. A DPU proposal promises to offload networking, storage, and security work. Finance asks whether every server should receive one.

There are competing explanations for the reported variation. The host may be short on CPU because infrastructure services compete with application threads. The data loader may instead be blocked on storage media, a shared network path, or inefficient input code. Adding a DPU can move supported data-plane and infrastructure functions away from the host, but it cannot create storage bandwidth that the backend does not provide or fix a slow model kernel. The proposal therefore needs workload evidence and an explicit offload map.

In the sampled nodes, host telemetry shows CPU peaks aligned with virtual switching and encryption activity. Storage backend latency remains stable, while the AI input pipeline loses throughput during those same peaks. That correlation makes host contention a credible target. The team should pilot a DPU on a representative node, confirm which network, storage, and policy functions are actually configured to use it, and compare host headroom and job input behavior under similar traffic. If offloaded services do not move or the same workload pattern is absent, the device count alone proves nothing.

Isolation is a separate benefit. A DPU can provide a boundary for infrastructure services and secrets so that host workloads do not automatically share the same trust domain. That benefit depends on platform configuration and operational controls; its presence is not proof of isolation. The added device also has firmware, an operating environment, monitoring, provisioning, and lifecycle requirements. A defensible fleet decision compares measured host pressure, isolation needs, supported offloads, and per-node lifecycle cost. Start with the subset of nodes where both the measured contention and the trust requirements justify the additional platform component, then review the evidence before expanding.

## How it works in practice

```oca-lab
{
  "id": "aiio-210-dpu-host-pressure-branch",
  "type": "branch",
  "title": "Evaluate a DPU pilot",
  "prompt": "Tie the offload proposal to measured host work and a clear verification plan.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Host CPU peaks align with virtual switching and encryption. Storage backend latency is stable, and data-loader throughput falls during those peaks. What should the platform team do next?",
      "choices": [
        {"label": "Pilot a DPU on a representative node, list the supported functions configured for offload, and compare host and job measurements under similar traffic.", "next": "decision", "verdict": "best", "outcome": "A testable offload hypothesis is formed", "explain": "The timing supports host contention as a candidate cause. A scoped pilot verifies that the named functions move and that the observed host and workload measures improve."},
        {"label": "Purchase DPUs for every node because the data loader is slow and the device includes security features.", "verdict": "avoid", "outcome": "Fleet scope outruns the evidence", "explain": "The case has evidence of contention only on sampled peak periods. Security capability and a slow loader do not prove every node needs the same offload or lifecycle cost."}
      ]
    },
    "decision": {
      "prompt": "The pilot moves the configured virtual switching and encryption work, host CPU peaks fall, and input throughput improves. What supports a limited expansion decision?",
      "choices": [
        {"label": "Expand first to nodes with the same measured contention and trust requirements, while assigning owners for firmware, monitoring, and DPU lifecycle.", "verdict": "best", "outcome": "The benefit and operating cost are both scoped", "explain": "The pilot connects configured offload to measured improvement. Matching node evidence supports expansion, while lifecycle ownership accounts for the additional platform system."},
        {"label": "Treat the pilot as proof that DPUs will solve storage latency and model compute limits across the fleet.", "verdict": "avoid", "outcome": "Unmeasured bottlenecks are included in the claim", "explain": "The observed gains concern host contention. The pilot did not show that a DPU increases backend storage capacity or accelerates model math, so those claims need separate measurements."}
      ]
    }
  }
}
```

The assignment sketch is the answer to the sceptics question: each function moves because it scales with connections and tenants rather than with model size. The justification still needs host load measurements from the actual nodes.

```bash
cat <<'EOF'
dpu-offload:
  networking: packet-processing-and-vswitch
  storage: data-path-services
  security: encryption-and-policy-boundary
  platform: telemetry-and-lifecycle
EOF
```

The benefit case rests on contention. When packet processing, encryption, and tenant enforcement share cores with data loading and job control, each burst steals from the others and accelerator feeding suffers. Moving those functions to a DPU gives each plane its own capacity and a cleaner trust boundary for multi tenant work. The cost side is real: another operating system, firmware lifecycle, and monitoring surface per node. The proposal should therefore quantify current host pressure and state which functions move first, rather than buying the device as a generic upgrade.

:::warning Common pitfalls
- **Buying DPUs without measured host pressure.** Idle host cores make the offload invisible.
- **Treating the DPU as a second GPU.** Its job is infrastructure, not training math.
- **Ignoring the new lifecycle.** Firmware and services on the DPU need patching discipline.
- **Claiming security by presence alone.** The trust boundary must be configured and audited.
- **Offloading blindly.** Workloads that never stress the host gain little.
:::

:::exam-lens Exam focus
A DPU proposal needs a named infrastructure task that the platform can offload. Check the CPU time spent on network or storage services and confirm support for that path. If most CPU time goes to application decoding, the same purchase may leave the bottleneck untouched. In a pilot, compare host CPU headroom, input delivery and completed training steps under equal traffic.
:::

## Summary

:::predict Host CPU peaks align with virtual switching and encryption, and the AI input path slows during those peaks while backend storage latency remains steady. What result would justify a DPU pilot expansion?
Expansion is supported when a representative pilot confirms the configured functions moved to the DPU and comparable traffic shows lower host contention with improved input behavior. Limit expansion to nodes with matching measurements and assign owners for firmware, monitoring, and lifecycle work.
:::

- Networking offload: Offload packet work that scales with connections.
- Storage offload: Place storage services where isolation helps.
- Security functions: Use the DPU as a trust boundary device.
- Infrastructure services and programmability: Manage DPUs as first class platform nodes.
- Trade offs and fit: Justify DPUs from measured host pressure.
