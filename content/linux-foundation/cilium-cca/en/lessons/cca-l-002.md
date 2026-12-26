---
id: cca-l-002
exam: cilium-cca
exam_version: Not stated on the current public exam page or exam-language guide
objective_ids:
- cilium-cca-architecture-1
lang: en
title: Following a packet through Cilium's datapath
summary: Relate Kubernetes endpoints, eBPF hooks, service forwarding, and policy decisions.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/ebpf/intro/
  title: Introduction to the Cilium eBPF datapath
  checked: '2026-12-13'
  expect:
  - The Cilium datapath uses these hooks
  - Endpoint Policy
- url: https://docs.cilium.io/en/stable/overview/intro/
  title: Introduction to Cilium and Hubble
  checked: '2026-12-13'
  expect:
  - Native routing mode
  - Overlay networking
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
A healthcare platform team reports that a newly deployed checkout service reaches Pods on the same node but times out when a backend Pod runs elsewhere. The cluster uses Cilium, and the change included a move from an overlay to native routing. The on-call engineer needs a mental model of Cilium's components and datapath to select useful checks before changing routes or policy.
:::

## What you need to know

### The agent connects cluster state to node behavior

Cilium's node-level agent observes relevant cluster state and configures networking for endpoints on its node. An endpoint generally represents a networked workload such as a Pod. The agent's job is not to process every application request in userspace. Instead, it prepares datapath state, including maps and programs that the kernel can use as packets move through networking hooks.

This separation helps explain why a control-plane update and a packet are different events. A policy or endpoint change can cause the agent to update kernel state. Later packets are processed using that programmed state. When investigating a failure, check both whether the intended endpoint and policy exist and whether packet processing reaches the expected node path.

### eBPF hooks support different datapath stages

Linux provides BPF hooks in the networking stack. Cilium attaches programs at selected hooks to perform functions such as endpoint policy, redirection, and service handling. XDP runs early in packet reception at the network driver. The traffic control, or tc, hooks run later and can support node processing and endpoint policy. Socket-related hooks can support selected TCP handling and redirection paths. These hooks are not interchangeable. Their position determines what packet context is available and which work they can perform efficiently.

A Pod commonly connects to its host through a virtual Ethernet pair. Cilium can attach programs to relevant interfaces to observe and enforce traffic. Endpoint policy uses identity and policy information to decide whether traffic can continue, be forwarded, or reach a Layer 7 proxy path. A service datapath can map a Service destination to one of its backends. Other objects and Linux routing then help carry traffic toward its destination.

Do not memorize a single universal packet path as if every mode were identical. Local versus remote endpoints, overlay versus native routing, encryption, service handling, and policy can alter the route. The useful exam-level model is that Cilium programs the datapath, policy evaluates workload traffic, service handling selects backends, and the configured network mode determines how nodes carry packets between themselves.

### Routing mode changes the underlay requirement

In overlay networking, Cilium encapsulates traffic between nodes using a supported tunnel such as VXLAN or Geneve. The underlying network needs IP connectivity between hosts, while the overlay carries workload traffic across that host network. This can simplify integration where the physical or cloud network does not route Pod CIDRs directly. Encapsulation adds a header and requires the underlay to pass the node-to-node traffic needed by the tunnel.

In native routing mode, Cilium uses the host's regular routing table for packet delivery. The surrounding network must be able to route workload addresses. This can integrate with cloud routers or routing daemons, but the route distribution and return path must be correct. A cluster can have healthy local Pod traffic and broken cross-node traffic if the underlay lacks the necessary route or a firewall blocks the path.

| Mode | What carries cross-node Pod traffic | Main network requirement | Operational question |
|---|---|---|---|
| Overlay | Encapsulated traffic between hosts | IP reachability between nodes and permitted tunnel traffic | Can the underlay carry the selected encapsulation? |
| Native routing | Host routing of workload addresses | The network routes Pod addresses and has a return path | Which system installs and advertises Pod routes? |

### Cilium supplies more than packet forwarding

The Cilium datapath can perform service load balancing and policy enforcement. Service handling selects a backend for traffic addressed to a Service. Policy can permit or deny based on identity and L3/L4 attributes, with supported Layer 7 rules handled through a proxy path. For encrypted node traffic, Cilium can integrate with Linux networking and cryptographic facilities according to the configured mode. Each function has configuration and environment prerequisites, so avoid assuming that enabling one feature implicitly enables every other feature.

Hubble consumes visibility provided by Cilium and eBPF to show flows and outcomes. It is useful for confirming whether traffic was seen and whether it was allowed or dropped. A flow observation is a clue, not a complete diagnosis. If Hubble sees an allowed connection but the application reports an error, investigate the application protocol and backend health. If no expected flow appears, check the source, destination, DNS answer, and node path before concluding that policy dropped it.

## How it works in practice

For the reported cross-node timeout, preserve evidence and trace the path in order.

1. Confirm the source and destination Pods, their nodes, namespaces, labels, and readiness. Verify that the Service selects the destination Pod and that its endpoint is ready.
2. Record the Service address and port, backend address and target port, and the protocol used by the client. This avoids testing a different path from the failing request.
3. Inspect Cilium's health and endpoint state on both nodes using the installed Cilium CLI commands appropriate to that release. Check agent and endpoint status before interpreting packet results.
4. Review the active routing mode and node routes. In native mode, confirm that the relevant Pod prefix is reachable through the expected node and that the return route exists. In overlay mode, verify node reachability and tunnel transport instead.
5. Examine applicable policy for both directions and the correct identities. A source may be allowed to initiate a connection while a distinct ingress rule controls delivery to the destination.
6. Query Hubble for flows involving the source and destination identities around the incident time. A policy drop points to policy evaluation; an absent flow points earlier in the path or to a mismatch in the query.
7. Make one scoped correction, then retest same-node and cross-node paths. Confirm that a denied path remains denied when the intended change is only to permit the checkout backend.

The worked example separates service selection from node routing. If the Service has no ready endpoint, changing the underlay will not fix it. If same-node traffic succeeds but remote traffic fails, routing mode and node-to-node transport deserve attention. If Hubble reports a policy drop, first compare the observed identities and ports with the policy selector and rule. Do not add a blanket allow rule before confirming that the packet reached policy enforcement.

Keep the change record precise. Note the routing mode, node pair, destination prefix, observed flow verdict, and policy identities. A statement such as “opened networking” is not actionable for the next operator. A narrow record lets the team determine whether a later regression comes from route advertisement, tunnel reachability, service endpoints, or a policy update.

### Diagnostic follow-up: use the node pair to narrow the timeout

A same-node checkout request succeeds, but the equivalent request from a checkout Pod on another node times out. The destination Service has a ready endpoint. Hubble records the remote flow as dropped before it reaches the destination policy verdict. This evidence shifts attention toward node-to-node routing or transport. Check the active mode first: native routing needs the Pod prefix and return path through the expected network; overlay mode needs node reachability and its configured tunnel transport. Do not apply a native-route fix to an overlay cluster.

A different result changes the next step. If Hubble reports a policy drop at the destination, compare the source identity and destination ingress rule. If the flow is absent, confirm that Hubble is observing the relevant nodes and that the query matches the actual endpoints and incident time. If same-node and cross-node requests both fail, return to Service endpoints, DNS, and application health before changing the underlay. Keep a small test matrix: same-node allowed, cross-node allowed, and a deliberately denied peer. Run the tests after one reviewed correction and record the verdict for each path.

The next operator needs the mode, source and destination nodes, Service and backend ports, endpoint identities, and Hubble verdict. “Networking fixed” cannot distinguish an endpoint issue from routing, tunnel, or policy behavior. Preserve the baseline so any later regression can be compared with the failing path rather than tested by broadening access.

:::predict Same-node traffic succeeds, cross-node traffic fails, and Hubble shows no policy drop at the destination. What should the operator verify next, and why should the fix depend on the active routing mode?
Verify node-to-node reachability and the expected Pod-prefix route or overlay tunnel, including the return path. Native and overlay modes use different transport assumptions, so the active mode determines which path evidence is relevant.
:::

```oca-lab
{
  "id": "cca-l-002-cross-node-diagnostic",
  "type": "branch",
  "title": "Narrow a cross-node timeout",
  "prompt": "Follow the observed path before changing policy or routing.",
  "trademark": "Illustrative troubleshooting exercise based on Cilium documentation. OpenCert Academy is independent of the Cilium project.",
  "start": "path",
  "nodes": {
    "path": {
      "prompt": "The same-node checkout request succeeds, the cross-node request times out, and the Service has a ready backend. What should you compare first?",
      "choices": [
        {"label": "Add a cluster-wide allow rule so the checkout can retry.", "verdict": "avoid", "outcome": "The test bypasses the path evidence and broadens access.", "explain": "The evidence has not identified a policy denial. Keep the existing policy boundary while locating the failed path."},
        {"label": "Check the active routing mode, node pair, Pod-prefix or tunnel reachability, and return path.", "verdict": "best", "outcome": "The comparison targets the cross-node difference without changing policy scope.", "explain": "Same-node success and a ready endpoint narrow the fault. Native routing and overlay mode require different path checks, so confirm the configured mode first.", "next": "verdict"},
        {"label": "Change the Service target port without checking the endpoint mapping.", "verdict": "avoid", "outcome": "A port change could break the working same-node path.", "explain": "The Service has a ready endpoint. Compare Service port, target port, and actual flow before changing them."}
      ]
    },
    "verdict": {
      "prompt": "The route or tunnel path is verified, but a new Hubble query now shows a destination policy drop for the observed source identity. What is the next scoped check?",
      "choices": [
        {"label": "Disable policy enforcement cluster-wide and retest.", "verdict": "avoid", "outcome": "The check removes the boundary and does not isolate the selector mismatch.", "explain": "Do not disable enforcement as a diagnostic shortcut. Compare the observed identities and ports with the applicable rule."},
        {"label": "Replace the Cilium agent on every node before reviewing the rule.", "verdict": "avoid", "outcome": "The action is broader than the evidence supports.", "explain": "A destination policy verdict is evidence to inspect the specific selector and direction first."},
        {"label": "Compare the Hubble identities and backend port with the destination ingress rule, then test allowed and denied paths.", "verdict": "best", "outcome": "The policy correction can stay tied to the observed flow.", "explain": "Use the recorded identities and port to justify a narrow rule change. Retest the intended flow and confirm an unapproved peer remains denied."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming all traffic traverses the same hooks.** Packet location, routing mode, and enabled features affect the path.
- **Blaming policy before checking routing.** Remote-node failures can result from missing routes or blocked tunnel transport.
- **Changing routes when the Service has no endpoints.** Verify selectors and ready backends first.
- **Treating an observed flow as proof of application success.** Confirm the request and response at the application layer.
- **Using a broad allow rule as a diagnostic.** Match the exact endpoint identities, direction, protocol, and port.
:::

:::exam-lens Exam focus
- Explain how eBPF hooks let Cilium implement networking functions in the kernel datapath.
- Distinguish endpoint policy processing from Service backend selection.
- Compare the underlay requirements of overlay and native routing.
- Use symptoms such as same-node success and cross-node failure to guide investigation.
:::

## Summary

- The Cilium agent translates relevant cluster state into programmed node datapath behavior.
- eBPF hooks operate at different points and support distinct networking tasks.
- Overlay mode encapsulates between nodes; native mode relies on routable workload addresses.
- Service forwarding, policy, routing, and application behavior are separate diagnostic layers.
- Hubble flow evidence helps locate a failure but does not replace route and application checks.
