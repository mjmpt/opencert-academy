---
id: ccsp-l-3.5
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-3.5]
lang: en
title: "Business continuity and disaster recovery planning for the cloud"
summary: "How to plan BC and DR in cloud environments: strategy options, business requirements such as RTO, RPO and recovery service levels, creating, implementing and testing the plan, and provider failure scenarios."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/business_impact_analysis
    title: "Business impact analysis (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["business impact analysis"]
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance"
    checked: 2026-11-24
    expect: ["security guidance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics company runs its route planning on one cloud provider in one region. A regional outage last year stopped trucks for six hours, and a ransomware attack at a partner showed that backups can be deleted by attackers with admin access. The board asks the cloud security manager for a continuity and recovery plan: what must keep running, how fast it must come back, what happens if the whole provider is unavailable, and how the company will know the plan works.
:::

## What you need to know

### BC and DR strategy

- **Business continuity (BC)** keeps critical business functions running during a disruption, including people, processes, facilities and suppliers.
- **Disaster recovery (DR)** restores IT systems and data after a disruption.

NIST SP 800-34 describes contingency planning steps: develop policy, conduct the BIA, identify preventive controls, create recovery strategies, develop the plan, test and train, and maintain it.

### Business requirements

From the **BIA**:

- **RTO**: maximum time to restore a service.
- **RPO**: maximum acceptable data loss.
- **Recovery service level (RSL)**: the percentage of normal capacity or functionality needed during recovery (for example 50 percent of trucks routed, or core functions only).
- **Maximum tolerable downtime (MTD)**: the point where damage becomes unacceptable; RTO must be shorter.

### Cloud recovery strategies

| Strategy | Description | RTO and RPO | Cost |
|---|---|---|---|
| Backup and restore | Backups in another region or account, restore when needed | Hours to days | Low |
| Pilot light | Minimal core (data replication, small components) running in DR region | Tens of minutes to hours | Medium-low |
| Warm standby | Scaled-down full environment running | Minutes | Medium |
| Multi-site active-active | Full capacity in two or more regions | Near zero | High |
| Multi-cloud | Critical services can run on a second provider | Depends on design | High, complex |

Cloud scenarios to plan for: zone failure, region failure, provider-wide service outage, account compromise (attacker deletes resources), data corruption, SaaS provider failure, and loss of connectivity to the cloud.

### Protecting recovery capability

Backups and DR environments must survive the same events: separate accounts with separate credentials for backups, immutable or locked backups, cross-region copies, infrastructure as code stored outside the primary account, and documented break-glass access.

### Creating, implementing and testing the plan

The plan names roles, activation criteria, communication, recovery steps per system, dependencies (identity, DNS, keys), and the way back. Tests range from **tabletop exercises** and **walkthroughs** to **simulations**, **parallel tests** (recovery site runs alongside production) and **full interruption tests** (production switched to recovery). Record results, compare actual RTO and RPO with targets, and update the plan.

### Shared responsibility in recovery

Providers design their services for availability (multiple zones, replication) and publish SLAs, but an SLA is a promise of service credits, not a recovery plan. The customer remains responsible for deciding which services need multi-zone or multi-region designs, for configuring backups and replication, for protecting backups from its own administrators and attackers, and for testing recovery. For SaaS, check what the provider backs up, how long deleted data can be restored, whether the customer can restore individual items, and whether third-party backup of the SaaS data is needed. Many organizations discover that SaaS providers protect against their own infrastructure failures but not against a customer administrator deleting data or a ransomware-infected sync client overwriting files.

### Activation and decision rights

Plans fail when nobody knows who may declare a disaster. Name the roles that can activate the plan, the criteria (for example a regional outage expected to exceed the RTO), and the escalation if those people cannot be reached. Pre-approve spending for emergency capacity so that recovery is not delayed by purchasing processes. After recovery, the plan must also describe how to return to the primary region and how to confirm data consistency before switching back.

## How it works in practice

The manager's plan:

1. **BIA**: route planning RTO 1 hour, RPO 5 minutes, RSL 70 percent; driver mobile app RTO 30 minutes; reporting RTO 2 days.
2. **Strategy**: route planning moves to a warm standby in a second region, with database replication and infrastructure as code; mobile app API active-active across two regions behind global load balancing; reporting uses backup and restore.
3. **Provider-wide outage**: a minimal fallback on a second provider for dispatch only (a static route file service that drivers' apps can use), tested twice a year; full multi-cloud judged too costly.
4. **Ransomware resilience**: backups copied to a separate backup account with object lock and different administrators; deletion requires approval from two people.
5. **Testing**: quarterly tabletop exercises, semi-annual region failover test of route planning in a maintenance window, annual test of restoring from immutable backups into a clean account.

First failover test results:

```
Test: route planning regional failover (2026-11-16)
Target RTO 60 min / RPO 5 min / RSL 70 %
Actual: RTO 48 min, RPO 2 min, capacity 75 % at 20 min after failover
Issues: DNS TTL 300 s delayed some drivers; secrets not yet replicated for one service
Actions: lower TTL to 60 s; replicate secrets; retest in Q1
```

### People and suppliers

Continuity also depends on people and suppliers: on-call staff who can reach the tools during an outage, alternate communication channels if the company's chat service is down, contact details for provider support, and contracts that state provider obligations during incidents. Include these in the plan and in exercises.

:::predict The route service met its regional RTO, but DNS delayed drivers and one service lacked secrets. What should the manager require before counting failover as successful?
The manager should treat the test as a partial pass, not as proof that the service is ready. The measured 48-minute recovery, two-minute data loss and 75 percent capacity meet the stated targets. However, the delayed driver resolution and missing secrets show that some users and one dependency could not recover on schedule. Record both gaps as corrective actions, assign owners and dates, and rerun the failover after lowering DNS TTL and replicating the secrets. The next exercise should measure from the user side, including dispatch access and route freshness. Keep the provider-wide fallback separate because a regional test does not demonstrate recovery from a provider outage.
:::

:::warning Common pitfalls
- **DR targets without a BIA.** Spending does not match need. Start with the BIA.
- **Backups reachable with production credentials.** Attackers delete them. Separate and lock.
- **Forgetting dependencies.** Identity, DNS, keys and secrets must also be available in recovery.
- **Plans never tested.** Real RTO is unknown. Test and record.
- **Ignoring provider-wide failures.** Concentration risk is real for critical services. Plan at least a minimal fallback.
- **Plans stored only in the failed environment.** Keep copies accessible offline.
:::

:::exam-lens Exam focus
- Define BC and DR, and derive RTO, RPO, RSL and MTD from the BIA.
- Choose cloud recovery strategies and plan for zone, region, provider and account compromise scenarios.
- Protect backups and recovery capability.
- Create, implement and test plans with appropriate test types.
:::

## Summary

- BC keeps the business running; DR restores systems.
- The BIA sets RTO, RPO and recovery service levels.
- Cloud strategies range from backup and restore to active-active and multi-cloud.
- Recovery capability must survive attacks and provider failures.
- Test the plan and improve it after every test.
