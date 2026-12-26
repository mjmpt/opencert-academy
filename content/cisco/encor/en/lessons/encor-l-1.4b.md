---
id: encor-l-1.4b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-1.4]
lang: en
title: "QoS behavior in practice: policing, shaping, queueing and WRED"
summary: "Policers drop or remark excess packets immediately at arrival. Shapers queue excess packets and release them at a controlled rate. Priority queueing serves voice first within a policed budget. WRED drops low priority packets early as average queue depth grows. Direction and congestion point decide which action belongs in a policy."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2474.txt
    title: "RFC 2474, Definition of the Differentiated Services Field (IETF)"
    checked: 2026-12-10
    expect: ["Differentiated Services Field"]
  - url: https://www.rfc-editor.org/rfc/rfc2697.txt
    title: "RFC 2697, A Single Rate Three Color Marker (IETF)"
    checked: 2026-12-10
    expect: ["Single Rate Three Color Marker"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
After markings are fixed at the campus boundary, the call center still reports choppy audio at the branch where a file server saturates the outbound WAN link. The wide area router shows the voice class counting packets, yet the priority queue drops grow during backup windows. The team must decide between policing, shaping and queueing actions, set sensible rates for voice and bulk classes and explain why average queue depth based dropping can protect interactive traffic. The change window allows one policy revision, so the reasoning has to be correct the first time.
:::

:::predict At the branch WAN egress, voice priority queue drops rise only during backup transfers and voice packets already match the intended class; which policy behavior should be checked first?
Check the priority queue rate and congestion scheduling at that egress. A shaper can pace aggregate traffic to the WAN rate, while a bounded priority queue serves voice within its configured budget. Increasing a policer would not create queue service.
:::

## What you need to know

### Policing limits rate by dropping excess

A policer enforces a contracted rate for a class. Traffic within the committed rate passes, traffic above the rate can be dropped or remarked to a lower priority depending on the configuration. A single rate three color marker is the IETF model behind many policer descriptions: packets are colored green, yellow or red against committed and excess rates. Policing acts immediately on arriving packets and does not buffer bursts beyond a small tolerance. That behavior suits ingress enforcement at a trust boundary, where marking abuse is stopped early. It is a poor sole tool for smoothing outbound WAN congestion, because excess packets are discarded rather than delayed in a queue that the sender can pace against. Exam stems signal policing with words such as exceeds the committed rate, drop excess or remark and forward. The correct operational question is what happens to the excess packet. If the answer is drop at ingress, policer. If the answer is queue and send at a controlled rate on egress, shaper. Confusing those two actions leads to designs that protect a contract by destroying voice bursts that a queue could have carried a few milliseconds later

### Shaping controls rate by queuing

A shaper enforces an outbound rate by holding excess packets in a queue and releasing them at the configured speed. On a WAN link slower than the physical interface, shaping aligns the router queue with the provider policer, so packets wait in the router queue where QoS policy can prioritize voice instead of being dropped blindly at the provider edge. Shaping needs enough buffer for the configured burst and adds delay when the queue stays full, which is why interactive classes still need priority treatment ahead of the shaped bulk classes. The classic exam pattern is a 100 Mbps interface handing traffic to a 40 Mbps service: shape the aggregate or the bulk classes to the service rate, then queue voice ahead within that shaped budget. Direction matters as much as the rate value. Shaping is an outbound action. A policer can act inbound or outbound. A stem that asks where excess packets wait, and which queue they wait in, points to shaping. A stem that asks where excess packets are discarded at the moment of arrival points to policing. Naming the fate of the excess packet is the fastest reliable discriminator in both lessons of this objective pair

### Queueing orders packets that survive

Queueing decides service order among packets that admission control allowed into the device. A low latency queue, commonly implemented as a priority queue for voice, serves marked voice packets first so delay and jitter stay low. Remaining classes receive weighted fair service according to their configured bandwidth shares, and default traffic receives what remains. That structure explains a frequent configuration reading result: DSCP EF packets count in the correct class yet still sound poor because the class has a bandwidth allocation but no priority treatment during congestion. Priority treatment has a cost, since unlimited priority traffic can starve every other class, so production policies also police the priority class to its engineered rate. The exam expects that pairing: priority queue for voice, policer on the voice class to protect the queue, bandwidth shares for video and business classes, and a managed default queue for everything else. Reading a policy therefore means following each class to its queueing action and its rate limit together. A priority statement without a policer is incomplete in a WAN design. A policer without a queue order explains drops but not fairness among surviving classes

### WRED and congestion avoidance

Weighted Random Early Detection, WRED, drops or marks packets probabilistically as queue depth grows, before the queue fills completely. Early drops signal congestion to TCP senders while buffers still hold packets for interactive classes. Without early detection, queues fill, tail drop discards bursts from many flows at once and senders synchronize their retransmissions in a sawtooth pattern that wastes capacity. WRED differentiates by DSCP, so low priority markings start dropping at shallower average depths than higher priority markings. The exam rarely asks for the mathematics of average queue calculation. The objective level expectation is behavioral: WRED discards some low priority packets early to avoid tail drop losses later, and it works with TCP congestion control rather than against it. Non responsive UDP bulk traffic does not back off in the same way, which is why WRED complements policing and shaping instead of replacing them. In scenario questions, a queue that fills and then loses synchronized bursts points toward tail drop without early detection. A policy that marks packets at increasing queue averages points toward WRED. Both mechanisms sit downstream of classification and marking, so the reading order from the previous lesson still applies

## How it works in practice

The revised wide area policy trusts EF markings, shapes bulk traffic to the service rate, prioritizes voice with a policer and applies WRED to the default class. The output below is the evidence the team checks during the backup window.

```text
WAN-RTR# show policy-map interface GigabitEthernet2/0
Service-policy output: WAN-OUT
Class-map: VOICE (match-any)
  match dscp ef
  Priority: 30%  12000 kbps, burst bytes 1500
  policed drops: 4
Class-map: BULK (match-any)
  match dscp af11
  shape 30000 kbps
  Queueing being done on tunnel interface
WAN-RTR# show interfaces GigabitEthernet2/0 | include drops
  input errors 12, CRC 0, frame 0
  output errors 0, collisions 0, interface resets 0
  queue drops: output queue 3/40 (drops: 18)
```

The counters tell a coherent story. Voice packets receive priority service within a policed rate, bulk traffic is shaped to the service expectation instead of filling the provider queue, and the small number of tail drops occurs in the default queue during the test burst. The team repeats the call test during the backup job and confirms that voice counters rise in the priority class while subjective quality stays acceptable. The single revision works because each excess packet now has an intended fate: voice is admitted and served first within its policed budget, bulk packets wait in the shaped queue, and default packets face early detection before tail drop.

The change record also states what was deliberately not done. The team did not raise the physical interface speed, because the provider contract remained the bottleneck. The team did not police voice to zero touched DSCP values, because the trust boundary already handled marking abuse. Writing those negatives matters for exam reasoning as well as operations. A correct QoS answer often identifies the one mechanism that matches the congestion point, while rejecting mechanisms that solve a different problem at a different layer or direction.

### Comparison

| Action | Fate of excess packets | Typical placement |
| --- | --- | --- |
| Policer | Dropped or remarked immediately | Ingress trust boundary or voice class guard |
| Shaper | Queued and released at set rate | Outbound WAN edge toward slower service |
| Priority queue | Served before other classes within budget | Outbound congestion point for voice |
| WRED | Probabilistic early drop by marking | Outbound queues carrying TCP bulk traffic |

:::warning Common pitfalls
- Policing outbound bulk traffic to the WAN rate and expecting queues to pace senders smoothly.
- Shaping to the physical interface speed when the provider service rate is much lower.
- Giving voice a priority queue with no policer so a marking error can starve all other classes.
- Expecting WRED to fix non responsive UDP floods without policing or shaping support.
- Raising bandwidth shares while the real bottleneck remains an unshaped provider policer upstream.
:::

:::exam-lens Exam focus
- Decide policer versus shaper by the fate of excess packets and by direction.
- Pair a priority queue for voice with a policer that protects that queue.
- Explain WRED as early probabilistic drop that avoids synchronized tail drop loss.
- Shape bulk classes to the service rate at the outbound congestion point.
:::

## Summary

- Policers drop or remark excess packets immediately at arrival.
- Shapers queue excess packets and release them at a controlled rate.
- Priority queueing serves voice first within a policed budget.
- WRED drops low priority packets early as average queue depth grows.
- Direction and congestion point decide which action belongs in a policy.
