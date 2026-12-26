---
id: sap-l-4.3b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-4.3]
lang: en
title: "Resilient operations: capacity headroom, working backups and continuity procedures"
summary: "Headroom is sized by the failure it must survive. A restore exercise converts backup policy into recovery evidence. Access prepared in advance decides incident speed. Backup deletion rights are a security boundary. Continuity procedures are operations, not documents."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
    title: "Amazon EC2 Auto Scaling (AWS)"
    checked: 2026-12-10
    expect: ["auto scaling"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS)"
    checked: 2026-12-10
    expect: ["well-architected framework"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch (AWS)"
    checked: 2026-12-10
    expect: ["cloudwatch"]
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
A service passes its availability review on paper: two zones, automated backups, and a runbook. A real zone evacuation then shows the surviving zone at 95 percent capacity, a backup restore takes six hours because nobody rehearsed it, and the on call engineer lacks permission to scale the standby account. You need operational resilience design where headroom, restore proof and access are engineered before they are needed.
:::

## What you need to know

### Capacity headroom for zone and component loss

Multi zone design only helps when surviving capacity can carry production load. An architecture running two zones at 70 percent each loses half its capacity in a zone failure and overloads the survivor, producing cascading timeouts that look like a second failure. Headroom planning sizes the fleet so the loss of the largest zone or the largest instance failure set still serves peak demand within latency objectives. Auto Scaling minimums reflect that survivor sizing, not average load, and load tests prove behaviour at survivor capacity with caches cold and queues draining. Database connection pools, NAT ports and throughput quotas are part of the same headroom inventory, because a compute survivor that cannot connect or transfer at the required rate has not actually survived.

Headroom has a price the design states explicitly. Running at survivor sized capacity in normal operation looks like waste in quiet periods, which is why the resilience requirement records the failure scenario that justifies it and the service level objective it protects. Seasonal peaks are forecast into minimum capacity before the peak arrives. Third party dependency quotas, such as payment provider rate limits and API gateway throttles, are raised ahead of peak events because quota increases are slow operations that cannot be improvised during an incident. The exam expects headroom answers tied to a named failure scenario rather than a generic call for extra capacity.

Quota management is the overlooked headroom discipline that continuity exercises expose. Service quotas for instances, load balancers, NAT gateways, KMS requests and API throttles are account level ceilings that planned capacity can hit during survivor scaling or DR promotion, producing failures that look like architecture defects while quota increases are pending. Quota requests take time, sometimes days, so the continuity design inventories quotas per account against survivor and recovery scenarios, requests increases ahead of peak seasons and exercises, and alarms near ceiling utilisation. Third party dependency quotas behave identically, with payment providers and SaaS APIs rate limiting recovery traffic that the platform assumed was available. Peacetime headroom reviews that ignore quotas certify a design the accounts are not permitted to run. Backup restore exercises surface the same ceilings from the other direction, because restored fleets request the same instance families and volumes as production. The professional pattern maintains a quota register owned by platform engineering, reviewed quarterly and before every major exercise or peak event, so continuity capacity is authorised as well as designed. Headroom that cannot be launched is not headroom.

### Backups that are proven restores

A backup is a recovery capability only when a restore has been timed and verified. AWS Backup vaults centralise backup plans across services with retention and lifecycle rules, and cross account copies protect against account level compromise and accidental deletion by the workload team. Point in time recovery windows for databases shrink data loss for logical errors, while immutable copies with Object Lock protect against ransomware style deletion. Restore rehearsals into isolated accounts measure duration, validate application smoke tests against restored data, and record achieved recovery point and recovery time per dataset. Findings such as missing KMS grants in the restore account or stale AMIs are fixed as pipeline defects, not discovered during a real incident.

Backup design separates data tiers by recovery need. Payment data gets frequent protected copies with tested restore automation. Analytical data gets scheduled copies matched to its rebuild cost. Ephemeral cache data may need no backup at all because it can be regenerated, and paying to back it up is waste. Deletion protection through vault lock and SCP denies backup deletion outside the backup administrator role closes the ransomware path where an attacker deletes backups first. The continuity requirement is met when a restore exercise, not a policy document, demonstrates the numbers leadership approved.

### Procedures, access and communication during continuity events

Continuity procedures fail on access and communication more often than on technology. On call roles pre authorised through Identity Center permission sets reach production and standby accounts with MFA, Systems Manager runbooks execute under scoped automation roles, and break glass access is vaulted with alarms and post use review. Communication templates for customers, regulators and internal stakeholders exist before the incident, with named decision makers for traffic failover, data promotion and public status updates. Incident timelines are reconstructed from centralised CloudTrail and CloudWatch evidence in the log archive account, which survives workload account compromise.

Procedures are exercised on a cadence that matches change rate. Zone evacuation drills, backup restore rehearsals, dependency outage game days and return to normal operations are scheduled operations with owners, not annual theatre. Each exercise compares achieved outcomes with service level objectives and files gaps against architecture, pipeline or training. Business continuity requirements finally connect to the earlier lessons in this domain: DR strategy sets recovery objectives, blast radius design bounds failures, and operational procedures prove both under pressure. A continuity plan that lives only in a document has not been designed, it has been described.

## How it works in practice

Size minimum capacity for survivor load, lock backups in a central vault account, and rehearse access plus restore. The command block lists backup vaults so copy and lock settings can be audited.

```bash
aws backup list-backup-vaults --region us-east-1
aws backup describe-backup-vault --backup-vault-name payments-vault --region us-east-1
```

Step 1: size Auto Scaling minimums and database capacity so peak load runs within objectives after losing the largest zone, and load test the survivor configuration with cold caches.

Step 2: centralise backups under AWS Backup in a vault account with copy rules, vault lock and Object Lock where required, and deny backup deletion to workload roles through SCPs.

Step 3: rehearse a restore into an isolated account quarterly, timing data recovery, application smoke tests and KMS grant fixes, and record achieved recovery objectives per dataset.

Step 4: pre authorise on call permission sets for production and standby accounts, publish communication templates and decision rights, and run a zone evacuation drill that includes access and notification steps.

### Comparison

| Continuity element | Design point | Proof |
| --- | --- | --- |
| Survivor capacity | Minimums sized for peak after zone loss | Load test at survivor configuration |
| Central protected backups | Vault account with lock and scoped deletion | Timed isolated restore exercise |
| Pre authorised incident access | Identity Center sets for prod and standby | Drill sign in without emergency grants |
| Decision and communication templates | Named owners for failover and status | Exercise timeline reviewed by stakeholders |
| Quota headroom | Dependency and service limits raised pre peak | Quota inventory with review dates |

:::predict After an Availability Zone loss, the remaining fleet operates at 92 percent of tested capacity and a restore exercise cannot decrypt its backup in the recovery account. What should the continuity owner do before declaring the design ready?
Treat both results as readiness gaps. Size and validate enough headroom for the stated component-loss scenario, and confirm the recovery account has the required key access before the next restore exercise. Test a representative restore into the intended account and Region, then record achieved recovery time, data point, and service checks. Keep deletion and key-change permissions scoped to trusted roles. A written backup schedule or nominal capacity figure does not prove that the recovery path works.
:::

```oca-lab
{
  "id": "sap-c03-continuity-capacity-restore",
  "type": "branch",
  "title": "Prove capacity and backup recovery under failure",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "After an Availability Zone loss, the remaining fleet reaches 92 percent of tested capacity. What should the continuity owner do before calling the design ready?",
      "choices": [
        {
          "label": "Accept the result because the service stayed online during this exercise.",
          "verdict": "avoid",
          "outcome": "The design has little demonstrated headroom for a further increase in demand or another component failure.",
          "explain": "Survival in one exercise does not prove sufficient capacity for the stated failure scenario. Compare the observed load with the required demand and validate a safe headroom target."
        },
        {
          "label": "Measure the surviving capacity against the required load, set a headroom target, and repeat the loss test.",
          "verdict": "best",
          "outcome": "The team can show whether the remaining fleet supports the required service level after the tested loss.",
          "explain": "Headroom must be sized for the failure the design claims to survive. Record the test load, remaining capacity, and user-facing result, then verify the revised target in an exercise.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A backup exists, but the previous restore exercise could not decrypt it in the recovery account. What is the next proof point?",
      "choices": [
        {
          "label": "Close the gap after confirming the backup job completed successfully.",
          "verdict": "avoid",
          "outcome": "The team still has no evidence that the recovery account can decrypt or restore the data.",
          "explain": "A successful backup job does not test recovery permissions, key access, restore duration, or application usability. The failed restore condition must be retested and documented."
        },
        {
          "label": "Restore a representative copy in the intended account and Region, validate key access and service checks, and record recovery time.",
          "verdict": "best",
          "outcome": "The team tests the full recovery path, including the key dependency and a usable service result.",
          "explain": "A backup policy is not proof of recovery. Confirm the recovery identity can use the required key, perform the restore, and record the achieved recovery time and validation evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Sizing minimum capacity for average load so the surviving zone overloads after an evacuation.
- Counting backup jobs as recovery proof with no timed restore into an isolated account.
- Discovering during an incident that on call lacks permission in the standby account.
- Letting workload administrators delete backups and vault copies in the same account.
- Raising third party and service quotas only after the peak incident begins.
:::

:::exam-lens Exam focus
- Size capacity for the survivor scenario, not for averages.
- Prove recovery with timed restores into isolated accounts.
- Pre authorise incident access across production and standby accounts.
- Protect backups centrally from the teams whose compromise they guard against.
- Exercise evacuation, access and communication together.
:::

## Summary

- Headroom is sized by the failure it must survive.
- A restore exercise converts backup policy into recovery evidence.
- Access prepared in advance decides incident speed.
- Backup deletion rights are a security boundary.
- Continuity procedures are operations, not documents.
