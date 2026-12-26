---
id: encor-l-4.2
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-4.2]
lang: en
title: "Flexible NetFlow configuration and verification"
summary: "Flexible NetFlow chains exporter, record and monitor before interface application. Key fields aggregate conversations and non key fields add measurements. Active timeout splits long flows and inactive timeout expires idle ones. Cache growth with collector silence points at the exporter path. Top talker records must match the saturated interface, direction and window."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc3954.txt
    title: "RFC 3954, Cisco Systems NetFlow Services Export Version 9 (IETF)"
    checked: 2026-12-10
    expect: ["NetFlow Services Export Version 9"]
  - url: https://www.rfc-editor.org/rfc/rfc7011.txt
    title: "RFC 7011, IP Flow Information Export (IETF)"
    checked: 2026-12-10
    expect: ["IP Flow Information eXport"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A branch WAN link saturates every afternoon and the team cannot tell whether payroll traffic, backups or a misbehaving host is responsible. Traditional NetFlow captures fixed fields, yet engineers need custom keys such as VLAN, interface direction and application related values for this investigation. The team deploys Flexible NetFlow with a tailored record, active timeout settings and a collector export check. The lesson shows how to configure the monitor, attach it in the right direction and prove that flow records actually reach the collector.
:::

## What you need to know

### Flexible NetFlow separates record, monitor and exporter

Flexible NetFlow on IOS XE uses three building blocks. A flow record defines which fields are collected as keys and non keys, such as match ipv4 source, match ipv4 destination, match transport destination port, collect counter bytes and collect interface output. A flow monitor binds a record to a cache from which data is exported and attaches key behavior such as active and inactive timeouts. A flow exporter defines the collector destination, address, transport and version behavior. The configuration order is exporter, record and monitor, then cache timeout tuning, then application to an interface in the input or output direction. Exam reading questions follow that chain. A monitor without a matching record collects nothing useful. A record without an interface application sees no traffic. An exporter pointed at an unreachable collector exports into a void. Naming which block is missing is the fastest diagnosis for a silent collector

### Keys, non keys and timeouts shape the record

Key fields identify a flow aggregation, while non key fields collect values without splitting the cache entry. Matching source and destination addresses, protocols and ports as keys creates conversation level records. Collecting bytes, packets, interface and TCP flags as non keys adds measurements to each conversation. Direction matters because an input monitor on a WAN interface and an output monitor on the same interface produce different views of the same traffic. Active timeout breaks long flows into periodic records so a day long transfer appears repeatedly. Inactive timeout expires idle conversations so the cache does not fill with finished sessions. Those timers explain a common reading puzzle: a collector shows many short records for one long transfer after active timeout is shortened. Timers are policy, not faults. Candidate records on a platform can predefine common field sets, yet a custom investigation names fields explicitly so the collector schema matches the question the team is asking about afternoon saturation

### Exporter transport and collector proof

Flow export commonly uses UDP to a collector address and port, with IPFIX as the standardized successor to NetFlow version 9 in many designs. UDP export was designed for appliance tolerance of loss, so a collector gap does not prove a forwarding fault. Verification therefore checks exporter statistics, monitor cache counts and collector receipt separately. Show commands for flow exporter status, flow monitor cache and cache entries reveal whether records are created, aged out and prepared for export. A collector receiving nothing while cache entries grow points at exporter destination, routing, ACL or version mismatch. A cache that stays empty points at record definition or interface application direction. Those two symptom families separate cleanly and exam stems exploit the difference. Security policy also enters at this boundary: flow exporters should target only the approved collector, and management ACLs protect the path where platform support allows. Exporting to a test laptop during a troubleshooting exercise and forgetting the destination afterward is a recurring operational fault

### Reading flows for a saturation ticket

Conversation records answer who talks to whom, which direction, which application port patterns and how many bytes move in a window. Top talker sorting at the collector turns thousands of cache entries into a decision: a backup server, a payroll application tier or one compromised host can dominate the egress queue. Interface values in records confirm that the dominant flow actually crosses the saturated WAN interface in the output direction. Port patterns distinguish a known application port from transient high ports or scanning behavior. TCP flag collection can add connection behavior insight on supported records. The ticket closes when the identified traffic matches the timing window, the egress interface and the QoS or capacity action taken. Flexible NetFlow earns its place in this objective because fixed record designs cannot always add the VLAN, interface or custom field the investigation needs. Naming the missing field in the original record is the design lesson: records should be drawn from recurring operational questions, not copied blindly from a template for another site

## How it works in practice

The branch WAN monitor uses a custom record with addresses, ports, interface and byte counters. The IOS XE fragments define the exporter, the record and the monitor, then attach the monitor outbound on the saturating interface.

```text
BR1(config)# flow exporter EXP-COLLECTOR
BR1(config-flow-exporter)# destination 10.90.0.25
BR1(config-flow-exporter)# transport udp 2055
BR1(config)# flow record REC-WAN
BR1(config-flow-record)# match ipv4 source address
BR1(config-flow-record)# match ipv4 destination address
BR1(config-flow-record)# match transport destination-port
BR1(config-flow-record)# collect counter bytes long
BR1(config-flow-record)# collect interface output
BR1(config)# flow monitor MON-WAN
BR1(config-flow-monitor)# exporter EXP-COLLECTOR
BR1(config-flow-monitor)# cache timeout active 60
BR1(config-flow-monitor)# cache timeout inactive 15
BR1(config)# interface GigabitEthernet0/0
BR1(config-if)# ip flow monitor MON-WAN input
BR1# show flow monitor MON-WAN cache
Cache type: Normal  Size: 2048  Current entries: 613
```

The cache count proves the first half of the chain. Records are being created on the branch interface with the custom fields the investigation requested. The collector check then proves the second half: export statistics increment and the collector receives conversation records ordered by bytes. Sorting those records during the afternoon window shows the backup server export dominating the WAN egress while payroll sessions remain small. The saturation mechanism is therefore asynchronous bulk traffic competing with interactive flows, and the corrective action discussion moves toward QoS treatment or backup scheduling with evidence attached.

The team leaves the monitor in place with a documented purpose and retention expectation. Active timeout of sixty seconds keeps long transfers visible as repeated records, and inactive timeout prevents stale conversations from filling the cache. The exporter destination is recorded in the ticket so the next engineer does not treat collector traffic as an anomaly. That documented end state turns a troubleshooting monitor into an operational monitoring design, which is the maturity step Flexible NetFlow configuration questions are testing.

### Comparison

| Block | Job in the chain | Silent failure symptom |
| --- | --- | --- |
| Flow exporter | Send records to a collector address and port | Cache grows, collector receives nothing |
| Flow record | Choose key and non key fields collected | Records exist but lack the needed field |
| Flow monitor | Bind record, cache and exporter with timeouts | No entries on the monitored interface |
| Interface application | Select monitored interface and direction | Other direction shows traffic, this cache empty |

:::warning Common pitfalls
- Creating a record and exporter but never applying the monitor to the WAN interface.
- Monitoring the input direction and concluding that egress saturation traffic is absent.
- Checking only the collector when local cache entries would have isolated the exporter fault.
- Setting active timeout so long that a day long transfer looks like one silent flow.
- Exporting production flow records to a temporary troubleshooting host and forgetting to remove it.
:::

:::exam-lens Exam focus
- Order exporter, record and monitor construction, then interface application and direction.
- Separate key fields, non key fields, active timeout and inactive timeout effects.
- Verify cache creation locally and collector receipt remotely as separate proofs.
- Name a missing chain block from the symptom family a stem describes.
:::

:::predict The collector dashboard shows no new records for the branch uplink, but the local flow monitor cache contains active entries. Which chain element should be investigated first?
Inspect exporter destination, export statistics, reachability and collector protocol compatibility. A populated cache proves the record and interface monitor are seeing traffic; it shifts the leading explanation to export delivery rather than flow creation.
:::

## Summary

- Flexible NetFlow chains exporter, record and monitor before interface application.
- Key fields aggregate conversations and non key fields add measurements.
- Active timeout splits long flows and inactive timeout expires idle ones.
- Cache growth with collector silence points at the exporter path.
- Top talker records must match the saturated interface, direction and window.
