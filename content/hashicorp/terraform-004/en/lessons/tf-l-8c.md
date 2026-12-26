---
id: tf-l-8c
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-8c
lang: en
title: Organize HCP Terraform workspaces and projects
summary: Choose project and workspace boundaries that make ownership, state, and operational
  targets clear.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cloud-docs/workspaces
  title: HCP Terraform workspaces
  checked: '2026-12-12'
  expect:
  - A workspace contains everything Terraform needs to manage a given collection of infrastructure
  - Separate workspaces function like completely separate working directories
- url: https://developer.hashicorp.com/terraform/cloud-docs/projects
  title: Projects in HCP Terraform
  checked: '2026-12-12'
  expect:
  - Projects let you organize your workspaces and Stacks and scope access to those workspace and Stack resources
  - Consider which groups of resources need distinct access rules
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
A retail company runs separate production, staging, and sandbox Terraform configurations. Its HCP Terraform organization has grown from four workspaces to forty, and teams now choose names inconsistently. A production run was queued from a staging directory because two workspaces had nearly identical names. The platform lead must establish boundaries that let teams find their work, apply shared controls, and still keep each independent state and run history distinct.
:::

## What you need to know

### Workspaces hold operational context
An HCP Terraform workspace represents a collection of infrastructure resources managed together. It associates a Terraform configuration with state, variables, run history, settings, and execution behavior. A workspace is therefore more than a label for a branch or a folder. Selecting the wrong workspace can mean planning against the wrong state, credentials, or environment. Teams should make the workspace name and its configuration source tell a consistent story.

Terraform CLI workspaces are a separate feature. They select multiple states within one working directory and configuration. HCP Terraform workspaces are remote operational units with their own settings and state. The shared word does not mean they are interchangeable. For HCP Terraform organization and environment design, use HCP Terraform workspaces and projects as the organizing layer. Do not rely on `terraform workspace select` to move between HCP Terraform workspaces.

A useful operational boundary usually aligns with an independently reviewed configuration and a meaningful lifecycle. Production and staging often need separate workspaces because they require different variables, approval rules, state, and blast-radius controls. A collection of tiny resources that always change together can belong in one workspace. Conversely, a monolithic workspace that mixes unrelated teams makes ownership and review harder.

### Projects group workspaces
Projects organize and group workspaces in an HCP Terraform organization. A project can express an ownership boundary across related workspaces and offers a place to organize access and project-level settings. Use a project for a product, platform area, or team portfolio whose workspaces share an owner. Workspaces remain the units with separate state and runs. Grouping them does not merge state or cause one workspace's plan to manage another's resources.

Start with a small hierarchy that users can explain. For example, a `commerce` project can contain `commerce-prod` and `commerce-staging`; a `shared-network` project can contain the network workspaces owned by the platform team. Project names should express ownership or portfolio, while workspace names should identify the exact operational target. If a team creates a project for every environment, the hierarchy may add clicks without adding a meaningful boundary.

Permissions deserve deliberate review. Project organization can help scope access and administration, but the effective capabilities available depend on the organization's HCP Terraform features and permissions. Do not assume that merely moving a workspace into a project removes every existing access path. Review team and user permissions, inherited or organization-wide grants, and workspace-specific settings after a reorganization. Treat access as a set of effective grants, not an assumption based on the folder-like appearance.

### Choose boundaries by change and ownership
The central decision is whether two configurations share a lifecycle. If the same team reviews them, they change together, and a single failure domain is acceptable, a shared workspace may be reasonable. If different teams deploy independently or one environment needs stricter governance, split them. Separate workspaces give independent state and run histories, but also require explicit outputs, remote state access, or other integration when one configuration needs another's values.

Avoid creating one workspace per resource. That fragments plans and makes dependency management cumbersome. Avoid a single workspace for every resource in a company. That creates a large blast radius and a crowded review queue. The useful boundary is the smallest coherent operational unit that an owner can plan, review, and operate responsibly.

### Naming and metadata reduce mistakes
Names should identify system, environment, and sometimes region or account. Choose a stable convention such as `payments-prod-eu` and use descriptions to record owner, purpose, and configuration location. Avoid embedding transient details such as an engineer's name. Naming conventions help operators recognize a target before they inspect its variables or state, but names are not security controls. Permissions must enforce boundaries.

Projects help answer “who owns this portfolio?” Workspaces help answer “what exact infrastructure and state will this run affect?” Tags or descriptions can add searchable context where supported, but they do not replace a clear project and workspace design. Review naming as part of onboarding rather than waiting until a console contains dozens of ambiguous entries.

## How it works in practice

The platform lead maps the existing workspaces to the teams and lifecycle boundaries before moving anything. The inventory includes current workspace name, project, owner, configuration source, environment, and whether state is consumed by another workspace. The team confirms a new naming convention, then reorganizes one low-risk service first.

In the HCP Terraform UI, open the organization and review its projects and workspaces. Create the project for the owning portfolio, then assign the appropriate workspaces to it. Inspect each workspace's configuration source and settings after the move. Confirm its run history and state are still the expected ones. Validate permissions with a representative user from the owner team and one user who should not have access. A move is an organizational change, so the operator records the before-and-after mapping and avoids changing state or configuration at the same time.

For this example, the intended map is:

```text
Project: commerce
  Workspace: commerce-staging
    Owner: commerce team
    Configuration: repos/commerce/infra, branch develop
  Workspace: commerce-prod
    Owner: commerce team
    Configuration: repos/commerce/infra, branch main
```

This text is an inventory convention, not a Terraform configuration file. The operator checks whether the existing VCS and branch settings actually match it. Next, run a speculative plan from each intended workspace through the established workflow and compare the targeted account, region, and resource addresses with the change ticket. Do not approve a production run merely because its workspace name looks right.

| Organization element | What it groups or controls | Typical decision |
|---|---|---|
| Organization | Shared HCP Terraform administration boundary | Which teams and policies belong together |
| Project | Related workspaces and ownership context | Which portfolio or team owns this set |
| HCP Terraform workspace | Configuration, state, variables, runs, and settings | What lifecycle is planned and applied together |
| Terraform CLI workspace | A state selection for one CLI configuration | Whether one directory intentionally manages multiple states |

### Worked diagnostic: move the workspace without moving its state

The commerce team wants `commerce-staging` grouped under a new `commerce` project. Its inventory already records the owner, VCS repository, working directory, branch, and current workspace state. This is an organizational move, not a request to merge state or change the configuration. Move one low-risk workspace, then inspect its project assignment, run history, state identity, integrations, and effective team permissions. Validate access with an intended user and a user who should not have access. Run a speculative plan through the established workflow and compare account, region, and addresses with the change record. If any target differs, stop before approval and correct the workspace settings or ownership record.

```oca-lab
{
  "id": "tf-l-8c-project-organization",
  "type": "branch",
  "title": "Reorganize a workspace without changing its state",
  "prompt": "Confirm ownership and integrations before validating the workspace after a move.",
  "start": "move",
  "nodes": {
    "move": {
      "prompt": "The inventory identifies `commerce-staging` as owned by the commerce team, with its repository, branch, and workspace state recorded. The request is to group it under the `commerce` project. What is the appropriate first change?",
      "choices": [
        {"label": "Move the workspace to the project and merge its state with `commerce-prod` so the project has one state boundary.", "verdict": "avoid", "outcome": "Confuse project grouping with state ownership", "explain": "Projects group workspaces; each HCP Terraform workspace retains its own state. The requested organization change does not authorize merging state."},
        {"label": "Move only the low-risk workspace into the project and preserve its existing configuration and state association.", "next": "verify", "verdict": "best", "outcome": "Apply the requested organizational change only", "explain": "The inventory supports the owner and destination project. Keeping state and configuration unchanged isolates the move from infrastructure changes."}
      ]
    },
    "verify": {
      "prompt": "The workspace appears in the project. What evidence should be checked before calling the reorganization complete?",
      "choices": [
        {"label": "Confirm workspace state and run history, repository and branch, permissions, integrations, and a speculative plan targeting the expected account and addresses.", "verdict": "best", "outcome": "Validate both governance and run context", "explain": "A project move should not alter operational targeting, but settings and access need verification. The plan confirms the configuration still points at the intended infrastructure."},
        {"label": "Approve the next production run because the workspace name and project now look correct.", "verdict": "avoid", "outcome": "Use display names as proof of target and access", "explain": "Names do not establish effective permissions, repository settings, or target account. Review those settings and the plan before approval."}
      ]
    }
  },
  "trademark": "Illustrative, simulated HCP Terraform workspace organization exercise."
}
```

:::predict The approved inventory maps `commerce-staging` to the commerce team, repository path, and branch. The goal is to group it in the `commerce` project. Should the operator also rename the workspace and change its state during the move?
No. Change one organizational boundary at a time. Move the workspace to the project, then verify its state, run history, configuration source, branch, integrations, and permissions. Confirm a speculative plan still targets the expected account and addresses before approving a run.
:::

:::warning Common pitfalls
- **Treating the two workspace features as the same thing.** HCP Terraform workspaces are remote operational units; CLI workspaces select states in a directory. Identify which feature a task describes.
- **Assuming a project is a state boundary.** State belongs to each workspace. Project grouping does not combine it.
- **Using names as access control.** A `prod` suffix does not deny access. Inspect actual permissions.
- **Creating too many tiny workspaces.** Fragmentation adds coordination and cross-workspace data paths. Align boundaries with independent ownership and lifecycle.
- **Moving workspaces without checking integrations.** Revisit configuration source, variables, permissions, and consumers after organizational changes.
- **Trusting a familiar display name before a run.** Confirm the workspace, account, region, and planned addresses in the run details.
:::

:::exam-lens Exam focus
- Distinguish HCP Terraform workspaces from CLI workspaces.
- Use projects to group related workspaces by portfolio or ownership.
- Keep independent state and lifecycles in separate HCP Terraform workspaces.
- Explain why project placement and workspace naming do not replace permission checks.
- Select a boundary based on ownership, change cadence, and acceptable blast radius.
:::

## Summary

- An HCP Terraform workspace associates a configuration with state, variables, runs, and settings.
- A project organizes related workspaces without merging their state.
- CLI workspaces are a distinct state-selection mechanism.
- Names communicate intent but do not grant or deny access.
- Review permissions and integrations whenever workspace organization changes.
