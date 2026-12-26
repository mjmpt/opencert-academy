---
id: encor-l-1.2
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-1.2]
lang: en
title: "Cisco Catalyst SD-WAN working principles: control plane and data plane"
summary: "Controllers distribute routes and policy while edge devices forward packets in tunnels. OMP advertises segment routes and tunnel locators to branch edges. Segments keep payment, corporate and guest routing separate. Application aware routing picks a transport from measured loss, latency and jitter. Underlay reachability and certificate health remain prerequisites for joining."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4364.txt
    title: "RFC 4364, BGP/MPLS IP Virtual Private Networks (IETF)"
    checked: 2026-12-10
    expect: ["BGP/MPLS IP Virtual Private Networks"]
  - url: https://www.rfc-editor.org/rfc/rfc4301.txt
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Security Architecture for the Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A pharmacy chain replaces aging MPLS circuits with broadband and LTE links at forty stores. Store managers report that card payments fail when the primary circuit drops, even though a second internet line is installed in each store. The current routers treat the lines independently and have no central policy for choosing a path per application. The architecture team proposes Cisco Catalyst SD-WAN, formerly sold under the Viptela name, with centralized controllers and application aware path selection. The lead engineer must explain how the control plane builds tunnels, how the data plane forwards store traffic and where the limits of the design appear.
:::

:::predict A branch user keeps the same address after moving between two fabric sites, but the remote site cannot reach the user until its endpoint location record refreshes; which plane and component explain the delay?
The control plane mapping and endpoint location update explain it. The data plane still forwards encapsulated traffic through the fabric once the edge has the current location. Check registration and cache freshness before treating this as an underlay routing failure.
:::

## What you need to know

### Control plane and data plane separation

Cisco Catalyst SD-WAN separates the intelligence that decides paths from the forwarding that carries packets. Management and control components sit in the overlay: SD-WAN Manager, formerly called vManage, provides centralized configuration and monitoring; controller nodes distribute route and policy information; branch devices build secure tunnels toward each other over whatever transport is available. The data plane runs on branch and hub devices such as Catalyst 8000V or ISR class routers and on the larger aggregation devices. Each site device establishes DTLS or TLS protected control connections to controllers, receives OMP routing information and learns which edge devices are reachable through which tunnels. The exam expects the terms control plane for route and policy distribution and data plane for packet forwarding through tunnels. A useful memory aid is that controllers do not forward store transactions. Edge devices forward transactions, and controllers tell them where the tunnels lead and which tunnel an application should prefer. That separation is the core benefit: policy changes at the controller reach every edge device without a site visit, while forwarding continues locally over broadband circuits that the business already buys

### Site devices, tunnels and segments

A branch edge device advertises the store networks behind it, for example the payment VLAN, the inventory VLAN and the management VLAN. Those local services map to segments, which behave as separate routing spaces with their own routes and policies. Tunnels form between edge devices over the available transports, so a store can reach headquarters and another store through encrypted overlays on broadband, LTE or MPLS underlay circuits. OMP, the overlay routing protocol, advertises segment routes and tunnel reachability in a style that students can compare with BGP: it carries prefixes, next hop tunnel information and policy attributes. Centralized policy can then prefer a low latency transport for voice, a high capacity transport for bulk updates and a surviving transport for payment traffic during a failure. Segmentation matters for the exam because a route learned for the payment segment must not leak into the guest wireless segment. When a stem mentions isolated tenant networks, colored transports or per application path preference, the answer usually sits in this tunnel and segment model rather than in traditional static routing at each store

### Benefits that the blueprint expects

The stated benefits cluster into four groups. Agility: a new store joins by authenticating to controllers and receiving device templates, instead of a visiting engineer configuring each router by hand. Cost: broadband and LTE underlays cost less than private circuits and can be added per store according to traffic value. Application performance: centralized policy measures loss, latency and jitter per transport and moves an application flow to a better tunnel without changing store addressing. Security and segmentation: tunnels are encrypted and segments keep payment, corporate and guest traffic apart even on shared transport. Operational visibility: controllers show tunnel health, application statistics and device state in one inventory. None of those benefits removes the need for local switching, local firewall decisions or a working underlay route to the controller. A store without internet reachability cannot join the overlay. A hub without capacity becomes the bottleneck for every spoke. Exam options that promise zero touch operation with no underlay connectivity, or unlimited scale with no controller design, describe marketing rather than the working principles the objective asks about

### Limitations and failure modes

The same architecture creates specific limitations. The underlay must first provide IP reachability to controllers and peer edges, so DNS, firewall rules and NAT behavior on broadband circuits can block tunnel formation. Controller availability and certificate health affect new tunnel setup and policy changes, even though existing tunnels can continue forwarding for a time. Large deployments need controller hierarchy and policy design discipline, because a badly scoped policy template can alter traffic at every site at once. Application aware routing depends on measurable tunnel state; a transport that looks healthy to probes can still fail for a specific application. Direct internet access from a branch adds local security requirements that the overlay alone does not satisfy. Cost also shifts rather than disappears: savings on circuits can be offset by controller licensing, edge refresh and operational training. In exam stems, limitation language often appears as a concrete failure: the control connection drops, a certificate expires, the underlay blocks UDP ports or a hub tunnel saturates. The correct response names the plane that failed. If routes vanish centrally, investigate controllers and OMP. If one store flow crosses the wrong tunnel, investigate policy and segment mapping. If no tunnel forms at one site, investigate the local underlay first

## How it works in practice

The pharmacy pilot uses one hub, two stores and both broadband and LTE transports at the first store. The verification commands below check tunnel state, segment routes and application path preference without changing production policy.

```text
STORE1# show sdwan system status
System  Status: OMP database 12 routes
        Site/device id: 101
STORE1# show sdwan tunnels
Interface  Color        System IP       State  Status
tunnel1000 biz-internet  10.255.1.1     up     up
tunnel1001 primary      10.255.1.2     up     up
STORE1# show sdwan omp routes vpn 10
10.60.10.0/24  via 10.255.1.1, color biz-internet, TLOC 10.255.1.1
10.60.10.0/24  via 10.255.1.2, color primary,     TLOC 10.255.1.2
STORE1# show sdwan app-route stats
PREFIX  TRANSPORT   LOSS  LATENCY  JITTER
10.60.10.0/24  primary  0%    22ms     1ms
```

The output shows the two planes working together. Tunnel state confirms that the data plane paths exist over both transports. The OMP route table shows the control plane advertising the headquarters payment segment through two tunnel locators, so the edge device can choose per application. The application route statistics then explain the choice: the primary transport currently offers lower latency, so card traffic prefers it, while the broadband tunnel remains available if measurements degrade. A failure ticket can now be classified in seconds by asking which line is abnormal: tunnel state, route advertisement or measured path quality.

The pilot team also records the limits found during testing. A store firewall rule that blocked the control transport prevented a second edge device from joining until the rule was corrected, even though the first tunnel forwarded traffic normally. That result matches the architecture: existing tunnels are resilient, new joins depend on underlay reachability and controller authentication. The rollout plan therefore fixes broadband firewall templates before shipping edge devices and stages policy changes to a pilot group first. Both habits follow directly from the control and data plane separation described in the lesson.

### Comparison

| Plane or component | Job in one line | Typical failure symptom |
| --- | --- | --- |
| SD-WAN Manager | Central templates, policy and inventory | Devices join but receive wrong policy |
| Controllers and OMP | Distribute segment routes and tunnel reachability | Routes missing across many sites |
| Edge data plane | Encrypt and forward store traffic in tunnels | One site down on all transports |
| Underlay transport | Provide IP reachability for tunnels | Tunnel never forms at one store |

:::warning Common pitfalls
- Saying the controller forwards payment transactions, when edge devices forward packets and controllers distribute policy.
- Assuming broadband savings remove the need for underlay routing, DNS and firewall rules at each store.
- Pushing one policy template to every store before testing path preference at a pilot site.
- Treating a tunnel that is up statistically as proof that a specific application flow follows the intended path.
- Letting guest, payment and corporate segments share routes because they share a physical transport.
:::

:::exam-lens Exam focus
- Separate control plane decisions (OMP routes, policy) from data plane forwarding (tunnels, segments).
- Name benefits: agility, transport choice, application aware routing, segmentation and central operations.
- Name limits: underlay reachability, controller and certificate health, hub capacity and policy blast radius.
- Classify a failure by tunnel state, route advertisement or measured path quality.
:::

## Summary

- Controllers distribute routes and policy while edge devices forward packets in tunnels.
- OMP advertises segment routes and tunnel locators to branch edges.
- Segments keep payment, corporate and guest routing separate.
- Application aware routing picks a transport from measured loss, latency and jitter.
- Underlay reachability and certificate health remain prerequisites for joining.
