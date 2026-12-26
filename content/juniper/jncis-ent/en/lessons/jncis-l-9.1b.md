---
id: jncis-l-9.1b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-9.1]
lang: en
title: "High availability concepts: graceful restart, GRES, NSR, NSB and unified ISSU"
summary: "Compare graceful restart, graceful Routing Engine switchover, nonstop active routing, nonstop bridging, and in-service software upgrade mechanisms."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/high-availability/topics/topic-map/gres-understanding.html
    title: "Understanding Graceful Routing Switchover (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Graceful Routing Switchover"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/high-availability/topics/topic-map/nonstop-active-routing-understanding.html
    title: "Understanding Nonstop Active Routing (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Nonstop Active Routing"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/high-availability/topics/topic-map/graceful-restart-understanding.html
    title: "Understanding Graceful Restart (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Graceful Restart"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/high-availability/topics/concept/high-availability-features-in-junos-introducing.html
    title: "Understanding High Availability Features on Juniper Networks Routers (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Graceful restart"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A dual Routing Engine router must survive control plane restarts and software upgrades without dropping forwarding or renegotiating every adjacency, and the team debates graceful restart against GRES with NSR and NSB. The ticket asks what each mechanism preserves, what helpers or backup state it needs, and how unified ISSU uses them during upgrade.
:::

## What you need to know

### Core ideas for this ticket

**Graceful restart**: Graceful restart extensions let a routing protocol restart its process while neighbours preserve forwarding and relearn routes from the restarting speaker. OSPF, IS-IS, and BGP each have restart behaviours with stale route timers and helper modes. Forwarding survives because the PFE and kernel state persist, while the control plane rebuilds. Neighbours that lack the extensions drop the adjacencies normally, which limits graceful restart to cooperating designs. Restart with helpers; forwarding preserved.

**GRES**: Graceful Routing Engine Switchover syncs kernel, interface, and PFE state from primary to backup Routing Engine. On primary failure the backup takes over without rebooting forwarding components. GRES alone does not preserve protocol adjacencies, so it must pair with graceful restart or NSR to protect routing sessions. The statement lives under chassis redundancy graceful-switchover on Junos. GRES preserves forwarding state across RE switchover.

**NSR**: Nonstop Active Routing runs rpd on both Routing Engines and synchronises protocol adjacencies and routes continuously. Switchover then needs no neighbour resend and no restart for supported protocols, making NSR a natural replacement for graceful restart where both ends support it. NSR requires GRES first. Junos rejects NSR and graceful restart together for the same protocol, because the models conflict. NSR keeps adjacencies alive on the backup RE.

### How the pieces fit together

**NSB**: Nonstop Bridging applies the NSR idea to Layer 2 protocols such as spanning tree on switches with redundant Routing Engines. Both engines process Layer 2 sessions, switchover is transparent to neighbour switches, and no STP reconvergence follows a Routing Engine change. NSB requires GRES, and EX Virtual Chassis designs enable the NSR and NSB pair for full control plane continuity. NSB is NSR for Layer 2 protocols.

**Unified ISSU and NSSU**: Unified in-service software upgrade on dual Routing Engine Junos platforms, called NSSU on EX Virtual Chassis, upgrades backup and primary in an automated sequence using GRES, NSR, and NSB, with traffic continuing through the PFE and remaining line cards. Pre upgrade checks disable or reconcile incompatible statements, and LAG member placement across line cards matters during the process. A plain ISSU without the nonstop pieces drops adjacencies by design. ISSU upgrades without dropping the control plane.

**Choosing mechanisms**: Choose graceful restart when neighbours support helpers and Routing Engine redundancy is absent or simpler. Choose GRES plus NSR and NSB when dual Routing Engines exist and transparency matters. Combine with BFD and LAG for detection speed and link level resilience beside them. State per protocol which model applies, because Junos commit rejects mixed graceful restart and NSR for the same protocol and the ticket must respect that boundary. Model per protocol, never mixed blindly.

### Reading output and choosing safely

Separate what restarts, what survives, and who helps, because each mechanism answers a different combination. Graceful restart presumes the routing protocol process restarts: neighbours act as helpers, hold routes in stale state, and resend their updates to the restarting router, which rebuilds its tables while forwarding continues on preserved kernel and PFE state. GRES is the Routing Engine switchover layer beneath several options: kernel and interface state sync to the backup Routing Engine, and if the backup misses primary keepalives it assumes mastership, without by itself preserving protocol adjacencies. NSR runs rpd on both Routing Engines and synchronises protocol state continuously, so switchover needs no helper resend and no adjacency renegotiation for supported protocols; NSB does the same for Layer 2 protocols on switches. Graceful restart and NSR are mutually exclusive for a given protocol on Junos, because one expects a restart with helper help and the other expects no restart at all. Unified ISSU, NSSU on EX Virtual Chassis platforms, strings GRES plus NSR and NSB into an automated dual Routing Engine upgrade where LAG members on different line cards keep traffic flowing during the process. In the ticket, state restart or switchover, preserved state, helper need, and protocol coverage for each option.

Apply the distinctions in this order. Restart with helpers; forwarding preserved. GRES preserves forwarding state across RE switchover. NSR keeps adjacencies alive on the backup RE. NSB is NSR for Layer 2 protocols. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Enable graceful switchover for Routing Engine state sync and nonstop routing for protocol sync, then read switchover readiness and Routing Engine state.

```text
set chassis redundancy graceful-switchover
set routing-options nonstop-routing
show system switchover
show system core-routing-engine || show chassis routing-engine
```

GRES alone would preserve kernel and forwarding state but let adjacencies renegotiate; adding nonstop-routing runs rpd on the backup and synchronises the adjacency state NSR needs, so the pair answers the ticket transparency requirement. show system switchover reports readiness fields that must agree before an upgrade window, including GRES and NSR state per Routing Engine. Graceful restart statements for individual protocols must not coexist with NSR for those protocols, because Junos rejects the combination at commit and because the models expect opposite neighbour behaviour. NSB follows the same GRES prerequisite on switches for Layer 2 sessions. Unified ISSU or NSSU then sequences backup upgrade, switchover, and primary upgrade under these mechanisms. In the ticket, record GRES state, NSR state, NSB state where relevant, and helper expectations per protocol. Exam options swap restart, switchover, and helper roles, so name all three for each mechanism.

### Comparison

| Mechanism | Process restarts | Helpers needed |
|---|---|---|
| Graceful restart | Yes, protocol process | Yes, neighbours resend |
| GRES alone | RE switchover only | No, but no adjacency save |
| GRES plus NSR | No, both engines run rpd | No |
| GRES plus NSB | No, Layer 2 both engines | No |

:::warning Common pitfalls
- **Enabling GRES and calling adjacencies protected.** GRES alone preserves forwarding, not sessions.
- **Mixing graceful restart and NSR for one protocol.** Commit rejects it and the models conflict.
- **Upgrading without switchover readiness checks.** ISSU windows fail on unverified backup state.
- **Expecting graceful restart without helper neighbours.** Standard adjacency loss follows.
- **Forgetting NSB for Layer 2 on switches.** STP reconverges after switchover without it.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Restart with helpers; forwarding preserved.
- Use the evidence field that proves the step you changed: NSR keeps adjacencies alive on the backup RE.
- Reject options that fix the wrong layer when the output points here: NSB is NSR for Layer 2 protocols.
- Sequence observation, one change, commit, and fresh verification: Model per protocol, never mixed blindly.
:::

## Summary

- Graceful restart: Restart with helpers; forwarding preserved.
- GRES: GRES preserves forwarding state across RE switchover.
- NSR: NSR keeps adjacencies alive on the backup RE.
- NSB: NSB is NSR for Layer 2 protocols.
- Unified ISSU and NSSU: ISSU upgrades without dropping the control plane.
- Choosing mechanisms: Model per protocol, never mixed blindly.

:::predict During a planned Routing Engine switchover, show system switchover reports GRES ready but NSR not ready; BGP remains established before the operation. Does the evidence support claiming adjacency continuity after switchover?
No. GRES readiness supports forwarding and system state transfer, but the explicit NSR not-ready status leaves protocol adjacency continuity unproven. Hold the change, inspect synchronization and NSR readiness, and repeat the same status check before proceeding.
:::

```oca-lab
{
  "id": "jncis-ent-redundancy-readiness",
  "type": "branch",
  "title": "Prove control-plane readiness",
  "prompt": "A planned dual Routing Engine upgrade requires forwarding continuity and protocol adjacency continuity. Review the readiness evidence before the window.",
  "start": "evidence-first",
  "nodes": {
    "evidence-first": {
      "prompt": "show system switchover reports GRES ready and NSR not ready. Which conclusion belongs in the change record?",
      "choices": [
        {
          "label": "Declare the router fully ready because GRES covers both forwarding and protocol sessions.",
          "verdict": "avoid",
          "outcome": "The plan assumes continuity the device has not reported.",
          "explain": "NSR is still unready. A green GRES indication alone cannot establish that the backup can maintain the adjacencies."
        },
        {
          "label": "Forwarding state readiness is indicated, but adjacency continuity is not established. Defer the upgrade and investigate NSR synchronization.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "The change record identifies the routing-state gap.",
          "explain": "Forwarding readiness and replication of protocol state are separate checks. Wait for the routing state to synchronize."
        }
      ]
    },
    "resolution": {
      "prompt": "After the synchronization issue is corrected, GRES and NSR both report ready. What should the operator verify next before starting the upgrade sequence?",
      "choices": [
        {
          "label": "Enable graceful restart for every protocol without checking current NSR configuration.",
          "verdict": "avoid",
          "outcome": "The change introduces unreviewed protocol behavior.",
          "explain": "Graceful restart depends on peer support and timer behavior. Enabling it indiscriminately changes the tested design."
        },
        {
          "label": "Check platform and release compatibility plus the documented ISSU prerequisites, then capture fresh readiness output in the approved window.",
          "verdict": "best",
          "outcome": "You can decide whether this release pair supports the planned upgrade.",
          "explain": "Runtime readiness covers the current system. Check the hardware, upgrade path, and feature restrictions for the target release as well."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos administration exercise. Juniper and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```
