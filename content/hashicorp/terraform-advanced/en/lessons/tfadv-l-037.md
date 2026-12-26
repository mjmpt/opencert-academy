---
id: tfadv-l-037
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-6a
lang: en
title: Follow an HCP Terraform run from commit to apply
summary: Trace a VCS-driven run through planning, policy checks, approval, application, and operational review.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/manage
  title: Manage and view runs (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Each workspace in HCP Terraform includes a list of its current, pending, and historical runs
  - The code commit associated with the run
- url: https://developer.hashicorp.com/terraform/cloud-docs/workspaces
  title: Workspaces (HashiCorp)
  checked: '2026-12-13'
  expect:
  - HCP Terraform performs Terraform runs on its own disposable virtual machines
  - using that workspace's configuration, variables, and state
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
A regional healthcare software company uses HCP Terraform to manage its production network. A pull request updates a subnet route, and the platform team must show which revision was planned, whether policy checks passed, who authorized the change, and what Terraform actually applied. A prior incident involved an engineer reviewing one plan while a later commit triggered another run, so the team needs to connect each decision to its exact run.
:::

## What you need to know

### A run is a sequence with evidence

An HCP Terraform run is the service's execution of Terraform for a workspace. A run can be triggered by a connected version control change, an API or CLI request, or an operator action, depending on the workspace configuration. The important unit for review is the run record, not a notification or a green check mark in a source control pull request. The run record carries the context needed to distinguish a proposed change from the one that eventually reached infrastructure.

The run details identify status, associated commit when applicable, how and when it started, the initiating user when applicable, an event timeline, and plan or apply output. These details answer different questions. The commit identifies configuration provenance. The initiator and trigger explain why work began. The timeline shows progression. The plan describes proposed resource actions, while apply output records the execution outcome. A run can stop before apply, so a successful plan does not by itself prove a change was applied.

With remote operations enabled, which is the default for HCP Terraform workspaces, HCP Terraform runs Terraform on disposable virtual machines using that workspace's configuration, variables, and state. That execution context is useful for consistency because the run uses the workspace's configured inputs rather than depending on an operator's laptop. It does not remove the need to inspect which workspace, variable values, credentials, and commit are involved. A run for staging cannot be treated as evidence for production merely because it came from the same repository.

### Understand the stages and gates

The run workflow typically moves from configuration acquisition to initialization and planning, then through checks and a decision about whether to apply. Exact stages depend on trigger, settings, and enabled features. A plan-only run can end after calculating proposed changes. A run that requires confirmation pauses so an authorized person can inspect the plan and choose whether to continue. A policy check can also affect the path. A hard-mandatory policy failure blocks continuation, while a soft-mandatory failure can permit an authorized override. The existence of an override is a governance exception, so reviewers should record why it was allowed.

Do not collapse plan, approval, and apply into one event. The plan is calculated from a configuration and state at a point in time. Approval authorizes a particular pending run. Apply performs operations from the approved run. A new commit can create a different run and plan. The earlier review does not transfer to the new revision. If the run is discarded, canceled, or fails, no successful apply should be inferred from its plan output.

Run controls depend on both status and permissions. An operator with permission to apply runs may see actions such as Confirm & Apply when a plan requires confirmation, Discard Run when a confirmation or soft-mandatory failure is pending, or Cancel Run while planning or applying is active. Override & Continue is tied to a soft-mandatory policy failure and requires policy override permission. Force Cancel Run has additional workspace administrator requirements. These controls are operationally meaningful. They are not interchangeable buttons for clearing an inconvenient run.

### Connect the run to production evidence

Terraform reports provider operations and state changes. It does not establish that the application is healthy, a route is passing traffic, or a business owner accepted the result. For a network change, the apply record should be followed by an independent service check such as route reachability from an approved probe, telemetry confirming the expected path, and the change ticket's acceptance criteria. Keep those results tied to the run identifier and deployed commit.

### Compare common run types

| Run situation | What it establishes | What it does not establish |
|---|---|---|
| Plan-only run | Terraform calculated actions for the selected context | That any provider change was applied |
| Pending confirmation | A plan is awaiting an authorized decision | That the plan has approval already |
| Applied run | Terraform completed the apply operation as recorded | That the application passed its own health checks |
| Policy override | An authorized actor allowed a soft-mandatory failure to continue | That the policy failure was harmless or should be routine |

## How it works in practice

The platform team receives request CHG-4821 to add a route for an internal artifact service. The pull request is merged as commit `8fb12a1`. The production workspace uses a VCS connection and remote execution. The reviewer opens that workspace's Runs tab, chooses the run created from the merge, and checks its commit and trigger before opening plan output. This avoids reviewing a similarly named staging run.

The plan shows one route addition and no replacement or deletion. The team checks the destination prefix against the approved request and confirms the workspace is `network-prod`. Policy checks pass, and the run pauses for confirmation. The on-call infrastructure lead verifies that the pending run still references `8fb12a1`, confirms the plan, and records the run ID in CHG-4821. If a new commit had arrived and produced a different pending run, the team would review that new plan separately.

After apply, the lead reviews the same run's final status and apply output. The network monitoring owner then tests the service path from the designated probe and records the result. If the application health check fails, the team opens a follow-up incident even if Terraform reports success. This separates infrastructure execution evidence from service outcome evidence.

For a plan that violates a soft-mandatory policy, the team first identifies the policy rule and the reason it fired. If business authorization permits an exception, a person with override permission can use Override & Continue and document the reason in the change record. For a hard-mandatory policy failure, that control is not the appropriate path. The configuration or policy must be corrected through the organization's approved workflow.

An operator investigating a stuck run should use its status and timeline before taking action. A run actively applying is different from a plan waiting for confirmation. Cancel is available for an active plan or apply. Force cancel is reserved for a run that could not be ended normally and requires workspace administrator access. Verify the resulting status before retrying work.

### Reconstruct a run from its evidence

A service owner reports that a merged change did not reach the cloud. The HCP Terraform workspace shows a run created from the expected commit, but its final status is errored. The team considers three explanations: the VCS trigger selected a different revision, a policy blocked the run, or the apply failed after a valid plan. The run details show the commit identifier matching the merge. The policy results passed, and the apply section contains a provider error for one resource. Those observations resolve the question: the run reached apply, so changing the VCS trigger or policy target would not address the failure.

The operator records the workspace, commit, run stage, plan summary, policy result, and exact failing resource address. They compare the provider identity and configuration in that workspace with a successful sibling run. The sibling's success is useful only if its provider, inputs, and target environment are comparable. The team then reproduces the operation in a controlled environment and checks the remote service status before retrying. A new run is appropriate after the cause is understood and the configuration change has passed review. Re-running the same apply without examining partial effects can create confusion about which objects were already changed. The run timeline also clarifies where approvals and policy checks occurred, so the change record can distinguish an approval delay from a technical failure. For handoff, the incident note points to run evidence without copying secrets or assuming that a green plan guarantees a successful apply.

:::predict The run matches the merged commit, policy results passed, and the timeline ends with a provider error during apply. Which stage should the incident owner investigate?
Investigate the provider operation and any partial remote effects from apply. The matching commit rules out a wrong revision for this run, and the passing policy results show policy did not block it. Record the failing resource and compare provider identity and inputs before retrying. A new run should follow a reviewed correction, not an assumption that the first apply changed nothing.
:::

:::warning Common pitfalls
- **Approving from a pull request status alone.** Open the production run and confirm its commit and workspace before deciding.
- **Treating a plan as completed infrastructure work.** Confirm the run reached apply and inspect its final status.
- **Reusing approval after a new commit.** Review the new run because its plan is a new proposal.
- **Using an override to clear any policy failure.** Confirm it is soft-mandatory and verify the actor has override permission.
- **Treating apply success as service health.** Run the agreed application or network checks and attach their evidence.
:::

:::exam-lens Exam focus
- Trace a run from its trigger and configuration revision through planning and apply.
- Distinguish a plan-only result from an applied change.
- Interpret run status, timeline, commit, and initiating-user evidence.
- Select run actions based on run state and access permissions.
- Explain why a policy override and a service health check are separate decisions.
:::

## Summary

- A run record connects a Terraform operation to its workspace, revision, trigger, and events.
- Remote execution uses the workspace's configuration, variables, and state.
- A reviewed plan, a confirmation, and a completed apply are distinct stages.
- Run controls depend on status and the actor's permissions.
- Terraform apply evidence does not replace independent service verification.
- Preserve the run identifier and commit with the change record.
