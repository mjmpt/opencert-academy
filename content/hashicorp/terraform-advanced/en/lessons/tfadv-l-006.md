---
id: tfadv-l-006
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1c
lang: en
title: Using apply planning and execution options deliberately
summary: Select apply options for a specific operational need and understand when they change a plan or its execution.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/apply
  title: terraform apply command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - -refresh-only
  - -parallelism=n
  - -lock-timeout=DURATION
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - -replace=ADDRESS
  - -target=ADDRESS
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
A logistics company is replacing a failed node in a noncritical cluster while also reconciling a console edit made during an incident. The operations ticket calls for one replacement and a separate review of the external edit. A junior operator suggests applying with a target address to make the output shorter. The change lead needs to choose options that express the actual intent without hiding related consequences.
:::

## What you need to know

### Planning options and execution options differ

The `terraform apply` command accepts options that affect the plan it creates and options that affect how Terraform executes or reports the apply operation. Planning options include variable values, planning modes, resource targeting, and requesting replacement of a particular instance. These options can change the actions Terraform proposes. Execution options affect behaviors such as the number of concurrent operations or how long Terraform retries for a state lock. Keep these categories separate when diagnosing a run.

When a saved plan file is supplied to apply, the plan has already been created. Planning options cannot be used to revise that saved plan during execution. If the intended plan needs a different variable, replacement, or mode, create a new plan and review it. This prevents a command line from silently changing the meaning of an artifact that another operator approved.

### Targeting and replacement

The `-target` option asks Terraform to focus planning on a resource instance and objects Terraform must include to satisfy dependencies. It can be useful in exceptional recovery situations, but it does not represent the full configuration. A targeted plan may leave other changes unapplied and can obscure the normal relationship between the declared configuration and infrastructure. HashiCorp advises using targeting only in exceptional circumstances. After targeted recovery, run a normal plan and resolve remaining changes.

The `-replace` option explicitly asks Terraform to plan replacement of a resource instance. It is preferable to the older taint workflow when replacement is intentional because the requested action appears in the plan. Replacement can interrupt service or discard instance-local data. Check provider behavior, lifecycle settings, dependencies, and recovery procedures before applying. Do not select replacement simply because a resource appears out of sync. First determine whether the provider can update it in place and whether an external change explains the difference.

### Refresh-only and destructive intent

Refresh-only planning updates Terraform state and root output values to reflect provider-observed remote changes. It does not update configuration to match those changes, and it does not make the remote infrastructure conform to configuration. This mode is useful when an external change is intentional and the team wants state to record the observed condition. A subsequent normal plan can still propose changes if configuration disagrees.

A destroy mode creates a plan to destroy managed objects. It is a high-impact lifecycle choice, not a way to remove an individual resource from configuration. Review the complete destruction plan and data-retention consequences. For a single resource that must be removed from management without destroying the remote object, use the appropriate state or configuration procedure instead of assuming apply destroy is equivalent.

### Locking and operation concurrency

Terraform state locking prevents simultaneous operations from writing the same state when the backend supports locking. A lock timeout instructs Terraform to retry acquiring a lock for a period before returning an error. It does not grant permission to break another operator’s lock or make concurrent state changes safe. When a lock wait times out, identify the active run and coordinate with its owner. Avoid disabling locking to force progress.

Parallelism controls the maximum number of concurrent graph operations. The apply reference documents a default of 10. Lowering the value can help with provider API throttling or a fragile environment, though it may lengthen the operation. Raising it can increase API pressure and does not guarantee faster completion. Terraform still follows dependency relationships; parallelism does not make dependent actions run out of order. Use measured provider limits and operational evidence to select a value.

| Option or mode | What it changes | Operational review |
|---|---|---|
| `-replace=ADDRESS` | Plans replacement for a specified instance | Inspect downtime, dependencies, and data handling |
| `-target=ADDRESS` | Narrows planning to a selected object and dependencies | Reserve for exceptional recovery, then run a normal plan |
| `-refresh-only` | Updates state and root outputs from observed remote values | Follow with configuration reconciliation where needed |
| `-lock-timeout=DURATION` | Retries lock acquisition for a time | Identify the current lock holder and active operation |
| `-parallelism=N` | Limits concurrent graph operations | Adjust based on provider limits and observed failures |

## How it works in practice

For the failed cluster node, the engineer first determines the exact Terraform address from the plan or state listing. They confirm that replacing that node is supported by the provider and will not destroy irreplaceable local data. Then they request replacement in an ordinary plan, review the result, and apply through the approved flow:

```shell
terraform plan -replace='module.cluster.example_node.worker[2]' -out=node-replacement.tfplan
terraform show node-replacement.tfplan
terraform apply node-replacement.tfplan
```

The address is illustrative and must match the configuration’s actual resource address. The plan should show the requested instance replacement and any dependent actions. If the plan includes an unexpected cluster-wide change, stop and investigate. A saved plan fixes the proposed actions for the reviewed run. The operator should not add new planning options when applying that file.

Suppose a console edit during an incident changed a remote tag, and the team decides to keep that tag. A refresh-only plan can record what the provider currently observes:

```shell
terraform plan -refresh-only -out=observe-incident.tfplan
terraform apply observe-incident.tfplan
terraform plan
```

The first plan displays state updates. Applying it records provider-observed values in state, rather than changing the provider object to match HCL. The final normal plan tells the team whether configuration still differs. The code owner can then update the configuration if the console edit is now the desired baseline, or use a normal plan to reverse it. Preserve the incident ticket and plan evidence so a later reviewer understands why the state changed.

If another run holds the backend lock, a short wait can be set for a routine command:

```shell
terraform apply -lock-timeout=3m
```

The duration makes Terraform wait for a lock rather than immediately returning an acquisition error. It does not justify ending another run or removing a lock file manually. Check the pipeline and coordinate with the run owner first. If lock waits recur, investigate long-running operations, duplicate automation, and the team’s state ownership pattern.

If the provider throttles requests, choose a lower concurrency limit and compare run behavior:

```shell
terraform apply -parallelism=4
```

Record the observed throttling and the chosen value. A lower limit changes execution concurrency, not the desired resources. Do not combine unrelated options in a command simply to get a run through. A reviewed plan should make clear which resource actions are intended; execution tuning should address a documented provider or environment constraint.

Targeting requires special care. If an incident requires a narrowly scoped recovery, the engineer may use `-target` after documenting why normal planning is unsuitable. They inspect dependency actions and then run a normal plan after recovery. If that follow-up shows deferred configuration changes, those changes receive their own review. A targeted apply should not become the recurring deployment method because it can leave declared configuration only partially realized.

:::predict A plan includes a replacement that the operator added with a replace option, although the ticket asks only for a routine tag correction. What evidence should determine whether to continue?
The ticket and the plan disagree. Verify the exact address, the reason replacement was requested, and whether the resource documentation says the changed field forces replacement. Do not apply solely because the option was supplied. Remove the unintended replacement request or obtain explicit approval for the replacement and its impact.
:::

:::warning Common pitfalls
- **Treating `-target` as a routine way to shorten reviews.** It can omit unrelated configuration changes, so reserve it for exceptional recovery.
- **Assuming refresh-only updates HCL.** It records observed remote values in state; configuration requires a separate edit.
- **Using replacement to clear any difference.** Establish why the difference exists and inspect downtime and data consequences first.
- **Disabling state locking to bypass a wait.** Coordinate with the lock holder and preserve single-writer behavior.
- **Raising parallelism without evidence.** Higher concurrency can increase API pressure and throttling.
- **Passing plan options alongside a saved plan.** Create a new plan when planning intent must change, then review that artifact.
:::

:::exam-lens Exam focus
- Separate planning modes and planning options from execution controls.
- Explain why resource targeting is exceptional and requires a later full plan.
- Choose refresh-only when state should record an intentional external change.
- Identify replacement, locking, and concurrency consequences before applying.
:::

## Summary

- Apply options can change the plan or control execution, and those roles should be clear in the change record.
- Targeting narrows scope and may defer configuration changes, so follow recovery with a normal plan.
- Refresh-only updates state to observed values without changing remote infrastructure.
- Replacement explicitly requests a new instance and requires review of disruption and data handling.
- Lock timeout and parallelism control execution behavior; neither removes the need to coordinate and monitor.
