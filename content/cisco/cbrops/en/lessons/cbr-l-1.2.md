---
id: cbr-l-1.2
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.2]
lang: en
title: "Security deployments: network, endpoint and application, agent and agentless, SIEM and SOAR"
summary: "Where security controls run and what each deployment sees, agent-based versus agentless protection, legacy antivirus versus modern antimalware, and how log management, SIEM and SOAR fit together in a SOC."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
    title: "Security information and event management (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["event management"]
  - url: https://csrc.nist.gov/glossary/term/security_orchestration_automation_and_response
    title: "Security orchestration, automation and response (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["orchestration"]
  - url: https://csrc.nist.gov/glossary/term/endpoint_detection_and_response
    title: "Endpoint detection and response (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["endpoint"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital wants better visibility after a ransomware scare at a neighboring clinic. In the planning meeting, the network team proposes a new intrusion prevention system (IPS) at the data center edge. The desktop team wants an endpoint agent on every workstation. The biomedical engineering team says its infusion pumps and imaging devices cannot run any agent and must not be patched without vendor approval. The CISO asks the SOC lead a direct question: "What would each option see, what would it miss, and how do we bring it all together so the analysts are not drowning in consoles?"
:::

## What you need to know

### Network, endpoint and application security systems

Security controls are deployed in three main places. Each sees a different slice of activity.

| Deployment | Examples | Sees well | Misses |
|---|---|---|---|
| Network security | Firewalls, IPS, network sandboxes, web proxies, email gateways | Traffic between many hosts at once, scans, known attack patterns, connections to bad domains | What happens inside a host; payloads hidden by encryption |
| Endpoint security | Antimalware, host firewall, host IDS, endpoint detection and response (EDR) | Processes, files, registry and command lines on the device, even if traffic is encrypted | Devices without the agent; traffic between other hosts |
| Application security | Web application firewall (WAF), application logs, runtime protection | Application logic: logins, queries, API calls, business rules | Anything outside that application |

A mature SOC combines all three. A network sensor may see a workstation beaconing to a suspicious IP address; the endpoint agent on that workstation shows which process opened the connection; the application log shows what the user did in the web portal before it happened.

### Agent-based and agentless protection

- **Agent-based** protection installs software on each host. The agent sees deep detail (process trees, file writes, memory) and can act locally: kill a process, quarantine a file, isolate the host from the network. The costs are deployment and updates, CPU and memory use, compatibility testing, and the simple fact that some devices cannot run an agent.
- **Agentless** protection collects data without installing software on the monitored system: from network traffic, from cloud provider APIs, from remote queries, from logs sent by the device, or from snapshots of virtual machine disks. It covers many systems quickly, including appliances and medical or industrial devices. It usually gives less detail and often cannot block locally.

In the hospital, workstations and servers get agents. Infusion pumps get agentless coverage: network monitoring of their traffic and segmentation so they can only talk to their management servers.

### Legacy antivirus versus antimalware and EDR

Legacy antivirus compares files with a database of known signatures. It is fast and catches known malware, but misses new or modified samples and fileless attacks that run in memory or through scripts. Modern antimalware adds heuristics, behavior analysis, machine learning models and cloud lookups. **EDR** goes further: it records endpoint activity continuously, so analysts can investigate what happened before and after an alert, and it offers response actions such as host isolation.

### Log management, SIEM and SOAR

- **Log management** collects logs from many sources, stores them, and lets you search them. It answers "what happened?" when you already know what to look for.
- A **security information and event management (SIEM)** system collects and normalizes logs and events, correlates them across sources with rules and analytics, and raises alerts. It answers "what in all this data is suspicious?"
- **Security orchestration, automation and response (SOAR)** takes alerts and runs playbooks: it orchestrates tools, automates repeatable steps and supports case management. Typical automated steps: look up an IP address in threat intelligence, pull the user's recent logons, open a ticket, quarantine a file, or isolate a host after approval.

| Tool | Main job | Output |
|---|---|---|
| Log management | Collect, store, search | Searchable log archive |
| SIEM | Normalize, correlate, alert | Alerts and dashboards |
| SOAR | Orchestrate and automate response | Enriched cases, executed actions |

## How it works in practice

The SOC lead answers the CISO with a coverage map.

```text
Hospital visibility plan (SEC-PLAN-14)

Asset group           Deployment           Data to SIEM
Workstations (2,400)  EDR agent            process, file, network events, alerts
Servers (310)         EDR agent + host FW  same + host firewall logs
Medical devices (900) Agentless            network sensor on their VLANs, NetFlow
Internet edge         Next-gen FW + IPS    connection logs, IPS alerts, URL categories
Email                 Email gateway        delivery logs, attachment verdicts
Patient portal        WAF + app logs       blocked requests, logon events

SIEM correlation examples
  IPS alert on outbound C2 pattern + EDR shows unknown process on same host -> high alert
  10+ failed portal logons then success from new country -> medium alert

SOAR playbook "Suspected C2 on workstation"
  1. Enrich destination IP and domain with threat intelligence
  2. Pull EDR process tree for the host
  3. If verdict malicious and host is not clinical: isolate host via EDR (analyst approves)
  4. Open ticket, notify desktop team, attach evidence
```

### What each option sees in one attack

Suppose a phishing email drops a malicious script on a nurse's workstation, which then contacts a command and control server over HTTPS. The email gateway may see the attachment. The network IPS sees an outbound HTTPS connection to a new domain but cannot read the encrypted payload. The EDR agent sees the script interpreter launched by the mail client, the file it wrote and the connection it made. The SIEM ties these together into one alert, and SOAR enriches it and isolates the host after an analyst clicks approve. Without the endpoint agent, the SOC would see only an odd HTTPS connection.

### Why the medical devices still matter

The pumps have no agent, so the plan relies on segmentation and network monitoring. If a pump suddenly talks to a workstation VLAN or the internet, the network sensor and NetFlow records show it, and the SIEM raises an alert.

```oca-lab
{
  "id": "cbrops-telemetry-gap",
  "type": "branch",
  "title": "Triage the missing endpoint timeline",
  "start": "agent",
  "nodes": {
    "agent": {
      "prompt": "The workstation EDR agent reports healthy, its last event is 19 hours old, and firewall logs show outbound sessions during the gap. What should the analyst verify first?",
      "choices": [
        {"label": "Check heartbeat delivery, endpoint clock, and collector queue, then align the gap with the firewall timestamps.", "verdict": "best", "next": "resolve", "outcome": "The team tests whether EDR evidence for this host and interval reached the search system.", "explain": "A healthy service state does not establish event delivery; the clock and collector can explain an empty search."},
        {"label": "Close the alert because the agent status says healthy.", "verdict": "avoid", "outcome": "The outbound sessions remain unexplained while endpoint telemetry is missing.", "explain": "Service health is not proof that process events arrived during the 19-hour gap."}
      ]
    },
    "resolve": {
      "prompt": "After preserving the firewall sessions and delivery evidence, the collector begins receiving events again. What is the next useful scope check?",
      "choices": [
        {"label": "Correlate process and file events for the same workstation and interval, then check whether other recipients or hosts show the same activity.", "verdict": "best", "outcome": "The analyst can distinguish a host-specific event from a broader pattern and retain the evidence gap.", "explain": "Firewall records show connections but not the initiating process or payload; endpoint and recipient evidence answer different parts of the case."},
        {"label": "Treat one outbound destination as proof that the workstation is compromised and stop collecting records.", "verdict": "avoid", "outcome": "The incident scope and cause remain unsupported.", "explain": "A connection during a telemetry gap needs corroboration from process, identity, or approved destination records."}
      ]
    }
  }
}
```

### Ticket review: test the telemetry path before declaring a clean host

For the workstation in the scenario, an agent's healthy service state is only one part of endpoint coverage. Record the endpoint identity, last event timestamp, agent policy, and collector destination. Compare the endpoint clock with the firewall timestamps, then inspect heartbeat delivery and collector queue health. A clock mismatch can make recent events appear outside the search window; a disconnected or backlogged collector can make the search empty. Preserve the firewall sessions and endpoint status before restarting or reinstalling the agent, since those actions can change the evidence.

The next source depends on what the firewall record establishes. A destination and time can show that a connection occurred, but encrypted traffic does not identify the process or payload. If EDR resumes, correlate the process tree and file activity for the same host and interval. If the device is an infusion pump that cannot run an agent, use the network sensor, segmentation logs, and the device management records instead. Do not use the absence of endpoint events as a clean result until the collection path is shown to be working for the period under review.

The SIEM alert should retain source references and uncertainty rather than merge unrelated observations into a single claim. SOAR can open the ticket and enrich the destination, but isolation of a clinical system remains subject to an analyst decision and the clinical impact process. Verify whether the host is clinical before any containment action, and record who approved it.

:::warning Common pitfalls
- **Assuming network tools see everything.** Encryption hides payloads; endpoint data fills the gap.
- **Assuming every device can take an agent.** Plan agentless coverage for appliances, medical, industrial and IoT devices.
- **Calling a SIEM a SOAR.** A SIEM correlates and alerts; a SOAR runs response playbooks.
- **Relying only on signature antivirus.** It misses new and fileless malware.
- **Automating destructive actions without approval.** Isolating a clinical workstation can affect patients; keep a human decision for high-impact steps.
:::

:::exam-lens Exam focus
- Compare network, endpoint and application security systems by what they see.
- Compare agent-based and agentless protection and when each fits.
- Contrast legacy antivirus with modern antimalware and EDR.
- Distinguish log management, SIEM and SOAR by their main job.
:::

:::predict EDR says an agent is healthy but has sent no events for 19 hours while firewall logs show outbound sessions. What should the analyst establish before treating an empty search as clean?
Check heartbeat and collector delivery, endpoint clock, policy, and queue status. The network evidence plus telemetry gap means absence of EDR events cannot establish a clean endpoint.
:::

## Summary

- Network controls see traffic between hosts; endpoint controls see inside hosts; application controls see application logic.
- Agents give depth and local response; agentless covers devices that cannot run software.
- Signature antivirus catches known malware; EDR records behavior for detection and investigation.
- Log management stores and searches, SIEM correlates and alerts, SOAR automates response.
- Combine deployments so one attack leaves traces in several places.
