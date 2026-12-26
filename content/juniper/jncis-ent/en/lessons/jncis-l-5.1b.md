---
id: jncis-l-5.1b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-5.1]
lang: en
title: "OSPF areas, router types, LSA types and stub behaviour"
summary: "Compare OSPF area types and router roles, the main LSA types, and how stub and NSSA areas change flooding and summarisation."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/ospf/topics/topic-map/configuring-ospf-areas.html
    title: "Configuring OSPF Areas (Juniper Networks)"
    checked: 2026-12-10
    expect: ["OSPF Areas"]
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-12-10
    expect: ["OSPF Version 2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A growing campus runs one flat OSPF area and reconvergence is slow after every access change, while a branch must not receive thousands of external routes from headquarters. The engineer must explain area types, internal, backbone, ASBR and boundary router roles, the LSA types each area carries, and which stub option fits the branch without breaking its default route.
:::

## What you need to know

### Core ideas for this ticket

**Areas and the backbone**: An OSPF area is a set of contiguous networks and routers sharing one LSDB per area. Area 0 is the backbone; every other area must connect to it directly or through a virtual link, and inter area traffic transits the backbone. Areas limit flooding scope and SPF size, at the cost of ABRs summarising between areas. Non contiguous designs fail silently in route terms: areas separated from area 0 exchange nothing. Backbone area 0 connects all areas.

**Router types**: Internal routers have all interfaces in one area. Area border routers connect areas and summarise between them. Backbone routers sit in area 0. Autonomous system boundary routers redistribute routes from other protocols into OSPF. One physical router can hold several roles at once, and the role follows its interfaces and redistribution, not its hostname. Roles follow interfaces and redistribution.

**LSA types in Junos study**: Type 1 router LSAs list a router links inside its area. Type 2 network LSAs list transit networks and attached routers, originated by the DR. Type 3 summary LSAs carry inter area prefixes from ABRs. Type 4 ASBR summary LSAs locate ASBRs for other areas. Type 5 external LSAs carry redistributed routes area wide in normal areas. Type 7 external LSAs are the NSSA form of external routes. Type numbers name origin and scope.

### How the pieces fit together

**Normal, stub and NSSA areas**: A normal area floods all types including external type 5. A stub area blocks type 5 at the ABR and advertises a default summary instead. An NSSA blocks type 5 but accepts type 7 from an internal ASBR and translates it at the border. A totally stubby area also blocks type 3 summaries present in Junos stub options. The branch exit count decides the fit: one exit suits stub, an internal redistribution source suits NSSA. Stub stops externals; NSSA translates its own.

**Summarisation points**: ABRs summarise by default when creating type 3 LSAs, using area range statements to aggregate prefixes inside an area. ASBRs and redistribution policies shape external advertisements. Summaries hide topology detail from neighbouring areas and shrink updates, but a coarse summary can attract traffic with no specific route behind it. Summarise at the ABR for area prefixes and at redistribution for external prefixes. Summarise at borders, not in the core.

**Virtual links and contiguity**: A virtual link carries area 0 adjacency across a transit area to connect a separated area to the backbone. It is a repair for contiguity, not a design preference, and it makes the transit area part of the backbone path. Both endpoints must agree on area and authentication, and the link uses the transit area LSDB for its adjacency. Permanent virtual links usually hide a cabling or addressing error. Virtual links repair contiguity at a cost.

### Reading output and choosing safely

Areas are flooding boundaries first and summarisation tools second, and confusing the two roles causes most design errors. Protocol packets never cross an area boundary; instead, area border routers summarise intra area LSAs into summary LSAs for the neighbouring area, and external routes enter through autonomous system boundary routers as type 5 or type 7 LSAs. A stub area stops type 5 flooding at its border router and relies on a summary default, which suits a single exit branch. An NSSA also stops type 5 but permits an ASBR inside the area to inject redistributed routes as type 7, later translated to type 5 at the border. Totally stubby areas go further and stop summary LSAs as well, leaving only the default. Router roles follow interfaces, not intent: a router with interfaces in multiple areas is an ABR, the backbone is area 0 and must stay contiguous, and a router redistributing other protocols is an ASBR. In the ticket, draw the area map with ABRs, ASBRs, and the stub boundary, then list which LSA types cross each border. Exam options test exactly that crossing list.

Apply the distinctions in this order. Backbone area 0 connects all areas. Roles follow interfaces and redistribution. Type numbers name origin and scope. Stub stops externals; NSSA translates its own. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Attach one interface to the backbone, make area 0.0.0.2 a stub area with a summarised range, then read the database and OSPF routes to see which LSA types remain.

```text
set protocols ospf area 0.0.0.0 interface ge-0/0/0.0
set protocols ospf area 0.0.0.2 stub
set protocols ospf area 0.0.0.2 interface ge-0/0/1.0
set protocols ospf area 0.0.0.2 area-range 192.0.2.0/24 advertise
show ospf database
show route protocol ospf
```

The backbone interface joins area 0, which makes this router an ABR once the stub area interface is added. The stub statement blocks type 5 external LSAs at this border and relies on the ABR summary default for off area destinations, which is the branch design in the ticket. The area-range statement summarises the branch prefixes into the backbone as a type 3 summary, hiding internal detail. show ospf database then proves the design: type 5 LSAs absent inside the stub, type 3 summaries present toward the backbone, type 1 and type 2 unchanged inside the area. show route protocol ospf separates intra area, inter area, and external routes by their OSPF route type tags. In the ticket, list LSA types per area before and after. Exam scenarios show a database with unwanted type 5 LSAs and expect stub or NSSA, based on whether an internal ASBR must inject routes.

### Comparison

| Area kind | External LSAs | Default provided |
|---|---|---|
| Normal | Type 5 flooded | From ASBRs |
| Stub | Type 5 blocked at ABR | Summary default from ABR |
| NSSA | Type 7 accepted and translated | Type 7 to type 5 at ABR |
| Totally stubby | Type 5 and type 3 blocked | Default only |

:::warning Common pitfalls
- **Running a flat area for a large campus.** Every change floods everywhere and SPF scope grows without bound.
- **Disconnecting an area from area 0.** No virtual link or backbone path means no inter area routes.
- **Making a stub area the only exit for a multi exit site.** The summary default then strands traffic.
- **Using NSSA without an internal ASBR need.** Plain stub is simpler and smaller.
- **Summarising so coarsely that black holes form.** The summary attracts traffic nothing specific can deliver.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Backbone area 0 connects all areas.
- Use the evidence field that proves the step you changed: Type numbers name origin and scope.
- Reject options that fix the wrong layer when the output points here: Stub stops externals; NSSA translates its own.
- Sequence observation, one change, commit, and fresh verification: Virtual links repair contiguity at a cost.
:::

:::predict The link is physically up and both endpoints have IPv4 addresses, but show ospf neighbor has no entry after a change. The interface is assigned to area 0.0.0.1 on one router and 0.0.0.2 on the other. What is the first correction to investigate?
Compare and correct the intended OSPF area assignment on the two ends of the link, then verify that compatible Hellos produce a neighbour. The physical link and IP addresses establish transport reachability, but they do not establish OSPF neighbour eligibility. Do not start by tuning DR priority: election happens only after compatible Hello parameters identify a neighbour.
:::

## Summary

- Areas and the backbone: Backbone area 0 connects all areas.
- Router types: Roles follow interfaces and redistribution.
- LSA types in Junos study: Type numbers name origin and scope.
- Normal, stub and NSSA areas: Stub stops externals; NSSA translates its own.
- Summarisation points: Summarise at borders, not in the core.
- Virtual links and contiguity: Virtual links repair contiguity at a cost.
