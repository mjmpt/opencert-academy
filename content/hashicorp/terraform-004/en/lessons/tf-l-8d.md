---
id: tf-l-8d
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-8d
lang: en
title: Connect HCP Terraform to VCS and integrations
summary: Configure repository-backed workspaces and reason about related integrations.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cloud-docs/vcs
  title: Connect to VCS providers
  checked: '2026-12-12'
  expect:
  - When workspaces are linked to a VCS repository, HCP Terraform can automatically initiate Terraform runs
  - When someone submits a pull request or merge request to a branch, any workspaces or Stack based on that branch performs a speculative plan
- url: https://developer.hashicorp.com/terraform/cloud-docs/workspaces/settings/vcs
  title: Configure workspace VCS connections
  checked: '2026-12-12'
  expect:
  - Specify the directory where Terraform will execute runs
  - "Manual apply: Terraform will ask for approval before applying changes from a successful plan"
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
A software company wants every infrastructure change reviewed through pull requests. Its first HCP Terraform workspace was created from the UI and receives manual configuration uploads. Engineers now need a repeatable connection to GitHub, while the security team requires narrowly scoped repository access and predictable run behavior. The platform engineer must connect the repository, select the correct working directory and branch behavior, and understand which events create speculative plans or runs.
:::

## What you need to know

### A VCS connection links configuration changes to runs
A version control system connection integrates HCP Terraform with a supported source provider. HCP Terraform can read configuration from the selected repository and associate changes with workspace runs. The connection is an integration between the organization and the VCS provider, while a workspace selects a repository and configuration details for its own execution. Supported providers and authentication methods vary, so use the provider-specific HashiCorp instructions that match the actual service and organization policy.

A VCS-driven workspace keeps the desired Terraform configuration in version control. Pull request changes can produce speculative plans for review, and changes merged to the configured branch can trigger runs according to workspace settings. This makes the code review and infrastructure plan visible together. It does not mean every repository event should apply automatically. Configure the workspace's run behavior to match the team's approval and deployment process.

A CLI-driven workflow is another valid integration pattern. Engineers run Terraform CLI locally and connect to HCP Terraform for remote state and execution, depending on configuration. A VCS-driven workspace has HCP Terraform monitor the selected repository. These are distinct workflows. Choose deliberately; changing a workspace from CLI-driven to VCS-driven changes where configuration comes from and how runs are initiated.

### Establish provider access with least privilege
The initial provider connection may require authorization by an organization owner or an administrator with the relevant rights. The user authorizing the connection should understand which repositories the integration can access. Prefer the narrowest available repository scope that supports the workspace. An organization-wide grant can be convenient, but it increases the impact of a compromised integration or accidental workspace selection.

The connection does not make repository contents safe by itself. Review branch protection, required reviews, and who can modify Terraform code. HCP Terraform credentials and workspace variables can also influence plans. The repository, provider connection, workspace settings, and execution permissions together form the control path. An infrastructure plan may be technically valid while still coming from an unreviewed branch or incorrect directory.

### Repository selection and working directory matter
A repository can contain multiple configurations. The workspace's selected working directory tells HCP Terraform where the Terraform files are located within the repository. A monorepo might have `services/payments/terraform` and `services/catalog/terraform`. Pointing both workspaces at the repository root can make them initialize the wrong configuration or evaluate unrelated files. Confirm the directory contains the intended root module and required local modules.

Branch configuration determines which changes represent the workspace's normal configuration. Teams commonly use a protected default branch for production and a development branch for nonproduction, but the exact mapping is an organizational choice. Pull request plans help reviewers inspect proposed changes against the target workspace. They should be checked for the right workspace, variables, and resource scope before approval.

### Integrations include more than VCS
HCP Terraform integrations can include VCS providers, notifications, run tasks, policy checks, and connections to external systems. Each integration has its own purpose and configuration scope. VCS provides configuration source and change events. Notifications report run outcomes to another service. Run tasks can call external systems during the run lifecycle. Policies evaluate plans against governance rules. Do not treat these as interchangeable: adding a notification does not validate a plan, and a VCS connection does not itself enforce policy.

Treat every integration as a dependency with an owner, credentials, and failure mode. If an external service is unavailable, determine whether the run blocks, retries, or continues according to that integration's documented behavior and settings. Avoid claiming an integration guarantees delivery or approval unless the specific configuration and product documentation say so.

### Workspaces are configured individually
An organization-level VCS connection can be reused by multiple workspaces, but each workspace still needs a deliberate repository and path association. A workspace also has its own variables, execution mode, and run controls. Review these settings after connecting the repository. The correct repo alone does not ensure a correct plan if the working directory, branch, credentials, or workspace variables are wrong.

## How it works in practice

The engineer first verifies that the repository contains the intended root module and that the production branch is protected by the team's review process. An authorized administrator creates or confirms the provider connection using the documented flow for the exact provider. During authorization, the administrator checks the requested repository scope and records who owns the connection.

In HCP Terraform, the operator opens the target workspace, chooses its VCS connection settings, selects the repository, and sets the working directory to the service's Terraform root. The operator confirms the branch setting and any pull request behavior shown in the workspace configuration. Then they inspect workspace variables and execution settings. The first run is reviewed as a controlled integration check: does the plan address the expected service and account, and does it exclude neighboring monorepo configurations?

A review checklist can capture the intended association:

```text
Workspace: payments-prod
VCS provider: GitHub connection approved by platform owner
Repository: infrastructure-live
Working directory: services/payments/terraform
Production branch: main
Run review: inspect the plan and target before approval
```

This checklist is operational documentation, not provider configuration syntax. After setup, open a small pull request that changes a harmless configuration comment or another reviewed no-op. Confirm that HCP Terraform detects the change and associates the resulting plan with the intended workspace. Do not merge an infrastructure change until the plan summary, affected resource addresses, and target environment match the ticket. If no run appears, inspect repository authorization, workspace VCS settings, branch selection, and working directory before reconnecting credentials.

| Integration or workflow | Primary role | Review question |
|---|---|---|
| VCS connection | Provides repository configuration and change events | Is this workspace linked to the right repository, branch, and directory? |
| CLI-driven workflow | Engineers invoke Terraform CLI while using configured backend/execution | Is the local configuration and remote target intentional? |
| Notification integration | Sends run or event information to another service | Who receives failures, and can they act on them? |
| Policy or run task integration | Adds governance evaluation or external lifecycle checks | What does it evaluate, and what happens when it fails? |

### Worked diagnostic: locate a missing VCS-triggered run

A pull request changes the payments configuration, but the expected workspace run does not appear. The workspace is connected to the correct repository, while its working directory points to the repository root instead of `services/payments/terraform`. In a monorepo, that path determines which configuration is associated with the workspace. Verify repository authorization, workspace VCS settings, branch selection, and working directory before reconnecting credentials. Correct the directory through the reviewed workspace settings, then use a small approved change to confirm that the intended workspace detects it. Check the plan's account and resource addresses before any merge or apply. A successful connection alone does not establish that the workspace watches the intended root module.

:::predict The VCS connection points to the right repository and branch, but no payments run appears after a change under `services/payments/terraform`. The workspace working directory is the repository root. Which setting should be checked first?
Check and correct the workspace working directory so it points to the payments Terraform root. Then verify repository authorization and branch behavior with an approved test change, and inspect the resulting plan's target before applying.
:::

:::warning Common pitfalls
- **Authorizing every repository by default.** Broad access increases exposure. Grant the narrowest supported scope and review it periodically.
- **Connecting a repository without setting its working directory.** Monorepos need the path to the intended root module.
- **Assuming VCS automatically means safe auto-apply.** Review workspace run behavior and approval controls explicitly.
- **Using an unprotected production branch.** A connection faithfully follows repository changes, including changes lacking proper review.
- **Confusing notifications with governance.** A message reports an event; it does not block a noncompliant plan unless a blocking control is configured.
- **Debugging only the provider token.** Wrong branch, repository, directory, or workspace variables can produce the same symptom of an unexpected or missing run.
:::

:::exam-lens Exam focus
- Describe how a VCS provider connection associates repository changes with HCP Terraform workspaces.
- Select the correct repository, branch, and working directory for a workspace.
- Distinguish VCS-driven runs from CLI-driven workflows.
- Match VCS, notification, policy, and run task integrations to their distinct roles.
- Include authorization scope and review behavior in integration design.
:::

## Summary

- A VCS connection supplies versioned configuration and change events to HCP Terraform.
- The organization connection and workspace repository selection are related but distinct settings.
- Monorepos require a correct workspace working directory.
- Branch protections and workspace run controls shape the review path.
- Integrations have separate purposes and failure behavior; verify each one from its provider documentation.
