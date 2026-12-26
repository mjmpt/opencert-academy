---
id: encor-l-4.1b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-4.1]
lang: en
title: "Conditional debugs and safe evidence collection on production devices"
summary: "Conditional debugs limit internal evidence to one peer, interface or flow. Hypothesis first filtering protects production processors during collection. Syslog, SNMP and captures often answer before a debug is justified. Every debug plan needs a recorded stop command and closeout check. Ticket evidence includes filter, window, finding line and undebug proof."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc5424.txt
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Syslog Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc3411.txt
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks (IETF)"
    checked: 2026-12-10
    expect: ["Simple Network Management Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc2330.txt
    title: "RFC 2330, Framework for IP Performance Metrics (IETF)"
    checked: 2026-12-10
    expect: ["Framework for IP Performance Metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A core router intermittently resets an OSPF adjacency for thirty seconds at unpredictable times. Normal logs show the neighbor going down and up, routing tables reconverge and users notice a brief application stall. The engineer needs packet and protocol detail without flooding the control plane with an unrestricted debug. The change plan uses conditional debugs tied to an access list and a specific neighbor, time boxed collection and a rollback note for every debug command.
:::

## What you need to know

### Unconditional debugs can become the outage

Debug commands ask a device to emit detailed internal events for a protocol or feature. On a busy production router an unrestricted debug for routing, packets or spanning tree can consume processor resources, flood console and logging buffers and slow the very control plane under investigation. The classic exam rule is that debugs belong in a maintenance window with a clear stop procedure. Conditional debugs reduce scope by attaching a filter: an access list for packet headings, an interface, a neighbor address or a VRF condition supported by the platform. The objective expects students to distinguish broad commands such as debug ip packet from targeted captures for one neighbor exchange. The production habit follows the same logic. State the event to prove, choose the narrowest debug that can prove it, set a collection period and disable the debug by name afterward. A debug that remains enabled after the incident becomes tomorrow incident cause. Operators therefore record the exact no debug command in the change plan before the first debug is typed

### Conditional filters tie evidence to a hypothesis

A useful conditional debug starts as a hypothesis sentence: adjacency resets correlate with packets from this neighbor on this interface during this window. The filter then selects only evidence capable of confirming or rejecting that sentence. For routing protocols, neighbor targeted debug output shows hello, update and acknowledgment events for one adjacency instead of every adjacency in the domain. For packet symptoms, an access list matched by a debug condition limits packet headings to the suspect flow. Platform syntax varies by feature, yet the stable IOS XE pattern uses debug commands with interface or neighbor arguments and routing protocol debug options for the specific process. Verification that the filter is active comes from the debug output itself: events outside the filter should be absent. If output floods despite the filter, the first action is to stop the debug and narrow the condition further or use a packet capture feature. That reaction protects the device and preserves the hypothesis for the next attempt

### Syslog, SNMP and captures complement debugs

Debugs show internal protocol reasoning. Syslog shows summarized events with timestamps for correlation across devices. SNMP counters show rates and error growth over polling intervals. Packet capture features such as embedded packet capture or SPAN collection show wire evidence at a point in the path. Mature troubleshooting selects the lightest tool that answers the current question. Timeline questions start with syslog. Rate questions start with SNMP or interface counters. Wire format questions start with a capture. Internal state questions justify a conditional debug. Exam stems embed that selection by giving one output type and asking for the next correct tool. A stem that supplies neighbor down syslog lines and asks for hello mismatch evidence expects a targeted routing debug. A stem that supplies counter growth expects SNMP polling interpretation, not a packet debug. A stem that supplies frame contents expects capture analysis. Matching tool scope to question scope is faster and safer than escalating to the broadest output available

### Time boxing and rollback are part of the technique

Every production debug plan needs four administrative elements. A start time tied to the expected event window. A stop command list written in advance, including debug all risk acknowledgement where platform rules require care. A buffer protection step, such as logging buffered size review or console discipline, so evidence is not overwritten by routine messages. A rollback statement that removes filters and debugs even when the event does not recur during collection. The exam may compress those elements into one correct option that mentions conditional debug with an access list. The professional form is longer because production devices punish forgotten output processes. After collection, the investigator exports or copies relevant lines into the ticket with timestamps, then disables debugs and confirms processor utilization returns to baseline. That closing check proves the diagnostic action itself did not become a second incident. Teaching that closeout step separates operators who can run a debug from engineers who can run a debug safely

## How it works in practice

The OSPF reset correlates with one neighbor on the core link. The plan applies a neighbor targeted debug for a fifteen minute window, watches processor load and captures only adjacency events for that peer.

```text
CORE1# show logging | include OSPF
14:02:11 %OSPF-5-ADJCHG: Adjacency changed state to Down with 10.255.1.2
14:03:48 %OSPF-5-ADJCHG: Adjacency changed state to Full with 10.255.1.2
CORE1# debug ip ospf neighbor 10.255.1.2
OSPF neighbor events for 10.255.1.2 enabled
CORE1# show processes cpu | include Five
CPU utilization for five seconds: 18 percent
14:05:02 OSPF: Rcv pkt from 10.255.1.2, Gi1/0/1, Dead timer mismatch
CORE1# undebug ip ospf neighbor 10.255.1.2
All possible neighbor debugs for 10.255.1.2 disabled
```

The targeted output answers the hypothesis directly. The syslog timeline brackets the adjacency loss, and the conditional debug captures a dead timer mismatch event for the suspect neighbor without flooding events from other adjacencies. Processor utilization stays low during collection, which confirms that the filter scope was appropriate for production. The engineer then checks the neighbor configuration on the remote side and finds a timer change from a recent template push, closes the debug by the recorded command and verifies that no debug output continues.

The ticket closes with the administrative evidence included. It lists the debug command issued, the filter used, the collection window, the mismatch line and the undebug confirmation. That completeness matters because the next intermittent OSPF event might involve a different neighbor and a different cause. A future operator can repeat the safe method instead of inheriting either a forgotten debug or a vague memory that debugs were run. The lesson objective is satisfied by the method as much as by the timer answer.

### Comparison

| Diagnostic tool | Best first question | Safety condition |
| --- | --- | --- |
| Conditional debug | What internal event just occurred for this peer | Narrow filter, time box and recorded undebug |
| Syslog review | What events align on one timeline | Synchronized clocks and adequate buffer |
| SNMP polling | Are counters growing during the symptom window | Management reachability to the collector |
| Packet capture | What frames actually crossed this point | Authorized capture point and limited duration |

:::warning Common pitfalls
- Enabling debug ip packet on a busy core router without a filter or stop plan.
- Leaving a debug active after the window and causing a later processor incident.
- Filtering so narrowly that the evidence cannot confirm or reject the hypothesis.
- Using a broad protocol debug when syslog already answers a timeline question.
- Forgetting to verify processor utilization and debug state after collection ends.
:::

:::exam-lens Exam focus
- Choose conditional neighbor or ACL filtered debugs over unrestricted packet debugs.
- Match the diagnostic tool scope to timeline, counter, wire or internal state questions.
- State time boxing, buffer awareness and explicit undebug closeout.
- Read targeted debug lines for the named mismatch event.
:::

:::predict A WAN complaint includes a longer response time than usual but no clear packet loss. SNMP interface counters show no errors, and the event log has no link transitions. Which measurement should be collected to distinguish path delay from a local interface fault?
Collect bounded, timestamped active measurements between representative endpoints and compare delay and loss across the same window. Clean interface counters weaken the local physical-fault explanation, while repeated path measurements test the user-visible network metric.
:::

```oca-lab
{
  "id": "encor41b-path-measurement",
  "type": "branch",
  "title": "Path measurement decision",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Two offices report different call quality during the same hour. WAN error counters are clean. Which measurements will narrow the fault?",
      "choices": [
        {
          "label": "Compare path measurements across the same complaint window.",
          "outcome": "Affected path delay rises while the control path remains stable.",
          "verdict": "best",
          "explain": "Correlate the time window with path telemetry and escalate the measured segment for a scoped investigation.",
          "next": "step2"
        },
        {
          "label": "Replace the WAN interface because counters are clean.",
          "outcome": "The interface is disrupted without evidence of a hardware fault.",
          "verdict": "avoid",
          "explain": "Clean counters do not measure end-to-end voice delay or packet loss along the rest of the path."
        }
      ]
    },
    "step2": {
      "prompt": "One probe saw a spike. The comparison probe ran ten minutes later. What should the engineer do before attributing the incident to routing?",
      "choices": [
        {
          "label": "Treat one isolated reading as proof of a routing loop.",
          "outcome": "The report names a loop without showing a repeating path.",
          "verdict": "avoid",
          "explain": "A single delay sample cannot distinguish transient congestion from a persistent path problem."
        },
        {
          "label": "Repeat bounded measurements from both endpoints and compare the same interval.",
          "outcome": "The single endpoint reading is inconsistent and the known-good control was omitted.",
          "verdict": "best",
          "explain": "Collect comparable samples before assigning cause; preserve the uncertainty in the incident record."
        }
      ]
    }
  }
}
```

## Summary

- Conditional debugs limit internal evidence to one peer, interface or flow.
- Hypothesis first filtering protects production processors during collection.
- Syslog, SNMP and captures often answer before a debug is justified.
- Every debug plan needs a recorded stop command and closeout check.
- Ticket evidence includes filter, window, finding line and undebug proof.
