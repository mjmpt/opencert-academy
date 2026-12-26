---
id: jncis-l-7.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-7.2]
lang: en
title: "Configuring, monitoring and troubleshooting BGP groups, peers and policy"
summary: "Configure Junos BGP groups and neighbours, apply import and export policy, and troubleshoot sessions and routes with BGP operational commands."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/bgp/topics/topic-map/bgp-peering-sessions.html
    title: "BGP Peering Sessions (Juniper Networks)"
    checked: 2026-12-10
    expect: ["BGP Peering Sessions"]
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-12-10
    expect: ["Border Gateway Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A provider migration replaces static routes with EBGP on two border routers and IBGP between them, but one session flaps on keepalive expiry and imported routes arrive without the agreed local preference. The engineer must configure groups and neighbours, apply policy at the right borders, and prove session state, received routes, and selected paths in order.
:::

## What you need to know

### Core ideas for this ticket

**Groups and neighbours**: Configuration lives under protocols bgp group, with type internal or external, peer-as for external groups, local-address for IBGP stability, and neighbour statements per peer. Group options inherit to neighbours and neighbour options override. Multihop settings relax TTL for non connected EBGP peers. The group is the template, the neighbour is the instance, and policy attaches at either level deliberately. Group templates, neighbour instances.

**Session troubleshooting**: show bgp summary gives state and counts per neighbour, show bgp neighbor detail gives hold and keepalive timers, capabilities, and last notification reason. Idle and Active cycling usually means TCP or OPEN faults. Keepalive expiry after Established means timers, authentication, or reachability between locals. Junos logs BGP notifications with codes that name the mismatch. Summary proves state; detail names the reason.

**Import policy**: Import policy on a group or neighbour filters inbound routes and sets attributes such as local preference, MED, community, and prepends. Terms match neighbour, protocol, prefix, or AS path, then act. A final reject term makes the policy explicit and auditable. Routes rejected at import never appear in received route reads after policy, so pre policy proof uses the received routes view with the right command form for the platform. Import shapes and tags inbound paths.

### How the pieces fit together

**Export policy**: Export policy filters and modifies outbound advertisements toward IBGP peers or EBGP providers. It decides which installed routes are announced, sets MED or prepends toward providers, and strips unwanted attributes. Export to IBGP normally announces best external and redistributed routes with local pref set by import. An absent route at a peer with a healthy session is an export policy read first. Export decides what leaves the router.

**Route verification**: show route protocol bgp lists selected routes, show route protocol bgp detail lists attributes and inactive reasons, and show bgp neighbor received-routes lists pre policy advertisements. Comparing received against selected separates peer behaviour from local selection in one look. Forwarding proof closes the ticket with show route forwarding-table for a test prefix. Received, selected, forwarding: three reads.

**Common configuration faults**: Recurring faults are wrong peer-as, missing local-address on IBGP over changing interfaces, group type mismatch, multihop missing for remote EBGP, and import policy without a final term. Each fault has a signature in summary or detail output. Fix one layer, re read the same command, and record movement before touching policy content. Signature first, config second.

### Reading output and choosing safely

Troubleshoot BGP in session, receipt, selection, and installation order, and stop at the first failing layer. Session proof is show bgp summary reaching Established with stable hold time, because every later proof is meaningless on a flapping TCP session. Receipt proof is the neighbour received routes read, which shows exactly what the peer sent before local policy, separating peer faults from policy faults in one step. Selection proof is show route protocol bgp detail with attributes and reason codes, which names the algorithm step that rejected each competing path. Installation proof is the forwarding table entry for the prefix. Policy placement follows the same order in configuration: import policy shapes what enters and sets attributes, export policy shapes what leaves toward IBGP peers or providers. Keepalive flaps point at timers, authentication, MTU, or control plane policing between loopback locals, in that check order. AS mismatch and capability mismatch close sessions with notifications, which logs record by name. Record summary state, received count for one test prefix, selected attributes, and forwarding entry in the ticket. Exam scenarios hand you those four outputs in scrambled order and ask which layer failed, so practise reading them as a sequence.

Apply the distinctions in this order. Group templates, neighbour instances. Summary proves state; detail names the reason. Import shapes and tags inbound paths. Export decides what leaves the router. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Configure the local AS, an IBGP group on loopback locals, and an EBGP group with multihop toward a non connected provider address, then read session and route detail.

```text
set routing-options autonomous-system 65001
set protocols bgp group ib type internal
set protocols bgp group ib local-address 192.0.2.1
set protocols bgp group ib neighbor 192.0.2.2
set protocols bgp group eb type external
set protocols bgp group eb peer-as 64500
set protocols bgp group eb multihop ttl 5
set protocols bgp group eb neighbor 198.51.100.130
show bgp summary
show route protocol bgp detail
```

The IBGP loopback local keeps the internal session stable across interface changes, and IGP routes to 192.0.2.2 must exist for the TCP session and for next hop resolution. The EBGP multihop ttl 5 statement relaxes the directly connected TTL assumption for the provider at 198.51.100.130. Verification reads summary for Established state and prefix counts, then detail for selected attributes, local preference values from import policy, and inactive reasons for competing paths. A session cycling through Active with notifications sends troubleshooting to peer-as, authentication, and capability matching in the OPEN exchange. A stable session with wrong local preference sends it to import policy terms and their order. That split between session faults and policy faults is the core exam skill for this objective, and the four reads above make it mechanical.

### Comparison

| Layer | Command | Proves |
|---|---|---|
| Session | show bgp summary | Established and stable |
| Receipt | show bgp neighbor received-routes | What the peer sent |
| Selection | show route protocol bgp detail | Attributes and reasons |
| Forwarding | show route forwarding-table | Installed next hop |

:::warning Common pitfalls
- **Debugging policy on a session that will not establish.** Session state is layer one, always.
- **Attaching import policy to the wrong group level unintentionally.** One neighbour then diverges from the template.
- **Omitting the final reject term.** Implicit behaviour then differs between routers in an audit.
- **Forgetting IGP reachability for IBGP next hops.** Routes go inactive with healthy sessions.
- **Proving selection from the summary count.** Detail attributes and reasons are the receipt.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Group templates, neighbour instances.
- Use the evidence field that proves the step you changed: Import shapes and tags inbound paths.
- Reject options that fix the wrong layer when the output points here: Export decides what leaves the router.
- Sequence observation, one change, commit, and fresh verification: Signature first, config second.
:::

## Summary

- Groups and neighbours: Group templates, neighbour instances.
- Session troubleshooting: Summary proves state; detail names the reason.
- Import policy: Import shapes and tags inbound paths.
- Export policy: Export decides what leaves the router.
- Route verification: Received, selected, forwarding: three reads.
- Common configuration faults: Signature first, config second.

:::predict At border R1, show bgp summary reports the provider peer Established, received-routes contains 40 prefixes, but the selected route table lacks 203.0.113.0/24. R2 has the prefix selected. Is session state or export/import policy the first issue to isolate?
The session is established, so first compare R1’s received route attributes and import-policy result with the selected route details, then inspect export policy only if the route is selected locally but absent at the intended recipient. A healthy session does not prove a route passed policy or became active.
:::

```oca-lab
{
  "id": "jncis-ent-bgp-policy-proof",
  "type": "branch",
  "title": "Trace a missing BGP route",
  "prompt": "At R1 the peer is Established and advertises 40 routes. The required prefix is absent from the selected table. Trace policy evidence before changing the peer.",
  "start": "evidence-first",
  "nodes": {
    "evidence-first": {
      "prompt": "The received-routes view contains 203.0.113.0/24, while route detail marks it inactive because local preference is 80 and a competing path has 140. What is the next check?",
      "choices": [
        {
          "label": "Inspect the matching import policy term and its attachment on this neighbor, then verify the route detail after a narrowly scoped correction.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "You can trace the lower local preference to an applied term.",
          "explain": "The route reached the router. Check which import rule sets the value before changing the path selection policy."
        },
        {
          "label": "Restart the BGP peer because an Established session cannot deliver a usable route.",
          "verdict": "avoid",
          "outcome": "The reset disrupts a session that already delivered the prefix.",
          "explain": "The received route proves the peer sent it. A reset would leave the preference comparison unchanged."
        }
      ]
    },
    "resolution": {
      "prompt": "After policy review, the route is selected locally with local preference 160, but R2 still lacks it. What evidence should be checked next?",
      "choices": [
        {
          "label": "Raise the provider hold timer to make R2 learn the route sooner.",
          "verdict": "avoid",
          "outcome": "The hold timer changes while the advertisement remains unverified.",
          "explain": "Hold time governs peer failure detection. It does not determine which selected prefixes R1 exports to R2."
        },
        {
          "label": "Compare R1 export policy and its advertised-routes view for the IBGP neighbor, then verify R2 received and selected views.",
          "verdict": "best",
          "outcome": "You establish whether R1 offered the route to R2.",
          "explain": "If the route appears in the outbound view, check acceptance on R2. Otherwise inspect R1 export rules for this neighbor."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos administration exercise. Juniper and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```
