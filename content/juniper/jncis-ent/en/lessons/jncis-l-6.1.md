---
id: jncis-l-6.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-6.1]
lang: en
title: "IS-IS concepts: LSDB, PDUs, TLVs, adjacencies, levels, DIS and metrics"
summary: "Explain the IS-IS link-state database, PDU types, TLVs, adjacencies, Level 1 and Level 2 areas, DIS election, and metrics."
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
  - url: https://www.rfc-editor.org/rfc/rfc1195
    title: "RFC 1195, Use of OSI IS-IS for routing in TCP/IP and dual environments (IETF)"
    checked: 2026-12-10
    expect: ["IS-IS"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A provider runs IS-IS as its only IGP and a new router forms no adjacency while a Level 1 router unexpectedly routes through a Level 1 neighbour instead of its Level 2 border router. The ticket asks the engineer to explain IS-IS PDUs and TLVs, how adjacencies differ from OSPF neighbours, what Level 1, Level 2 and Level 1-2 routers do, and how the DIS and metrics shape the path.
:::

## What you need to know

### Core ideas for this ticket

**Link-state database**: Each IS-IS level maintains its own LSDB per router, built from flooded Link State PDUs. Level 1 LSDBs hold area topology, Level 2 LSDBs hold backbone topology, and Level 1-2 routers keep both. SPF runs per level over the local LSDB copy. Divergent databases at one level produce divergent paths only inside that level, which narrows troubleshooting by level first. One LSDB per level per router.

**PDU types**: IS-IS PDUs include Level 1 and Level 2 Hello PDUs for adjacency discovery, Point to Point Hello PDUs on serial links, Link State PDUs for flooding, Complete Sequence Number PDUs for database synchronisation on broadcast circuits, and Partial Sequence Number PDUs for incremental refresh. The PDU type and level together tell you which database and adjacency a packet belongs to during troubleshooting. PDU type plus level names the job.

**TLVs**: TLVs are type length value blocks inside PDUs. Neighbour TLVs list circuit neighbours, IP Reachability TLVs carry prefixes and metrics, hostname and capability TLVs carry identity and extensions, and traffic engineering TLVs carry wide metrics and TE data. A route family that does not appear usually has a missing or mismatched TLV encoding, not an SPF fault. TLVs carry the payload PDUs deliver.

### How the pieces fit together

**Adjacencies**: IS-IS adjacencies form when hellos match circuit type, level, area address, and authentication. Broadcast circuits use Hello PDUs with DIS awareness, point to point circuits use point to point hellos and can form Level 1-2 simply. Unlike OSPF, IS-IS adjacency checks are level specific, so a Level 1 adjacency can be up while Level 2 is down on the same interface. Level matching decides adjacency.

**Levels and areas**: A Level 1 area is identified by the area address portion of NETs inside it. Level 1 routers know only their area plus a default toward Level 1-2 routers. Level 2 is the backbone and requires contiguous areas. Level 1-2 routers belong to both: they summarise Level 1 prefixes into Level 2 and leak the Level 2 default into Level 1. Mixing levels on one interface without intent is a frequent fault. L1 area, L2 backbone, L1-2 border.

**DIS and metrics**: On broadcast circuits the Designated Intermediate System is elected by priority, highest wins with default 64, then system ID as tie break. The DIS originates the pseudonode LSP listing attached routers. Metrics are per TLV and per level, with narrow metrics capped at 63 in classic encoding and wide metrics using TE TLVs for larger values. SPF sums metrics along the path within the level. DIS by priority then system ID; metric sums on path.

### Reading output and choosing safely

Keep the OSPF comparison close but watch the three places IS-IS genuinely differs. First, identity: IS-IS needs a NET with an area address and system ID on the loopback, configured under the iso family, and adjacencies fail when area addresses or levels cannot match, even with perfect IP addressing. Second, vocabulary: IS-IS speaks PDUs and TLVs, where Level 1 and Level 2 Hello PDUs build adjacencies, Link State PDUs flood the LSDB, and Partial Sequence Number PDUs refresh changed fragments. TLVs carry the payload inside those PDUs, from neighbour lists and IP reachability to traffic engineering data, so a missing TLV looks like a missing route family. Third, hierarchy: Level 1 areas are like OSPF areas but Level 1 routers route toward the nearest Level 2 router by default route behaviour rather than summarising every inter area prefix, and Level 1-2 routers join both levels. Circuit type on each interface decides which hellos are sent. DIS election on broadcast circuits resembles DR election but priority and system ID decide it, and a DIS change refloods the pseudonode LSP. In the ticket, capture adjacency level, DIS, and LSDB level by level before touching metrics.

Apply the distinctions in this order. One LSDB per level per router. PDU type plus level names the job. TLVs carry the payload PDUs deliver. Level matching decides adjacency. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Address the loopback with a NET in area 49.0001, attach the transit interface to IS-IS as Level 2 only by disabling Level 1 at protocol level, make the loopback passive, then read adjacencies and the database.

```text
set interfaces lo0 unit 0 family iso address 49.0001.1920.0200.1001.00
set interfaces ge-0/0/0 unit 0 family iso
set protocols isis level 1 disable
set protocols isis interface ge-0/0/0.0
set protocols isis interface lo0.0 passive
show isis adjacency
show isis database detail
```

The NET structure matters more than its exact digits: area address 49.0001 groups this router with backbone neighbours, the system ID names the router, and the trailing 00 is the NSEL. Disabling Level 1 at the protocols isis level hierarchy restricts this router to Level 2 adjacencies, so hellos advertise only Level 2 capability on the interface. The passive loopback advertises its prefix without hellos. show isis adjacency reports level per neighbour, and show isis database detail lists LSPs per level with TLV contents. A missing adjacency with correct IP addressing usually resolves to NET area, circuit type, or level mismatch. A Level 1 router choosing a wrong exit usually resolves to which Level 1-2 router advertises the better default metric. Exam scenarios test those level decisions, not generic neighbour states.

### Comparison

| Item | Level 1 | Level 2 |
|---|---|---|
| Scope | One area | Backbone across areas |
| LSDB | Area topology | Backbone topology |
| Inter level | Default via L1-2 | Summaries from L1-2 |
| Hello circuit | L1 or L1-2 | L2 only |

:::warning Common pitfalls
- **Configuring IS-IS without a NET.** Adjacencies cannot form without area and system ID identity.
- **Leaving both levels on a backbone interface by default.** Unintended Level 1 adjacencies leak area topology.
- **Reading one LSDB as the whole protocol.** Level 1 and Level 2 databases are separate views.
- **Expecting OSPF style DR timers.** DIS election uses priority then system ID, on broadcast circuits only.
- **Debugging metrics before levels.** A route absent at Level 1 is normal, not a metric fault.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: One LSDB per level per router.
- Use the evidence field that proves the step you changed: TLVs carry the payload PDUs deliver.
- Reject options that fix the wrong layer when the output points here: Level matching decides adjacency.
- Sequence observation, one change, commit, and fresh verification: DIS by priority then system ID; metric sums on path.
:::

:::predict Two routers show a Full IS-IS adjacency at Level 2. A technician claims this proves the Level 1 area route is flooded too. Which command evidence resolves the claim?
Inspect the Level 1 adjacency and Level 1 database separately, then check the Level 1 route table. A Full Level 2 adjacency proves only Level 2 connectivity and database exchange. The separate level views determine whether the area route is present and installed; a Level 2 state alone cannot establish Level 1 reachability.
:::

## Summary

- Link-state database: One LSDB per level per router.
- PDU types: PDU type plus level names the job.
- TLVs: TLVs carry the payload PDUs deliver.
- Adjacencies: Level matching decides adjacency.
- Levels and areas: L1 area, L2 backbone, L1-2 border.
- DIS and metrics: DIS by priority then system ID; metric sums on path.
