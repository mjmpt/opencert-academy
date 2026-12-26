---
id: jn-l-7.1b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-7.1]
lang: en
title: "Firewall filters and unicast reverse path forwarding: concepts, evaluation and actions"
summary: "What stateless firewall filters do in the Packet Forwarding Engine, how terms, match conditions and actions are evaluated, what the implicit discard means, how policers fit, and how uRPF strict and loose modes stop spoofed sources."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/concept/firewall-filter-overview.html
    title: "Firewall filter overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["discard", "reject", "accept"]
  - url: https://www.rfc-editor.org/rfc/rfc3704
    title: "RFC 3704, Ingress Filtering for Multihomed Networks (IETF)"
    checked: 2026-11-24
    expect: ["Reverse Path Forwarding"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/statement/rpf-check-edit-interfaces.html
    title: "rpf-check (Juniper CLI reference)"
    checked: 2026-11-24
    expect: ["rpf-check"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hosting provider receives an abuse report: a DDoS attack against a third party used spoofed source addresses, and some of the spoofed packets came from the provider's customer network. The security team asks for two controls on the customer-facing routers. First, drop any packet whose source address does not belong to the customer link it came from. Second, block a known attack port toward all customers and count the hits, without affecting normal traffic. The network team chooses unicast reverse path forwarding for the first and a firewall filter for the second. This lesson explains how both work before the next lab configures them.
:::

## What you need to know

### What a firewall filter is

A Junos **firewall filter** is a stateless packet filter evaluated in the Packet Forwarding Engine. Stateless means each packet is judged on its own headers; the filter does not track sessions. Because it runs in the PFE, it works at line rate. Filters are defined per protocol family, for example `family inet` for IPv4 or `family inet6` for IPv6, and applied to logical interfaces.

On SRX devices, **security policies** add stateful inspection between security zones. They are a different feature. Firewall filters still exist on SRX and run before and alongside security processing.

| Feature | Firewall filter | Routing policy | Security policy (SRX) |
|---|---|---|---|
| Acts on | Packets | Routes | Sessions |
| State | Stateless | Not applicable | Stateful |
| Where | PFE, per interface and direction | Routing Engine, per protocol | Flow processing, per zone pair |
| Typical use | Block ports, protect the RE, police traffic | Choose routes to accept and advertise | Permit applications between zones |

### Where filters apply

A filter is applied to a logical interface under its family, as `filter input <name>` or `filter output <name>`. An **input** filter sees packets arriving on the interface, before the route lookup. An **output** filter sees packets leaving the interface. An input filter on the loopback interface `lo0` sees all traffic destined to the Routing Engine, which makes it the place for control-plane protection. Several filters can be combined in order with `input-list` and `output-list`.

### Terms, matches and actions

A filter is a list of **terms**, evaluated in order. Each term has `from` (match conditions) and `then` (actions).

Common match conditions for `family inet`: `source-address`, `destination-address`, `address`, `protocol`, `source-port`, `destination-port`, `port`, `tcp-flags`, `tcp-established`, `icmp-type`, `dscp` and `fragment-flags`. Conditions of different types must all match. A list of values for one condition matches if any value matches. A term with no `from` matches every packet.

| Action type | Actions | Meaning |
|---|---|---|
| Terminating | `accept` | Let the packet through |
| Terminating | `discard` | Drop silently |
| Terminating | `reject` | Drop and send an ICMP message (by default, administratively prohibited) |
| Terminating | `routing-instance <name>` | Forward using another table (filter-based forwarding) |
| Non-terminating | `count`, `log`, `syslog`, `policer`, `forwarding-class`, `loss-priority` | Record, rate limit or classify the packet |
| Flow control | `next term` | Continue with the next term |

If a term matches and has only non-terminating actions, Junos treats it as accepting the packet, unless you add `next term`. Write the terminating action explicitly to avoid surprises.

### The implicit discard

Every filter ends with an invisible term that discards all packets not matched by earlier terms. This is safe by default, but it means that applying a filter with only "block" terms drops all other traffic too. A filter meant to block a few things must end with an explicit accept term.

### Policers

A **policer** limits the rate of traffic that matches a term. It is defined under `firewall policer` with `if-exceeding` (a bandwidth limit and a burst size) and an action for traffic above the limit, usually `discard`. A filter term then calls it with `then policer <name>`. Typical uses are limiting ICMP toward the RE and enforcing a customer's contracted rate.

### Unicast reverse path forwarding

**uRPF** checks the source address of each arriving packet against the forwarding table. RFC 3704 describes the method for ingress filtering.

- **Strict mode**: the packet passes only if the best route back to its source points out of the same interface it arrived on. A spoofed source fails.
- **Loose mode**: the packet passes if any route to the source exists, on any interface. It stops packets from unrouted or bogus address space but allows asymmetric paths.

On Junos, uRPF is enabled per logical interface and family with `rpf-check`, with `mode loose` for loose mode. A `fail-filter` can decide what to do with failing packets, for example to count or allow DHCP. Strict mode is ideal on single-homed customer links. On links where traffic legitimately returns by another path, strict mode drops good packets; use loose mode there, or a platform option that considers all feasible paths.

## How it works in practice

### Designing the customer-edge controls

```text
Customer link ge-0/0/3.0, customer block 198.51.100.0/24, single-homed

  Control 1: uRPF strict on ge-0/0/3.0
    packet from 198.51.100.20 arrives on ge-0/0/3.0 -> route back via ge-0/0/3.0 -> pass
    packet from 192.0.2.77 arrives on ge-0/0/3.0    -> route back via core link  -> drop

  Control 2: output filter CUST-OUT on customer links
    term ATTACK-PORT: protocol udp, destination-port 11211 -> count, discard
    term ALLOW-REST:  (no match conditions)                -> accept
```

The block term counts and discards packets to the attack port. The final term, with no `from`, accepts everything else, so the implicit discard never sees normal traffic.

### What the configuration looks like

```text
set firewall family inet filter CUST-OUT term ATTACK-PORT from protocol udp
set firewall family inet filter CUST-OUT term ATTACK-PORT from destination-port 11211
set firewall family inet filter CUST-OUT term ATTACK-PORT then count attack-port
set firewall family inet filter CUST-OUT term ATTACK-PORT then discard
set firewall family inet filter CUST-OUT term ALLOW-REST then accept
set interfaces ge-0/0/3 unit 0 family inet filter output CUST-OUT
set interfaces ge-0/0/3 unit 0 family inet rpf-check
```

`show firewall filter CUST-OUT` shows the `attack-port` counter. On many platforms `show interfaces ge-0/0/3.0 extensive` reports packets dropped by the RPF check.

### Worked diagnostic: a counter-only term does not block the matched packet

An output filter counter for `ATTACK-PORT` increases when UDP packets target destination port 11211, but those packets still leave the customer interface. The term matches and has `count` but no terminating `discard` or `reject`. In this filter model, a matching term with only non-terminating actions is treated as accepting the packet unless `next term` is used. Add the intended terminating action after the counter, then verify the counter and a synthetic allowed packet through the final `ALLOW-REST` term. Also confirm that the filter remains attached in the intended direction. Do not infer packet behavior from a counter alone: it records a match, not necessarily a drop. The final explicit accept keeps unrelated traffic from reaching the filter's implicit discard.

:::predict The `ATTACK-PORT` counter increases for matching UDP destination-port 11211 packets, but the packets still leave the interface. The term has `count` and no terminating action. What change and verification are needed?
Add the intended `discard` after `count`, then confirm matching packets are counted and dropped while a nonmatching synthetic packet reaches `ALLOW-REST` and is accepted. A counter-only match is non-terminating and can accept the packet; verify the filter's interface and direction too.
:::

:::warning Common pitfalls
- **Forgetting the final accept term.** The implicit discard drops all traffic that no term matched.
- **Putting a broad term first.** Order matters; a term that matches everything early hides the terms below it. Use `insert` to reorder.
- **Using `reject` on the internet edge.** It generates ICMP from the device for every dropped packet. `discard` is usually better against attacks.
- **Relying on a term with only `count`.** It accepts the packet; add the action you really want.
- **Using strict uRPF on asymmetric links.** It drops legitimate packets; use loose mode there.
- **Expecting a filter to understand sessions.** Filters are stateless; return traffic needs its own match, for example `tcp-established`.
:::

:::exam-lens Exam focus
- Explain what firewall filters do and how they differ from routing policy.
- Trace a packet through filter terms, including the implicit discard.
- Choose between `accept`, `discard` and `reject`, and know non-terminating actions such as `count` and `policer`.
- Decide whether a filter belongs on input or output, and why `lo0` input protects the RE.
- Explain uRPF strict and loose modes and when each fits.
:::

## Summary

- Firewall filters are stateless packet filters in the PFE, per family and per interface direction.
- Terms are evaluated in order; the first terminating action decides.
- Every filter ends with an implicit discard; end permissive filters with an explicit accept.
- `discard` drops silently, `reject` drops and sends ICMP; `count` and `policer` add visibility and rate limits.
- uRPF strict drops packets whose source is not reachable back through the arrival interface; loose only requires a route.
- Routing policy acts on routes; filters act on packets; SRX security policies act on sessions.
