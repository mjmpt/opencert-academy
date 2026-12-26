---
id: tf-l-3f
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-3f
lang: en
title: Destroy managed infrastructure
summary: Plan and review teardown of Terraform-managed objects, including the scope
  and limits of destroy mode.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/destroy
  title: Terraform destroy command reference
  checked: '2026-12-12'
  expect:
  - terraform destroy command deprovisions all objects managed by a Terraform configuration
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: Terraform plan command reference
  checked: '2026-12-12'
  expect:
  - without the -out=FILE option then it will create a speculative plan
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
A project team is closing a temporary integration environment after a migration rehearsal. The environment contains several Terraform-managed resources, but a shared DNS zone is managed by a different stack. The operator must identify the exact state scope, review a destroy plan, obtain approval, and verify that only the temporary environment is removed.
:::

## What you need to know

### Purpose and decision boundary

terraform destroy deprovisions all objects managed by the current Terraform configuration and state context. It is a convenience alias for terraform apply -destroy. Destroy mode plans removal rather than the usual reconciliation toward configured objects. The command scope follows the selected root module, workspace, backend, and state. A command in the wrong context can target the wrong set of managed objects.

### Operational behavior

A destroy operation should start with context verification. Confirm the repository directory, workspace, backend, and account or subscription credentials. Inspect the resource addresses Terraform manages and compare them with the retirement request. Terraform removes managed objects represented in its state scope; it does not mean every object in the cloud account is deleted. Unmanaged resources are outside that action.

Use terraform plan -destroy to produce a speculative destroy plan. It shows the effects without executing them. Review the addresses and any dependencies that will be removed. A saved destroy plan can be created with terraform plan -destroy -out=FILE, then inspected with terraform show. The destroy command itself does not accept a plan file argument. For a saved artifact, apply the plan file through terraform apply.

### Inputs, scope, and review

A production teardown needs explicit approval because dependent services can fail when network, identity, storage, or DNS components disappear. Review whether objects are shared, whether backups or exports are required, and whether an external owner depends on them. Terraform can explain its managed scope, but it cannot decide whether a business process still needs an object. The change record should identify the intended environment and retained dependencies.

In the rehearsal example, the operator selects the temporary workspace and confirms the stack owns only the temporary application resources. The shared DNS zone belongs to another state and should not appear in the destroy plan. If it does appear, stop and investigate the workspace, module, or resource ownership before approving. Do not use a targeted destroy to hide an incorrect context.

## How it works in practice

The operations team is retiring a temporary environment after its workload has moved. It checks the active workspace and inventory before planning any removal.

```shell
# Inspect the target context and preview removal.
terraform workspace show
terraform state list
terraform plan -destroy

# For a reviewed automation artifact:
terraform plan -destroy -out="retire-test.tfplan"
terraform show "retire-test.tfplan"
# After explicit approval, apply the saved plan.
terraform apply "retire-test.tfplan"
```

The -target option can focus a destroy operation on a resource and its dependencies. It is a narrow tool, not a replacement for retirement planning. Targeted actions may leave other configured resources and dependencies in place. If only one object must be removed, assess the graph and then run a normal plan to understand the remaining configuration relationship.

### Interpret the result

Destroying infrastructure and removing a resource block from configuration are related but distinct workflows. Removing a block from configuration usually asks Terraform to delete the object during a normal plan, while destroy mode asks for removal of all objects in scope. Use the approach that matches lifecycle intent, then review the resulting plan. Avoid editing state manually as a shortcut for physical deletion.

Terraform may encounter provider errors during teardown. Some resources require an external prerequisite to be removed first, or an API may be temporarily unavailable. A failed destroy does not prove that nothing was removed. Inspect the command output, state, and provider system, correct the specific issue, and plan again. Do not repeatedly issue destructive commands without understanding partial completion.

### Review evidence and handoff

After successful teardown, verify that expected managed objects are absent and retained shared objects remain available. Check state and the cloud inventory using the approved read-only tooling. Also confirm that the repository configuration and state now agree about what remains. Keep evidence in the retirement ticket, including the approved plan summary and verification observations.

For the exam, recognize that terraform destroy is shorthand for apply in destroy mode and that plan -destroy previews the effect. Understand that the command operates on managed infrastructure in the active context. Distinguish the all-managed-object destroy operation from a targeted destroy, and know that a saved plan file is applied with terraform apply rather than passed to terraform destroy.

Retirement work also has a sequencing problem. A database may need an export before deletion, and a DNS record may need to remain until clients have moved. Those requirements belong in the plan for the change, not in an assumption that Terraform can infer business dependencies. Use dependencies represented in configuration to order managed operations, and document external steps separately. If a shared object is intentionally retained, confirm that it is outside this stack’s ownership or adjust the lifecycle design deliberately. A destroy plan is a useful inventory, but operational retention decisions still require owners and evidence.

## Comparison

| Action | Scope | Use |
| --- | --- | --- |
| terraform plan -destroy | All managed objects in active context | Preview retirement |
| terraform destroy | All managed objects in active context | Interactive destroy workflow |
| terraform destroy -target ADDRESS | Target and dependencies | Exceptional narrow recovery |
| terraform apply FILE | Operations in saved plan | Execute reviewed destroy plan |


### Diagnostic review

### Worked diagnostic: a destroy plan includes shared DNS

A retirement ticket covers a temporary test environment. The destroy plan lists the test compute and storage resources, but it also includes a shared DNS zone used by another application. The operator expected that zone to belong to a separate state. The plan is evidence of the selected configuration’s managed scope, not a decision that every listed object is disposable. The shared-zone deletion must not be approved until ownership and context are resolved.

Stop before destroy. Record the backend, workspace, root module, provider account identity, resource addresses, and plan artifact. Confirm the zone owner and inspect the state mapping and configuration references using read-only commands. Compare the current context with the temporary environment’s expected state and the shared DNS owner’s records. If the wrong workspace or backend is active, correct the context and generate a new destroy plan. If the current state legitimately manages the zone, pause retirement and coordinate an ownership migration or explicit retention plan. Do not use `-target` merely to make the plan look acceptable without understanding the broader state relationship.

Once scope is corrected and approved, inspect a fresh plan for expected removals only. If using a saved destroy plan, bind approval to that exact file and apply it through `terraform apply`. Afterward, verify the test resources are absent and the shared DNS service remains available. Keep the retirement ticket, plan summary, and verification evidence together. The correct scope is established by backend, workspace, state ownership, and business dependencies, not by the command name alone.
:::predict Evidence: a temporary-environment destroy plan includes a shared DNS zone that another application uses. What should be confirmed before teardown?
Stop and verify backend, workspace, state ownership, provider identity, and the DNS owner’s dependency. Correct context or coordinate ownership and retention before generating a newly reviewed destroy plan.
:::
:::warning Common pitfalls
Destroy mode targets all objects managed by the selected configuration and workspace. It does not mean every object in the cloud account will be deleted, and it does not necessarily remove external dependencies that Terraform does not manage. Confirm the backend, workspace, and resource inventory before creating the destroy plan. For a single-object retirement, compare targeted or configuration-driven approaches with the broader destroy scope and follow the team's approved process.
:::

:::exam-lens Exam focus
A speculative `terraform plan -destroy` exposes proposed removals without executing them. Review data retention, DNS cutover, dependent services, and any object that must survive the teardown. If the plan is saved, protect the artifact and ensure the apply step uses that exact reviewed file. After completion, verify both the Terraform state and the external service inventory; a successful command alone may not establish that an independently managed dependency was handled.
:::

## Summary

- Destroy mode plans removal of objects managed by the selected configuration and state.
- A speculative destroy plan exposes proposed removals without executing them.
- Confirm the backend, workspace, inventory, and dependencies before approval.
- Use a saved reviewed plan when the approved workflow requires an artifact.
- Verify both Terraform state and independently managed service dependencies afterward.
