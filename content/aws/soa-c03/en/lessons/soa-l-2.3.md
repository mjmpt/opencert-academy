---
id: soa-l-2.3
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-2.3]
lang: en
title: "Centralised backups with AWS Backup plans and vaults"
summary: "Backup plans, rules, vaults, lifecycle and retention in AWS Backup, and how a central plan protects many resources at once."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup"
    checked: 2026-12-08
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/about-backup-plans.html
    title: "Backup plans in AWS Backup"
    checked: 2026-12-08
    expect: ["lifecycle", "retention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An audit finding says that backups for the finance account are scattered. Some EBS volumes have snapshots made by a script, some databases have automated snapshots with a different retention, and two file systems have no backup at all. The auditor asks for one place that shows which resources are protected, how long each copy is kept, and where the copies are stored. Your change ticket asks you to move all backups into one central service with a single policy that the team can review.
:::

## What you need to know

### What AWS Backup does

AWS Backup is a managed service that creates, moves and restores backups for many AWS resources from one place. The documentation describes it as a way to centralise backup configuration for supported services. Each service still keeps its own features, but AWS Backup gives you one view, one policy language and one audit trail.

The core objects are the **backup plan**, the **backup rule**, the **resource assignment**, the **backup vault** and the **recovery point**. A recovery point is the stored backup that you can restore from. A vault is the container that holds recovery points and controls their encryption and access.

### Backup plans and rules

A **backup plan** is a named policy. It holds one or more **rules**. Each rule defines when a backup runs, which vault stores the result, how long the copy is kept, and whether it moves to colder storage. The documentation describes the lifecycle and retention settings as part of each rule. A typical rule might say: create a daily backup at 02:00 UTC, store it in the vault `finance-vault`, move it to cold storage after 30 days, and delete it after 365 days.

Lifecycle and retention are separate ideas. **Lifecycle** decides when a recovery point moves to a cheaper storage tier. **Retention** decides when the recovery point is deleted. A rule can move a backup to cold storage and keep it for a longer period. Check the cold storage rules for your resource type before you set a short lifecycle, because the rules decide what a move costs.

### Resource assignments

A plan does nothing until you **assign resources** to it. An assignment selects resources by ID or by tag. Tag-based assignment is the more scalable choice, because a new volume with the tag `backup=finance-daily` is protected automatically the next time the plan runs. The auditor's question "which resources are protected?" is answered by looking at the assignments.

Tag discipline matters. A resource without the tag is not protected, and nothing warns you unless you check. Add a periodic report of resources that match no plan, and review it.

### Backup vaults and access control

Each rule stores its recovery points in a **backup vault**. Vaults are encrypted, and you can use a customer managed key for them. Access to the vault is controlled by IAM and by the vault access policy. Separating the vault from the team that runs the workloads makes it harder for one mistake or one compromised account to delete every copy. Use a separate account or a separate vault for the copies that must survive an incident.

### Comparing backup approaches

| Approach | Where the policy lives | Good for | Limitation |
|---|---|---|---|
| AWS Backup plan | One central policy | Many services and accounts | Only for supported resource types |
| Native automated snapshots | Each service | One service, simple needs | Several places to check |
| Custom script | Your code | Unusual resources | You own the failures and the audit |

## How it works in practice

The team builds one plan for the finance account. The steps:

1. Create a backup vault named `finance-vault`, encrypted with the team's customer managed key.
2. Create a plan `finance-daily` with one rule: daily at 02:00 UTC (the schedule expression is in UTC), store in `finance-vault`, move to cold storage after 30 days, delete after 365 days.
3. Assign the resources by tag `backup=finance-daily`.
4. Check the first run, and check that the old scripts are switched off so they do not create duplicate copies.

With the AWS CLI v2:

```bash
aws backup create-backup-vault \
  --backup-vault-name finance-vault \
  --encryption-key-arn arn:aws:kms:eu-west-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab

aws backup create-backup-plan --backup-plan '{
  "BackupPlanName": "finance-daily",
  "Rules": [{
    "RuleName": "daily-0200",
    "TargetBackupVaultName": "finance-vault",
    "ScheduleExpression": "cron(0 2 * * ? *)",
    "Lifecycle": {"MoveToColdStorageAfterDays": 30, "DeleteAfterDays": 365}
  }]
}'

aws backup create-backup-selection \
  --backup-plan-id PLAN-ID-FROM-PREVIOUS-OUTPUT \
  --backup-selection '{
    "SelectionName": "finance-tagged",
    "IamRoleArn": "arn:aws:iam::111122223333:role/service-role/AWSBackupDefaultServiceRole",
    "ListOfTags": [{"ConditionType": "STRINGEQUALS", "ConditionKey": "backup", "ConditionValue": "finance-daily"}]
  }'
```

The plan ID comes back from `create-backup-plan`, so replace the placeholder with it. Check the first result with `aws backup list-backup-jobs --by-backup-vault-name finance-vault`. Each job shows its state, the resource and the recovery point ARN.

Verify the retention numbers with `aws backup list-recovery-points-by-backup-vault --backup-vault-name finance-vault`. Look at the lifecycle fields and the expiry date for one recovery point. A value that does not match the policy is an incident, not a cosmetic issue.

### Restore practice

A backup that has never been restored is an assumption. Schedule a restore test each quarter. Pick one recovery point, restore it to a test location, and check the data. Record the time the restore took, because that is the recovery time the business will ask for.


## Proving that a backup policy covers the resource

A quarterly review finds that the finance account has 74 tagged resources, while the AWS Backup report lists 61 protected resources. The missing 13 are not all the same type. Nine EBS volumes have an older script-created snapshot, two file systems have no recovery point, and two database resources are excluded by a tag condition. The team initially suggests that the backup service is delayed. However, the last backup job for an included EBS volume completed successfully, and the resource assignment report confirms that the two database resources do not match the policy selection. A delay may explain one recent recovery point, but it does not explain an excluded assignment or missing file-system coverage.

Separate policy design from job execution. A backup plan defines rules, schedules, lifecycle settings, and retention. A backup vault stores recovery points and can apply access controls. Resource assignments determine which supported resources receive the plan. A completed job proves that one job ran; it does not prove that every intended resource is assigned. Likewise, finding an old snapshot does not prove it meets the current retention, account, or recovery requirements.

The safe remediation is to reconcile the inventory against assignments by resource type and environment tag, correct the two database tag conditions, and add the uncovered file systems to an approved plan after confirming service support and required retention. Keep the legacy snapshot script under review until a successful managed recovery point and restore test are recorded. Do not delete the old copies merely because a central plan exists. Compare recovery point age, lifecycle, vault, and resource ID. Then test a restore into an isolated recovery target and document the expected recovery time and validation steps. A backup policy is operational only when scope, job status, retention, and restore evidence agree.

:::predict The finance inventory has 74 resources and the report has 61; two databases fail the plan’s tag assignment and two file systems have no recovery point. One recent EBS job succeeded. What should be corrected first?
Reconcile policy assignments and coverage by resource type, fix the database tag condition, and add the uncovered file systems to an approved plan. The successful EBS job argues against a general service delay, while the assignment evidence identifies concrete scope gaps. Preserve legacy copies until managed recovery and restore evidence meet the retention requirement.
:::

```oca-lab
{
  "id": "soa-c03-l23-backup-coverage-review",
  "type": "branch",
  "title": "Resolve finance backup coverage gaps",
  "prompt": "Follow the inventory and job evidence to choose a reviewable backup remediation.",
  "start": "scope-check",
  "nodes": {
    "scope-check": {
      "prompt": "The inventory lists 74 resources and the report lists 61. Two databases miss the assignment tag condition, two file systems have no recovery point, and one EBS job succeeded. What comes first?",
      "choices": [
        {
          "label": "Raise the backup service schedule frequency for every resource because the report is short by 13.",
          "verdict": "avoid",
          "outcome": "A broad schedule change misses the observed assignment causes",
          "explain": "More frequent jobs cannot include resources excluded by tags or a missing plan assignment. Fix scope before changing cadence."
        },
        {
          "label": "Reconcile assignment scope by resource type, correct the database tag condition, and include the uncovered file systems in an approved plan.",
          "next": "restore-proof",
          "verdict": "best",
          "outcome": "Specific coverage gaps are tied to policy scope",
          "explain": "The report identifies assignment and coverage gaps. A successful EBS job is not evidence that the other resources are protected."
        }
      ]
    },
    "restore-proof": {
      "prompt": "Assignments are corrected and new recovery points exist. The older script snapshots remain. What evidence is needed before retiring them?",
      "choices": [
        {
          "label": "Restore a representative managed recovery point in an isolated target and record data validation and recovery timing.",
          "verdict": "best",
          "outcome": "The team validates recoverability before changing retention",
          "explain": "A restore test verifies more than job completion. Its results support a deliberate decision about legacy copies and retention."
        },
        {
          "label": "Delete the older snapshots immediately because the central plan now reports the resources as protected.",
          "verdict": "avoid",
          "outcome": "Existing recovery options are removed before validation",
          "explain": "A protected status does not demonstrate that the new recovery points restore usable data. Keep prior copies during validation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
1. **Old scripts still running.** A script and a plan that both copy the same volume double the cost and split the history. Retire the script once the plan is verified.
2. **Retention set without lifecycle.** A short delete without a cold-storage step may be cheaper, but the team must know the rule. Document both values.
3. **Tags missing on new resources.** A resource without the tag is not protected. Check for unassigned resources.
4. **Vault in the same account as the workload only.** An attacker or mistake with that account's permissions can remove the copies. Separate the copies where the risk requires it.
5. **No restore test.** The first restore should not happen during an incident. Test each quarter.
:::

:::exam-lens Exam focus
- Create a backup plan with a rule that sets a schedule, a vault, lifecycle and retention.
- Assign resources to a plan by tag so that new resources are covered automatically.
- Explain the difference between lifecycle (move to cold storage) and retention (delete).
- Describe the role of a backup vault and how its access can be restricted.
- Choose AWS Backup or a service-native backup for a given requirement, and justify the choice.
:::

## Summary

- AWS Backup centralises backup plans for many supported resources.
- A plan holds rules. Each rule sets the schedule, the vault, the lifecycle and the retention.
- Assign resources by tag so new resources are protected without a manual step.
- Lifecycle moves a recovery point to cold storage. Retention deletes it.
- Keep vault access narrow, and separate copies from the workload when the risk requires it.
- Test restores on a schedule and record the time they take.
