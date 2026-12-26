---
id: tfadv-l-007
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1d
lang: en
title: Destroying a temporary environment with a reviewed plan
summary: Review teardown scope and use a saved destroy plan to clean up temporary
  infrastructure.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/destroy
  title: terraform destroy command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - The terraform destroy command deprovisions all objects managed by a Terraform
    configuration
  - This command is just a convenience alias for the following command
  - does not accept a plan file argument
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - creates an execution plan
  - Reads the current state of any already-existing remote objects
  - does not actually carry out the proposed changes
- url: https://developer.hashicorp.com/terraform/cli/commands/apply
  title: terraform apply command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - executes the operations proposed in a Terraform plan
  - When you run terraform apply without passing a saved plan file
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
A data engineering group has finished a short-lived performance test in a dedicated cloud account. The cleanup ticket names the test workspace, but its state also includes a shared log bucket that the team must retain. You need to inspect the proposed removals, confirm the target context, and execute cleanup only after the owner accepts the impact.
:::

## What you need to know

### What destroy means

Terraform destroy removes objects that Terraform manages through the configuration and state selected for the command. It does not mean “delete every object in this cloud account,” and it is not a provider inventory cleanup operation. The selected working directory, backend, workspace, credentials, and state determine the managed objects Terraform can address. A mistaken context can therefore make a valid destroy command act on the wrong environment.

The `terraform destroy` command is a convenience alias for `terraform apply -destroy`. It forces destroy planning mode and accepts most apply options, but it does not accept a plan file argument. This matters when an organization needs approval of a specific saved plan: generate a destroy plan with `terraform plan -destroy -out=cleanup.tfplan`, review it, then apply that saved plan with `terraform apply cleanup.tfplan`. A direct `terraform destroy` instead creates a new plan and presents an interactive approval prompt unless automation changes that interaction.

A destroy plan is speculative until applied. Running `terraform plan -destroy` displays proposed destroy changes without executing them. The plan reads existing remote objects and compares current configuration and prior state to calculate actions. It gives reviewers a concrete list of objects and attributes, but it cannot guarantee the remote service will remain unchanged between planning and execution. Treat the plan as a time-bound proposal, particularly if another operator can edit the environment.

### Scope and dependencies

A configuration can manage multiple related objects. For example, an ephemeral test stack may include a compute instance, a temporary security group, a database snapshot, and a shared logging destination. Terraform orders actions according to dependency relationships in its graph. Review the objects and relationships, not just the command name. A destroy operation can remove dependencies in an order that respects Terraform's graph, but application-level dependencies may not be represented in HCL. A database may still be needed by a separate team even if the configuration graph permits its removal.

Removing a resource block from configuration is also not a universal substitute for explicit cleanup planning. Terraform's normal plan compares configuration and state, and may propose destruction for an object no longer declared. For a deliberate full environment teardown, a destroy plan makes the intent explicit and gives the reviewer a focused view. For one retained resource, revise the ownership boundary or configuration deliberately and inspect the resulting plan. Do not edit state merely to hide an unwanted action; state manipulation changes Terraform's record and can orphan real infrastructure.

Destroying managed infrastructure is different from deleting Terraform state. A destroy operation asks providers to delete remote objects and then updates state as operations complete. Deleting a state file or removing a backend does not call provider delete operations. The remote objects may remain and become unmanaged. State is an operational record, not a cleanup command.

### Choosing a safe execution path

Interactive use provides a confirmation step, but a prompt is not a substitute for review. A person can approve the wrong workspace just as quickly as the right one. Automation often uses saved plans so the plan reviewed by one stage is the plan applied by a later stage. Protect the plan artifact because it can contain sensitive values and because its integrity matters to the approval chain. Limit access and retention according to the environment's data policy.

The destroy command supports options accepted by apply, subject to the destroy command's special constraints. `-auto-approve` disables the interactive approval prompt. It does not make the action safer or validate the target. Use it only when the automation pipeline has already enforced target selection, plan review, and authorization. A CLI flag such as `-target` narrows planning to selected addresses, but targeted operations can leave the rest of the configuration inconsistent. Avoid using targeting as a routine cleanup scope control; separate environments or configurations by lifecycle ownership instead.

### Comparing the cleanup methods

| Method | Executes deletions | Review behavior | Appropriate use |
|---|---:|---|---|
| `terraform plan -destroy` | No | Shows proposed destroy actions | Inspecting and sharing a cleanup proposal |
| `terraform destroy` | Yes, after approval | Creates a destroy plan and prompts | Deliberate interactive teardown |
| `terraform plan -destroy -out=FILE` then `terraform apply FILE` | Yes, when applied | Applies the exact saved plan | Gated automation or separate review and execution |
| Delete state or backend data | No provider deletion | Removes Terraform's record | Never use as a substitute for teardown |

## How it works in practice

A team runs its test environment from a separate configuration directory and a dedicated workspace. Before planning, an operator confirms the account identity, backend, and workspace using the team's documented checks. The command context should be visible in the change record. For this example, assume the shared logging destination is owned by a different configuration and does not appear in the test stack's state.

```sh
terraform workspace show
terraform plan -destroy -out=cleanup.tfplan
terraform show cleanup.tfplan
```

The first command displays the selected CLI workspace. It does not by itself prove the cloud account or backend is correct. The runbook must also establish those details, such as by checking the configured backend and identity using the provider's documented identity command. The plan command calculates destroy actions and saves them. `terraform show` renders the saved plan for inspection. The reviewer checks every resource address, account and region context, data retention obligations, and any unexpected dependencies.

If the plan includes the shared log bucket, stop. The ticket scope and configuration ownership disagree. Do not approve the plan merely because the instance and security group are also listed. Ask the owner whether the bucket belongs to this stack, and correct the ownership boundary before generating a new plan. A saved plan is a proposal, not a mechanism to waive a mismatch.

After approval, the execution stage applies the reviewed artifact:

```sh
terraform apply cleanup.tfplan
```

Passing a saved plan file causes Terraform to execute the operations in that plan. It does not ask for a new interactive approval in the same way as an apply without a plan file, so the surrounding pipeline must enforce the approval gate. If the plan is stale or no longer applicable, generate and review a new one. Do not silently switch to `terraform destroy -auto-approve` to bypass a failed saved-plan step.

When a small local lab has no separate approval stage, a maintainer can run `terraform destroy` and inspect the generated plan at the prompt. The command is still scoped by the active configuration and state. Capture the selected environment and the final result in the change record. If the operation partially fails, inspect the resulting state and remote objects before retrying. Terraform may have completed some deletions before an error, so a second plan is needed to understand what remains.

### Building a teardown checklist

A checklist should confirm the target account, authorized objects, retention and dependencies, plus an auditable execution path. These checks matter when environments share accounts.

:::predict The temporary environment plan lists destruction of its test network and one shared DNS object used by another environment. Which evidence resolves whether the destroy is safe?
The shared DNS object is a scope conflict. Confirm ownership and dependencies from the configuration, state address, and service inventory, then exclude it from the temporary environment teardown through a corrected ownership or configuration plan. Do not approve the destroy while the plan includes a shared object without its owner’s authorization.
:::

```oca-lab
{
  "id": "terraform-advanced-007-case-branch",
  "type": "branch",
  "title": "Resolve a destroy scope conflict",
  "prompt": "A temporary environment is approved for teardown, but the destroy plan includes a shared object.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Given the evidence below, what is the best next action?\n• The target workspace is the temporary environment.\n• The plan includes its test network.\n• The plan also destroys a DNS object recorded as shared by a second environment.",
      "choices": [
        {
          "label": "Pause and confirm ownership, then correct the plan so shared DNS is outside this teardown.",
          "next": "result",
          "verdict": "best",
          "outcome": "The team identifies a shared DNS record in the teardown scope.",
          "explain": "Workspace identity alone does not establish ownership of every object. The shared DNS evidence conflicts with the approved temporary scope."
        },
        {
          "label": "Proceed because destroy mode is intended to remove every listed object.",
          "verdict": "avoid",
          "outcome": "Other environments could lose their DNS record.",
          "explain": "Destroy mode does not grant authorization for shared resources. The conflict requires owner review and corrected scope."
        }
      ]
    },
    "result": {
      "prompt": "The DNS owner confirms that the object serves both environments and is not approved for removal. What should the operator do?",
      "choices": [
        {
          "label": "Keep the destroy plan unchanged and rely on the owner to restore DNS afterward.",
          "verdict": "avoid",
          "outcome": "The recovery plan still allows an avoidable DNS outage.",
          "explain": "Restoration after destruction is not equivalent to excluding a shared dependency from the authorized teardown."
        },
        {
          "label": "Revise the ownership or teardown configuration so the shared DNS object is not in scope, then inspect a new destroy plan.",
          "verdict": "best",
          "outcome": "A revised plan leaves the shared record intact.",
          "explain": "The new plan must reflect the confirmed ownership boundary before approval."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Treating destroy as account-wide deletion.** It operates on objects managed by the selected configuration and state. Verify ownership and context first.
- **Assuming the plan command deletes objects.** `terraform plan -destroy` is a preview. Applying a plan or approving destroy performs operations.
- **Using state deletion as cleanup.** Removing state can orphan resources. Use a provider-backed destroy workflow.
- **Adding `-auto-approve` to solve an approval problem.** The flag removes the prompt. It does not verify authorization, scope, or target.
- **Using `-target` as a regular teardown selector.** Targeting can omit related changes and leave configuration inconsistent. Model lifecycle boundaries explicitly.
- **Retrying after partial failure without inspection.** Refresh and review a new plan to see which objects remain before another execution.
:::

:::exam-lens Exam focus
- Distinguish the non-executing `terraform plan -destroy` preview from a destroy apply.
- Recognize `terraform destroy` as a convenience alias for `terraform apply -destroy`.
- Select saved-plan execution when a reviewed proposal must be applied later.
- Identify workspace, backend, state, and credential context as part of destructive scope.
:::

## Summary

- Destroy targets Terraform-managed objects in the selected configuration and state.
- A destroy plan previews actions without carrying them out.
- A saved plan supports a separate review and apply stage.
- The direct destroy command creates a fresh plan and requires approval unless explicitly configured otherwise.
- State deletion is not infrastructure deletion.
- Confirm target context, ownership, retention, dependencies, and approval before execution.
