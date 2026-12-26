---
id: sscp-l-3.4
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-3.4]
lang: en
title: "Operating security monitoring platforms continuously"
summary: "Continuous monitoring collects logs, metrics and alerts from systems, networks and identities. Platform choices balance coverage, fidelity, retention, cost and analyst capacity. Detection content needs tuning, testing and ownership or alerts become noise. Time synchronisation and log integrity make evidence correlate across sources. Monitoring operations include triage queues, escalation paths and health checks for the platform itself."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "NIST SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Computer Security Log Management"]
  - url: https://csrc.nist.gov/projects/cybersecurity-framework
    title: "NIST Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["Cybersecurity Framework"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
    title: "OWASP Logging Cheat Sheet (OWASP)"
    checked: 2026-12-10
    expect: ["Logging"]
  - url: https://www.rfc-editor.org/rfc/rfc5905.txt
    title: "RFC 5905, Network Time Protocol Version 4 (IETF)"
    checked: 2026-12-10
    expect: ["Network Time Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retailer buys a monitoring platform and forwards firewall, server and endpoint logs into it, yet analysts ignore most alerts because rules fire on every software update and nobody owns tuning. A real intrusion hides inside the noise for two days. The operations manager asks whether the platform failed or the operating model failed. This lesson covers continuous monitoring as a staffed service: deciding what to collect, writing and tuning detections, protecting log integrity, and keeping the platform itself healthy.
:::

## What you need to know

### What continuous monitoring collects

Continuous monitoring observes security relevant events without waiting for audits or incidents. Sources include authentication logs, endpoint detections, firewall and proxy records, cloud control plane events, application audit trails, email gateway verdicts and vulnerability state. Metrics add trends such as failed sign in bursts, unusual data volumes and disabled agents. The design question is coverage with purpose. Each feed should answer a detection or investigation need, with parsing that normalises fields such as user, host, source address and outcome. Collection transports need reliability queues so a network blip does not silently drop evidence, and agents need tamper resistance where attackers target defenders first. Coverage gaps must be visible: enrolled versus discovered assets, forwarding health per source, and blind spots like unmanaged contractor laptops. Exam stems signal monitoring weakness with phrases such as logs exist but nobody reviews them or platform purchased but rules untuned. Collection without analysis is storage, not monitoring.

### Detection content and tuning

Detections translate observations into alerts or risk signals. Rules can be threshold based, such as many failed sign ins from one address, pattern based, such as impossible travel between logins, or behaviour based, scoring rarity against peer groups. Content needs owners who test rules against known events, tune thresholds to local baselines, and retire rules that only produce noise. Tuning is not weakening security. A rule firing on every nightly patch hides the attacker who also fires it, so update windows belong in suppression logic with expiry. Test events, purple team exercises and incident lessons keep detections honest. Analysts need context in the alert: asset criticality, user history, linked tickets and recommended first steps. Severity labels must mean something consistent, or queues fill with everything marked critical. Exam answers that assign rule ownership, test data, tuning cycles and analyst context beat answers that add more feeds to an already noisy platform.

### Log integrity, time and retention

Evidence is useful only if it can be trusted and correlated. Time synchronisation through authenticated sources such as NTP keeps timestamps aligned across firewalls, servers and cameras, so a sequence of events can be reconstructed. Integrity protections such as append only storage, hash chaining or forwarding to a separate security account make quiet tampering visible. Retention balances investigation needs, legal duties and cost. Hot storage serves recent triage, colder tiers serve hunts and audits, and deletion follows schedule with legal hold exceptions. Sensitive logs containing personal data need access control and masking where analysts do not need full content. Forwarding failures deserve alerts of their own, since a silent agent on a compromised host is a common blind spot. Exam stems about conflicting timelines usually trace to unsynchronised clocks or editable local logs. Fix time sources, forward off host quickly, protect stored evidence, and align retention tiers with duty.

### Operating the monitoring service

Platforms do not run themselves. Operations define intake queues, triage steps, escalation paths to incident response, shift coverage or on call rotas, and service levels by severity. Health monitoring watches the watchers: agent coverage, ingestion lag, dropped events, rule execution errors and storage pressure. Analysts need runbooks for common alerts, enrichment data such as asset ownership and vulnerability state, and feedback loops where incident findings improve detections. Metrics include mean time to triage, false positive rates by rule, coverage percentage and untuned alert backlog. Staffing realities shape design. A small team needs fewer, higher fidelity detections and automation for enrichment, not an enterprise rule library nobody maintains. Exam answers should pair technology with people and process: ownership, runbooks, coverage reporting and tuning cycles. Monitoring that exists on a slide but has no rota, queue discipline or health checks will fail exactly when an incident needs it most.

## How it works in practice

The retailer rebuilds monitoring operations around ownership and tuning. The extract below shows the queue discipline and health checks adopted.

```text
Monitoring operations extract, retailer security platform
Feed health reviewed daily:
  Endpoint agents reporting 98.6 percent, 4 hosts investigated this week
  Firewall log forwarding lag under 2 minutes, no drops recorded
Detection ownership:
  Rule for password spraying owned by identity lead, threshold tuned monthly
  Patch window suppression added to update alerts, expires each window
  Two noisy rules retired after false positive review, reasons recorded
Triage queue discipline:
  Severity 1 triage within 15 minutes, duty analyst rota published
  Each alert carries asset owner, user history and first step guidance
  Incident lessons reviewed weekly feed new or tuned detections
Time and integrity:
  All sources synchronise to internal NTP, drift alert at 2 seconds
  Logs forwarded off host within 1 minute to protected storage
```

The rebuild treats monitoring as a service with staff, queues and maintenance rather than a product installation. Feed health catches silent agents, rule ownership and retirement keep queues meaningful, patch suppressions carry expiry, and time discipline makes correlation possible. The operator model also fits capacity: fewer tuned detections with fast triage beat a larger noisy library. For the exam, ask four questions of any monitoring stem. What is collected and is coverage known. Who owns and tunes detections. Can evidence be trusted and correlated. Who triages it, how fast, and what happens on escalation. Platforms answer only the first question unprompted.

### Comparison

| Monitoring element | Failure symptom | Operational fix |
| --- | --- | --- |
| Collection coverage | Agents silent on compromised hosts | Coverage report reconciled with asset inventory |
| Detection quality | Every update fires high severity alerts | Owned rules, test events and expiry suppressions |
| Evidence integrity | Clocks disagree, local logs edited | NTP discipline plus off host protected storage |
| Triage operation | Alerts wait days in an unowned queue | Rota, service levels, runbooks and escalation path |
| Platform health | Ingestion lag discovered during incidents | Health alerts for lag, drops and rule errors |

Continuous monitoring is staffing, tuning and evidence discipline around a platform. Coverage, ownership, integrity and triage must all be present.

:::predict The operations dashboard shows zero authentication failures for 40 minutes. Every source except the identity service has sent recent events. What should the operator verify before reporting a quiet period?
Check the last source event, forwarding state and ingestion timestamp for the identity feed. Mark the interval as incomplete until delivery is restored and any backlog is reconciled.
:::

```oca-lab
{
  "id": "sscp-3.4-review",
  "type": "branch",
  "title": "Check a monitoring gap",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The source has current events and the collector queue is growing. Where should the operator focus?",
      "choices": [
        {
          "label": "Lower the alert threshold for failed logins.",
          "verdict": "avoid",
          "outcome": "The dashboard still lacks events.",
          "explain": "A threshold cannot evaluate records that never arrive."
        },
        {
          "label": "Compare queue age and delivery acknowledgments with the receiving service.",
          "verdict": "best",
          "outcome": "The review isolates delayed delivery.",
          "explain": "The source continues to produce events, so the gap lies farther along the path.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Delivery resumes and the newest event is current. What proves the missing interval is covered?",
      "choices": [
        {
          "label": "Close the incident based on the latest timestamp.",
          "verdict": "avoid",
          "outcome": "Historical coverage remains unknown.",
          "explain": "New arrivals alone cannot account for queued events."
        },
        {
          "label": "Reconcile source and destination counts for that interval and check for gaps or duplicates.",
          "verdict": "best",
          "outcome": "The recovery check covers the backlog.",
          "explain": "A current timestamp can coexist with missing older records."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Buying a platform and calling log collection monitoring before anyone tunes detections.
- Keeping noisy rules forever until analysts ignore real alerts inside the noise.
- Leaving clocks unsynchronised so incident timelines cannot be reconstructed.
- Storing logs only on the hosts attackers control first during intrusions.
- Ignoring platform health until an incident reveals silent agents and dropped events.
:::

:::exam-lens Exam focus
- Design collection around detection needs with known coverage and reliable transport.
- Own, test, tune and retire detection rules with local baselines and expiry suppressions.
- Protect log integrity with time discipline, off host forwarding and retention tiers.
- Staff triage queues with runbooks, service levels and escalation to incident response.
- Monitor the monitoring platform health, coverage and false positive burden.
:::

## Summary

- Continuous monitoring collects logs, metrics and alerts from systems, networks and identities.
- Platform choices balance coverage, fidelity, retention, cost and analyst capacity.
- Detection content needs tuning, testing and ownership or alerts become noise.
- Time synchronisation and log integrity make evidence correlate across sources.
- Monitoring operations include triage queues, escalation paths and health checks for the platform itself.
