---
id: cissp-l-1.7
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.7]
lang: en
title: "Business continuity requirements: scope, business impact analysis, MTD, RTO and RPO"
summary: "How to start a BC program, run a business impact analysis and turn its results into recovery targets."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "SP 800-34 Rev. 1, Contingency Planning Guide (NIST)"
    checked: 2026-11-23
    expect: ["contingency planning", "business impact analysis"]
  - url: https://csrc.nist.gov/glossary/term/business_impact_analysis
    title: "Business impact analysis, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["business impact analysis"]
  - url: https://csrc.nist.gov/glossary/term/maximum_tolerable_downtime
    title: "Maximum tolerable downtime, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["maximum tolerable downtime"]
  - url: https://csrc.nist.gov/glossary/term/recovery_time_objective
    title: "Recovery time objective (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["recovery time objective"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An online retailer lost its main data center to a flood for five days last year. The disruption cost sales, triggered penalty clauses with delivery partners and damaged trust. The board now asks for a continuity plan, but nobody can say how long each process can really be offline, which systems come back first, or how much data the company can afford to lose. The security manager is asked to lead the early stage: set the scope, run a business impact analysis and turn its results into measurable continuity requirements.
:::

## What you need to know

### Terms that get mixed up

- **Business continuity (BC)**: keeping critical business functions running, or restoring them quickly, during and after a disruption.
- **Business continuity plan (BCP)**: the documented approach for the business side, including people, premises, suppliers and processes.
- **Disaster recovery (DR)**: restoring IT services and data after a disaster. It is a subset of BC.
- **Continuity of operations (COOP)**: the government term for similar planning.
- **Crisis management**: leadership decisions and communication during a major event.

### The planning process

NIST SP 800-34 describes a contingency planning process. A parallel flow appears in ISO 22301. The steps are:

1. **Policy and governance**: management commits, assigns roles and approves scope.
2. **Scope and planning team**: choose business units, locations and services, and form a team across business, IT, facilities, legal, HR and communications.
3. **Business impact analysis (BIA)**.
4. **Recovery strategy selection**.
5. **Plan development**.
6. **Training, testing and exercises**.
7. **Maintenance**: updating after changes.

### Business impact analysis

The BIA identifies critical processes and measures what happens when they stop. For each process you gather:

- The dependencies: people, applications, data, suppliers, facilities, utilities.
- The impact over time: financial loss, legal penalties, safety effects, reputation, customer loss.
- The time limits that matter.

The key outputs are time and data loss targets.

| Term | Meaning | Who sets it |
|---|---|---|
| Maximum tolerable downtime (MTD), also called maximum tolerable period of disruption (MTPD) | The longest outage before the organization's survival or key objectives are threatened | Business owners, from impact analysis |
| Recovery time objective (RTO) | The target time to restore a process or system after a disruption | Set below the MTD |
| Recovery point objective (RPO) | The maximum acceptable data loss, measured as time back to the last good copy | Business owners |
| Work recovery time (WRT) | Time to verify data and resume normal work after systems are back | Operations |
| Minimum business continuity objective (MBCO) | The minimum service level that is acceptable during recovery | Business owners |

A basic relationship: RTO plus WRT must fit inside the MTD. If the MTD is 24 hours, an RTO of 20 hours and a WRT of 8 hours break the limit.

### Prioritizing

Rank processes by impact and by the shortest MTD. Critical ones restore first. Dependencies matter: an order system needs the database, identity service, network and payment gateway. Restoring in the wrong order wastes time. Also note single points of failure and critical suppliers.

### Risk assessment as an input

BIA tells you what matters. Risk assessment tells you what could happen. Together they shape the choice of strategies. Common threats include natural events, power loss, cyberattack, supplier failure, pandemic and human error.

### Requirements, not solutions

Continuity requirements are statements like "orders must be accepted within four hours of an outage with no more than 15 minutes of lost transactions". How to meet them (hot site, cloud region failover, manual workaround) comes in the strategy stage, covered in the Security Operations domain. At this stage the job is to get the requirements right and agreed.

### Roles

Executives sponsor the program and approve budgets. A BC coordinator leads planning. Process owners provide impact information and sign the targets. IT supplies recovery capability data. Legal advises on obligations. Communications prepares messages for staff, customers and regulators.

## How it works in practice

### Running a BIA for the retailer

1. Interview process owners with a short questionnaire: what do you do, who depends on it, what happens at 1 hour, 4 hours, 24 hours, 3 days, a week.
2. Record dependencies and manual workarounds.
3. Estimate the loss at each time interval.
4. Agree MTD, RTO and RPO per process.
5. Consolidate and ask executives to approve.

A result might look like this.

| Process | Loss at 4 h | Loss at 24 h | MTD | RTO | RPO | Key dependencies |
|---|---|---|---|---|---|---|
| Web order intake | 120,000 | 900,000 | 24 h | 4 h | 15 min | Order DB, payment gateway, identity service |
| Warehouse picking | 40,000 | 450,000 | 48 h | 12 h | 1 h | Warehouse system, handheld scanners |
| Payroll | 0 | 5,000 | 7 days | 3 days | 24 h | HR system, bank connection |
| Marketing site | 2,000 | 10,000 | 7 days | 2 days | 24 h | Web hosting |

Currency units are only illustrative here. The shape matters: orders get the shortest targets, so they get the most expensive recovery strategy.

### Checking the timeline arithmetic

```
Process:     Web order intake
MTD:         24 h
RTO:         4 h  (systems restored)
WRT:         3 h  (reconcile orders, test, reopen)
Check:       4 h + 3 h = 7 h, which is below 24 h. Margin is acceptable.
RPO 15 min:  requires replication or log shipping at least every 15 min
```

An RPO of 15 minutes eliminates nightly tape backup as the only protection. It points to replication.

### Linking to later work

The approved targets feed the recovery strategy choices, the disaster recovery plan, supplier agreements (service level agreements must match the RTO) and the test program. Review the BIA yearly and when processes change.

### Turning impact into a recovery requirement

The claims owner maps the payment workflow, its people, data, suppliers and supporting services. The six-hour limit is a business tolerance, so it becomes an RTO no greater than six hours. The fifteen-minute transaction limit becomes an RPO no greater than fifteen minutes. The team then checks dependencies: a payment service may be ready while identity, network connectivity or a settlement partner is not. A recovery exercise should measure the whole business process, record actual restoration time and data point, and assign corrective actions where either target is missed.

:::predict The claims team can tolerate no more than six hours without its payment service, and can recreate at most fifteen minutes of transactions. Which recovery targets should the team record?
Set the RTO at six hours or less and the RPO at fifteen minutes or less. Confirm that the business owner accepts both targets and that the recovery design can meet them. These values describe different limits: elapsed restoration time and the age of recoverable data.
:::

:::warning Common pitfalls
- **Skipping the BIA and buying technology first.** You end up with a hot site for a payroll system and nothing for the order line.
- **Confusing RTO with MTD.** RTO is a target set below the MTD to leave margin.
- **Letting IT set the targets.** The business owns impact and tolerance. IT advises on feasibility.
- **Ignoring dependencies.** A restored application with no identity service or DNS is still down.
- **Forgetting people and premises.** A plan that restores servers but has no space or staff to use them fails.
- **Treating the plan as finished.** Business changes make old BIAs wrong.
:::

:::exam-lens Exam focus
- Define BC, DR, BIA, MTD, RTO, RPO and WRT, and calculate with them.
- Know that the BIA comes before strategy selection and that business owners set the targets.
- Prioritize processes by impact and shortest tolerable downtime, with dependencies considered.
- Recognize management commitment and scope as the first steps.
- Choose answers that tie requirements to business impact, not to technology preferences.
:::

## Summary

- Continuity planning starts with management commitment, scope and a cross-functional team.
- The BIA finds critical processes, dependencies and the effect of downtime over time.
- MTD is the limit, RTO the restore target below it, RPO the allowed data loss, WRT the post-restore work.
- Business owners approve the targets and IT shows what is feasible.
- Requirements come first. Recovery strategies and DR plans follow.
- Review and test continuity requirements on a regular schedule.
