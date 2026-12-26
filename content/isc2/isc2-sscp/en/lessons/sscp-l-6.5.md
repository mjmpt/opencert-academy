---
id: sscp-l-6.5
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-6.5]
lang: en
title: "Network security appliances and services: firewall, IDS, IPS and proxies"
summary: "Firewalls enforce path policy, intrusion systems detect or block hostile patterns. Proxies terminate and inspect application traffic at controlled points. Appliances fail only safely when placement, bypass behaviour and updates are designed. Rule sets need testing, tuning and ownership like software under change control. Logging from appliances feeds monitoring but never replaces segmentation and patching."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines on Firewalls and Firewall Policy"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Intrusion Detection and Prevention Systems"]
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10 (OWASP)"
    checked: 2026-12-10
    expect: ["OWASP Top 10"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "NIST SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Computer Security Log Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retailer installs an intrusion prevention appliance at the internet edge, discovers it drops valid payment traffic whenever signatures update, and bypasses it for a week while the vendor promises a fix. During that week the gateway runs without inspection and nobody records the exception. This lesson explains what each network appliance actually does, where it belongs, and how to operate appliances so protective value survives updates, failures and staff enthusiasm for bypass switches.
:::

## What you need to know

### Firewall roles and placement

Firewalls enforce boundary policy between trust zones. Packet filters judge addresses and ports, stateful firewalls track connection contexts, application aware firewalls inspect protocols more deeply, and web application firewalls specialise in HTTP threats against published applications. Placement decides value. Edge firewalls face internet noise, internal firewalls enforce zone crossings, host firewalls protect individual systems, and cloud security groups act as distributed stateful filters for workloads. Rules need default deny, least privilege flows and logging for denied attempts. High availability pairs reduce single points of failure, management interfaces sit on protected paths, and configuration backups support recovery. Exam stems test layer and placement together. A web application firewall cannot replace network segmentation, and an edge packet filter cannot stop application input attacks. Match appliance type to path, threat and inspection depth before tuning features.

### Intrusion detection and prevention

Intrusion detection systems observe traffic or host telemetry and alert on suspicious patterns. Signature based detection matches known attack patterns quickly, protocol anomaly detection flags malformed traffic, and behaviour based methods score rarity against baselines. Intrusion prevention systems sit inline and can block matched traffic, trading false positive risk against stopping power. Network sensors see crossing flows, host sensors see local process and file behaviour after arrival. Placement at aggregation points maximises visibility, while taps and spans must handle load without dropping evidence silently. Tuning decides operational value. Rules need testing against local traffic, update processes with change windows, and feedback from incidents. Exam stems about alerts without blocking point to detection, while inline blocking with business breakage points to prevention tuning. Neither replaces patching the vulnerable service both systems keep reporting.

### Proxies and application gateways

Proxies terminate connections and originate new ones, placing an inspected intermediary between parties. Forward proxies serve internal users reaching approved internet destinations with authentication, categorisation and logging. Reverse proxies front public applications, terminating TLS, enforcing request limits, hiding origins and applying web application rules. Mail gateways inspect messages before delivery, and API gateways authenticate service calls with rate limits and schema checks. Proxy value comes from policy at application layer: allowed destinations, inspected uploads, blocked categories and recorded identities. Risks include privacy duties for inspected traffic, certificate deployment for TLS interception, and single point performance limits. Exam stems describing users browsing anywhere or public servers exposed directly point to missing proxy control. Choose forward control for egress and reverse control for publishing, with exemptions narrow, logged and reviewed.

### Operating appliances through failure and change

Appliances are production systems with failure modes. Fail open designs pass traffic uninspected during outage, preserving availability at security cost. Fail close designs halt protected paths, preserving policy at business cost. The choice belongs in architecture records per crossing, not in a vendor default nobody read. Signature and firmware updates need staged deployment with rollback, because a bad update that bypasses inspection for a week is an undeclared incident. Bypass switches and emergency rules need expiry alerts and owner approval. Capacity planning covers encrypted traffic inspection load, log volume and high availability sync. Health monitoring watches rule hits, dropped packets, update state and clock accuracy. Exam answers should treat appliance changes like any consequential change: test, window, rollback, record and review. Protective hardware operated informally becomes decorative hardware with bypass procedures.

## How it works in practice

The retailer fixes appliance operations after the bypass week. The extract below shows placement decisions and a sample detection rule pattern reviewed by the duty team.

```text
Appliance placement record, retailer gateway
Edge stateful firewall: default deny inbound, allow published shop services only
Web application firewall in front of shop application: HTTP rules in blocking mode for known attacks
Intrusion prevention sensor inline at zone crossing: signatures updated in staged windows
Forward proxy for office egress: approved categories only, uploads logged by user
Failure behaviour recorded:
  Shop path fails closed for uninspected traffic, bypass requires duty lead approval
  Bypass ticket expires in 24 hours with automatic review alert
Signature update pattern:
  Test update on standby unit first, payment traffic checks, then promote to active
Sample detection intent reviewed weekly:
  Alert on repeated authentication failures from one source to shop admin paths
```

Placement now matches threats to inspection points instead of stacking products at one edge. The web tier gets application rules, zone crossings get intrusion prevention, and office egress gets proxy policy. Failure behaviour and bypass expiry stop a maintenance shortcut from becoming permanent uninspected exposure. Staged signature updates protect payment traffic from the cure causing the outage. For the exam, name the appliance job, place it on the path where that job matters, state fail open or fail closed behaviour, and wrap updates and bypasses in change control. Logging alone never compensates for a bypassed control.

### Comparison

| Appliance | Position and job | Main operational risk |
| --- | --- | --- |
| Stateful firewall | Zone boundary enforcing flow policy | Rule drift and broad temporary openings |
| Web application firewall | In front of published HTTP applications | False positives blocking valid customer requests |
| Intrusion prevention | Inline sensor that can block matches | Bad signatures dropped or bypassed silently |
| Forward proxy | Egress intermediary for internal users | Overbroad categories and unreviewed exemptions |
| Reverse proxy | Published application entry point | Origin exposure if directly reachable around it |

Match inspection depth to the path and threat. Failure behaviour, staged updates and bypass expiry are part of appliance configuration, not afterthoughts.

:::predict A sensor produces an alert and the application log shows that the request completed. The service owner expected the appliance to block the request. Which record should the analyst inspect first?
Check the approved placement and active policy for that traffic path. A passive sensor can report activity while the application continues to receive traffic. Even an inline device may be configured to alert for a particular rule. Correlate the rule action with the device log and service event before declaring enforcement faulty. If prevention is required, review the proposed policy change and its impact on legitimate traffic before deployment.
:::

:::warning Common pitfalls
- Bypassing intrusion prevention for a week with no ticket, owner or expiry review.
- Expecting a packet filter to stop application input attacks it cannot inspect.
- Leaving origin servers directly reachable around reverse proxies meant to hide them.
- Applying signature updates to production with no standby test or rollback.
- Treating appliance logs as a substitute for patching repeatedly reported flaws.
:::

:::exam-lens Exam focus
- Place firewalls and web application filters by boundary, layer and threat inspected.
- Distinguish detection alerts from inline prevention blocking and tune both.
- Use forward proxies for egress policy and reverse proxies for publishing control.
- Decide and record fail open or fail closed behaviour per crossing.
- Control updates, bypasses and capacity through change and health monitoring.
:::

## Summary

- Firewalls enforce path policy, intrusion systems detect or block hostile patterns.
- Proxies terminate and inspect application traffic at controlled points.
- Appliances fail only safely when placement, bypass behaviour and updates are designed.
- Rule sets need testing, tuning and ownership like software under change control.
- Logging from appliances feeds monitoring but never replaces segmentation and patching.
