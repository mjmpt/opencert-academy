---
id: sap-l-5.4
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-5.4]
lang: en
title: "Design operational automation and resilient systems: runbooks, self healing and event driven response"
summary: "Runbooks are reviewed operational code. Attempt limits stop healing loops from amplifying outages. Scoped roles bound automation blast radius. Replacement without diagnosis hides defects. Humans keep novel decisions, automation keeps repetition."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
    title: "AWS Systems Manager Automation (AWS)"
    checked: 2026-12-10
    expect: ["automation"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge (AWS)"
    checked: 2026-12-10
    expect: ["eventbridge"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda (AWS)"
    checked: 2026-12-10
    expect: ["aws lambda"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch (AWS)"
    checked: 2026-12-10
    expect: ["cloudwatch"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
    title: "Amazon EC2 Auto Scaling (AWS)"
    checked: 2026-12-10
    expect: ["auto scaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Operators repeat the same incident steps by hand: restart a hung service, rotate an expired certificate, drain a queue, and patch a fleet across accounts. Scripts live on one laptop and every execution depends on who is on call. You need operational automation that encodes runbooks, heals known failures safely, and leaves humans the novel decisions.
:::

## What you need to know

### Automation runbooks for known operations

AWS Systems Manager Automation defines runbooks as documents of steps with inputs, approvals, retries and notifications, executed under scoped IAM roles across EC2, hybrid and now cloud instances. Automation replaces console clicking for patching fleets, rotating leaked credentials, restarting services, collecting diagnostics and executing the disaster recovery promotion steps from Domain 4. Association schedules run maintenance windows outside business impact, and approval steps insert human gates for destructive or customer impacting actions. Runbook versions are code reviewed infrastructure, so operational change inherits the IaC discipline instead of laptop scripts.

Event driven execution connects signals to runbooks. CloudWatch alarms, EventBridge rules on state changes and Scheduler schedules trigger Automation documents or Lambda functions for known remediations, such as restarting an unhealthy target group member or scaling a queue consumer. Guardrails bound automation blast radius: targets scoped by tag, maximum concurrency, error catch and rollback steps, and automatic stop conditions when remediation does not improve the signal. An automation that restarts a failing service in a loop without a counter becomes an outage amplifier, so every self healing path needs attempt limits and escalation to humans.

Automation safety review deserves the same rigour as production code review because runbooks execute with real privileges against real fleets. Target selection by tag must be tested against tag mistakes, since a mistagged development instance included in a production patch runbook becomes an unplanned change, and parameter validation must reject empty or wildcard targets for destructive documents. Concurrency controls prevent overlapping executions from racing each other during flapping alarms, and idempotency checks make repeated execution safe when events deliver twice. Notification design separates routine success summaries from exception escalations, because operators conditioned to ignore chatty automation miss the one execution that needs them. Rollback steps need the same testing as forward steps, including a rehearsed stop for a runbook mid execution. Cost guardrails close the loop, alarming on automation execution volume and on self healing capacity created, so a defect cannot convert the automation layer into an unbounded scaling engine. Organisations that review runbooks quarterly, prune obsolete automations and game day the dangerous paths keep automation an asset, while estates that accumulate unreviewed scripts eventually meet the automation incident that teaches the lesson publicly.

### Self healing and resilient system behaviour

Resilient systems recover from common failures without human involvement. Auto Scaling replaces unhealthy instances, load balancer health checks drain failing targets, RDS Multi AZ fails over zone loss, and queue consumers scale from depth signals. Application level self healing includes connection pool recycling, cache refresh on stale detection, and feature flag kill switches that disable a broken feature path without redeployment. Infrastructure templates recreate lost resources identically, which is recovery by replacement rather than repair. These mechanisms work when health signals test real user conditions, as the observability lesson emphasised, and when replacement capacity exists in the surviving zones.

Automation design distinguishes healing from hiding. Repeated instance replacement for a bad deployment churns capacity while the defect persists, so health based replacement pairs with deployment rollback signals. Certificate rotation automation renews before expiry and validates the new certificate on targets, because a silent rotation failure becomes tomorrow outage. Queue draining automation scales consumers to a defined maximum with cost alarms, because unbounded consumer scaling against a poison message burns money while the dead letter queue waits for human inspection. Each automation records its actions in CloudTrail and SSM execution history for post incident review.

### Human operations on top of automation

Automation handles the known and repetitive so operators handle the novel and consequential. On call staff receive executions with linked dashboards, approve gated steps, and escalate when automation attempt limits trip. ChatOps and incident tooling invoke runbooks with the same role scoping as scheduled automation, keeping one audited execution path. Training and game days exercise automation failure modes: a runbook with wrong targets, a healing loop against a bad deployment, and an EventBridge rule firing during an unrelated incident. Access to invoke destructive runbooks is a privileged permission set reviewed like production access.

Operational excellence metrics prove the system improves. Measures include mean time to detect, mean time to remediate known failures, automation success rate, manual intervention count and repeat incident rate. Quarterly reviews retire automations that no longer match the estate and promote incident manual steps into runbooks after the second occurrence. The exam expects operational automation answers to combine SSM Automation and EventBridge triggers, scoped roles, attempt limits, approval gates and execution audit, with humans retained for judgement calls. That combination is the operational excellence pillar made concrete.

## How it works in practice

Encode the top five manual incident procedures as Automation runbooks triggered by alarms and schedules. The command block starts an Automation execution shape for a fleet patch runbook.

```bash
aws ssm start-automation-execution --document-name AWS-RunPatchBaseline --parameters InstanceIds=tag:LogicalEnv=prod --region us-east-1
aws events put-rule --name checkout-auto-remediation --event-pattern file://pattern.json --region us-east-1
```

Step 1: inventory repeat manual procedures from incident tickets and select the top five by frequency and risk. Rewrite each as a versioned Automation runbook with scoped roles, target tags, approval gates and rollback steps.

Step 2: trigger known safe remediations from CloudWatch alarms through EventBridge, with attempt limits, concurrency caps and escalation to on call when signals do not recover.

Step 3: add self healing pairs: health based instance replacement with deployment rollback signals, certificate rotation with validation alarms, and queue consumer scaling with dead letter inspection tasks.

Step 4: measure automation success, mean time to remediate and manual intervention counts monthly, game day the dangerous automations quarterly, and promote each repeat manual incident step into a runbook after its second occurrence.

### Comparison

| Automation pattern | Handles | Guardrail |
| --- | --- | --- |
| Scheduled Automation runbook | Patching, rotation and maintenance windows | Approval gates and scoped target tags |
| Alarm triggered remediation | Known service failure recovery steps | Attempt limits with human escalation |
| Health based replacement | Failed instances and targets | Deployment rollback signals to stop churn loops |
| Event driven scaling | Queue depth and schedule based demand | Maximum concurrency and cost alarms |
| Kill switch feature flags | Broken feature path in production | Flag change audit and owner review |

:::predict An alarm-triggered remediation restarts a failing service every minute, but the error rate does not fall and the replacement capacity keeps growing. What change should the automation owner make?
Stop the repeated action and bound the runbook with an attempt limit, concurrency cap, and a clear escalation condition. Check whether a deployment defect or dependency failure is causing the health signal before restarting more instances. Use a scoped role and target tags, capture each execution in the audit history, and make rollback or stop behaviour explicit. Route the unresolved incident to a human with the linked dashboard and runbook context. Healing should address a known failure mode, not amplify an unknown one.
:::

:::warning Common pitfalls
- Automating a restart loop with no attempt limit against a defective deployment.
- Running runbooks under broad administrator roles across every account.
- Healing instances while hiding the deployment defect that keeps failing health checks.
- Keeping runbooks as laptop scripts outside version control and audit.
- Triggering destructive automation from alarms with no approval or stop condition.
:::

:::exam-lens Exam focus
- Encode repeat procedures as versioned Automation runbooks with scoped roles.
- Trigger safe remediations from alarms and schedules through EventBridge.
- Bound every automation with attempt limits, concurrency caps and escalation.
- Pair self healing with rollback signals so defects surface instead of churning.
- Measure remediation time and promote repeat manual steps into runbooks.
:::

## Summary

- Runbooks are reviewed operational code.
- Attempt limits stop healing loops from amplifying outages.
- Scoped roles bound automation blast radius.
- Replacement without diagnosis hides defects.
- Humans keep novel decisions, automation keeps repetition.
