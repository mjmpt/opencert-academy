---
id: jncis-l-3.3
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-3.3]
lang: en
title: "DHCP snooping, dynamic ARP inspection, and IP source guard"
summary: "Explain and configure DHCP snooping trust, dynamic ARP inspection, and IP source guard as a cooperating Layer 2 security chain."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/bridging-and-vlans.html
    title: "Bridging and VLANs (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Ethernet switching table"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Dynamic Host Configuration Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Hosts intermittently receive wrong gateway addresses from a rogue DHCP server on a classroom switch, and ARP poisoning reports follow. The engineer must make real server ports trusted, snoop bindings on access ports, then enforce those bindings with dynamic ARP inspection and source guard. The ticket requires the full chain in Junos statements plus the verification each feature provides.
:::

## What you need to know

### Core ideas for this ticket

**DHCP snooping**: DHCP snooping watches DHCP exchanges and builds a binding table of MAC, IP, VLAN, and port for leased addresses. Server offers arriving on untrusted ports are dropped, which stops rogue servers from answering discover messages meant for the real service. Snooping learns bindings by watching leases.

**Trusted ports**: Uplink ports toward real DHCP servers are marked trusted so offers pass and binding learning works. Every other port stays untrusted, and a server reply on an untrusted port is the exact event snooping exists to block. Trust the path to the server only.

**Dynamic ARP inspection**: DAI validates ARP packets against the snooping binding table, dropping ARP replies that claim an IP address bound to a different MAC or port. Static ARP entries can supplement bindings for devices that never use DHCP. DAI enforces bindings at ARP time.

### How the pieces fit together

**IP source guard**: Source guard drops IP packets whose source address does not match the binding for that port, stopping spoofing from a compromised host. It complements DAI by policing data packets after ARP has been validated. Guard polices source IP on data traffic.

**Rate limiting and logs**: DHCP snooping rate limits on untrusted ports blunt discover floods, and Junos logs violations. Counters and binding displays prove which hosts hold which leases and which ports attempted violations. Limits and logs turn silent drops into evidence.

**Chain order**: Snooping must run before DAI and guard can use bindings, and trusted ports must be correct before enablement. Enabling enforcement without snooping leaves empty tables that block legitimate hosts. Learn bindings first, enforce second, trust paths first of all.

### Reading output and choosing safely

Walk a lease through the whole chain and every statement earns its place. A host broadcasts a DHCP discover. The real server, reached through the trusted uplink, answers with an offer. Snooping records the binding of host MAC, leased IP, VLAN, and port. Later the host ARPs for its gateway, and DAI compares that ARP packet against the binding table before forwarding it. A spoofed ARP claiming the gateway address from a different MAC or port fails inspection and is dropped, with the failure visible in the inspection statistics. Source guard then applies the same binding idea to data packets, dropping IP traffic whose source does not match the port binding. Two ordering rules protect the chain: trust only the path to the real server, and enable enforcement only after bindings exist, with static bindings for hosts that never lease. In the ticket, capture one binding, one passed ARP, and one failed inspection if available. Exam scenarios test that order directly: enforcement before learning, or trust on an access port, are the two faults they plant most often.

Static infrastructure deserves explicit treatment in the chain, because inspection designs often pass every DHCP host and fail the first static server. Printers, management interfaces, and network appliances may never lease, so they need static bindings that mirror their real MAC, IP, VLAN, and port assignments. Those bindings must be maintained like addresses themselves: a replaced printer on a new port inherits a stale binding and then fails inspection for correct traffic, which looks like a snooping fault until the binding table is read. Rate limiting on untrusted ports is the companion control, bounding discover floods from a misbehaving client before they consume control plane capacity. Logs and inspection counters together separate rogue server offers, spoofed ARP, and source guard drops into three auditable event classes. Record one example of each class where available, and the ticket proves the chain rather than asserting it.

Apply the distinctions in this order. Snooping learns bindings by watching leases. Trust the path to the server only. DAI enforces bindings at ARP time. Guard polices source IP on data traffic. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Trust the uplink toward the real DHCP server in the staff VLAN, enable ARP inspection and IP source guard for that VLAN, then read the binding table and the inspection counters.

```text
set vlans staff forwarding-options dhcp-security dhcp-trusted-port xe-0/0/0
set vlans staff forwarding-options dhcp-security arp-inspection
set vlans staff forwarding-options dhcp-security ip-source-guard
show dhcp-snooping bindings
show arp inspection statistics
show configuration vlans staff | display set
```

Marking xe-0/0/0 as the trusted port allows real server replies through the staff VLAN while every access port remains untrusted, so a rogue server plugged into a wall port has its offers dropped. Configuring arp-inspection and ip-source-guard under the VLAN forwarding-options dhcp-security hierarchy also enables DHCP snooping for the VLAN automatically, and the binding table then records each host MAC address, leased IP address, VLAN, and port as leases complete. Verification reads show dhcp-snooping bindings for completeness and show arp inspection statistics for packets that passed or failed inspection. Infrastructure hosts with static addresses need static bindings in the same hierarchy, because inspection compares every ARP packet against the table. In the ticket, close the chain in order: trusted path correct, snooping learning, DAI enforcing ARP, guard enforcing data sources. Exam scenarios reward that sequence and punish enforcement without bindings.

### Comparison

| Feature | Watches | Drops |
|---|---|---|
| DHCP snooping | DHCP transactions | Server replies on untrusted ports |
| DAI | ARP packets | ARP claiming wrong binding |
| Source guard | IP data packets | Wrong source IP per port |

:::warning Common pitfalls
- **Trusting access ports by mistake.** Rogue servers then answer freely on those ports.
- **Enabling DAI before snooping learns.** Empty bindings block legitimate ARP.
- **Forgetting static hosts without DHCP.** They need static bindings to pass inspection.
- **Trusting a VLAN but not the physical port path.** Both scopes must agree with the real server location.
- **Ignoring rate limits on untrusted ports.** Discover floods can still exhaust the switch control plane.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Snooping learns bindings by watching leases.
- Use the evidence field that proves the step you changed: DAI enforces bindings at ARP time.
- Reject options that fix the wrong layer when the output points here: Guard polices source IP on data traffic.
- Sequence observation, one change, commit, and fresh verification: Learn bindings first, enforce second, trust paths first of all.
:::

:::predict A client binding exists in the snooping table, yet its ARP traffic is rejected after a switch maintenance change; the DHCP server port remains trusted and the client moved to another access port. What binding detail should be checked first?
Check whether the binding’s interface and VLAN still match the client’s present attachment. A valid IP and MAC pair learned on the former port does not prove that the new port has a usable binding for enforcement. Verify the current DHCP snooping entry and the ARP inspection or source guard decision at the new interface. If the client has not renewed, follow the approved lease renewal process and confirm the refreshed binding before changing trust boundaries.
:::

## Summary

- DHCP snooping: Snooping learns bindings by watching leases.
- Trusted ports: Trust the path to the server only.
- Dynamic ARP inspection: DAI enforces bindings at ARP time.
- IP source guard: Guard polices source IP on data traffic.
- Rate limiting and logs: Limits and logs turn silent drops into evidence.
- Chain order: Learn bindings first, enforce second, trust paths first of all.
