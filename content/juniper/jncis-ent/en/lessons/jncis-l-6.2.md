---
id: jncis-l-6.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-6.2]
lang: en
title: "Configuring, monitoring and troubleshooting IS-IS"
summary: "Configure IS-IS levels and interfaces in Junos, apply routing policy, and troubleshoot adjacencies, databases and routes level by level."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/is-is/topics/concept/isis-configuring-understanding.html
    title: "Understanding IS-IS Configuration (Juniper Networks)"
    checked: 2026-12-10
    expect: ["IS-IS"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/is-is/topics/example/isis-multi-level.html
    title: "Example: Configuring a Multi-Level IS-IS Topology (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Level 1"]
  - url: https://www.rfc-editor.org/rfc/rfc5305
    title: "RFC 5305, IS-IS Extensions for Traffic Engineering (IETF)"
    checked: 2026-12-10
    expect: ["IS-IS"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A provider migration moves two routers from OSPF to IS-IS and one new router reaches Level 2 neighbours but its Level 1 area stays empty, while redistributed static routes appear with unexpected metrics. The engineer must configure levels per interface, verify adjacencies and databases per level, and apply export policy for redistributed routes without flooding the backbone.
:::

## What you need to know

### Core ideas for this ticket

**Interface and level configuration**: IS-IS enables per logical interface under protocols isis interface, with level disable, circuit type, metric, and passive options. The iso family address on the loopback supplies the NET. Disabling a level at protocol level or interface level shapes hellos and adjacency levels. The same physical interface can carry Level 1 and Level 2, which is the Level 1-2 pattern, only when the design intends a border router. Level per interface is the design statement.

**Adjacency verification**: show isis adjacency lists neighbour system ID, interface, level, and state. Up at Level 2 with Down at Level 1 means hellos match at one level only, pointing at level disable or area mismatch. DIS identity per broadcast circuit appears in interface detail. Authentication mismatches stop hellos at both levels and present as no adjacency at all. Level in the output narrows the fault.

**Database verification**: show isis database displays LSPs with level, sequence, age, and TLV contents. Level 1 fragments show area topology, Level 2 fragments show backbone topology, and pseudonode LSPs list broadcast attachments. Comparing databases between Level 1-2 routers separates summarisation faults from flooding faults. A prefix in the LSDB with no installed route points at policy or level routing rules. Database per level is the flooding proof.

### How the pieces fit together

**Route and metric checks**: show route protocol isis displays installed IS-IS routes with level and metric. Wide metrics from TE TLVs avoid the classic 63 cap, so mixed narrow and wide configurations produce inconsistent sums. Redistributed routes take metrics from export policy terms. A route present at Level 1 but absent at Level 2 is usually summarisation or leaking policy at the border, not SPF. Metric plus level tags the installed route.

**Routing policy application**: Export policy under protocols isis controls redistributed routes into each level, and import policy and level leaking statements control what Level 1-2 routers pass between levels. Terms match protocol, prefix, and level, then set metric or accept. Overly broad export floods static routes backbone wide, which the ticket must prevent with restrictive terms. Policy gates redistribution per level.

**Troubleshooting order**: The stable order is NET, interface family iso, levels and circuit type, adjacency per level, database per level, route per level, then forwarding. Each step is read only and names the next suspect. Traceoptions under protocols isis log hello and LSP events during a window for intermittent adjacencies. Skipping to metrics before levels wastes the window on a healthy SPF. NET to forwarding, level by level.

### Reading output and choosing safely

Work IS-IS troubleshooting level by level and family by family, because both dimensions hide faults from each other. Start with identity: NET present on the loopback iso address, system IDs unique, area addresses matching inside each Level 1 area. Then circuit type: broadcast interfaces send Level 1 and Level 2 hellos by default, point to point behaviour and level disable statements change what is advertised, and passive interfaces advertise prefixes without adjacencies. Then adjacency: show isis adjacency names level and state per neighbour, and a Level 2 only adjacency beside an empty Level 1 database is a configuration result, not a flood fault. Then database: show isis database per level exposes LSP fragments and TLV reachability, separating missing prefixes from missing adjacencies. Policy comes last for redistributed routes, where export terms and metric assignment decide what enters each level. Record NET, levels per interface, adjacency level, and one LSP per level in the ticket. Exam options plant a level mismatch or a missing NET and expect that ordered read to find it before any metric debate.

Apply the distinctions in this order. Level per interface is the design statement. Level in the output narrows the fault. Database per level is the flooding proof. Metric plus level tags the installed route. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Configure the NET and iso family, enable IS-IS on the transit interface with metric 10, make the loopback passive, and export static routes through a restrictive policy, then read adjacencies and databases.

```text
set interfaces lo0 unit 0 family iso address 49.0001.1920.0200.1001.00
set interfaces ge-0/0/0 unit 0 family iso
set protocols isis interface ge-0/0/0.0 metric 10
set protocols isis interface lo0.0 passive
set policy-options policy-statement export-static term statics from protocol static
set policy-options policy-statement export-static term statics then accept
set protocols isis export export-static
show isis adjacency
show isis database
```

The metric statement sets the Level 1 and Level 2 circuit metric for prefixes advertised through ge-0/0/0, and SPF sums it with neighbour metrics along each path. The passive loopback contributes its prefix to the LSDB without hellos. The export policy admits only protocol static routes, so redistributed prefixes enter IS-IS as external reachability with policy assigned metrics rather than flooding every route type. Verification reads adjacency level first: both levels up on a border interface, Level 2 only on a backbone interface. Database reads then confirm LSP fragments at the intended levels, and route reads confirm level tags and metrics. If Level 1 stays empty while Level 2 is full, the level disable or area address is the fault, and no metric change will fill it. Exam scenarios reward that level first order.

### Comparison

| Check | Command | Healthy sign |
|---|---|---|
| Identity | show configuration interfaces lo0 | NET under family iso |
| Adjacency | show isis adjacency | Up at intended level |
| Database | show isis database | LSPs at both levels as designed |
| Route | show route protocol isis | Level and metric as expected |

:::warning Common pitfalls
- **Leaving the default levels on every interface.** Backbone links then form unintended Level 1 adjacencies.
- **Reusing a system ID.** Duplicate IDs corrupt LSP identity across the level.
- **Exporting all protocols by default term.** Static and other routes flood without a restrictive match.
- **Comparing databases across levels as one view.** L1 and L2 LSDBs are separate by design.
- **Tuning metrics for a missing adjacency.** Identity and level faults must clear first.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Level per interface is the design statement.
- Use the evidence field that proves the step you changed: Database per level is the flooding proof.
- Reject options that fix the wrong layer when the output points here: Metric plus level tags the installed route.
- Sequence observation, one change, commit, and fresh verification: NET to forwarding, level by level.
:::

:::predict The Level 2 database contains the expected LSP and prefix, but show route protocol isis has no installed route. The adjacency is Up. Which layer is the leading next check?
Check route selection and policy for the prefix, including whether the route is eligible at this level and whether a competing route wins. An Up adjacency and an LSP show that control-plane exchange succeeded. They do not prove installation. Changing circuit metric before reading the inactive-route reason risks changing path preference without addressing a policy or eligibility block.
:::

```oca-lab
{
  "type": "branch",
  "id": "jncis-ent-6-2-isis-level-route-check",
  "title": "Separate IS-IS flooding from route installation",
  "prompt": "Use level-specific adjacency, database, and route evidence to isolate the failed dependency.",
  "start": "level",
  "nodes": {
    "level": {
      "prompt": "A new border router is Up with a neighbor at Level 2. The requested area prefix is absent from its Level 1 database. What should the operator inspect next?",
      "choices": [
        {
          "label": "Check the Level 1 adjacency, interface level configuration, and Level 1 database on the intended area link.",
          "next": "policy",
          "verdict": "best",
          "outcome": "The check follows the missing prefix to its own IS-IS level",
          "explain": "Level 2 Up proves backbone exchange only. The absent Level 1 prefix calls for Level 1 interface and database evidence before any policy or metric conclusion."
        },
        {
          "label": "Increase the Level 2 metric until the area prefix becomes preferred.",
          "verdict": "avoid",
          "outcome": "A path metric change cannot create missing Level 1 flooding evidence",
          "explain": "The prefix is absent from the Level 1 database, so route preference is premature. Verify the intended Level 1 adjacency and flooding first."
        }
      ]
    },
    "policy": {
      "prompt": "The prefix is now present in the Level 1 database, but the route table marks it inactive because another protocol has a preferred route. What is the safe next step?",
      "choices": [
        {
          "label": "Review the inactive reason and intended route preference with the change owner, then verify route selection and forwarding after approval.",
          "verdict": "best",
          "outcome": "The remaining issue is treated as route selection",
          "explain": "The database now proves the prefix was flooded at Level 1. The inactive reason points to competition at installation, so preserve the evidence and handle preference under the approved routing design."
        },
        {
          "label": "Disable the interface circuit level and re-enable it to rebuild the whole IS-IS database.",
          "verdict": "avoid",
          "outcome": "A disruptive adjacency reset does not address the competing route",
          "explain": "The prefix is already present in the correct database. Resetting the level would interrupt a functioning adjacency while leaving route preference unchanged."
        }
      ]
    }
  }
}
```

## Summary

- Interface and level configuration: Level per interface is the design statement.
- Adjacency verification: Level in the output narrows the fault.
- Database verification: Database per level is the flooding proof.
- Route and metric checks: Metric plus level tags the installed route.
- Routing policy application: Policy gates redistribution per level.
- Troubleshooting order: NET to forwarding, level by level.
