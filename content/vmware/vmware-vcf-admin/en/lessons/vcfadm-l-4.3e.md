---
id: vcfadm-l-4.3e
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.3]
title: "Operate and troubleshoot VCF networks"
summary: "Use VCF Operations visibility and a layered fault process to investigate network service incidents."
scenario: "An application team reports intermittent access to an internal service after a network change."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
    title: "Why VCF 9.0 Improves IT Operations and Management"
    checked: 2026-12-18
    expect: ["network operations", "transport nodes", "network metrics and properties"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
    title: "VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds"
    checked: 2026-12-18
    expect: ["agile operations and monitoring", "troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
The service desk receives a ticket that an application VM intermittently cannot reach an internal API. The application owner reports that the issue began after a network change, but does not know whether the change affected the VM, virtual network, NSX transport path, or physical uplink. The on-call administrator needs to use the available VCF Operations network views and establish evidence before making another change.
:::

## What you need to know

### Network observability across layers

VCF Operations provides visibility into network components, including NSX instances, transport nodes, and edge clusters. In VCF 9, network metrics and properties that were previously available through different interfaces can be reviewed in a more unified operational view. This helps an operator connect an alert or workload symptom to the infrastructure objects that may explain it. Dashboards are an investigation aid. They do not prove that a particular packet followed a path or that an application request succeeded.

Troubleshooting still requires a layered model. Start with the workload's interface, address, route, and name resolution. Continue through the logical segment or VPC, distributed firewall and routing configuration, transport node, edge services when applicable, physical uplink, and destination service. The relevant layers depend on the topology. A direct host-to-fabric model can differ from an overlay path that traverses edge nodes. Understand the deployed network design before interpreting a missing component as a fault.

| Layer | Evidence to collect | Typical question |
|---|---|---|
| Workload | Interface state, address, route, DNS result | Does the VM have expected local configuration? |
| Logical network | Segment or VPC attachment and policy | Is the VM attached to the intended network? |
| NSX datapath | Transport node health and relevant counters | Is the host participating in the expected path? |
| Edge services | Edge cluster health and service status | Does this flow depend on an edge function? |
| Physical network | Uplink status and upstream path evidence | Can traffic leave the host and reach the next hop? |
| Destination | Service health and response evidence | Is the target listening and returning traffic? |

### Metrics and symptoms

Network metrics and properties provide context. A rising error count, degraded node health, or an edge alert can help prioritize where to investigate. Correlate timestamps with the incident and change record. Compare the affected workload with a healthy peer on the same segment or a similar path. If both workloads fail, the problem may be shared. If only one VM fails, check its configuration and policy association first.

Latency, loss, and reachability are different symptoms. A latency increase can reflect congestion, a slow endpoint, or application processing. Packet loss can occur at a host interface, an uplink, or a destination. A failed name lookup may occur before any application packet is sent to the target. Avoid treating every timeout as a routing failure. Gather the exact source, destination, protocol, port, time window, and expected response.

VCF Operations dashboards can help locate relevant NSX objects and review their status. The administrator should also use the appropriate product interface and supported diagnostics for detailed flow investigation. Do not infer flow permission from a green overall health tile. A healthy transport node can still enforce a firewall rule that blocks one application's traffic.

### Safe incident practice

A network incident creates pressure to make quick changes. First capture the current state and identify the last known good time. Compare the change with the affected route, policy, or service. Make one controlled change at a time and define the rollback condition. If a security policy is suspected, use the authorized workflow to validate the rule and its scope. Do not disable broad firewall controls to test a narrow flow.

After recovery, confirm the application transaction from the original source and repeat the same test from an unaffected peer. Record the evidence, change, and outcome in the ticket. Update operational documentation if the incident exposed a missing dependency or ambiguous owner.

## How it works in practice

The application VM at `10.24.8.15` intermittently fails to connect to API host `10.40.2.20` on TCP port `8443`. A network change was made during the same hour. The administrator follows a fault-isolation sequence:

1. Record the request time, source VM, destination, protocol, port, error, and expected application response. Ask the application owner to reproduce the symptom.
2. Check the VM interface, address, default route, and DNS lookup. Confirm that the application uses the expected destination address rather than a stale alias.
3. In VCF Operations, review the network-related views for the relevant NSX instance, transport node, edge cluster, and time range. Note alerts and changes, but treat them as leads.
4. Confirm the VM's logical network attachment and the policy that applies to the source and destination. Check whether the recent change altered a route, firewall rule, or network assignment.
5. Determine whether the path traverses an edge service or exits directly through a host uplink. Inspect the corresponding health and counters rather than assuming an edge is involved.
6. Compare the affected VM with a healthy peer. If the peer shares the route and policy, a difference in VM configuration or group membership becomes more likely.
7. Use the supported flow diagnostic or authorized packet evidence to verify whether traffic leaves the source, reaches the next hop, and receives a reply. Avoid capturing unrelated tenant traffic.
8. If the change is implicated, make a narrow correction through the normal change process. Retest the application transaction and monitor for recurrence.
9. Record the evidence, correction, and verification in the incident ticket. Add an alert or runbook step if the same failure would otherwise require repeated manual discovery.

This method separates observation from conclusion. A dashboard alert helps locate a suspect component. A workload-level test confirms whether the service is restored. The operator can explain the fault path and show why the corrective change was appropriate.

Record the source, destination, port and timestamp for one failed connection. Compare these with the flow that incremented the deny counter. A rule can match several applications, so a rising total alone cannot identify the failed request.

:::predict A deployment probe fails for one project after a network change. DNS returns the expected address, the gateway responds, and a policy counter records denied traffic at the destination. Should you expand the route before checking the policy match?
No. The evidence points to enforcement at the destination. Compare the intended project rule and the logged match, then make a scoped approved correction if the mismatch is confirmed.
:::

```oca-lab
{
  "id": "vcfadm-l-4-3e-network-path",
  "type": "branch",
  "title": "Network incident triage",
  "prompt": "Use the recorded case evidence to choose the next controlled administrative action.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The failing client resolves the expected address and the destination policy records a deny after the approved network change. What should the administrator do?",
      "choices": [
        {
          "label": "Expand the route and disable destination controls so the probe can pass.",
          "verdict": "avoid",
          "outcome": "The destination loses protection while the cause remains unclear.",
          "explain": "A routing change cannot correct an unintended policy match. Removing controls also changes the test conditions."
        },
        {
          "label": "Compare the policy match with the intended project rule, then make a scoped change only after confirming the mismatch.",
          "verdict": "best",
          "next": "second",
          "outcome": "The denial is tied to a specific project rule.",
          "explain": "A logged destination deny is stronger evidence than a route hypothesis. Broad changes would erase the control boundary."
        }
      ]
    },
    "second": {
      "prompt": "New evidence: The rule matches the intended project but the destination service is also failing its local health check. What is the next appropriate action?",
      "choices": [
        {
          "label": "Hold the network configuration and ask the service owner to investigate the local health check while preserving the deny evidence.",
          "verdict": "best",
          "outcome": "The local service failure reaches its owner.",
          "explain": "The route and policy evidence do not justify more network changes; the local service signal needs its owner."
        },
        {
          "label": "Repeat network edits until the application probe succeeds.",
          "verdict": "avoid",
          "outcome": "The local check still fails.",
          "explain": "A local failure can occur without crossing the project network. Inspect the service before changing that network again."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a healthy dashboard as proof that an application flow works. Test the actual source-to-destination transaction.
- Assuming all traffic traverses an edge cluster. Follow the deployed topology and path.
- Changing firewall rules before identifying source, destination, protocol, and scope. Capture the flow details first.
- Blaming the network when DNS or the destination service is unavailable. Test each layer separately.
- Making multiple changes at once. Isolate one cause and keep a rollback path.
- Capturing broad traffic during troubleshooting. Collect only authorized evidence needed for the incident.
:::

:::exam-lens Exam focus
- Locate network components and metrics in VCF Operations views.
- Trace a fault across workload, logical network, NSX, edge, physical uplink, and destination layers.
- Correlate monitoring signals with change and application evidence.
- Apply controlled changes and verify service recovery end to end.
:::

## Summary

- VCF Operations provides unified visibility into network infrastructure and metrics.
- Dashboards guide investigation but do not replace workload-level verification.
- Diagnose from source to destination using topology-aware layers.
- Record flow details and correlate them with alerts and changes.
- Apply narrow fixes, verify the application transaction, and document the result.
