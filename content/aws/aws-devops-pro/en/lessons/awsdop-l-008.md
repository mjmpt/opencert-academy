---
id: awsdop-l-008
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-4
lang: en
title: Choose deployment strategies by platform
summary: Match rollout behavior, health evidence, and rollback design to EC2, ECS, and Lambda.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'DOP-C02 Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Implement deployment strategies for instance, container, and serverless environments
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: '2026-12-13'
  expect:
  - minimum healthy hosts
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuring-alias-routing.html
  title: Implement Lambda canary deployments using a weighted alias
  checked: '2026-12-13'
  expect:
  - distribute the traffic between the two function versions
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A retail platform runs a customer API on an EC2 Auto Scaling group, an ECS service, and a Lambda function. A release caused increased errors, and the team discovered that each platform had a different traffic-shift mechanism. The release manager needs choices that limit impact, define health evidence, and provide a rollback path across these platforms.
:::

## What you need to know

### Match strategy to compute platform

The DOP-C02 task statement expects you to compare deployment methods across EC2, ECS, EKS, and Lambda; distinguish mutable from immutable patterns; understand storage patterns; configure permissions and agents; troubleshoot deployments; and use methods such as blue/green and canary. Start with the platform and the failure domain. A strategy controls how new code reaches capacity and how traffic reaches that code. It does not by itself prove the application is healthy or that rollback will preserve data compatibility.

An in-place EC2 deployment updates existing instances. It can reduce spare capacity needs, but the fleet temporarily contains mixed versions and deployment hooks or health checks must handle partial progress. A blue/green deployment prepares a replacement environment and shifts traffic after validation. It can simplify reversal by returning traffic to the old environment, but requires capacity and careful handling of stateful data, sessions, and external side effects. Immutable infrastructure replaces instances or task sets rather than modifying them in place. Mutable patterns change an existing resource; immutable patterns create a replacement and retire the old one after validation.

### CodeDeploy configurations and ECS traffic shifting

CodeDeploy deployment configurations define rules and success or failure conditions that depend on the compute platform. For EC2/on-premises deployments, a configuration specifies minimum healthy hosts, with optional zonal values. The default configuration is `CodeDeployDefault.OneAtATime` if none is specified. `AllAtOnce`, `HalfAtATime`, and `OneAtATime` trade speed for the number of hosts updated concurrently and the success criteria. Do not interpret “one at a time” as an absolute guarantee that every failure is rolled back automatically. Read the documented deployment outcome rules and configure alarms and rollback behavior for the application.

For ECS, deployment configuration controls traffic shifting to the updated task set. CodeDeploy supports canary, linear, and all-at-once approaches for ECS. Canary exposes a smaller initial portion before the rest; linear increases traffic in increments; all-at-once switches in one step. More gradual shifts give observation time but extend deployment duration and require meaningful alarms. The service must have a viable previous task set and compatible load balancer setup for the chosen strategy. A deployment controller and service configuration determine which modes are available.

### Lambda aliases and serverless releases

Lambda versions are published snapshots, and an alias can route traffic between up to two published versions of the same function. A weighted alias is a canary mechanism. The two versions need compatible execution role and dead-letter queue configuration, and the alias cannot point to `$LATEST` as its weighted target. Low invocation volume can produce noticeable variance from the configured traffic percentage because routing is probabilistic. Use version-specific telemetry and business-level indicators, not only the configured weight, to judge results.

CodeDeploy with AWS SAM can automate a rolling Lambda deployment using weighted alias routing, manage rollback, and respond to deployment alarms when configured. The alias is the traffic control point; invoking `$LATEST` directly bypasses the intended release boundary. Rollback restores routing to a prior version, but it does not reverse database writes or external effects performed by the new code. Keep schema changes backward compatible across the overlap period, and design idempotent handlers where retries may occur.

### Health, rollback, and storage

A deployment needs explicit success criteria. These may include instance health, load balancer health, application error rates, latency, or a business metric. Choose alarms with a window and threshold that can detect a bad release without being dominated by normal noise. Deployment automation can halt or roll back when a configured alarm fires, but only if the alarm is connected to that deployment mechanism and the rollback target remains available. Confirm that dashboards distinguish versions, task sets, or deployment groups.

Storage often outlives compute. EBS volumes, EFS file systems, and S3 objects have different attachment and sharing patterns. Replacing compute does not necessarily restore data to a prior state. If a release changes data formats, use an expand-and-contract sequence: add compatible schema first, deploy code that handles both forms, migrate data, then remove old support in a later change. Snapshot or backup policy should be selected from recovery requirements, not assumed from the deployment strategy.

| Strategy | Traffic behavior | Useful when | Main operational concern |
|---|---|---|---|
| EC2 in-place, one at a time | Updates hosts sequentially | Capacity is limited and app tolerates mixed versions | Slow release; host health and hooks matter |
| EC2 blue/green | Shifts to replacement fleet | Fast traffic reversal and parallel capacity are available | Capacity cost and state compatibility |
| ECS canary or linear | Shifts load gradually to new task set | Metrics can validate a limited exposure | Alarm quality and observation duration |
| ECS all-at-once | Moves traffic in one change | Release is low risk or rapid transition is required | Broad impact if validation is insufficient |
| Lambda weighted alias | Splits invocations between published versions | Small exposure with version-aware monitoring | Low-volume statistical variance and side effects |

## How it works in practice

The retail API team selects a CodeDeploy blue/green deployment for EC2 because it can keep the existing fleet available while the replacement is checked. The team first validates that both fleets can reach required data services and that session state is externalized. It deploys to the replacement group, runs health checks, reviews application alarms, and then shifts traffic. The previous fleet remains available for the agreed observation period. The runbook says which deployment state and alarm evidence permits traffic reversal, and who can initiate it.

The ECS service uses a canary configuration. A small traffic portion reaches the new task set first. CloudWatch alarms cover increased 5xx responses and latency, with dimensions or logs that identify the task set or release. The pipeline pauses for observation before advancing. If an alarm triggers, the deployment fails and the team follows the configured rollback. They verify the previous task set remains healthy and that the load balancer target group registration matches expectations. They do not infer success solely because tasks entered a running state.

The Lambda handler is published as versions 41 and 42, then an alias named `live` routes a small configured share to version 42. A representative CLI update has this shape:

```bash
aws lambda update-alias \
  --function-name order-status \
  --name live \
  --routing-config 'AdditionalVersionWeights={"42"=0.05}'
```

The team checks the alias target and routing configuration before release, then monitors error rate and latency by executed version. When traffic volume is low, the observed split may differ from five percent. The team checks the executed version and allows for sampling variance. After observation, it increases the weight or moves traffic to version 42. If health degrades, it points the alias back to version 41.

Test rollback outside production. Include health checks, routing, data compatibility, and permissions. Verify the CodeDeploy agent for EC2, separate image pull permissions from the application task role, and reserve Lambda alias updates for the deployment role.



### Platform-specific rollout evidence

A service update contains an EC2 application change and a container task definition change. The team defines a health signal for each target: instance health and application checks for EC2, and task health plus service-level request results for the container service. Deployment progression waits for the relevant signal rather than assuming that a successful API response means the new code is healthy. The change owner also confirms the rollback path before starting. If the container health check fails while EC2 remains healthy, the container rollout pauses or rolls back according to its deployment configuration. The evidence is kept separate because each platform reports different states and has different recovery behavior. A shared dashboard can summarize both, but the underlying gate must preserve the meaning of each platform’s status.

:::predict Evidence: An EC2 rollout reports healthy instances while a container task health check is failing in the same service release. Should the team use the EC2 health result to authorize the full rollout?
No. Evaluate health using the signal for each platform and stop the affected rollout until its service-specific health check passes or the deployment is rolled back.
:::

:::warning Common pitfalls
- **Choosing a strategy by name alone.** Check platform-specific behavior, capacity, and success criteria.
- **Assuming rollback reverses data changes.** Plan for schema and external side-effect compatibility.
- **Using weak or unversioned health signals.** Make alarms identify the release being evaluated.
- **Treating a Lambda weight as an exact request count.** Routing is probabilistic, especially at low volume.
- **Updating EC2 hosts without checking agent and hook health.** Validate deployment prerequisites before rollout.
- **Removing the old environment immediately.** Retain a known-good rollback target for the defined observation window.
:::

:::exam-lens Exam focus
- Compare mutable in-place changes with immutable replacement environments.
- Select EC2, ECS, or Lambda deployment controls appropriate to the target compute platform.
- Relate canary, linear, and all-at-once traffic behavior to risk and observation needs.
- Identify the role of health alarms, deployment permissions, and agents in a safe rollout.
- Account for storage and data compatibility when planning rollback.
:::

## Summary

- Deployment configuration behavior varies by compute platform.
- In-place changes save replacement capacity but can expose mixed versions.
- Blue/green keeps parallel environments, while canary and linear approaches shift traffic gradually.
- Lambda weighted aliases route between published versions and rely on probabilistic distribution.
- Alarm quality, permissions, and rollback testing determine whether automation is useful.
- Reverting code does not automatically undo data changes or external side effects.
