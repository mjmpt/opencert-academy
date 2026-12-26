---
id: acnt-l-5.4
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-5.4]
lang: en
title: "Inter-VLAN routing"
summary: "VLANs never cross at layer 2 by design. A router function with an interface per VLAN enables crossing. Router on a stick uses subinterfaces on a trunk. Multilayer switches use routed VLAN interfaces. Verify triples, gateways, routes, then cross VLAN ping."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1Q/6047/
    title: "IEEE 802.1Q, Virtual Bridged Local Area Networks (IEEE)"
    checked: 2026-12-09
    expect: ["Virtual Bridged Local Area Networks"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Staff in VLAN 10 must reach the file server in VLAN 30, yet pings between the VLANs fail while pings inside each VLAN succeed. The switches forward frames correctly and the trunks carry both VLANs. The missing piece is a layer 3 path between the subnets: no router interface or routed VLAN interface exists for either network. Inter VLAN routing supplies that missing hop.
:::

## What you need to know

### Why VLANs alone cannot talk

VLANs are layer 2 broadcast domains, and frames never cross from one VLAN to another at layer 2. Two hosts in different VLANs also sit in different IP subnets by design, so each host treats the other as off link and sends packets to its default gateway. Communication therefore needs a router function that owns an interface or routed port in each VLAN, receives the packets, consults its routing table and forwards between subnets. That function lives either on an external router connected by a trunk, called router on a stick, or on a multilayer switch with routed VLAN interfaces, sometimes called switch virtual interfaces. Both patterns forward identically at IP level: gateway MAC in, routing decision, gateway MAC out on the target VLAN. Exam stems describe successful intra VLAN traffic and failed inter VLAN traffic, then ask what enables the crossing. The answer is always the layer 3 device with interfaces in both VLANs, never a trunk setting or a faster cable.

### Router on a stick pattern

In router on a stick designs, one physical router interface connects through a trunk port to the switch. Subinterfaces on that single interface each carry one VLAN with 802.1Q encapsulation and hold that subnet gateway address. Frames for VLAN 10 arrive tagged, the router routes them, and frames leave tagged for VLAN 30 on the same physical link. The design is simple and cheap, ideal for small sites and teaching labs. Its limits are equally clear: one link carries all inter VLAN traffic, and that link plus router become a throughput and failure concentration point. Exam recognisers include the phrase trunk to a router interface, subinterface addressing per VLAN, and gateway addresses on the router. Configuration bunches per VLAN: encapsulation identifier, IP address, no shutdown. Troubleshooting checks tag match between switch trunk allowed lists and router subinterfaces, because a VLAN missing from either side silently blackholes that subnet.

### Multilayer switch pattern

Multilayer switches integrate the router function. Each VLAN gets a routed interface, typically named interface vlan with an IP address in that subnet, enabled with no shutdown. The switch then routes between VLANs in hardware while still switching frames within them. This pattern scales to many VLANs and keeps traffic local to the switch, which is why campus cores use it. HPE AOS-CX platforms support this pattern with ip routing concepts and routed VLAN interfaces, alongside external routing. Exam stems cue the pattern by mentioning interface vlan addresses or enabling routing on the switch. Verification uses show ip route for connected VLAN subnets and show interfaces for routed port state. The pattern choice rarely changes exam answers about reachability logic; it changes which device owns the gateway addresses. Either way, stating gateway ownership per VLAN and the routing table proof answers the stem.

### Steady checks for inter VLAN faults

Work the crossing in order. Confirm each host triple matches its VLAN subnet and gateway. Confirm the trunk or routed interfaces carry the VLAN with matching tags. Confirm gateway interfaces are up with correct addresses using show commands. Confirm the routing table lists both subnets as connected through the layer 3 device. Ping gateway to gateway from a test host mindset, then host across VLANs by IP number. Common planted faults follow the checklist: gateway address configured on the wrong VLAN, routed interface shut down, trunk allowed list missing a VLAN, host gateway pointing at another subnet. Policy between VLANs, such as guest denied to staff, applies after reachability works, by access lists or firewall rules on the routed interfaces. Exam design questions may add that policy requirement on top of the routing pattern. Reachability first, policy second, verification always.

## How it works in practice

The school crossing is built step by step. The multilayer switch pattern is used, with routed VLAN interfaces as gateways.

```text
Multilayer switch gateways
 interface vlan 10: ip address 192.168.10.1/24, no shutdown
 interface vlan 30: ip address 192.168.30.1/24, no shutdown
 (router on a stick alternative: subinterfaces on one
  trunk interface to the switch, one per VLAN)

Host triples
 Staff PC:   192.168.10.44/24 gateway 192.168.10.1
 File server:192.168.30.10/24 gateway 192.168.30.1

Verify
 show ip route        -> both subnets connected
 show vlan            -> membership unchanged
 ping across VLANs by IP -> works once gateways exist
Policy after reachability: permit staff to server,
 deny guest VLAN to staff VLAN
```

No switch ports changed membership and no trunk settings moved. Adding routed interfaces created the only missing element, a layer 3 hop between subnets. The verification order matters in later tickets: host triple, gateway state, routing table, then cross VLAN ping. Each failed check localises the fault to one VLAN boundary instead of the whole design. Timing checks belong in the verification list as well. After routed interfaces come up, spanning tree and ARP learning settle within moments on modern platforms, so an immediate cross VLAN ping that fails usually reflects configuration, not convergence delay. Repeating the ping by number after gateway checks removes that ambiguity.

### Comparison

| Pattern | Gateway location | Strength | Watch point |
| --- | --- | --- | --- |
| Router on a stick | Subinterfaces on one router trunk | Simple, cheap, clear teaching model | Single link bottleneck |
| Routed VLAN interfaces | Multilayer switch per VLAN | Fast local routing at scale | Needs routing capable platform |
| Access port change only | Not applicable | Moves a host between VLANs | Never enables crossing by itself |
| Trunk port change only | Not applicable | Carries VLANs between devices | Carries tags, does not route |

Trunks move VLANs; routed interfaces move packets between VLANs. Exam stems test that verb distinction.

```oca-lab
{
  "id": "hpe-u01-54-vlan-path",
  "type": "branch",
  "title": "Trace an inter-VLAN path",
  "start": "initial",
  "nodes": {
    "initial": {
      "prompt": "A server at 192.168.30.20/24 reaches VLAN 30 peers but not VLAN 10. Its gateway is 192.168.30.254; the active routed VLAN interface is 192.168.30.1. What should be fixed first?",
      "choices": [
        {
          "label": "Add another trunk and leave server settings unchanged.",
          "verdict": "avoid",
          "outcome": "The host still uses the wrong gateway.",
          "explain": "A trunk does not correct an invalid host gateway."
        },
        {
          "label": "Correct the server gateway to the active interface and test the flow.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The server can deliver off-subnet traffic to its router.",
          "explain": "The server reaches local peers, but its off-subnet next hop is not the active gateway."
        }
      ]
    },
    "followup": {
      "prompt": "The client reaches the service port, but ping is blocked by documented policy. What should close the ticket?",
      "choices": [
        {
          "label": "Remove the policy so every protocol is allowed.",
          "verdict": "avoid",
          "outcome": "The exception permits more traffic than the ticket requires.",
          "explain": "Broadening access is unnecessary and conflicts with the documented restriction."
        },
        {
          "label": "Confirm the application works and record the expected ping restriction.",
          "verdict": "best",
          "outcome": "The record distinguishes service access from ICMP policy.",
          "explain": "The service path works under the intended policy."
        }
      ]
    }
  },
  "trademark": "Illustrative network administration exercise. OpenCert Academy is not affiliated with any network equipment vendor."
}
```

The successful peer test shows that the server interface and local switching can carry at least some traffic. It does not validate off-subnet delivery. A host sends replies for VLAN 10 toward its configured next hop, so an incorrect gateway can produce an asymmetric symptom: a client request may arrive through the routed interface, while the server response goes nowhere useful. Verify the approved address before changing it, then test the service port from a representative VLAN 10 client. If the gateway is correct and the service still fails, inspect the trunk, routed interface state, route table, and policy in that order. Keep a ping result separate from the application result because policy may treat them differently.

:::predict A server at 192.168.30.20/24 reaches VLAN 30 peers but not VLAN 10. Its gateway is 192.168.30.254, while the active routed VLAN interface is 192.168.30.1. What should be fixed first?
Set the server gateway to the approved active gateway, 192.168.30.1, then verify its return path and the intended application flow.
:::

:::warning Common pitfalls
- Expecting a trunk alone to route between the VLANs it carries.
- Configuring gateway addresses on access ports instead of routed interfaces.
- Forgetting no shutdown on a routed VLAN interface.
- Letting host gateway values drift from the VLAN plan.
- Adding policy blocks before basic reachability works.
:::

:::exam-lens Exam focus
- Explain why different VLANs need a layer 3 hop.
- Contrast router on a stick with routed VLAN interfaces.
- Verify host triples, gateway state and connected routes.
- Separate reachability faults from policy faults.
:::

## Summary

- VLANs never cross at layer 2 by design.
- A router function with an interface per VLAN enables crossing.
- Router on a stick uses subinterfaces on a trunk.
- Multilayer switches use routed VLAN interfaces.
- Verify triples, gateways, routes, then cross VLAN ping.
