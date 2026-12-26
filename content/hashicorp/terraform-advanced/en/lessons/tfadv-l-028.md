---
id: tfadv-l-028
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-3d
lang: en
title: Share configuration data across Terraform states
summary: Compare root outputs, remote state, HCP Terraform outputs, and purpose-built data stores for cross-configuration
  dependencies.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/state/remote-state-data
  title: The terraform_remote_state Data Source
  checked: '2026-12-13'
  expect:
  - uses the latest state snapshot
  - more secure because it does not require full access to workspace state
  - the full state snapshot data
- url: https://developer.hashicorp.com/terraform/cloud-docs/workspaces/state
  title: Manage workspace state in HCP Terraform
  checked: '2026-12-13'
  expect:
  - Each HCP Terraform workspace has its own separate state data
  - follow the principle of least privilege
- url: https://developer.hashicorp.com/terraform/cli/workspaces
  title: Manage workspaces
  checked: '2026-12-13'
  expect:
  - Each HCP Terraform workspace has its own Terraform configuration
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
A retail company separates its shared network foundation from application deployments. The network configuration creates a private subnet, and several application configurations need its identifier. A security review finds that the application team's remote-state permission also permits access to the foundation state snapshot, which contains unrelated infrastructure details.
:::

## What you need to know

### Treat each state as an ownership boundary

Terraform state maps resource instances in a configuration to real objects. Separate configurations often use separate state so teams can manage infrastructure independently. HCP Terraform workspaces each have their own configuration, variable values, state data, run history, and settings. A workspace boundary therefore carries both an operational role and an access-control decision.

To share information, a producing configuration can publish root-level `output` values. A consuming configuration may use the built-in `terraform_remote_state` data source to read the latest root outputs from a specified backend and workspace. The producer's root module must explicitly expose a nested module value if another configuration needs it. A child module output is not automatically visible outside its root configuration.

An output is an interface contract. Give it a stable, meaningful name and a type that expresses the value the consumer needs. For example, publish a subnet identifier rather than an entire provider configuration. Avoid making a consumer depend on internal resource addresses or incidental state structure. When an output changes meaning, coordinate the producer and consumer updates as an interface change.

### Understand the security cost of terraform_remote_state

Terraform displays only root outputs through `terraform_remote_state`, but access to those outputs requires access to the complete state snapshot. The state data is a single object. A user or process able to read the output can also obtain the full snapshot through direct network requests. State commonly contains attributes that are sensitive even when they are not marked as output values.

This means an output is not a security filter for state. Marking an output `sensitive` controls display behavior in some Terraform output contexts; it does not change the underlying authorization boundary or remove sensitive values from state. Before sharing state, inventory the full snapshot and assess who can read it. If the consumer only needs a small value, prefer a data source or store with permissions scoped to that value.

For HCP Terraform or Terraform Enterprise, HashiCorp recommends the `tfe_outputs` data source from the HCP Terraform/Enterprise provider when accessing outputs. It can fetch outputs without requiring full workspace state access, making it more secure for this case. It requires a configured `tfe` provider and a token with suitable access. HCP workspace state sharing controls for `terraform_remote_state` do not apply to `tfe_outputs`, so provider permissions still need review.

### Choose the right sharing mechanism

Remote state is convenient when two Terraform configurations are intentionally coupled and the consumer is permitted to read the producer's state. It supports root outputs and avoids a second storage mechanism. It is less suitable when many systems need the value, when consumers should not read full state, or when producer and consumer lifecycles must be loosely coupled.

HashiCorp recommends publishing externally consumed data to a separate location when possible. Use domain-appropriate sources: DNS records for addresses and hostnames, a parameter store for configuration values, an object store for structured documents, or a provider data source that discovers the shared resource. These interfaces can support consumers outside Terraform and can receive access policies different from state permissions.

HCP Terraform also supports workspace outputs and run triggers. A downstream workspace can react when a dependency changes, subject to the selected integration. A trigger coordinates work; it does not replace a data interface. The consumer still needs an authorized way to obtain the value. Review the dependency graph so that updates run in a deliberate order and do not produce a cycle.

### Distinguish CLI workspaces from HCP Terraform workspaces

The CLI `workspace` command selects a separate state for the same configuration in a backend that supports workspaces. It is not a complete isolation boundary for unrelated systems or separate teams. The selected workspace name is stored in the local `.terraform` directory, which makes the current selection easy to overlook in a reused checkout. Scripts should select and verify the intended workspace explicitly.

HCP Terraform workspaces are broader units. Each has its own configuration, variables, state, run history, and settings. They can be connected to version control and governed with workspace access. Do not treat HCP Terraform workspaces as merely renamed local state files. The operational boundaries and access controls are different.

## How it works in practice

The network team owns a root configuration in an HCP Terraform workspace named `network-prod`. It exposes a single subnet identifier from a child module:

```hcl
output "application_subnet_id" {
  description = "Subnet for approved production application workloads"
  value       = module.network.application_subnet_id
}
```

An application configuration can read the value using the `tfe_outputs` data source. The provider needs a token whose permissions are limited to the required organization and workspace:

```hcl
data "tfe_outputs" "network" {
  config = {
    organization = "example-corp"
    workspaces = {
      name = "network-prod"
    }
  }
}

resource "aws_instance" "service" {
  subnet_id = data.tfe_outputs.network.outputs.application_subnet_id
}
```

The sample uses illustrative names. The provider configuration and authentication must be set up according to the installed TFE provider version. The platform team grants access to the necessary outputs and confirms that the value is appropriate for the consumer. It avoids giving the application runner broad workspace state access.

If the team uses `terraform_remote_state` with an appropriate backend, the producer still defines a root output and the consumer configures the backend and workspace. That option is simpler in some deployments, but it carries full state access. For values needed by monitoring, deployment tools, and Terraform configurations, the network team can publish a DNS record or parameter-store entry instead. Consumers then receive access to the specific published data, and the network state remains private.

| Sharing method | Consumer receives | Best fit | Security consideration |
|---|---|---|---|
| `terraform_remote_state` | Root outputs, with permission to read full snapshot | Closely coupled Terraform configurations | Audit all state contents and readers |
| HCP `tfe_outputs` | Output values through provider API | HCP Terraform output sharing | Scope provider token and workspace access |
| Provider data source or DNS | Specific external resource values | Many Terraform or non-Terraform consumers | Scope access to the published object |
| CLI workspace selection | A different state for the same configuration | Related environments sharing configuration | Verify selection; it is not team isolation |

:::predict An application state reads a network identifier through terraform_remote_state. The application team can read the required output, but an audit notes the data source receives the latest snapshot and the underlying state includes unrelated subnet and service attributes. The team claims that requesting one output limits access to that output. Is that claim supported?
No. The output expression controls what the configuration references, but the remote state data source requires access to the state snapshot and exposes its outputs from that snapshot. The audit concern is therefore valid even if the application code reads only one named value. If the access boundary must expose only a network identifier, publish that value through a purpose-built store or a narrowly scoped interface supported by the organization rather than granting broad state access. Keep the consumer dependency explicit and document how the value is refreshed. The evidence distinguishes data use from authorization scope: selecting a single output in an expression does not itself narrow the underlying permission to read state.
:::

:::warning Common pitfalls
- **Assuming remote-state outputs hide other state values.** Assess access as if the consumer can read the full snapshot.
- **Trying to read a child module output directly.** Add an explicit root output that passes through the needed value.
- **Publishing an overly broad object.** Expose the smallest stable interface that meets the consumer's requirement.
- **Using state as a general configuration database.** Prefer a purpose-built store when other systems also need the value.
- **Confusing CLI and HCP Terraform workspaces.** Check which model is in use before reasoning about state, configuration, and permissions.
- **Assuming a run trigger grants data access.** Configure an authorized output or data-source path separately.
:::

:::exam-lens Exam focus
- Identify root module outputs as the interface for remote-state consumers.
- Explain why `terraform_remote_state` access can expose the entire producer state snapshot.
- Select `tfe_outputs` for HCP output access when full state access is unnecessary.
- Compare state outputs with provider data sources and external configuration stores.
- Distinguish a CLI workspace's separate state from an HCP Terraform workspace's broader configuration boundary.
:::

## Summary

- A root output makes a selected value available to another configuration.
- `terraform_remote_state` exposes root outputs but requires permission to read full state.
- HCP `tfe_outputs` can retrieve output values without full workspace state access.
- Separate stores can provide narrower access and support consumers outside Terraform.
- Workspace names and boundaries differ between Terraform CLI and HCP Terraform.
- A run trigger coordinates execution, while a data interface provides the value.
