---
id: jn-l-2.1b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-2.1]
lang: en
title: "Transit and exception traffic, and how Junos protects the Routing Engine"
summary: "Which packets the PFE handles alone, which ones it sends to the Routing Engine, why the path between them is rate limited, and how a loopback filter protects the control plane."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-architecture.html
    title: "Junos OS architecture overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["routing engine", "packet forwarding engine"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/concept/firewall-filter-overview.html
    title: "Firewall filter overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["firewall filter"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-components-and-processes.html
    title: "Junos OS components and processes (Juniper documentation)"
    checked: 2026-11-24
    expect: ["rpd"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A university's border router comes under a flood of TCP SYN packets aimed at its own loopback address and at its customer-facing interface addresses. Traffic to the campus keeps flowing, but OSPF adjacencies to the core flap twice, SSH from the NOC times out, and SNMP polling shows gaps. The security team asks why an attack on "just the router's own IP" hurt routing when the much larger transit traffic did not. The network lead must explain transit and exception traffic and then put a protection filter in place during an emergency change.
:::

## What you need to know

### Two kinds of traffic

From the point of view of a Junos device, every packet is one of two kinds.

- **Transit traffic** passes through the device toward another destination. A web request from a student PC to a cloud service is transit traffic for the border router. The PFE looks up the destination in its forwarding table and forwards the packet. The RE is not involved.
- **Exception traffic** needs special handling and is sent from the PFE to the RE.

Exception traffic includes:

- **host-bound (local) traffic**: packets addressed to the device itself, such as SSH, SNMP, NTP, BGP, OSPF hellos, ping to the router's address;
- packets with **IP options** that the PFE does not process in hardware;
- packets that need an **ICMP message generated**, for example when the TTL expires (that is how traceroute works) or a destination is unreachable;
- some Layer 2 control traffic, depending on platform.

### Why exception traffic is special

The RE runs all control and management functions on general-purpose CPU. It cannot process packets at the rate the PFE forwards them. If every packet aimed at the router reached the RE, an attacker could overload it with a small fraction of the line rate. To prevent this, Junos rate limits the traffic sent from the PFE to the RE. Rate limiting protects the RE's CPU, but it has a side effect: when a flood of junk fills the limited path, legitimate exception traffic, such as OSPF hellos, can be dropped too. That is exactly what happened in the scenario.

### The loopback interface as the RE's front door

The loopback interface `lo0` represents the device itself. Junos applies an input firewall filter on `lo0.0` to all host-bound traffic, no matter which physical interface it arrived on. That makes `lo0` the natural place for a control-plane protection filter.

| Traffic | Example | Handled by | Protection tool |
|---|---|---|---|
| Transit | Student PC to a cloud service | PFE only | Interface firewall filters, uRPF, policers |
| Host-bound | SSH, SNMP, OSPF, BGP to the router | PFE then RE | Input filter on `lo0`, built-in rate limiting |
| Needs ICMP generated | TTL expired, unreachable | PFE then RE | ICMP rate limits, `lo0` filter terms |
| IP options | Packets with record-route option | PFE then RE | Filters that discard unwanted options |

### How filters are evaluated

A firewall filter is a list of terms checked in order. Each term has match conditions (`from`) and actions (`then`). The first term whose conditions match decides the packet's fate when its action is terminating, such as `accept` or `discard`. A packet that matches no term is discarded by an implicit rule at the end of every filter. On `lo0`, that implicit discard is powerful and dangerous: if you forget a term for OSPF or BGP, those protocols stop.

## How it works in practice

### Emergency change: a basic RE protection filter

```text
[edit]
user@border# set firewall family inet filter PROTECT-RE term MGMT-SSH from source-address 10.0.0.0/24
user@border# set firewall family inet filter PROTECT-RE term MGMT-SSH from protocol tcp
user@border# set firewall family inet filter PROTECT-RE term MGMT-SSH from destination-port ssh
user@border# set firewall family inet filter PROTECT-RE term MGMT-SSH then accept
user@border# set firewall family inet filter PROTECT-RE term OSPF from protocol ospf
user@border# set firewall family inet filter PROTECT-RE term OSPF then accept
user@border# set firewall family inet filter PROTECT-RE term SNMP from source-address 10.0.0.50/32
user@border# set firewall family inet filter PROTECT-RE term SNMP from protocol udp
user@border# set firewall family inet filter PROTECT-RE term SNMP from destination-port snmp
user@border# set firewall family inet filter PROTECT-RE term SNMP then accept
user@border# set firewall family inet filter PROTECT-RE term ICMP from protocol icmp
user@border# set firewall family inet filter PROTECT-RE term ICMP then accept
user@border# set firewall family inet filter PROTECT-RE term DENY-REST then count re-denied
user@border# set firewall family inet filter PROTECT-RE term DENY-REST then discard
user@border# set interfaces lo0 unit 0 family inet filter input PROTECT-RE
user@border# commit confirmed 5 comment "emergency RE protection"
```

The filter allows SSH only from the NOC subnet, OSPF, SNMP from the poller and ICMP. Everything else sent to the router is counted and dropped in the PFE, before it reaches the rate-limited path. Transit traffic is not affected, because the `lo0` filter only sees host-bound traffic.

The engineer uses `commit confirmed 5`. If a missing term cuts the engineer's own access, the device rolls back in five minutes. After checking that OSPF is up and SSH works, the engineer runs `commit` again to keep it.

### Verifying

```text
user@border> show firewall filter PROTECT-RE
user@border> show ospf neighbor
user@border> show chassis routing-engine
```

The `re-denied` counter climbs during the attack, OSPF neighbors stay in state Full, and RE CPU drops. A production filter would also include terms for BGP peers, NTP servers, DNS replies and traceroute, as needed. A real ICMP term usually also has a policer.

### Validate the filter without widening the change

Before applying an input filter to `lo0.0`, list the host-bound protocols that the router must receive in this environment. The example admits SSH from a management subnet, OSPF, SNMP from one poller, and ICMP. It is not a universal policy: a device that uses BGP, BFD, NTP, or other control services needs explicit terms for those sources and protocols. The final discard is intentional only after required traffic has been accounted for. A missing term can break adjacency or management even while transit packets keep moving.

During the emergency window, compare the candidate filter and attachment with the ticket before committing. `commit confirmed` provides a timed return to the prior configuration if the management path is lost. After the change, check the filter counter, OSPF neighbor state, and a new SSH connection from the allowed NOC range. Also confirm that expected transit traffic remains unaffected. If a counter rises unexpectedly or a required neighbor drops, use the planned rollback path and review the exact term order and match conditions. Keep the validation synthetic or use approved operational checks; do not generate a flood against the device to prove that the filter works.

:::predict During a SYN flood to the router’s own addresses, customer transit counters remain steady, but OSPF adjacency and SSH access drop. Which traffic path explains both observations, and where should the protective filter apply?

**Answer:** The SYNs are host-bound exception traffic sent from the PFE toward the RE, where rate limiting can also drop legitimate control packets. An input filter on `lo0` protects the RE across physical arrival interfaces while leaving transit traffic outside that host-bound filter.
:::

:::warning Common pitfalls
- **Applying the protection filter to a physical interface.** It then also filters transit traffic and leaves other interfaces open. Use `lo0` for host-bound traffic.
- **Forgetting control protocols.** The implicit discard drops OSPF, BGP, BFD or NTP if no term accepts them.
- **Committing a filter without `commit confirmed`.** One missing SSH term can lock out every remote engineer.
- **Thinking traceroute replies come from the PFE.** TTL expired messages are generated by the RE, so they are exception traffic and are rate limited. A slow hop in traceroute does not always mean slow forwarding.
- **Treating rate limiting as full protection.** It protects the CPU, not the legitimate protocols that share the limited path. A filter is still needed.
:::

:::exam-lens Exam focus
- Classify a packet as transit or exception traffic.
- List examples of exception traffic: host-bound, IP options, ICMP generation.
- Explain why exception traffic is rate limited between the PFE and the RE.
- Choose `lo0` as the place for a filter that protects the Routing Engine.
:::

## Summary

- Transit traffic passes through and is handled by the PFE alone.
- Exception traffic goes to the RE: traffic to the device, IP options and packets needing ICMP replies.
- The PFE to RE path is rate limited to protect the RE, which can also drop good control traffic during a flood.
- An input filter on `lo0` applies to all host-bound traffic, from any interface.
- Every filter ends with an implicit discard, so accept all needed control and management protocols.
- Use `commit confirmed` when changing an RE protection filter.
