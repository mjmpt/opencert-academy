---
id: awsdop-l-015
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-3
lang: en
title: Inventory and desired state across a managed fleet
summary: Use Systems Manager Inventory and State Manager to discover fleet configuration and keep approved settings
  in place.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: 'Content Domain 2: Configuration Management and IaC'
  checked: '2026-12-13'
  expect:
  - Automating system inventory, configuration, and patch management
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-inventory.html
  title: AWS Systems Manager Inventory
  checked: '2026-12-13'
  expect:
  - The shortest collection interval is every 30 minutes
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-state.html
  title: AWS Systems Manager State Manager
  checked: '2026-12-13'
  expect:
  - State Manager is a secure and scalable configuration management service
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - Using patch policies is the recommended method for configuring your patching operations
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
A regional healthcare software provider has 280 EC2 instances across development, staging, and production accounts. A quarterly audit finds inconsistent agent versions, missing endpoint protection on several hosts, and patch records that arrive days after a change window. Operators currently run separate shell scripts from jump hosts. The platform team needs a repeatable, centrally visible way to inventory nodes and maintain approved configuration without granting broad interactive access.
:::

## What you need to know

### Start with visibility, then enforce

Large scale automation begins with a reliable description of the fleet. AWS Systems Manager Inventory collects metadata from managed nodes, including installed applications, AWS components, network settings, services, tags, and Windows updates. It answers questions such as which nodes have an approved agent version. It is not a scanner of application data or a substitute for application health monitoring. Treat its output as operational metadata and define which fields matter to a policy.

Inventory data can be targeted to all managed nodes, selected nodes, or tag groups. A resource data sync can collect data into a central Amazon S3 bucket, where teams can query information across accounts and Regions with Athena. This helps answer fleet questions without logging into each instance. Inventory collection is not instantaneous. The documented shortest interval is every 30 minutes, and reporting can take additional minutes. Do not promise minute-by-minute detection from an inventory view.

### Maintain configuration with State Manager

Systems Manager State Manager associates a desired configuration with resources and schedules evaluation. An association can target tags, resource groups, node IDs, or all managed nodes in an account and Region. It can install software at startup, run a script on a schedule, or keep a service running. The association describes what should be true; the document defines the actions that make it true.

The first run normally happens immediately when an association is created. If a change must wait for a defined maintenance period, select the option to apply only at the next cron interval. State Manager supports rate and most standard cron expressions, but its association cron expressions do not support specifying months. Validate schedule semantics before using them to define a compliance promise.

State Manager and Maintenance Windows can both coordinate node operations. Choose State Manager when the goal is ongoing desired-state compliance, such as ensuring an agent remains installed. Choose a Maintenance Window when the goal is a high-priority task that must run during a specified period, such as an approved patch wave. Patch Manager is the patching capability; Quick Setup patch policies provide centralized configuration across an organization.

### Scale safely across a fleet

A fleet-wide association can multiply a small mistake. Start with stable tags that identify environment, application, and maintenance cohort. Separate a canary cohort from broad production. Confirm that managed nodes have the required SSM Agent and instance permissions, and that the document uses least privilege. Use output destinations and retention that support incident review. A successful command status is not the same as proof that the application is healthy.

For patching, distinguish assessment from installation. Patch Manager can scan and report missing patches or scan and install them. A custom patch baseline defines which patches count as approved. AWS states that it does not test patches before they become available through Patch Manager, and Patch Manager does not perform major operating system version upgrades. A safe rollout therefore needs a representative test group, a change window, an application health check, and a rollback or replacement plan outside the patch action itself.

### Select the automation primitive

Use Inventory when the question is what software or configuration exists. Use State Manager when a setting should converge repeatedly toward a desired state. Use Run Command for an on-demand command across managed nodes. Use Automation runbooks when a workflow coordinates multiple AWS resources or requires branching and approval. Use EventBridge to route supported service events to an automation target. These services can work together, but each has a different responsibility.

| Need | Suitable mechanism | Operational boundary |
|---|---|---|
| Discover installed package versions | Systems Manager Inventory | Metadata collection has an interval and reporting delay |
| Keep an agent installed | State Manager association | Requires managed nodes, targets, permissions, and document review |
| Execute an approved one-time command | Run Command | Does not itself define lasting desired state |
| Coordinate a multi-step repair | Systems Manager Automation | Runbook permissions and failure branches require review |
| Patch many accounts and Regions | Quick Setup patch policy | Baselines, windows, and staged rollout still need ownership |

## How it works in practice

The provider first marks existing nodes with tags such as `Environment=prod`, `PatchWave=canary`, and `Service=claims`. Operators verify managed-node status and instance role permissions. They then enable Inventory for the relevant tags and configure a resource data sync to a controlled S3 bucket. An Athena query or Inventory view identifies nodes whose installed agent version is older than the approved version.

The team creates a State Manager association for a reviewed SSM document that checks the agent and installs it only when absent or outdated. The association targets `PatchWave=canary` and runs at a controlled rate. The document writes command output to the approved logging destination. The team checks association status, then verifies agent health through its own monitoring. Only after the canary behaves as expected do they target the next cohort.

For patching, the change owner defines the approved baseline and Quick Setup patch policy, with production accounts included explicitly. A scan run produces compliance evidence before installation. Installation is scheduled in the approved window, and the operations dashboard watches service-level error rate and latency. If those indicators worsen, the on-call operator halts the next cohort and follows the service rollback procedure. Patching automation changes nodes; it does not decide whether a business service can tolerate the resulting behavior.

A useful operational record includes the association identifier, document version, target expression, schedule, execution status, and change ticket. For audit, retain the compliance view and the approval that authorized the patch baseline. Do not copy secret values or full instance state into a ticket. Use IAM roles for service access and scope permissions to the intended nodes, documents, and output locations.

:::predict A quarterly fleet review finds several managed instances missing the required monitoring agent, while inventory data is current for only part of the fleet. What should the operator do before enforcing the desired state broadly?
First establish which instances are managed and whether the inventory gap reflects missing associations, access, or reporting delay. Compare the known instance population with the inventory and compliance records, then test the State Manager association on a representative nonproduction cohort. Confirm that the association installs or maintains the intended agent version and that failures are visible. Expand only after the team can account for the missing records and has a safe response for failed instances.
:::

:::warning Common pitfalls
- **Treating Inventory as live telemetry.** Use it for metadata discovery and account for collection and reporting delay.
- **Targeting every production node immediately.** Validate on a canary cohort, then expand with explicit gates.
- **Assuming an association runs only at its next schedule.** By default, creation triggers an immediate run; set the delayed behavior when needed.
- **Using State Manager for every time-bound operation.** Prefer a Maintenance Window when the task must execute during a named period.
- **Confusing missing patches with patch installation.** Decide whether the run scans only or installs, and review the baseline first.
- **Calling a completed command proof of service health.** Check application signals separately and halt rollout on regression.
:::

:::exam-lens Exam focus
- Match Inventory, State Manager, Patch Manager, Run Command, and Automation to their operational roles.
- Design tag-based targets and staged changes for a large managed-node fleet.
- Explain the difference between recurring desired-state enforcement and a scheduled maintenance task.
- Recognize that inventory is metadata with a collection interval, not instantaneous monitoring.
- Include permissions, compliance evidence, and a canary gate in a safe automation design.
:::

## Summary

- Inventory supplies searchable metadata about managed nodes and can be aggregated across accounts and Regions.
- State Manager associations apply a defined configuration to selected targets on a schedule.
- Quick Setup patch policies centralize patch configuration, while baselines define approved patches.
- Large-scale automation should use bounded targets, reviewed documents, least privilege, and staged rollout.
- Validate application health independently from the success status of a Systems Manager command.
