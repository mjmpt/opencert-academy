---
id: cysa-l-3.2
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-3.2]
lang: en
title: "The incident response process: lifecycle, NIST SP 800-61 Rev. 3 and CSF 2.0"
summary: "The phases of incident response from preparation to post-incident activity, how NIST SP 800-61 Rev. 3 maps them to the Cybersecurity Framework 2.0 functions, and what each phase means for a SOC analyst."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["cybersecurity framework"]
  - url: https://www.first.org/standards/frameworks/csirts/csirt_services_framework_v2.1
    title: "CSIRT Services Framework version 2.1 (FIRST)"
    checked: 2026-11-24
    expect: ["csirt"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An online retailer's SOC receives an alert on a Saturday night: card data may be leaking from the checkout servers. The on-call analyst is new and asks the team lead "what do I do first?". The company has an incident response plan, but it was written years ago, nobody has tested it, and it does not mention the cloud services the retailer now uses. A clear process, understood by everyone before an incident, is what turns panic into a controlled response.
:::

## What you need to know

### The classic lifecycle

Most organizations describe incident response in phases:

1. **Preparation**: policies, plans, roles, contact lists, tools, logging, training and exercises.
2. **Detection and analysis**: spot signs of an incident, validate them, determine scope, severity and type, and document.
3. **Containment**: limit damage, with short-term actions (isolating hosts, blocking accounts) and longer-term ones (temporary fixes while preparing eradication).
4. **Eradication**: remove the cause: malware, attacker accounts, persistence mechanisms, exploited vulnerabilities.
5. **Recovery**: restore systems and services, monitor closely, return to normal operations.
6. **Post-incident activity**: lessons learned, root cause, improvements, evidence retention, reporting.

The phases loop: lessons learned feed preparation, and containment and analysis often alternate as new evidence appears.

### NIST SP 800-61 Rev. 3

Revision 3 of NIST SP 800-61 (2025) reframes incident response as part of overall **cybersecurity risk management** and maps it to the six **CSF 2.0 Functions**:

| CSF 2.0 Function | Incident response role |
|---|---|
| Govern | Policies, roles, responsibilities and risk strategy for incident response |
| Identify | Asset inventories, risk assessment, improvement from lessons learned |
| Protect | Safeguards that reduce incidents and support response (access control, training, backups) |
| Detect | Finding and analyzing anomalies and adverse events |
| Respond | Managing, analyzing, mitigating, reporting and communicating incidents |
| Recover | Restoring assets and operations and communicating recovery |

The key message: incident response is not only the SOC's job. Governance, preparation and recovery involve leadership, IT operations, legal, communications and business owners.

### Incident definitions and severity

An **event** is any observable occurrence; an **adverse event** has negative consequences; an **incident** jeopardizes confidentiality, integrity or availability, or violates policy. Severity models usually combine **functional impact** (effect on business services), **information impact** (data affected: none, privacy, proprietary, integrity loss) and **recoverability** (time and resources needed). Severity drives escalation and communication.

### Roles

A typical response involves an **incident commander** (coordinates), **analysts and responders** (technical work), **IT operations** (systems changes), **legal and compliance** (notification duties, evidence), **communications** (internal and external messages), **HR** (insider cases) and **executives** (business decisions). External parties may include law enforcement, regulators, card brands, insurers and incident response retainers.

### Documentation

Record everything with timestamps: alerts, decisions, who approved them, actions taken, evidence collected. Use a ticket or case management tool. Good documentation supports legal needs, regulators and the lessons-learned review.

### Detection sources and indicators

Incidents are discovered through many channels: SIEM and EDR alerts, IDS/IPS, user reports, help desk tickets, threat intelligence notifications, partners, customers, law enforcement and even attackers' ransom notes. Indicators fall into **precursors** (signs an incident may happen, such as a vulnerability announcement or scanning activity) and **indicators** (signs it is happening or has happened). Analysts must separate true incidents from false positives quickly, which depends on knowing what normal looks like for each system. Baselines, asset context (owner, criticality, data held) and correlation across sources make validation faster. Every validated incident gets a case number at once, so all evidence and decisions are attached to it from the start.

### Containment strategy choices

Containment decisions balance damage against business impact and evidence needs. Isolating a payment server stops sales; leaving it online risks more data loss. Factors include the potential damage, the need to preserve evidence, service availability, the time and resources needed, and how effective the strategy will be. Pre-agreed criteria in the plan make these decisions faster under pressure.

## How it works in practice

The retailer's Saturday incident, step by step:

```text
Detection & analysis
  22:14 Alert: outbound connections from checkout-02 to unknown host on TCP 443
  22:20 Analyst validates: new process injected into web server; JS file on checkout page changed
  22:31 Severity: High (payment data, customer-facing); incident commander paged
Containment
  22:45 Remove checkout-02 from load balancer; block destination domain at WAF and proxy
  23:05 Take memory capture and disk snapshot of checkout-02 before changes
  23:20 Check checkout-01 and -03: same modified JS on -03 -> remove from pool too
Eradication
  Sun 02:00 Root cause: vulnerable plugin; attacker web shell found; remove, rotate secrets
Recovery
  Sun 06:00 Rebuild servers from clean images with patched plugin; file integrity monitoring on
  Sun 08:00 Return to service with enhanced monitoring for 30 days
Post-incident
  Legal: card brands and acquirer notified per contract; regulator assessment
  Lessons learned meeting within 2 weeks; plan updated with cloud runbooks
```

### Preparing before the next incident

Preparation is where most improvement happens: keep contact lists current, define who can take systems offline, make sure logs cover cloud services and are retained long enough, pre-approve containment actions for common scenarios, and run tabletop exercises with executives at least once a year. A retainer with an external incident response firm speeds up help when internal skills are not enough.

Write down the containment choice, who approved it and why, in the case record. Regulators, insurers and the lessons-learned meeting will all ask why a particular option was chosen, and a short written reason made at the time is far more convincing than a memory reconstructed weeks later.

Keep these records with the case for as long as the retention policy requires, and make them available to the lessons-learned meeting.

### Worked example: choosing the next response action

At 22:14, monitoring reports an unusual outbound connection from checkout-02. The alert is an event, not yet a confirmed incident. The analyst checks the process record and web change log. Both show activity outside the approved release window, and the payment service owner confirms customer transactions are affected. These independent facts support incident classification and a high functional impact. The analyst opens a case, records the source and collection times, and pages the incident commander under the escalation plan.

The commander asks operations to remove checkout-02 from the serving pool while evidence is captured. This limits exposure while keeping the other checkout nodes available. The response team checks those nodes and the shared deployment history. A matching unauthorized change on checkout-03 expands the scope. The team records that update and obtains approval to remove that node from service. The sequence shows why scoping and containment can alternate. A first boundary is provisional until the next evidence review.

The case log distinguishes confirmed facts from working hypotheses. It records who approved each action, the business effect, and the evidence preserved before changes. After clean recovery, the team compares the timeline with the plan. If a cloud log source was missing, the owner and due date for adding it become a preparation task. This closes the lifecycle loop with a concrete improvement rather than a general reminder.

:::predict Checkout telemetry shows the payment page changed at 22:20, the outbound alert began six minutes earlier, and two sibling servers share the same deployment image; what should the incident lead do next?
Validate the signals as one incident, open a case, and scope all three servers while preserving their current state. The lead should assign an owner to collect time-stamped logs and snapshots, ask the service owner about current payment impact, and record severity using business, information, and recovery impact. Containment can then be approved against the documented risk and evidence needs. The shared image is a lead to investigate, not proof that every server is compromised. Keep analysis active as containment proceeds, and update the scope when evidence changes. Once the affected systems and cause are understood, eradicate the cause, recover from trusted images, monitor service behavior, and document decisions for the post-incident review.
:::

:::warning Common pitfalls
- **Wiping and rebuilding before collecting evidence**, which prevents root cause analysis.
- **No pre-agreed authority** to take business systems offline.
- **Plans that ignore cloud and SaaS services.**
- **Skipping lessons learned** because the incident is "over".
- **Poor timestamps and notes**, which weaken legal and regulatory reporting.
:::

:::exam-lens Exam focus
- Put incident response phases in order and know what happens in each.
- Explain how NIST SP 800-61 Rev. 3 aligns response with CSF 2.0 Functions.
- Determine severity using functional impact, information impact and recoverability.
- Identify the roles and stakeholders involved in a response.
:::

## Summary

- Preparation, detection and analysis, containment, eradication, recovery and post-incident activity.
- SP 800-61 Rev. 3 ties incident response to CSF 2.0's Govern, Identify, Protect, Detect, Respond and Recover.
- Severity combines business, data and recoverability impact.
- Collect evidence before rebuilding systems.
- Lessons learned feed back into preparation.
