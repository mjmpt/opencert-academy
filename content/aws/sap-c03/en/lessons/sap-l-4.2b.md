---
id: sap-l-4.2b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-4.2]
lang: en
title: "Disaster recovery implementation: DNS failover, cross Region data and recovery runbooks"
summary: "DNS TTL decides how fast clients honour failover. Health checks must probe real readiness, not port openness. Promotion without fencing risks split brain data. Runbooks under change control beat improvised recovery. Return to the primary Region is part of the design."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Creating Amazon Route 53 health checks (AWS)"
    checked: 2026-12-10
    expect: ["health checks", "failover"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy (Amazon Route 53)"
    checked: 2026-12-10
    expect: ["routing policy"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
    title: "Amazon Aurora (AWS)"
    checked: 2026-12-10
    expect: ["amazon aurora", "aurora"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
    title: "AWS Systems Manager Automation (AWS)"
    checked: 2026-12-10
    expect: ["automation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A warm standby design exists on paper in a second Region. During the annual exercise, DNS still pointed at the failed primary for twenty minutes, the standby database lagged schema changes from production, and operators improvised promotion steps from chat messages. You need implementation discipline for traffic failover, data promotion and automated runbooks that make recovery a rehearsed procedure.
:::

## What you need to know

### Traffic failover with health checks and TTL design

Route 53 failover routing returns a primary record while its health check passes and a secondary record when it fails. Health checks can probe an endpoint over HTTPS, TCP or HTTP with thresholds and request intervals that decide detection speed. Calculated health checks combine child checks so specialised conditions such as two Regions both failing can be expressed. CNAME flattening at the apex and alias records to load balancers and distributions keep names stable across endpoint changes. TTL values on failover records control how long clients cache the primary answer, so a five minute TTL can strand users after a correct DNS decision, while a very short TTL increases query volume to Route 53.

Global Accelerator offers a different failover shape with a fixed anycast address and endpoint groups whose weights and health determine steering without DNS TTL dependence. Choosing between Route 53 failover and Global Accelerator is a latency, client behaviour and endpoint type decision the exam tests. Either way, failover must be exercised with real clients, because resolver caches and application connection pooling can keep traffic on a failed endpoint after DNS answers change. Connection draining and client retry behaviour belong in the exercise criteria.

TTL and health check tuning interact with client behaviour in ways exercises must measure rather than assume. Mobile applications and libraries cache DNS aggressively beyond resolver TTLs in some stacks, connection pools hold dead endpoints open, and long lived HTTP connections survive DNS changes entirely. Failover exercises with real clients and production like connection patterns expose these behaviours, after which designs add connection draining timeouts, client retry configuration and shorter lived sessions where the workload allows. Health check thresholds trade detection speed against false failover, because an aggressive three failure rule during a transient packet loss event can move production traffic to a standby Region unnecessarily and create the split brain fencing problem under load. Calculated health checks help composite cases, such as requiring both application health and database readiness before declaring the primary failed. Promotion runbooks also need abort criteria, because promoting into lag beyond the RPO budget trades downtime for data loss that the business may reject if the primary returns minutes later. Recording detection time, decision time, promotion duration and client observed recovery separately shows which phase dominates each exercise, and improvement work targets the dominant phase instead of the most visible screen.

### Data promotion without improvisation

Cross Region data promotion follows the replication mechanism per store. A read replica is promoted to standalone primary, Aurora global database secondary clusters are managed through failover controls, S3 replication becomes authoritative for reads in the recovery Region, and DynamoDB global table writes continue in the surviving Region. Schema and configuration drift between Regions is the silent failure in the scenario, prevented by deploying both Regions from the same infrastructure templates and migration pipeline so schema versions advance together. Promotion runbooks state the exact order, verification queries, lag thresholds that abort promotion, and the point of no return after which rollback means resynchronising the old primary.

Split brain risk must be addressed explicitly. If the primary Region is partitioned rather than destroyed, writes in both Regions can diverge. Fencing the old primary through DNS withdrawal, security group isolation and credential revocation before promoting the standby prevents double writes. For active active designs the consistency model accepts divergence windows by design. The professional DR implementation names the fencing steps, the promotion gates and the resync procedure for returning to the primary Region, because recovery that creates two primaries has traded an outage for data corruption.

### Runbooks, automation and exercise cadence

Systems Manager Automation runbooks encode promotion steps with approval gates, retries and notifications. Infrastructure pipelines deploy recovery environments identically to production, and scheduled exercises rotate through failure combinations: zone loss, Region loss, data corruption restore, and DNS only failover. Each exercise records detection time, decision time, promotion duration, data lag at promotion and user facing recovery time against objectives. Findings become tickets with owners, and the runbook version used in the exercise is recorded so the procedure itself is under change control.

Operational readiness also covers people. On call staff need pre authorised temporary credentials for the recovery account, rehearsed communication templates for customers and regulators, and access to dashboards in the recovery Region. Game day blast radius controls stop an exercise from becoming an incident. The exam expects DR answers that combine the strategy choice from the previous lesson with these implementation mechanics: health checked DNS, measured replication, fenced promotion, automated runbooks and exercised objectives.

## How it works in practice

Automate promotion as a runbook, fence the old primary, and exercise DNS plus data failover together. The command block creates the Route 53 health check parameters shape used for the primary endpoint.

```bash
aws route53 create-health-check --caller-reference payments-primary-2026 --health-check-config Type=HTTPS,FullName=payments.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,RequestInterval=30,MeasureLatency=true
```

Step 1: publish failover records with a thirty to sixty second TTL, health checks probing the real readiness endpoint, and alarms on health check state changes into the incident channel.

Step 2: deploy both Regions from one pipeline with schema migrations applied to standby data stores on the same schedule, and alarm continuously on replication lag against the RPO budget.

Step 3: encode promotion in a Systems Manager Automation runbook: fence the primary, verify lag, promote data stores, scale the standby tier, switch DNS weight, run smoke tests, and notify stakeholders at each gate.

Step 4: exercise quarterly with rotating scenarios, time every phase, and file gaps as pipeline or runbook changes. Rehearse return to the primary Region after the exercise, including resync of writes taken in the standby Region.

### Comparison

| Recovery element | Failure it prevents | Evidence from exercises |
| --- | --- | --- |
| Short TTL failover records | Users cached on a failed primary endpoint | Client measured failover duration |
| Calculated health checks | False failover on a single probe path | Health check state timeline |
| Fencing before promotion | Split brain writes in two Regions | Old primary isolation record |
| Same pipeline both Regions | Schema drift in the standby | Deployment version parity report |
| Automated promotion runbook | Improvised steps under pressure | Timed runbook execution log |

:::predict During a regional exercise, Route 53 health checks pass because the standby port is open, but application readiness is unknown and replication lag is 22 minutes against a 15-minute RPO. Should the operator promote the standby?
No. An open port does not prove that the application is ready, and the measured lag exceeds the accepted data-loss objective. Keep the primary authoritative while the team validates application readiness and investigates lag. Use the runbook's abort threshold, fence the old primary before any promotion, and promote only after the data owner accepts a measured state within the RPO gate. Record detection, decision, promotion, and client recovery times separately. A DNS change alone cannot make unsafe data promotion safe.
:::

```oca-lab
{
  "id": "sap-c03-dns-recovery-gate",
  "type": "branch",
  "title": "Gate regional promotion on readiness and data safety",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The standby port responds, but the readiness endpoint has not been checked and replication lag is 22 minutes against a 15-minute RPO. What should the incident lead do?",
      "choices": [
        {
          "label": "Keep the primary authoritative, verify application readiness, and resolve or explicitly accept lag within the RPO gate.",
          "verdict": "best",
          "outcome": "The team retains a known data authority while it checks service readiness and the measured recovery point.",
          "explain": "Promotion needs both application readiness and an accepted data state. Compare measured lag with the RPO threshold and record the owner decision before proceeding.",
          "next": "second"
        },
        {
          "label": "Promote now because the DNS health check sees an open port.",
          "verdict": "avoid",
          "outcome": "Traffic may reach an unready application while the promotion exceeds the accepted data-loss window.",
          "explain": "A port probe does not establish application readiness, and 22 minutes of lag is outside the 15-minute RPO. Hold promotion until the runbook gates are met."
        }
      ]
    },
    "second": {
      "prompt": "The primary Region begins responding again while operators are preparing the standby. What must happen before the standby accepts writes?",
      "choices": [
        {
          "label": "Fence the old primary through the approved isolation steps, then follow the promotion runbook and verify the new writer.",
          "verdict": "best",
          "outcome": "Only one Region remains authorized to accept writes during the transition.",
          "explain": "A returning but partitioned primary can create divergent writes. The runbook must isolate the old writer before promoting the standby, then verify the selected writer and application path."
        },
        {
          "label": "Allow both Regions to accept writes until DNS caches expire, then compare their records.",
          "verdict": "avoid",
          "outcome": "The recovery process can create split-brain data before clients converge on one endpoint.",
          "explain": "DNS TTL does not fence a database writer. Prevent concurrent writes with the approved isolation step before promotion."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Setting a long TTL on failover records and blaming DNS when users stay on the failed endpoint.
- Promoting a standby whose schema lags production by unapplied migrations.
- Promoting without fencing a partitioned primary, creating divergent writes.
- Keeping promotion steps in chat messages instead of versioned runbooks.
- Exercising only database restore while DNS and application scaling stay untested.
:::

:::exam-lens Exam focus
- Drive traffic failover with health checks and short TTL values.
- Deploy and migrate both Regions from one pipeline to prevent drift.
- Fence the old primary before promoting the standby.
- Encode promotion, smoke tests and notifications in automation runbooks.
- Exercise the full path and record achieved objectives per phase.
:::

## Summary

- DNS TTL decides how fast clients honour failover.
- Health checks must probe real readiness, not port openness.
- Promotion without fencing risks split brain data.
- Runbooks under change control beat improvised recovery.
- Return to the primary Region is part of the design.
