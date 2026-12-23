---
id: pca-l-6.4
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.4]
lang: en
title: "Supporting deployed solutions: support models, capacity and cost operations"
summary: "How to support solutions after launch: Google Cloud support plans and case handling, operational ownership and on-call, capacity and quota management, cost monitoring and optimization, and keeping solutions secure and up to date."
origin: ai-draft
sources:
  - url: https://cloud.google.com/support/docs
    title: "Google Cloud Customer Care documentation"
    checked: 2026-11-24
    expect: ["support"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Budgets and budget alerts"
    checked: 2026-11-24
    expect: ["budget"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview"
    checked: 2026-11-24
    expect: ["cloud monitoring"]
  - url: https://docs.cloud.google.com/support/docs/customer-care-procedures
    title: "Create and manage support cases"
    checked: 2026-12-23
    expect: ["support case priority", "escalate a case"]
  - url: https://docs.cloud.google.com/support/docs/best-practices
    title: "Best practices for working with Customer Care"
    checked: 2026-12-23
    expect: ["priority", "escalating"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Production team establishes escalation tiers and capacity forecasts
Six months after launch, a travel booking platform is stable, but problems appear in support: a quota limit stopped new bookings during a sale because nobody watched quota use, a support case to Google took a day to get a useful answer because it lacked details, costs grew 30 percent with flat traffic, and two services have no clear owner since their team was reorganized. The architect is asked to set up how deployed solutions are supported over time.
:::

## Operate support models, capacity planning, and ongoing FinOps

### Ownership and on-call

Every service needs an owning team, documented in a service catalog with contacts, SLOs, dependencies, runbooks and escalation paths. On-call rotations should be sustainable (enough people, handover notes, limits on night pages), with escalation to platform and security teams and to the provider when needed.

### Working with Google Cloud Customer Care

Google Cloud offers support plans with different response times, channels and services (for example Standard, Enhanced and Premium Support, with technical account management in the higher tiers). To get fast, useful help:

- Choose a support plan that matches the business impact of outages.
- Open cases with the right **priority** (based on business impact), the **project ID, resource names, region, timestamps (with time zone)**, error messages, what changed, and what you already tried.
- Use the **Service Health** dashboard and **Personalized Service Health** to check for known incidents affecting your resources.
- Grant support **access** to details only as needed, and use Access Transparency logs to see provider access where available.


For the sale rehearsal, use the sample booking impact to practice setting priority instead of choosing from a percentage alone. If bookings remain usable with a quick workaround, classify the case from that degraded impact; if the production service is unusable with critical business impact and no quick workaround, set P1. If impact changes, update the priority and explain what changed. Escalate when the resolution process is stuck or breaks down, not simply to request a faster response. Google assigns an escalated case to an Escalation Manager and notifies the customer within an hour. Use the [case priority and escalation guidance](https://docs.cloud.google.com/support/docs/customer-care-procedures) and [Customer Care best practices](https://docs.cloud.google.com/support/docs/best-practices) during the drill.

### Capacity and quotas

- Monitor **quota usage** with Cloud Monitoring (quota metrics) and alert at a percentage of limits (for example 80 percent).
- Request **quota increases** ahead of launches and seasonal peaks.
- Use **reservations** for critical capacity in specific zones.
- Review capacity trends monthly against growth forecasts.

### Cost operations

- **Budgets and alerts** per project or label, with forecast-based alerts.
- **Billing export** to BigQuery for detailed analysis by service, SKU, label and project.
- **Recommendations** for idle resources, oversized VMs, unattached disks, and commitment opportunities.
- **Anomaly detection** on cost to catch sudden increases.
- **Committed use discounts** reviewed as usage stabilizes.
- Regular FinOps reviews with engineering and finance.

### Keeping solutions current and secure

- Track **product deprecations** and version end-of-life (GKE versions, runtimes, database versions) and plan upgrades.
- Patch OS and container base images regularly.
- Review **Security Command Center** findings and fix them within agreed times.
- Rotate secrets and certificates (automate where possible).
- Review IAM access periodically.

### Communicating with customers during incidents

Supporting a deployed solution includes telling customers what is happening. Keep a status page that is hosted outside the main platform, with templates for "investigating", "identified", "monitoring" and "resolved", and update it at a regular rhythm during incidents (for example every 30 minutes). After major incidents, publish a short summary of the cause and the prevention steps. Customers forgive outages more easily than silence, and support teams get fewer duplicate tickets when the status page is current.

### Handovers between teams

When a service moves to a new owning team, run a handover: walk through the architecture, open risks, recent incidents, runbooks, dashboards and costs, and have the new team take a few on-call shifts with the old team available. Update the service catalog and alert routing on the day ownership changes.

## Align Cloud Support tiers with business criticality SLAs

The architect's support model for the booking platform:

1. **Service catalog** entry for every service with owner team, on-call alias, SLOs, dependencies and runbooks; the two orphaned services are assigned in the first week.
2. **Quota monitoring**: alerts at 80 percent of key quotas (Cloud Run instances, Compute Engine CPUs per region, API requests per minute); quota increase requests are part of the launch checklist for every sale event.
3. **Support plan**: Enhanced Support for production with a documented case template:

```
Title: [P2] Cloud SQL failover latency in europe-west1 since 10:12 CET
Project: travel-prod-bookings (123456789012)
Resource: instance bookings-db-prod, region europe-west1
Impact: 3 % of bookings failing with connection timeouts; started 2026-11-24 10:12 CET
Changes: none in the last 48h (deployment log attached)
Evidence: error logs query link, Cloud Monitoring chart of connection errors
Already tried: verified client retries, checked Service Health (no incident listed)
```

4. **Cost**: billing export dashboard by team label, forecast budgets with alerts at 90 and 100 percent, a weekly cost anomaly review. The 30 percent increase is traced to verbose logging and idle staging environments; exclusions and scheduled shutdown of staging outside working hours remove most of it.
5. **Currency**: a quarterly "platform health" review covers deprecations, GKE version status, base image age and open security findings.

### Health reviews per service

Once a quarter, each owning team reviews its services with a short template: SLO attainment and incidents, open security findings, dependency and version status, cost trend, toil hours and known risks. The review takes an hour and produces two or three actions. It keeps services from drifting into an unowned, outdated state, which is how many production problems begin.

Document Cloud Support escalation contacts, project quota alerts at 75% utilization, and clear handoffs between product teams and operations.

:::predict Why is proactive capacity planning still important when using autoscaling cloud services?
Regional quotas, IP subnet exhaustion, and downstream database limits can still cap scale unless forecasted and raised ahead of traffic spikes.
:::

:::warning Avoid waiting for peak holiday traffic to discover quota limits
- **Services without owners.** Incidents bounce between teams. Assign owners in a catalog.
- **Support cases without details.** Responses are slow. Include IDs, times, impact, changes and evidence.
- **Quotas discovered during an outage.** Monitor quota use and request increases early.
- **Cost reviewed once a year.** Waste accumulates. Review weekly or monthly with alerts.
- **Ignoring deprecations.** Forced upgrades arrive at bad times. Track and plan them.
- **Burned-out on-call teams.** Mistakes increase. Keep rotations sustainable and reduce noise.

- **No status page or a status page hosted on the same platform.** It fails with the service. Host it separately and update it during incidents.
- **Support cases opened at the wrong priority.** Urgent problems wait in queues. Map business impact to case priority in advance.
:::

:::exam-lens Structure incident support tiers, quotas, and lifecycle cost reviews
- Define ownership, on-call and escalation for deployed solutions.
- Choose support plans and open effective support cases; use Service Health.
- Monitor quotas and capacity and plan increases and reservations.
- Operate costs with budgets, billing export, recommendations and commitments.
- Keep solutions secure and current through patching, upgrades and reviews.

Key takeaways:

- Every service needs an owner, SLOs, runbooks and an on-call path.
- Good support cases carry identifiers, timestamps, impact and evidence.
- Watch quotas and capacity before they become outages.
- Cost needs continuous attention with budgets, analysis and recommendations.
- Regular health reviews keep solutions secure and current.
- Keep a separately hosted status page and update it regularly during incidents.
- Hand over services between teams with shared on-call shifts.
:::
