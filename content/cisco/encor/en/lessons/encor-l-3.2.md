---
id: encor-l-3.2
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-3.2]
lang: en
title: "Layer 3 routing choices: comparing EIGRP and OSPF in an enterprise"
summary: "OSPF routers share a link state database inside areas and run SPF locally. EIGRP DUAL tracks successors and feasible successors by distance values. Feasibility allows instant backup without a query when conditions hold. OSPF summarization concentrates at area borders and EIGRP at chosen boundaries. Administrative distance can decide a cross protocol route selection."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7868.txt
    title: "RFC 7868, Cisco EIGRP (IETF)"
    checked: 2026-12-10
    expect: ["Enhanced Interior Gateway Routing Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc2328.txt
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-12-10
    expect: ["OSPF Version 2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A manufacturing group operates one company wide routing protocol today and is evaluating whether to standardize on EIGRP everywhere or move the largest plant to OSPF. The operations lead asks for a fair comparison: convergence behavior, address family support, summarization control, scaling boundaries and operational familiarity. The design board needs a recommendation based on protocol mechanics rather than personal preference, and the lesson must give students a reliable way to answer compare questions without memorizing slogans.
:::

## What you need to know

### OSPF builds a link state database

OSPF is a link state interior gateway protocol. Routers flood link state advertisements describing neighbors, networks and costs, and every router in an area builds the same topology database and runs the shortest path calculation independently. Areas bound flooding scope: intra area routes stay inside an area, inter area routes cross through area border routers using summary advertisements and external routes enter from redistribution or other address families. That structure gives OSPF predictable scaling methods for large networks: hierarchy through areas, summarization at area borders and stub options for leaf areas. The cost is database size and operational discipline. A router that misses an area design rule can receive unexpected routes or fail adjacency checks over area ID, timers, authentication or network type. The exam expects students to connect an OSPF symptom to one of those structural facts. Hello and dead timer mismatches prevent adjacency. Area ID mismatch on a point to point link prevents adjacency. A missing route can mean the prefix lives in another area and only a summary should cross. Those are link state consequences, and they make OSPF answers recognizable in stems that mention areas, LSAs or SPF calculation

### EIGRP uses DUAL and feasibility

EIGRP is an advanced distance vector protocol built around the Diffusing Update Algorithm, DUAL. Each router tracks successors, which are feasible next hops with the lowest metric, and feasible successors, which are backup next hops that satisfy the feasibility condition. A reported distance from a neighbor must be less than the current feasible distance for instant backup switchover without a network wide query. When no feasible successor exists, the router enters an active state and queries neighbors for an alternate path. That mechanism gives fast local convergence in many failures and explains exam vocabulary such as successor, feasible successor, reported distance and feasible distance. Classic EIGRP used autonomous system numbers and wide metrics based on bandwidth and delay, with K values normally left at defaults. Modern IOS XE supports named mode and address families for IPv4 and IPv6. Summarization in EIGRP can occur on interfaces at any logical boundary, which differs from OSPF summarization that concentrates at area borders. The exam trap is to treat EIGRP as a simple distance vector that always queries during failure. Feasibility is the point: a feasible successor makes the failure a local switch rather than a query event

### Comparison dimensions that matter

A fair comparison uses dimensions an operator can observe. Scope: OSPF scales through areas, EIGRP scales through autonomous system design and summarization boundaries. Convergence: OSPF recalculates shortest paths after database changes, EIGRP uses DUAL feasibility for instant backup when available. Control: OSPF area structure is visible in addressing and LSA scope, EIGRP query scope can grow if summarization boundaries are poorly placed. Address families: both support IPv4 and IPv6 in modern implementations, OSPFv3 for IPv6 and EIGRP address families. Vendor history: OSPF is an open standard, while EIGRP was Cisco proprietary for many years and was later documented as an informational RFC. That history explains scenario hints: a multivendor core often points toward OSPF, a Cisco only campus often points toward EIGRP, and a question about open standards points toward OSPF vocabulary. Neither protocol wins every dimension. Large routed domains with strict hierarchy favor OSPF areas. Networks that value simple summarization at arbitrary boundaries and DUAL backup behavior often favor EIGRP. Exam stems usually include one decisive dimension. The answer follows that dimension rather than a global favorite protocol

### Metrics, defaults and reading output

OSPF cost derives primarily from interface bandwidth, calculated as a reference bandwidth divided by interface bandwidth. Changing a reference bandwidth across a domain can alter path choices everywhere, which is why exam output questions compare cost values after a reference change. EIGRP metric derives from bandwidth, delay and reliability factors controlled by K values, with the slowest bandwidth along the path dominating the calculation. Reading show output therefore means matching the protocol vocabulary: OSPF neighbor state Full, area IDs, costs and LSA types on one side; EIGRP successor, feasible distance and reported distance on the other. Administrative distances also enter compare questions when routes from both protocols compete. OSPF internal routes carry a lower default administrative distance than EIGRP internal routes on Cisco platforms, while EIGRP external routes sit higher. Those defaults are platform conventions students are expected to know for Cisco exams. A route selection stem might therefore choose OSPF for identical prefixes from both protocols, even when the EIGRP path looks attractive in a metric comparison. Keeping metric, administrative distance and protocol mechanism in separate mental columns prevents that selection error

## How it works in practice

The largest plant runs OSPF areas while a smaller satellite uses EIGRP. The outputs below show the vocabulary difference an engineer uses during a route selection review at the redistribution boundary.

```text
PLANT1# show ip ospf neighbor
Neighbor ID Pri State Dead Time Address Interface
10.255.1.2 1 Full/DR 00:00:32 10.10.10.2 Gi1/0/1
PLANT1# show ip route 10.44.0.0
Routing entry for 10.44.0.0/24
  Known via "ospf 10", distance 110
  * 10.10.10.2, via GigabitEthernet1/0/1
SAT1# show ip eigrp neighbors
H  Address Interface Hold Uptime SRTT
0 10.20.10.2 Gi1/0/1 10 00:12:44 12
SAT1# show ip eigrp topology 10.44.0.0/24
P 10.44.0.0/24, 1 successors, FD is 28160
  via 10.20.10.2 (28160/25600), GigabitEthernet1/0/1
```

The output contrast is immediate. OSPF evidence centers on neighbor state and route source, while EIGRP evidence centers on successor selection with feasible distance 28160 and reported distance 25600. A student who reads those numbers structurally can state the backup condition: a feasible successor must advertise a reported distance below the feasible distance. The OSPF line gives no successor vocabulary because the database and calculation model do not use DUAL terms. Exam options that mix the vocabularies, such as an OSPF feasible successor claim, fail on mechanism grounds before any number is checked.

The design board uses the same contrast for policy. The plant keeps OSPF because its area hierarchy already bounds the database across four buildings. The satellite keeps EIGRP because its summaries at the branch boundary limit query scope and its team operates Cisco equipment only. Redistribution between the domains is limited to summarized prefixes with route maps, because the board does not want either protocol to inherit the full internal detail of the other. That compromise follows from the comparison dimensions rather than from protocol loyalty, which is the professional conclusion the objective expects.

### Comparison

| Dimension | OSPF pattern | EIGRP pattern |
| --- | --- | --- |
| Core mechanism | Link state database and SPF calculation | DUAL with successor and feasible successor |
| Scaling boundary | Areas and area border summarization | Summarization at chosen interface boundaries |
| Backup path | Recalculate after database change | Feasible successor can switch instantly |
| Exam vocabulary | LSA, area ID, cost, Full adjacency | Reported distance, feasible distance, successor |

:::warning Common pitfalls
- Calling an OSPF backup path a feasible successor, which imports DUAL vocabulary into a link state protocol.
- Assuming EIGRP always queries during failure and ignoring feasibility condition checks.
- Changing OSPF reference bandwidth on one router and expecting local path effects only.
- Summarizing EIGRP inside a query region so broadly that DUAL queries scope across the enterprise.
- Choosing a route by metric alone while administrative distance decides between protocols.
:::

:::exam-lens Exam focus
- Compare OSPF link state areas with EIGRP DUAL feasibility in vocabulary and behavior.
- Read neighbor and topology output for each protocol and name the backup mechanism.
- Use administrative distance when OSPF and EIGRP routes compete for one prefix.
- Match scale, hierarchy or vendor hints to the protocol pattern a stem describes.
:::

:::predict An OSPF neighbor stays in ExStart after a link migration. Both routers can ping each other, and the adjacency is stable at other sites. What evidence should guide the first configuration comparison?
Compare the two interfaces for MTU and OSPF network and area parameters, then inspect the database description exchange. Successful ping proves basic reachability but not compatible database exchange; an MTU mismatch is a leading explanation for this state.
:::

```oca-lab
{
  "id": "encor32-ospf-adjacency",
  "type": "branch",
  "title": "OSPF adjacency evidence decision",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Two wired neighbors exchange small pings but stall during OSPF database exchange. The interface MTUs differ. What should change first?",
      "choices": [
        {
          "label": "Match the documented interface MTU after validating both ends and retest adjacency.",
          "outcome": "The two interfaces have different MTU values and database description exchange stalls.",
          "verdict": "best",
          "explain": "Align the intended MTU under change control and verify the neighbor reaches Full.",
          "next": "step2"
        },
        {
          "label": "Raise transmit power because ping succeeds.",
          "outcome": "The database exchange still encounters different packet size limits.",
          "verdict": "avoid",
          "explain": "Transmit power does not reconcile the MTU values advertised by OSPF neighbors."
        }
      ]
    },
    "step2": {
      "prompt": "The MTUs now match. Another adjacency on the same site still fails after a template change. What should the engineer compare?",
      "choices": [
        {
          "label": "Compare area and network type on the two ends of this adjacency.",
          "outcome": "Both ends share the area, but their network types differ.",
          "verdict": "best",
          "explain": "Correct the unintended interface setting and observe this neighbor without disrupting unrelated adjacencies."
        },
        {
          "label": "Clear all routing processes across the site immediately.",
          "outcome": "Healthy adjacencies also have to form again.",
          "verdict": "avoid",
          "explain": "A site-wide reset interrupts working routes and leaves any template mismatch in place."
        }
      ]
    }
  }
}
```

## Summary

- OSPF routers share a link state database inside areas and run SPF locally.
- EIGRP DUAL tracks successors and feasible successors by distance values.
- Feasibility allows instant backup without a query when conditions hold.
- OSPF summarization concentrates at area borders and EIGRP at chosen boundaries.
- Administrative distance can decide a cross protocol route selection.
