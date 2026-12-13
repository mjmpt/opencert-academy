---
id: tfadv-l-038
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-6b
lang: en
title: Organize HCP Terraform workspaces and scope access
summary: Choose workspace boundaries, connect configuration and variables, and reason about effective team permissions.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cloud-docs/workspaces
  title: Workspaces (HashiCorp)
  checked: '2026-12-13'
  expect:
  - HCP Terraform manages infrastructure collections with workspaces instead of directories
  - separate workspaces function like completely separate working directories
- url: https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/permissions
  title: Permission model in HCP Terraform (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Each permission is additive
  - the highest level of permissions possible
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A logistics company has one large Terraform repository for its network, warehouse application, and monitoring stack. The network team needs to manage production routes, while application developers should plan changes to a development service without seeing production secrets or applying network changes. The company is moving to HCP Terraform and needs workspace boundaries and team permissions that reflect those responsibilities.

## What you need to know

### A workspace is an infrastructure collection

An HCP Terraform workspace groups the configuration and operating data Terraform uses to manage a collection of resources. It holds or references configuration, variables, state, and credentials. It also retains state versions and run history. The workspace is therefore both an execution context and an important access boundary. A run uses the selected workspace's context, so selecting the wrong workspace can direct a valid configuration toward the wrong infrastructure collection.

HCP Terraform workspaces are not the same as Terraform CLI workspaces. In local CLI use, a workspace selects a state instance associated with one working directory and configuration. It is an optional way to manage multiple state files from that directory. HCP Terraform requires a workspace for managed infrastructure collections, and its workspace is central to configuration, remote execution, and role-based access. The shared name can confuse operators who assume the two features have identical behavior.

Each HCP Terraform workspace can obtain configuration from a linked version control repository or receive configuration through API or CLI uploads. Variables are configured in the workspace instead of existing only as local `.tfvars` files. State is held in the workspace, and credentials or secrets can be stored there as sensitive variables. In remote operations, the service uses the workspace's configuration, variables, and state on its disposable execution machines. These properties reduce dependence on a particular engineer's local directory, but teams must still track the workspace settings that shape a run.

### Choose boundaries that fit ownership

A workspace should represent a manageable infrastructure collection with a clear owner, lifecycle, and access policy. A single workspace for an entire organization may seem simpler at first. Over time, unrelated teams then share state, run queues, variables, and permissions. A mistake in one component can have a large review surface, and it becomes harder to delegate responsibilities without broad access.

Splitting a monolithic configuration into components can enable teams to work in parallel. For example, `network-prod`, `warehouse-prod`, and `monitoring-prod` can each have a separate configuration and workspace. A corresponding development workspace can use a separate state and its own variable values. The boundaries should follow real dependencies and ownership. If application infrastructure depends on network outputs, the teams need a deliberate way to share the required values, with an explicit contract and permissions. A workspace split does not automatically make outputs available across boundaries.

Projects group workspaces for organization and permission scope. They help teams apply consistent access to related workspaces. The workspace remains the unit with its own configuration and state. A project does not merge states or convert several workspaces into one execution context. Workspace names should convey environment and purpose, and configuration references should be audited during creation so that a production workspace does not accidentally use a development branch or variable set.

### Calculate effective access, not just local roles

HCP Terraform permissions can be assigned at organization, project, and workspace scopes. A team may receive access from multiple scopes. Permissions are additive, and effective access is the highest permission level granted through the applicable scopes. A restrictive workspace role does not cancel a more permissive organization-level grant. When investigating unexpected access, inspect all relevant grants and inherited project or organization permissions.

Use the principle of least privilege. A plan reviewer may need to read configuration and run details without managing variables. An operator responsible for applying changes needs run permissions in the workspaces they own. A workspace administrator may need to change settings or manage workspace access. These roles should match job duties. Do not grant organization-wide administration simply because a person needs to approve one production run.

Permissions should also reflect the sensitivity of workspace contents. Run output and state can expose infrastructure details, and workspace variables can include credentials. Marking a variable sensitive affects how its value is displayed, but it does not mean every person who can manage the workspace should receive the secret. Limit who can edit variables and who can run configurations that use them. Check external cloud permissions separately, because HCP Terraform permissions do not determine what a provider credential can do inside the target account.

### Compare workspace selection approaches

| Design | Appropriate use | Main review concern |
|---|---|---|
| Separate HCP workspaces by environment | Production and development need separate state, variables, or access | Ensure each workspace points to the intended revision and credentials |
| Separate workspaces by component and owner | Network, application, and monitoring teams deploy independently | Define how dependencies and shared values cross boundaries |
| One large shared workspace | A genuinely cohesive system has one lifecycle and owner | Shared state and broad permissions increase coordination needs |
| Terraform CLI workspace in one directory | Local workflow needs multiple state instances from one configuration | Do not confuse it with an HCP Terraform workspace or access boundary |

## How it works in practice

The logistics company first maps ownership. The network team owns routes and shared connectivity. The application group owns the warehouse service. The reliability group owns alerting and dashboards. They create three production workspaces, each connected to a configuration path or repository source that contains only the relevant component. Development has a separate workspace for the application component because it needs different variables and provider credentials.

The team tests each workspace with a non-production change. It confirms the VCS branch, working directory, Terraform version, variables, and state context before allowing a production run. When the application needs a network identifier, the platform owners agree on a narrow output contract and a supported sharing mechanism. The application team receives access to that value without gaining permission to edit network state or variables. The source and consumer references are reviewed together when the contract changes.

Next, the organization creates teams for `network-operators`, `app-developers`, and `platform-auditors`. It grants network operators the permissions required to manage network production runs. Application developers receive write or plan capabilities only in the application development workspace, based on the organization's chosen run process. Auditors receive read access to relevant workspaces and project run evidence. The exact permission names available can vary with product features and organization configuration, so the administrator selects the documented role that matches each duty rather than assuming a role from another scope is equivalent.

Before granting production access, an administrator reviews organization, project, and workspace grants. Suppose `app-developers` has a read role on `network-prod` but also has a broader organization grant that manages all workspaces. The effective permission is the broader grant. Setting a narrow workspace role does not reduce access already granted elsewhere. The administrator removes or narrows the broad grant, then verifies effective access through a test account or the permission view.

Workspace setup should include operational ownership. Record who can change variables, initiate runs, and approve production changes. A workspace lock temporarily prevents new runs; it does not erase state or make a workspace an archive. Before the first production plan, check the source branch, configuration path, variables, credentials, and team grants.

## Common pitfalls

- **Confusing CLI workspaces with HCP Terraform workspaces.** Identify which feature is in use before reasoning about state and access.
- **Using one workspace for unrelated owners.** Split components when lifecycle, secrets, or responsibilities differ materially.
- **Assuming a project replaces workspace state.** Projects organize workspaces; each workspace retains its own execution context.
- **Expecting a narrow workspace role to revoke broad grants.** Calculate effective access across organization, project, and workspace scopes.
- **Treating sensitive variables as a complete access boundary.** Limit workspace management and inspect provider permissions separately.
- **Creating a workspace without checking its source and inputs.** Verify branch, configuration path, variables, and credentials before production use.

## Exam focus

- Distinguish an HCP Terraform workspace from a Terraform CLI workspace.
- Identify what configuration, variables, state, credentials, and history belong to a workspace.
- Choose workspace boundaries based on ownership, lifecycle, and access needs.
- Determine effective permissions when multiple scopes grant access.
- Apply least privilege to teams and sensitive workspace operations.

## Summary

- HCP Terraform workspaces manage distinct collections of infrastructure and their run context.
- Workspaces retain configuration connections, variables, state, and operational history.
- Projects group workspaces but do not combine their state.
- Effective permission is additive across scopes, with the highest granted level prevailing.
- Separate workspaces can support independent ownership while requiring explicit dependency contracts.
- Check the workspace source, variables, state, and access before production runs.
