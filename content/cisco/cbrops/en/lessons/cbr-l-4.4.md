---
id: cbr-l-4.4
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.4]
lang: en
title: "Inline traffic interrogation versus taps and traffic monitoring"
summary: "How inline devices (IPS, NGFW) and out-of-band monitoring (network taps, SPAN ports) differ in their ability to block, their effect on availability and latency, what they capture, and how to choose placement."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems"
    checked: 2026-11-25
    expect: ["intrusion detection"]
  - url: https://csrc.nist.gov/glossary/term/intrusion_prevention_system
    title: "Intrusion prevention system (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["intrusion prevention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital is installing a new intrusion detection and prevention appliance in front of its electronic health record (EHR) servers. The security team wants it **inline** so it can block attacks. The clinical systems team is worried: if the appliance fails or blocks a legitimate request, doctors may not reach patient records during an emergency. The network team suggests a **tap** instead. The SOC lead must explain both options, what each sees and can do, and recommend a design that protects both security and availability.
:::

## What you need to know

### Inline traffic interrogation

An **inline** device sits directly in the traffic path: every packet passes through it on the way to its destination. Intrusion prevention systems (IPS) and firewalls are inline. NIST SP 800-94 describes inline sensors as deployed so that traffic must pass through them, which lets them stop attacks.

- **Can block**: drop malicious packets, reset connections, rewrite or normalize traffic, quarantine hosts.
- **Sees**: all traffic that passes through it, in real time.
- **Risks**: it is a potential **single point of failure** and adds **latency**. If it crashes, is overloaded or blocks legitimate traffic (a false positive), it directly affects availability.
- **Mitigations**: **fail-open** bypass (traffic flows uninspected if the device fails) or **fail-closed** (traffic stops, more secure but less available); redundant pairs; careful tuning; running new rules in alert-only mode first.

### Out-of-band monitoring: taps and SPAN

An **out-of-band** (passive) sensor receives a **copy** of the traffic and analyzes it without being in the path. An IDS is usually deployed this way.

- A **network tap** is a hardware device placed on a link that copies all traffic to a monitoring port. Passive taps work even without power for the monitored link; they copy everything, including errors, and do not drop packets under load (though aggregation taps can oversubscribe).
- A **SPAN port** (port mirroring) is a switch feature that copies traffic from chosen ports or VLANs to a monitoring port. It needs no extra hardware but can drop packets when the switch is busy or the mirrored traffic exceeds the monitor port's capacity, and it usually does not copy malformed frames.

- **Can do**: detect, alert, record full packets, feed NetFlow and analytics. It **cannot block** directly; at most it can trigger another device (for example, send a TCP reset or ask a firewall to block), which is slower and less reliable.
- **Risks to the network**: none to availability or latency; a failed sensor only loses visibility.

### Comparison

| Aspect | Inline (IPS / NGFW) | Tap | SPAN port |
|---|---|---|---|
| Position | In the traffic path | On the link, passive copy | Switch copies traffic |
| Can block | Yes | No | No |
| Effect on latency | Adds some | None | None |
| Failure impact | Can stop traffic (unless fail-open) | Loses visibility only | Loses visibility only |
| Packet loss for monitoring | n/a (sees all it forwards) | Very low | Possible under load |
| Malformed frames | Processes them | Copied | Often dropped |
| Cost | Higher | Hardware per link | Uses existing switch |

### Choosing placement

- Use **inline** where blocking is worth the risk: internet edge, between user and server zones, in front of high-risk applications, with redundancy and fail-open or fail-closed chosen on purpose.
- Use **taps** for reliable, complete copies on critical links where you need forensic-quality capture or cannot risk inline failure.
- Use **SPAN** for flexible, lower-cost monitoring where some packet loss is acceptable.
- Many designs combine them: an inline IPS at the edge in prevent mode, plus taps feeding an IDS and packet capture inside.

### Bypass modes and monitoring the sensor itself

Inline sensors are usually installed with a bypass function: if the sensor loses power or its software hangs, a hardware relay passes traffic straight through (fail open) or blocks it (fail closed). The choice is a business decision. A hospital network may prefer fail open to keep clinical systems reachable, while a payment zone may prefer fail closed. Either way the SOC must monitor the sensor's health, because a sensor in bypass sees nothing. A sudden drop to zero alerts from a busy sensor is itself an event worth a ticket.

## How it works in practice

The SOC lead proposes a design for the EHR servers.

```text
EHR protection design (CHG-EHR-0412)

Layer 1: inline NGFW/IPS pair (active/standby) between user VLANs and EHR server VLAN
  Mode: prevent for high-confidence signatures (exploits, known malware)
        detect-only for medium-confidence signatures for 30 days, then review
  Failure: hardware bypass FAIL-OPEN (clinical availability takes priority, approved by risk committee)
  Latency budget: < 1 ms added (measured in test: 0.3 ms)

Layer 2: passive tap on the EHR server uplinks -> IDS sensor + packet capture (7 days)
  Purpose: full visibility even if inline device fails open or is bypassed
  Captures: all traffic, including malformed packets, for forensics

Layer 3: SPAN on access switches of clinical VLANs -> NetFlow generator
  Purpose: flow data for lateral movement detection (some loss acceptable)
```

### Testing the failure case

During the change window, the team pulls power from the active inline device. The standby takes over in under a second. Then both are powered off: the hardware bypass passes traffic, EHR access continues, and the SOC receives an alert that inline inspection is down. The tap and IDS keep recording, so the SOC is not blind while the inline pair is repaired.

### Handling a false positive inline

On day three, an IPS signature blocks a legitimate EHR software update because its file resembles an exploit pattern. Because the signature had been set to prevent mode too early, clinicians saw an error for 20 minutes. The rule goes back to detect-only, the vendor confirms the false positive, and the team adds an exception for the update server. This is the main operational risk of inline devices, and the reason new rules start in detect mode.

### Measure the visibility gap
A bypass starts at 12:02 and ends at 12:19. The passive recorder reports dropped traffic between 12:07 and 12:11. Record seventeen minutes without inline inspection and four minutes of incomplete passive evidence within that interval. Ask the application owners for service logs covering those four minutes. Avoid treating the two intervals as consecutive outages or reporting that the passive recorder reconstructed every request.

:::predict The inline IPS pair is configured to fail open, and the passive tap continues capturing while the SOC receives an inspection-down alert. What protection remains during the outage?
Traffic availability remains through the bypass, while the tap and IDS preserve passive visibility; prevention by the inline pair is unavailable until inspection returns.
:::

```oca-lab
{
  "id": "cbrops-l-4.4-case-branch",
  "type": "branch",
  "title": "Handle inline inspection failure",
  "prompt": "Use the case evidence at each step. Choose the supported defensive administration action.",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "The approved continuity plan keeps traffic flowing when an inline sensor fails. The bypass is active and a passive sensor receives copies. What should operations do?",
      "choices": [
        {
          "label": "Disable the bypass to force traffic through the failed inline device and assume the tap provides prevention.",
          "verdict": "avoid",
          "outcome": "The change risks an outage without restoring inspection.",
          "explain": "The failed inline device cannot provide its normal control, and a passive copy cannot stop forwarded traffic."
        },
        {
          "label": "Keep the approved fail-open bypass, confirm the inspection-down alert, and use tap and IDS records for visibility until inline inspection is restored.",
          "next": "confirm",
          "verdict": "best",
          "outcome": "Service continues with reduced protection documented.",
          "explain": "A passive sensor can observe copied traffic while the approved bypass maintains connectivity."
        }
      ]
    },
    "confirm": {
      "prompt": "The inline appliance now reports healthy. What should the owner verify before closing the incident?",
      "choices": [
        {
          "label": "Confirm the live path leaves bypass and an approved test appears in inline inspection records.",
          "verdict": "best",
          "outcome": "The owner verifies both forwarding and inspection.",
          "explain": "Appliance health alone cannot show whether production traffic traverses it."
        },
        {
          "label": "Close when the passive sensor produces another event.",
          "verdict": "avoid",
          "outcome": "Inline enforcement remains unverified.",
          "explain": "The passive sensor was already producing events during bypass."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Putting an IPS inline without a failure plan.** Decide fail-open or fail-closed and test it.
- **Expecting a passive IDS to block.** It can only alert or trigger other devices.
- **Relying on SPAN for forensics on busy links.** It can drop packets; taps are more complete.
- **Turning on all prevent rules at once.** False positives inline become outages.
- **Forgetting to monitor the monitor.** Alert when sensors stop receiving traffic.
:::

:::exam-lens Exam focus
- Compare inline interrogation with taps and traffic monitoring.
- Explain blocking capability, latency and failure impact of each.
- Distinguish taps from SPAN ports.
- Choose a placement for a scenario that balances security and availability.
:::

## Summary

- Inline devices sit in the traffic path and can block, at the cost of latency and failure risk.
- Taps and SPAN ports give copies for passive monitoring that cannot block.
- Taps copy everything reliably; SPAN is flexible but can drop packets.
- Fail-open favors availability; fail-closed favors security.
- Combine inline prevention with passive monitoring for resilience and visibility.
