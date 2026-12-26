---
id: tfadv-l-032
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-4d
lang: en
title: Extract existing resources into a child module
summary: Move root configuration into a reusable module while preserving Terraform state addresses with an explicit
  refactor plan.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/modules/configuration
  title: Use modules in your configuration
  checked: '2026-12-13'
  expect:
  - Add a module block
  - Transfer resource state into modules
- url: https://developer.hashicorp.com/terraform/language/modules/develop/refactoring
  title: Refactor modules
  checked: '2026-12-13'
  expect:
  - moved block
  - does not destroy the resource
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
A health services company manages a production application network from one large root configuration. A maintenance ticket asks the team to standardize that network for two additional regions, but the original resources are already tracked in the production state. The team wants to extract the network definitions into a child module without recreating live infrastructure.
:::

## What you need to know

### A module boundary organizes configuration

Every Terraform configuration has a root module. A child module is a collection of configuration files in a directory that a `module` block calls. The root module passes values as arguments and reads selected child outputs. Moving files into a directory alone does not call that directory as a module. The root needs a module block with a source path and the required inputs.

A useful module boundary groups resources that are operated and reused together. A network module might own a virtual network, subnets, route tables, and security rules. The interface should expose decisions that callers legitimately vary, such as a region, CIDR range, and tags. Internal naming details can remain inside the child. Keep the module narrow enough that one caller can understand its effect from the inputs, outputs, and plan.

A child module has its own scope. Root variables are not automatically available inside it. The caller must pass each value through an argument, and the child must declare the corresponding input variable. Likewise, a child output is referenced through `module.<label>.<output>`. These explicit connections make dependencies visible to reviewers and let other roots reuse the same module contract.

### State tracks addresses, not file locations

Terraform state associates configured resource addresses with remote objects. A root resource may have an address such as `aws_vpc.main`. After extraction, its intended address can become `module.network.aws_vpc.main`. Terraform does not infer that these two addresses refer to the same object just because the resource block text moved into a module directory. Without a state migration, Terraform may plan to create the new address and destroy the old address.

A `moved` block declares an address transition. Terraform checks whether the `from` address exists in state and, if so, updates the address to the `to` address while building the plan. This is a configuration-level migration that can be reviewed and retained in version control. The `moved` block does not change the cloud object by itself. The rest of the configuration still needs to describe the same intended object. A plan must confirm that Terraform recognized the move and proposes no unintended replacement.

### The extraction is a staged change

First identify the exact resources and dependencies to extract. Check state addresses, references from resources that remain in the root, provider configuration, and outputs consumed by other components. Then create the child module and define its inputs. Preserve resource types, labels, and meaningful settings during the first move. A simultaneous rename, resource redesign, provider upgrade, and module extraction makes plan differences harder to diagnose.

Next add the module call and state address moves. References from the root to child resources should generally be replaced with child outputs or data passed through the module interface. Terraform references to child outputs create dependencies when used in expressions. Do not have the root reach into a child's internal resource address as if it were a public API. The module output is the contract.

Run `terraform init` after introducing a new module source so Terraform installs it. Then generate a plan using the same workspace and state as the intended change. The plan should show the address move and any genuine configuration updates. If it shows a destroy and create for a resource meant to remain, stop and inspect the address, provider, key, and configuration differences. Do not apply a plan that contains unexplained destruction in production.

### Resource identity can involve instance keys

Resources using `count` or `for_each` have instance addresses. For example, `aws_subnet.private[0]` and `aws_subnet.private["app"]` identify separate instances. The `from` and `to` addresses in a move must identify the correct instances or collection. If a refactor changes from `count` to `for_each`, a mapping may be needed for each existing instance. The migration should reflect real identity, not merely force Terraform to accept a desired plan.

### Migration blocks are part of module maintenance

A reusable module may evolve after it has users. Keeping `moved` blocks in the module can help existing callers transition from old internal addresses to new ones. Removing a previously published moved block can break callers whose state still uses the old address. Terraform documentation treats removal of a moved block as a breaking change. Keep migration history for as long as supported callers may need it, and follow the module's versioning policy.

## How it works in practice

A team extracts one virtual network and two subnets from a root. The child module uses the same resource types and labels as the original blocks. In the root, the new call passes the values needed by the child and exposes an output for an application security rule that remains outside the module.

```hcl
module "network" {
  source      = "./modules/network"
  name        = var.network_name
  cidr_block  = var.network_cidr
  environment = var.environment
}

moved {
  from = aws_vpc.main
  to   = module.network.aws_vpc.main
}

moved {
  from = aws_subnet.private
  to   = module.network.aws_subnet.private
}
```

The child declares the inputs and outputs used at its boundary:

```hcl
variable "name" {
  type = string
}

variable "cidr_block" {
  type = string
}

variable "environment" {
  type = string
}

resource "aws_vpc" "main" {
  cidr_block = var.cidr_block
  tags = {
    Name        = var.name
    Environment = var.environment
  }
}

output "vpc_id" {
  value = aws_vpc.main.id
}
```

The root can then refer to `module.network.vpc_id`. The team must also move the subnet definitions, pass their inputs, and replace root references to `aws_vpc.main.id` with the module output. In a real configuration, retain the provider requirements and ensure the child receives the intended provider configuration.

The review sequence is deliberate. Inspect the active workspace and backend. Confirm the old addresses with `terraform state list`. Add the child and `moved` declarations, run `terraform init`, and then create a plan. The expected plan should record address moves for the VPC and subnet. It should not create a second VPC. If unrelated settings also change, separate them where practical so a reviewer can identify which change caused each action.

| Refactor action | State effect | Safe review signal |
|---|---|---|
| Move a resource block into a child module | Address changes from root to module path | Plan reports a move and retains the remote object |
| Rename a resource or module label | Address changes to the new label | Explicit mapping covers every existing instance |
| Change an immutable resource property | Remote object may need replacement | Replacement is intentional and approved independently |
| Add a module without moving existing state | New module address is not linked to old object | Plan may propose duplicate creation and old-object deletion |

After a successful apply, verify the state addresses and the remote service through the team's normal operational checks. Keep the `moved` declarations in source control while supported states may still need them. Repeat the migration in a non-production environment first when possible. A clean plan there is useful evidence, but production still requires the correct backend, workspace, and reviewed state. Preserve the backend’s normal locking and backup process.

### Evidence from an extraction review

A service team has four root resources for a shared queue and wants a child module. The pull request moves the resource blocks and adds a module call. The plan proposes replacement of the queue, while the team expected no remote change. One explanation is that the extraction altered an argument such as the queue name. Another is that the resource address changed from a root address to one beneath the module call. The reviewer compares the before and after configuration, provider selection, and full resource addresses in the plan. Unchanged arguments alongside a new module-qualified address support the state-address explanation, but do not alone authorize an apply.

The module author checks Terraform's documented refactoring guidance and determines whether a `moved` block can represent the address transition for this configuration. They add the mapping, run a new plan, and require the queue to remain managed without replacement. If the plan still shows replacement, they inspect the remaining changed attributes and provider context rather than broadening the move speculatively. A second reviewer checks each moved address against the actual resource and confirms that no unrelated queue is mapped. The module interface then exposes only the input values callers need and outputs used by the root. This evidence-based review protects the remote object while keeping the extraction understandable. The merge record includes the original address, destination address, plan action before correction, and final plan action. It also notes any behavior that intentionally differs after extraction.

:::predict The extraction plan shows an unchanged queue name and arguments but changes the address from `aws_sqs_queue.jobs` to `module.queue.aws_sqs_queue.jobs`, with replacement proposed. What is the best next diagnosis?
Treat the address transition as the leading explanation and review Terraform's documented resource move mechanism for the exact old and new addresses. Do not apply the replacement or alter queue arguments without evidence. Add a precise address mapping when supported, then require a fresh plan to show the queue remains managed without replacement. If replacement remains, inspect the remaining plan differences before proceeding.
:::

:::warning Common pitfalls
- Moving resource files without adding a module call leaves the child configuration unused. Add a root `module` block with its source and inputs.
- Assuming Terraform follows a resource by its cloud name can cause destructive plans. Map the prior and new Terraform addresses explicitly.
- Changing resource labels and infrastructure settings together obscures why a replacement appears. Make the address migration first, then plan behavior changes separately.
- Leaving root references pointed at internal child resources couples callers to implementation details. Publish outputs for values the root needs.
- Forgetting `count` or `for_each` instance keys can move only part of a resource collection. Map the actual addresses that exist in state.
- Removing a migration block too early can strand callers on old state addresses. Retain the migration according to the module's supported upgrade path.
:::

:::exam-lens Exam focus
- Describe the root and child module relationship and how values cross the boundary.
- Recognize that resource addresses change when resources move into a module.
- Use a `moved` block to associate existing state with a new address.
- Interpret an unexpected create or destroy action as a signal to stop and inspect the migration.
:::

## Summary

- Modules organize resources behind explicit inputs and outputs.
- Moving a resource block changes its Terraform address even if the remote object is unchanged.
- A `moved` block records an address transition for Terraform to apply to state planning.
- Plans must confirm that intended moves preserve resources and expose no unexplained destruction.
- Migration declarations should remain available to supported callers until they are no longer needed.
