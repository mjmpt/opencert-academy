---
id: vcfarch-l-3.12
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.12]
title: "Design a monitoring strategy for VMware Cloud Foundation (VCF)"
summary: "Design unified observability, alerting, capacity, network, and compliance monitoring across VCF fleets and instances."
scenario: "A global logistics firm operates multiple VCF instances and suffers alert fatigue while struggling to isolate intermittent network latency between sites."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
    title: "Why VCF 9.0 Improves IT Operations and Management"
    checked: 2026-12-18
    expect: ["network metrics and properties", "network operations"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
    title: "Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads"
    checked: 2026-12-18
    expect: ["unauthorized file changes", "auto-remediates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A global logistics firm manages three regional data centers running VMware Cloud Foundation. Operations engineers currently monitor compute, storage, network flows, and security compliance in separate tools with duplicated alert rules. During a recent shipment-tracking slowdown, teams spent four hours debating whether the root cause was ESXi CPU contention, vSAN latency, or dropped packets on an overlay gateway. Meanwhile, the on-call desk receives hundreds of low-value warnings every morning, hiding critical incidents.

Leadership asks the architect to design a unified VCF monitoring strategy. The design must provide fleet-level visibility across multiple VCF instances, integrate network metrics and properties alongside compute and storage telemetry, track configuration drift and unauthorized file changes, and reduce alert noise so engineers act on verified, actionable symptoms.
:::

## What you need to know

A monitoring strategy defines what signals to collect, how to correlate them across infrastructure and applications, who receives alerts, and how long telemetry is retained. Effective observability in VCF turns raw metrics and logs into faster root-cause isolation, proactive capacity planning, and verifiable compliance posture.

### Fleet-level operations across VCF instances

In VCF 9.0, a VCF Fleet is a new VCF 9.0 term describing an operational grouping where multiple instances of VCF can be deployed and managed under a unified operations and governance model. Monitoring designs must account for both local instance health and fleet-wide trends.

- **Single-instance view:** Tracks cluster CPU ready time, memory pressure, datastore latency, management appliance availability, and local certificate expirations.
- **Fleet-level view:** Aggregates capacity forecasts, license consumption, lifecycle drift, health scores, and cross-site alert summaries so leadership and central SRE teams avoid logging into separate consoles for every region.

### Unified telemetry pillars: metrics, logs, flows, and compliance

No single data source explains every outage. A complete VCF monitoring strategy combines four complementary pillars:

1. **Performance and capacity metrics:** Time-series measurements across compute, memory, vSAN storage, and physical hosts that expose contention and exhaustion trends before SLAs break.
2. **Network operations telemetry:** Integrated network metrics and properties, flow records, firewall drop counters, and path diagnostics that tie virtual machine symptoms directly to NSX overlays, gateways, or physical uplinks.
3. **Structured logs and events:** Centralized collection from ESXi, vCenter, NSX, VCF Automation, and guest operating systems to trace exact configuration changes, authentication failures, and crash sequences.
4. **Compliance and configuration state:** Continuous checks for baseline drift and unauthorized file changes so operations and security teams spot unexpected modifications before they escalate into outages or audit findings.

### Comparison of VCF monitoring signal types

| Signal type | Primary diagnostic value | Typical retention | Primary consumer |
| --- | --- | --- | --- |
| Compute and storage metrics | Contention, latency, saturation, capacity trends | Months to 13+ months (rolled up) | Platform SRE and capacity planners |
| Network metrics and properties | East-west flow paths, packet drops, gateway health | Days to months | Network operations and NetSec |
| Platform and guest logs | Audit trail, error strings, auth events, change timing | 30 days hot; 1+ year archive | Ops triage, SecOps, auditors |
| Compliance and drift state | Unauthorized file changes and baseline deviations | Continuous current state plus audit history | SecOps and Compliance teams |

### Actionable alerting and noise reduction

Alert fatigue degrades response speed faster than a missing dashboard. Every alert in a monitoring design should tie to an actionable runbook and an owning team. Use symptom-based alerts (for example, sustained datastore latency exceeding SLA thresholds or an unreachable management appliance) rather than firing pages for transient single-sample spikes. Group related symptoms using dependency awareness so one failed top-of-rack switch triggers a single correlated incident instead of fifty individual host alerts.

### Retention, sizing, and security of monitoring data

Monitoring platforms generate significant storage and network load. Estimate ingestion rates (logs per second, flow volume, metric cardinality) before sizing collector appliances and repositories. Separate hot storage used for live troubleshooting from lower-cost archival storage kept for compliance audits. Because logs and metrics contain hostnames, usernames, IP addresses, and security events, enforce TLS transport, role-based dashboard access, and immutable retention where regulations require audit integrity.

## How it works in practice

Build a VCF monitoring strategy across six disciplined design steps:

1. **Define operational objectives and personas.** Align monitoring views with the people who use them: executive capacity summaries, SRE real-time health dashboards, network operations flow diagnostics, and SecOps compliance boards. Document exact SLA targets for detection time, acknowledgment, and escalation.
2. **Design fleet and collector placement.** Map where VCF Operations components, log collectors, and network telemetry collectors reside across your VCF Fleet. When multiple instances of VCF are deployed across regions, keep local collectors close to high-volume sources to reduce WAN bandwidth while rolling up summarized health and alerts to the central fleet view.
3. **Standardize telemetry coverage.** Verify every host, management appliance, NSX edge, storage cluster, and critical guest OS ships metrics and logs automatically via onboarding templates or post-deployment scripts. Include network metrics and properties alongside compute and storage counters so network operations teams share one troubleshooting timeline with platform engineers.
4. **Integrate compliance and drift telemetry.** Feed continuous compliance findings into operations workflows so baseline deviations, unauthorized file changes, and approved rules that auto-remediates drift appear next to performance and change events. That correlation immediately reveals whether a sudden latency spike followed an unapproved configuration change.
5. **Tune alert policies and escalation paths.** Replace noisy default thresholds with tiered severity rules: informational logs for dashboards only, warnings routed to ticketing during business hours, and critical outages paged immediately to on-call teams. Attach a link to the relevant troubleshooting runbook in every critical alert payload.
6. **Review metrics quarterly and prune noise.** Track top ten firing alerts, mean time to detect (MTTD), and mean time to resolve (MTTR). Suppress flaky alerts, tighten noisy thresholds, and validate collector disk headroom and certificate expiration alerts after every VCF upgrade.

At the global logistics firm, the architect consolidates dashboards into a fleet-wide view pairing compute, storage, and network metrics and properties. Transient 15-second CPU spikes move to informational tracking, while sustained gateway packet drops page the network operations team directly with linked path diagnostics. Alert volume drops dramatically within the first month.

:::predict A distribution company sees checkout latency only during Monday order imports; VCF Operations shows a brief CPU peak, network flow records show packet drops at one gateway for 11 minutes, and no compliance drift event appears; which signal should own the first actionable alert, and how should the competing CPU explanation be handled?
Make the sustained gateway packet drops the first actionable alert and route it to the network operations owner with the affected time window and path context. The CPU peak is a competing signal, but its brief duration and the flow evidence do not establish it as the cause. Retain the CPU observation for correlation and compare the two timelines against checkout latency. Absence of a compliance drift event reduces support for a recent configuration change, but does not prove that the network path is healthy. This design makes the alert actionable without discarding useful evidence.
:::

:::warning Common pitfalls
- **Monitoring compute and storage while ignoring the network.** Without integrated network metrics and properties, overlay MTU mismatches, asymmetric routing, and firewall drops masquerade as slow applications or storage timeouts.
- **Treating every warning as a page.** Sending unactionable CPU or memory spikes to on-call phones creates alert fatigue, causing engineers to mute or ignore genuine outages.
- **Forgetting to monitor the monitoring stack itself.** If a log collector fills its disk, loses NTP sync, or hits an expired certificate, the platform goes blind precisely when an incident occurs. Always monitor collector health and ingestion lag.
- **Ignoring fleet-scale WAN and sizing limits.** Streaming verbose raw logs and high-frequency flows from every remote site to one central appliance can saturate WAN links and exhaust collector storage.
- **Leaving monitoring out of workload onboarding.** Provisioning new VMs or VCF domains without automated agent and collector registration creates blind spots in capacity planning and incident triage.
- **Separating compliance drift from operational events.** Viewing unauthorized file changes only in a quarterly security report hides the direct link between configuration drift and production instability.
:::

:::exam-lens Exam focus
For exam `2V0-13.25` objective `vmware-vcf-arch-3.12`, expect scenario questions testing how to design holistic, low-noise observability for VCF:

- Understand that a **VCF Fleet** is a new VCF 9.0 term where **multiple instances of VCF can be deployed**, requiring both local instance monitoring and centralized fleet visibility.
- Include **network metrics and properties** to support **network operations** alongside compute and storage telemetry for end-to-end root-cause analysis.
- Combine all four telemetry pillars: **metrics, logs, network flows, and continuous compliance state** (including unauthorized file changes and drift remediation status).
- Apply **alert hygiene**: symptom-based thresholds, correlation to reduce noise, clear ownership, and linked runbooks.
- Account for **collector placement, storage retention tiers, WAN bandwidth, TLS security, and self-monitoring** in the logical and physical design.

Watch for exam scenarios mentioning alert fatigue, siloed tools, multi-site deployments, or intermittent latency. Favor designs that unify telemetry, preserve local resilience, and route actionable alerts to the right team.
:::

## Summary

A resilient VMware Cloud Foundation monitoring strategy delivers unified visibility across a VCF Fleet where multiple instances of VCF operate together. Combine compute and storage metrics with network metrics and properties, centralized logs, and continuous compliance monitoring that tracks unauthorized file changes and drift remediation. Tune alerts around actionable symptoms with clear ownership, size collectors and retention tiers realistically, automate telemetry onboarding for new workloads, and monitor the health of the observability platform itself.
