---
id: jn-l-7.2
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-7.2]
lang: en
title: "Lab: writing, applying and verifying a routing policy, a loopback firewall filter and uRPF"
summary: "An export policy that advertises selected static routes into OSPF, a Routing Engine protection filter with a policer on lo0, uRPF on a lab link, and the commands that verify each part."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/concept/policy-routing-policies-overview.html
    title: "Routing policies overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["export"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/concept/firewall-filter-overview.html
    title: "Firewall filter overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["firewall filter"]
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
A campus core router, `core-1`, has static routes to two research lab networks inside 172.16.0.0/16. The rest of the campus runs OSPF and cannot reach the labs, because nobody advertises those routes. The security team adds two requests to the same change: SSH to the router only from the management subnet 10.0.0.0/24, with ICMP to the router rate limited, and a stop to spoofed traffic from the lab link `ge-0/0/5`, which has been the source of strange packets. The change window is one hour. The engineer builds the three parts in one candidate, commits with a safety net and verifies each part separately.
:::

## What you need to know

### Part 1: export policy into OSPF

OSPF's default export policy advertises nothing beyond OSPF itself. To make OSPF announce static routes, you write an export policy that matches them and accepts them, and apply it under `protocols ospf export`. The routes then appear in the OSPF database as **external** LSAs, and other routers install them as OSPF external routes with preference 150. Match carefully: an export policy that accepts all static routes would also advertise a default route or management routes you did not intend to share.

### Part 2: an RE protection filter with a policer

The filter on `lo0` input sees all traffic sent to the Routing Engine. The usual design has, in order: terms that accept the management and control protocols you need, from the sources you expect; a term that rate limits ICMP; and a final term that counts and discards everything else. Missing a needed protocol breaks it, so list them before you write the filter: here SSH from management, OSPF, NTP replies from the time servers, and ICMP.

### Part 3: uRPF on the lab link

`ge-0/0/5` is the only path to the lab. Every legitimate source on that link is inside the lab's address range, and the route back to those sources points out of `ge-0/0/5`. That makes strict uRPF a good fit.

### Order of work and safety

| Part | Risk | Safety step |
|---|---|---|
| Export policy | Advertising too much | Precise route filter; check the OSPF database |
| `lo0` filter | Locking yourself out, dropping OSPF | Accept terms for SSH and OSPF first; `commit confirmed` |
| uRPF | Dropping legitimate lab traffic | Confirm the link is the only path back; watch drop counters |

## How it works in practice

### 1. The export policy

```text
set policy-options policy-statement STATIC-TO-OSPF term LABS from protocol static
set policy-options policy-statement STATIC-TO-OSPF term LABS from route-filter 172.16.0.0/16 orlonger
set policy-options policy-statement STATIC-TO-OSPF term LABS then accept
set protocols ospf export STATIC-TO-OSPF
```

Both conditions in `from` must match: the route must be static and inside 172.16.0.0/16. Other static routes match no term, so the OSPF default export policy rejects them.

### 2. The RE protection filter

```text
set firewall policer ICMP-1M if-exceeding bandwidth-limit 1m
set firewall policer ICMP-1M if-exceeding burst-size-limit 15k
set firewall policer ICMP-1M then discard
set firewall family inet filter PROTECT-RE term SSH from source-address 10.0.0.0/24
set firewall family inet filter PROTECT-RE term SSH from protocol tcp
set firewall family inet filter PROTECT-RE term SSH from destination-port ssh
set firewall family inet filter PROTECT-RE term SSH then accept
set firewall family inet filter PROTECT-RE term OSPF from protocol ospf
set firewall family inet filter PROTECT-RE term OSPF then accept
set firewall family inet filter PROTECT-RE term NTP from source-address 10.0.0.10/32
set firewall family inet filter PROTECT-RE term NTP from source-address 10.0.0.11/32
set firewall family inet filter PROTECT-RE term NTP from protocol udp
set firewall family inet filter PROTECT-RE term NTP from source-port ntp
set firewall family inet filter PROTECT-RE term NTP then accept
set firewall family inet filter PROTECT-RE term ICMP from protocol icmp
set firewall family inet filter PROTECT-RE term ICMP then policer ICMP-1M
set firewall family inet filter PROTECT-RE term ICMP then accept
set firewall family inet filter PROTECT-RE term OTHER then count re-drops
set firewall family inet filter PROTECT-RE term OTHER then discard
set interfaces lo0 unit 0 family inet filter input PROTECT-RE
```

The two NTP source addresses form a list, so either one matches. ICMP within the policer's limit is accepted; ICMP above it is discarded by the policer.

### 3. uRPF

```text
set interfaces ge-0/0/5 unit 0 family inet rpf-check
```

### 4. Review and commit

```text
[edit]
user@core-1# show | compare
user@core-1# commit check
user@core-1# commit confirmed 5 comment "CHG-7310 lab export, RE filter, uRPF"
```

From a new SSH session from the management subnet, check access, then run the verification below and confirm with `commit`.

### 5. Verify each part

```text
user@core-1> show ospf database external
user@core-1> show ospf neighbor
user@core-1> show firewall filter PROTECT-RE
user@core-1> show firewall
user@core-1> show interfaces ge-0/0/5.0 extensive | match rpf
user@core-1> ping 172.16.1.1 source 10.0.0.1 count 3
```

The OSPF database shows the lab prefixes as external LSAs originated by `core-1`, and a neighbor router shows them in `show route protocol ospf` with preference 150. OSPF neighbors stay Full, which proves the OSPF term works. The `re-drops` counter shows what the filter blocks; the policer counters show ICMP above the limit. RPF drop statistics, where the platform reports them, show spoofed packets stopped on the lab link.

### 6. Fixing a term order mistake

If a later review adds a BGP term after `OTHER`, it will never match, because `OTHER` matches everything first. Move it:

```text
[edit firewall family inet filter PROTECT-RE]
user@core-1# insert term BGP before term OTHER
```

`show route advertising-protocol` is not used for OSPF. OSPF floods LSAs instead of advertising routes per neighbor, so the OSPF database is the place to check exports.

### Worked diagnostic: evaluate each change against its own acceptance evidence

The combined candidate contains an OSPF export policy, a loopback input filter, and strict uRPF on the single-homed lab link. The acceptance record should keep their evidence separate. For export, the lab prefixes must appear as external LSAs and as OSPF routes on a neighbor; unrelated static routes must remain absent. For the RE filter, a new SSH session from `10.0.0.0/24` must work, OSPF neighbors must remain Full, and `re-drops` should account for blocked traffic. For uRPF, the return route to legitimate lab sources must use `ge-0/0/5`; review platform-reported RPF drops without assuming every platform exposes the same counter. If one check fails, identify its control before changing the candidate. Keep `commit confirmed` active until management access and each required path are verified, then confirm the commit and record the outputs. For the export check, compare the advertised external LSAs with the two intended lab subnets and check that unrelated static routes did not appear. For the filter, distinguish allowed traffic from counted drops: OSPF should remain Full, an approved management SSH source should connect, and the final `OTHER` term should account for unmatched traffic. For uRPF, confirm the reverse route for legitimate sources points to the arriving lab interface before treating a drop as spoofing. If one observation fails, keep it attached to its own configuration component instead of changing all three controls at once.

:::predict After a confirmed test commit, OSPF external LSAs and Full neighbors are present, but a new SSH session from the approved management subnet fails and `re-drops` rises. Which part should be investigated first, and what should remain protected?
Inspect the `PROTECT-RE` SSH term order, source-address match, and protocol/port conditions, then compare the client source with `10.0.0.0/24`. Keep the OSPF and uRPF evidence separate and do not confirm the candidate until management access and the remaining acceptance checks pass. Use the `commit confirmed` back-out behavior if access cannot be restored within the change window.
:::

:::warning Common pitfalls
- **Exporting all static routes.** Always add a route filter or prefix list to an export policy.
- **Forgetting OSPF or NTP terms in the `lo0` filter.** The implicit discard drops them, and adjacencies or time sync fail.
- **Appending a term after the catch-all term.** It never matches; use `insert ... before`.
- **Applying the RE filter on a physical interface.** Use `lo0` so it covers all host-bound traffic.
- **Turning on strict uRPF without checking the paths.** Asymmetric links drop good traffic; use loose mode there.
- **Committing without `commit confirmed`.** A filter mistake can lock out all remote access.
:::

:::exam-lens Exam focus
- Write and apply an export policy under a protocol, with correct `from` and `then` statements.
- Use `route-filter` match types such as `orlonger` correctly.
- Build a `lo0` input filter that accepts needed traffic before a final discard.
- Configure a policer and call it from a filter term.
- Enable uRPF with `rpf-check` and choose loose mode for asymmetric paths.
- Verify with the OSPF database, `show firewall` and interface statistics.
:::

## Summary

- `set protocols ospf export <policy>` advertises matched routes as OSPF external routes.
- Conditions in one `from` must all match; values in one condition form an OR list.
- An RE filter on `lo0` input accepts SSH, OSPF, NTP and policed ICMP, then counts and discards the rest.
- Policers are defined under `firewall policer` and used with `then policer`.
- `rpf-check` enables strict uRPF; `mode loose` relaxes it.
- Use `commit confirmed`, then verify each part on its own before confirming.
