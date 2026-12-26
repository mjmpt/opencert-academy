---
id: sap-l-4.2
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-4.2]
lang: en
title: "Design disaster recovery architectures: RTO, RPO and the four DR strategies"
summary: "RTO bounds downtime, RPO bounds data loss. Cheaper strategies trade longer recovery for lower running cost. Pilot light, warm standby and active active form a cost spectrum. Lag measurement sets the honest RPO. Untested DR is assumed DR, which is no DR at all."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Creating Amazon Route 53 health checks (AWS)"
    checked: 2026-12-10
    expect: ["health checks", "failover"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
    title: "Amazon Aurora (AWS)"
    checked: 2026-12-10
    expect: ["amazon aurora", "aurora"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS)"
    checked: 2026-12-10
    expect: ["well-architected framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A payments platform operates in one Region. Leadership sets recovery objectives after a regulator finding: critical payment services must recover within four hours with at most fifteen minutes of data loss, while reporting systems can tolerate a day. The current backup plan restores a database in nine hours and has never been tested. You need DR strategies matched per workload to recovery time and recovery point objectives, with cost rising only where objectives demand it.
:::

## What you need to know

### Recovery objectives drive strategy selection

Recovery time objective, RTO, is the maximum acceptable time to restore service after a disaster. Recovery point objective, RPO, is the maximum acceptable data loss measured backwards from the disaster moment. Strategy cost rises as both numbers shrink. Backup and restore keeps copies of data with minimal running infrastructure, achieving long RTO and RPO set by backup frequency and restore duration. Pilot light keeps a minimal core environment ready in the recovery Region, such as a scaled down database and networking, so business systems can scale up quickly. Warm standby runs a scaled down but functional copy of the environment, cutting recovery time at steady cost. Multi site active active serves production in multiple Regions concurrently, achieving the smallest RTO and RPO with the highest cost and data consistency complexity.

The four strategies are a spectrum applied per workload, not a single estate choice. Payment authorisation tiers with a four hour RTO and fifteen minute RPO may fit warm standby with frequent replication. Reporting with a day of tolerance fits backup and restore. The exam expects candidates to read RTO and RPO values in the stem and select the cheapest strategy that meets them, resisting the default answer of active active everywhere. Infrastructure as code makes pilot light and warm standby environments deployable and testable, which shrinks recovery time without permanent duplicate production cost.

Strategy selection sharpens when recovery objectives are challenged by owners rather than accepted as initial requests. A four hour RTO that nobody has priced can quietly demand warm standby spend for systems whose business impact tolerates a day, while a fifteen minute RPO accepted casually can mandate continuous replication for data whose loss window the business would happily trade for backup economics. The architecture workshop therefore presents each objective with its strategy cost curve, and owners sign the combination they fund. Data gravity complicates the cheapest path, because a warm standby in a distant Region still needs application tiers, secrets, certificates and integration endpoints deployed there, and those dependencies often push pilot light designs toward warm standby in practice. Testing cadence must match change rate, since a standby exercised annually in an estate deploying weekly is a historical artefact. Regulator and customer communication duties also enter recovery objectives, because a technically recovered service whose status communication lags creates a second incident. Professional DR design records objectives, funded strategies, measured lag and exercise results per workload, so leadership reviews recovery as a purchased capability with evidence rather than a diagram with intentions.

### Data replication choices behind each strategy

Data movement behind a DR strategy must match the RPO. RDS and Aurora automated backups with point in time recovery support restore based strategies with RPO determined by backup and transaction log retention. Cross Region read replicas and Aurora global databases replicate continuously with measurable lag, supporting pilot light and warm standby with RPO in minutes or seconds depending on lag. S3 cross Region replication and backup vault copies support object and file recovery. DynamoDB global tables replicate item changes across Regions for multi site patterns with per item consistency acceptance. Measured lag under load, not vendor adjectives, sets the honest RPO number.

Application tier readiness completes the strategy. A warm standby database with no deployable application architecture behind Route 53 failover is a half design. Infrastructure as code templates, AMIs, container images and configuration must exist in the recovery Region under the same change control as production, tested by actually failing over in DR exercises. DNS failover with health checks and short TTL values directs users, while data tier promotion steps are automated runbooks with timed gates. The regulator finding in the scenario is answered only when a timed exercise proves recovery inside four hours at fifteen minutes data loss.

### Cost, complexity and testing discipline

DR cost is dominated by running duplicate capacity and replicating data continuously. Pilot light minimises running cost while accepting scale up time during recovery. Warm standby pays for scaled down running capacity continuously. Multi site active active pays near double production cost plus cross Region transfer and consistency engineering. Backup and restore pays storage for copies and retrieval time during recovery. The design states the monthly DR cost per workload beside its RTO and RPO, so leadership funds objectives knowingly instead of discovering them in the bill.

Testing is a strategy component, not an optional extra. Game days and scheduled DR exercises fail over pilot light environments, restore backups into isolated accounts, measure achieved RTO and RPO, and record gaps as engineering tickets. An untested warm standby decays as production changes, because AMIs, schemas and DNS drift away from the recovery copy. Runbook automation through Systems Manager and pipeline triggered deployments keep recovery environments current. The exam repeatedly rewards answers that include tested recovery, measured objectives and per workload strategy selection over monolithic designs.

## How it works in practice

Assign strategies per workload from the objectives, replicate data to match each RPO, and prove recovery by exercise. The command block starts an AWS Backup on demand recovery point shape for the restore based tier.

```bash
aws backup list-recovery-points-by-backup-vault --backup-vault-name payments-vault --region us-west-2
aws backup describe-recovery-point --recovery-point-arn arn:aws:backup:us-west-2:111122223333:recovery-point/0123456789abcdef0 --region us-west-2
```

Step 1: record RTO and RPO per workload with business owners. Reporting accepts backup and restore. Payment services require warm standby. Static content tiers with multi Region serving already meet objectives through CDN and replicated objects.

Step 2: replicate payment data continuously to the recovery Region with measured lag alarms tied to the fifteen minute RPO. Deploy pilot and standby application capacity from the same infrastructure templates as production.

Step 3: publish DNS failover with Route 53 health checks and a short TTL for the payment endpoint, and automate standby promotion steps as runbooks with timed gates and rollback criteria.

Step 4: run a timed failover exercise in a maintenance window, measure achieved RTO and RPO against objectives, fix gaps, and repeat quarterly so drift cannot silently invalidate the design.

### Comparison

| Strategy | Typical RTO and RPO shape | Running cost |
| --- | --- | --- |
| Backup and restore | Hours to a day, RPO by backup frequency | Storage copies only |
| Pilot light | Tens of minutes to hours to scale up | Minimal core environment |
| Warm standby | Minutes to tens of minutes | Scaled down functional environment |
| Multi site active active | Near zero downtime, seconds of data loss risk | Near duplicate production everywhere |

:::predict A payment service needs an RTO of 4 hours and an RPO of 15 minutes; the latest restore exercise took 9 hours, while the reporting tier tolerates a day of recovery. Which strategy should the owner fund for each workload?
Use a recovery strategy that meets each workload's objective. The payment tier needs a faster recovery path than the tested backup-and-restore plan, so evaluate a warm standby with continuous replication and measured lag under 15 minutes. Keep backup and restore for reporting if its restore duration and backup frequency meet the one-day objectives. Record the monthly cost and prove the payment path in a timed exercise. Do not select active-active by default because it costs more and adds consistency work without evidence that these objectives require it.
:::

:::warning Common pitfalls
- Selecting active active for every workload regardless of its stated objectives.
- Quoting RPO from replication marketing instead of measured lag under production load.
- Keeping a standby database with no deployable application tier or DNS failover behind it.
- Treating backup existence as recovery proof without a timed restore exercise.
- Letting standby environments drift from production AMIs, schemas and configuration.
:::

:::exam-lens Exam focus
- Derive the strategy per workload from its RTO and RPO values.
- Match data replication lag to the RPO and measure it continuously.
- Deploy recovery environments from the same templates as production.
- Fail users over with health checks and short TTL values.
- Prove objectives with timed exercises and close the gaps found.
:::

## Summary

- RTO bounds downtime, RPO bounds data loss.
- Cheaper strategies trade longer recovery for lower running cost.
- Pilot light, warm standby and active active form a cost spectrum.
- Lag measurement sets the honest RPO.
- Untested DR is assumed DR, which is no DR at all.
