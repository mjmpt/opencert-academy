---
id: sap-l-5.1b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-5.1]
lang: en
title: "Operating infrastructure as code: drift, updates, replacement and multi account deployment"
summary: "Drift is a process signal, not just a resource state. Replacement behaviour must be previewed for stateful resources. Percentage rollouts bound infrastructure blast radius. Stack deletion is a data governance decision. Pipelines stay authoritative when console paths are restricted."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
    title: "CloudFormation StackSets concepts (AWS)"
    checked: 2026-12-10
    expect: ["stacksets"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation (AWS)"
    checked: 2026-12-10
    expect: ["cloudformation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
    title: "AWS Config (AWS)"
    checked: 2026-12-10
    expect: ["aws config"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS)"
    checked: 2026-12-10
    expect: ["security best practices in iam", "least privilege"]
  - url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
    title: "What is the AWS CDK (AWS)"
    checked: 2026-12-10
    expect: ["aws cdk", "cloud development kit"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A platform team adopts templates, then discovers three live problems. Drift alerts fire weekly because incident fixes were made in the console, a stack update tries to replace a production database, and rolling a network fix to 40 accounts means forty manual deployments. You need IaC operations that handle drift, protect stateful resources, and deploy across accounts as one controlled operation.
:::

## What you need to know

### Drift detection and correction discipline

CloudFormation drift detection compares live stack resources with the template and reports drifted, in sync or not checked states per resource. Drift is corrected by updating the template to match an intentional live change, reverting the live change through a stack update, or importing resources that were created outside the template so the template becomes their record. Which correction is right depends on intent: an emergency firewall opening during an incident should be reviewed after the incident and either codified with a ticket or reverted with a change record. Silent acceptance of drift recreates the console managed estate with template decoration.

Frequent drift in one stack type signals a process defect rather than operator error. Causes include resources that self modify such as Auto Scaling desired capacity managed by scaling policies, third party controllers writing tags, and teams with console permissions who bypass the pipeline. Fixes live in IAM policy that restricts mutating console access in production accounts, template design that models the self modifying behaviour, and incident procedures that require a follow up template change within a defined window. CDK and Terraform estates have analogous drift concepts through plan operations, and the operational discipline transfers across tools.

Replacement policy design protects the data path that stack operations can otherwise destroy casually. DynamoDB tables, RDS instances, S3 buckets and load balancers each react differently to replacement, and the consequences range from endpoint changes clients must rediscover to outright data unavailability. DeletionPolicy retain on a bucket preserves objects through stack deletion for later governed disposal, while snapshot policies on volumes and databases create recovery points before replacement, and both choices must be deliberate per resource rather than copied boilerplate. Update ordering matters within a stack as well, because security group references, IAM policies and application configuration must change in an order that never leaves a window where the application cannot authenticate or connect. Rollback behaviour completes the picture, since CloudFormation rollback restores prior resource configuration for many failures but cannot undo data written by a partially rolled out application. Teams rehearse stack rollback in staging with the same seriousness as deployment, timing the operation and verifying data state after forced failure. Multi account rollouts add blast radius control through percentage deployment and halt criteria, turning the central pipeline into the organisation change safety system for infrastructure.

### Safe updates and replacement protection

Stack updates apply template changes to live resources. Some changes update in place, others replace the resource, and replacement of stateful resources such as databases, load balancers and volumes can cause downtime or data pathway changes. Change sets preview the action per resource before execution, which is mandatory practice for production stateful stacks. Deletion policies and update replace policies control behaviour on replacement and deletion, such as retaining a bucket or snapshotting a volume before deletion where the design requires it. Rollback on failure returns the stack to its prior state for many error classes, but data written during a partial rollout is not rolled back, so application level rollback planning remains necessary.

Update sequencing protects data migrations. Database schema changes deploy through the application pipeline with backward compatible steps, not as a surprise inside an infrastructure stack update. Maintenance windows and snapshot before update procedures are recorded per stateful stack. The exam expects candidates to choose change sets, replacement policies and rollback awareness for production, and to reject direct apply of unreviewed templates to stateful resources. An IaC operation that can replace a production database because the template parameters changed is a design failure even when the template itself is valid.

### Multi account and multi Region deployment

CloudFormation StackSets deploy a template to multiple accounts and Regions from an administration account, with service managed permissions through IAM roles in target accounts. Deployment options control failure tolerance, concurrency and ordering such as deploying to a percentage of fleet before proceeding. That percentage rollout is the IaC equivalent of canary deployment for infrastructure baselines, and it bounds the blast radius of a defective network or IAM template. CDK pipelines and Terraform workspace patterns solve the same fan out problem in their ecosystems, with remote state and locking discipline replacing StackSets mechanics.

Account vending connects here: a new account receives baseline StackSets for logging, Config, network and IAM before workloads land, which is the landing zone automation from Domain 2 expressed as IaC operations. Cross account roles for StackSets administration are scoped principals in the security model, and template changes themselves flow through the central pipeline with review. The professional IaC operation therefore covers drift correction, protected updates and fanned out deployment as one system whose failure modes are rehearsed, because an untested replacement or fan out defect is itself an outage class.

## How it works in practice

Turn on scheduled drift detection, require change sets for stateful stacks, and roll baseline changes by StackSet percentage. The command block checks drift status and creates a change set for review.

```bash
aws cloudformation detect-stack-drift --stack-name prod-network --region us-east-1
aws cloudformation create-change-set --stack-name prod-data --change-set-name review-2026-12 --template-body file://data.yaml --region us-east-1
```

Step 1: schedule drift detection for production stacks weekly, route drift findings to stack owners with a correction deadline, and restrict production console mutations by IAM policy so the pipeline is the normal path.

Step 2: require change set review for every stateful stack update, set deletion and replacement policies deliberately per resource, and snapshot databases before updates that can replace instances.

Step 3: convert baseline account stacks to StackSets administered from the central account, and roll template changes to a small percentage of accounts before full fleet deployment.

Step 4: after each incident console fix, file the template correction or revert task in the incident follow up, and close drift only when live state and template agree by decision record.

### Comparison

| Operation | Protects against | Mechanism |
| --- | --- | --- |
| Scheduled drift detection | Forgotten console changes | Per resource drift report to owners |
| Change set review | Surprise replacement of stateful resources | Preview of update actions before execution |
| StackSets percentage rollout | Defective baseline reaching every account | Staged fleet deployment with failure tolerance |
| Deletion and replace policies | Accidental data loss on update or removal | Retain, snapshot or block per resource intent |
| Pipeline only production access | Bypass of review under time pressure | IAM restriction with break glass logging |

:::predict A stack drift check finds that a production database was manually resized in the console, and the proposed template update says it will replace the database. What should the operator do before applying the update?
Pause the update and reconcile the deployed state with the intended template. Inspect the change set and replacement behaviour for the stateful database, confirm backup and recovery evidence, and obtain owner approval for any required replacement window. Correct drift through the governed template path, with protections and staged rollout appropriate to the resource. Do not treat drift correction as harmless when it could replace data-bearing infrastructure. Record the approved target state and verify it after deployment.
:::

:::warning Common pitfalls
- Accepting weekly drift as background noise instead of correcting intent.
- Applying template updates directly to production databases without a change set preview.
- Deploying a network template to forty accounts at full concurrency with no canary scope.
- Deleting stacks whose data retention and dependent stacks were never checked.
- Allowing routine console mutation in production accounts that own stacks.
:::

:::exam-lens Exam focus
- Detect drift on a schedule and correct it by decision, not by habit.
- Preview stateful stack changes with change sets and replacement policies.
- Fan out baselines with StackSets in staged percentages.
- Restrict production mutation to pipelines with logged break glass exceptions.
- Close incident loops by codifying or reverting emergency console changes.
:::

## Summary

- Drift is a process signal, not just a resource state.
- Replacement behaviour must be previewed for stateful resources.
- Percentage rollouts bound infrastructure blast radius.
- Stack deletion is a data governance decision.
- Pipelines stay authoritative when console paths are restricted.
