---
id: tf-l-6b
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-6b
lang: en
title: Use state locking to prevent overlapping writes
summary: Understand when Terraform locks state, how to respond to a held lock, and
  why manual lock removal needs evidence.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/state/locking
  title: State Locking
  checked: '2026-12-12'
  expect:
  - State locking happens automatically on all operations that could write state.
- url: https://developer.hashicorp.com/terraform/language/backend
  title: Backend Configuration
  checked: '2026-12-12'
  expect:
  - backend defines where Terraform stores its state data files
- url: https://developer.hashicorp.com/terraform/language/state
  title: Terraform State
  checked: '2026-12-12'
  expect:
  - Terraform expects a one-to-one mapping between configured resource instances and
    remote objects.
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
A release pipeline starts an apply for a production database while an engineer also launches an apply from a laptop. Both operations could write the same state and make decisions from competing snapshots. The remote backend reports a lock held by the pipeline. The engineer needs to know what locking guarantees, what it does not, and how to recover without breaking an active operation.
:::

## What you need to know

Terraform state locking is a coordination mechanism used by supported backends to prevent concurrent operations from writing the same state. Terraform automatically locks state for operations that could write it when the backend supports locking. The lock makes another cooperating Terraform process wait or fail instead of proceeding concurrently. It reduces the chance that two runs overwrite one another's updates.

Locking is tied to a state location, usually a workspace or state key. Two teams using different state locations do not contend for one lock, even if they manage similar resource names. Conversely, two runs targeting the same workspace can conflict even if they came from different machines. Correct backend and workspace selection is therefore part of safe locking. A lock on the wrong workspace does not protect the intended state.

A lock is not a general mutex for all infrastructure activity. It coordinates Terraform operations that use that backend's locking protocol. A cloud console edit, a separate tool, or a Terraform operation configured against a different state may not participate in the same lock. Locking does not prove that the proposed change is correct, and it does not grant authorization. Backend credentials and access policies still decide who can read or change state.

Backend capabilities differ. Terraform cannot guarantee locking for a backend that does not support it. Consult the current backend documentation before relying on locking. The local backend has local locking behavior, while remote backends implement coordination through their storage or service. The presence of an error mentioning a lock is useful evidence that Terraform could not acquire the coordination token; it is not a reason to run another write operation immediately.

When a lock acquisition fails, inspect the lock information and identify the owning run. A pipeline may still be applying, refreshing, or saving state. Wait for it to finish and review its result. If it failed or was cancelled, verify that no process remains active, confirm the state location, and use the backend's recovery guidance. Do not remove lock artifacts by hand. A stale-looking lock might belong to a slow but valid run.

A documented administrative recovery command can remove a lock for the current configuration's state. Use it only as an exceptional recovery action, not to win a race or clear an inconvenience. Before using it, verify the displayed lock ID, workspace, owner, operation, and whether the operation is still running. Coordinate with the operator or pipeline owner. Removing an active lock can allow two operations to write state simultaneously and create the very corruption locking is meant to prevent.

`-lock=false` disables locking for commands that support the flag. It can be useful only when an operator has another reliable mechanism preventing concurrent writes and understands the risk. In normal shared workflows, disabling a lock to get a plan or apply through is unsafe. Even a plan can refresh and update state in some workflows, so do not assume every read-looking command is entirely outside state coordination. Prefer the backend's normal locking behavior and resolve contention at its source.

## How it works in practice

A safe response to a lock error is an investigation, not a retry loop. First record the workspace and command in the deployment log. Inspect the error's lock ID, operation, and owner metadata. Check the pipeline console for a still-running job. If it is active, wait. If it has ended, inspect its final logs and current state before starting another operation.

```sh
terraform workspace show
terraform plan
```

The second command is appropriate only after the active operation is known to have ended and the backend is available. It gives a fresh assessment; it should not be used to race the owner of the lock. A team can reduce accidental collisions by serializing deployments per workspace in the CI system, while retaining backend locking as a second guard.

If the run is confirmed abandoned and the backend still holds its lock, capture the lock metadata and follow the backend's documented procedure. Use the exact lock ID from the error or backend, not a guessed value. Do not attempt administrative recovery with an invented ID. After recovery, run a fresh plan and inspect it before applying. If the state is in an unexpected condition, stop and involve the state owner rather than running state surgery.

A lock does not stop out-of-band drift. If an operator changes a security rule in a cloud console while Terraform is idle, state locking has nothing to serialize. A subsequent refresh and plan can detect the difference. Teams therefore combine locking with change control, least-privilege access, and drift review.

## Comparison

| Situation | What locking does | What it does not do | Operator response |
|---|---|---|---|
| Two Terraform applies target one supported state | Prevents cooperating writes from running concurrently | Does not decide which change is correct | Let the active operation finish, then plan |
| Console user edits an object | No Terraform lock participates | Does not block the console change | Refresh and review drift |
| Two runs use different workspaces | Each state is coordinated separately | Does not detect shared-object ownership errors | Verify workspace boundaries and ownership |
| Backend lacks lock support | No backend lock can be relied on | Does not create universal coordination | Choose external serialization or a locking backend |
| A lock may be stale | Preserves a warning until resolved | Does not know whether a process is truly dead | Verify owner and operation before recovery |

This table separates coordination from correctness, permissions, and drift detection. Those are related operations concerns, but they are not properties supplied by one lock.

### Worked diagnostic: identify the lock owner before recovery

A remote backend rejects a plan with lock metadata naming a CI job that began a production apply a few minutes earlier. The job still appears active. This evidence calls for waiting and checking the pipeline result, not for clearing the lock. Confirm that the lock refers to the intended workspace, preserve the displayed owner and operation, and contact the pipeline owner if its status is unclear. If the run has ended but the lock remains, verify that no process is still active and follow the backend's documented recovery process using the exact lock ID. After recovery, start a fresh plan and review its result. Locking coordinates cooperating Terraform operations against one state; it does not block a console edit or decide whether a plan is correct.

```oca-lab
{
  "id": "tf-l-6b-lock-recovery",
  "type": "branch",
  "title": "Resolve state lock contention safely",
  "prompt": "Use lock owner and operation state before considering recovery.",
  "start": "owner",
  "nodes": {
    "owner": {
      "prompt": "A production lock names a CI apply that is still active and targets the intended workspace. What should the engineer do?",
      "choices": [
        {"label": "Remove the lock so a local plan can proceed while the pipeline continues.", "verdict": "avoid", "outcome": "Allow competing writes to the same state", "explain": "The owner metadata identifies an active apply. Removing its lock can let two Terraform operations write the same state concurrently."},
        {"label": "Record the lock ID and operation, contact the pipeline owner, and wait for its completed result.", "next": "stale", "verdict": "best", "outcome": "Let the current owner finish", "explain": "The pipeline is still active, so the lock is doing its job. A fresh plan is appropriate only after the operation ends and the backend is available."}
      ]
    },
    "stale": {
      "prompt": "The pipeline has ended, its logs show failure, and the owner confirms no process remains. The backend still reports the same lock. What is the next safe recovery step?",
      "choices": [
        {"label": "Capture the exact lock metadata and follow the backend's documented recovery procedure, then run and review a fresh plan.", "verdict": "best", "outcome": "Recover only the confirmed abandoned lock", "explain": "The ended run and owner confirmation support exceptional recovery. Exact workspace and lock identity must be checked before using the backend procedure."},
        {"label": "Disable locking on the next apply and use a guessed lock ID if the error returns.", "verdict": "avoid", "outcome": "Remove coordination without reliable identity", "explain": "Disabling locking or guessing an ID can expose state to concurrent writes. Use the verified backend recovery path and inspect a new plan."}
      ]
    }
  },
  "trademark": "Illustrative, simulated Terraform state-locking exercise."
}
```

:::predict A lock error names the correct production workspace and a CI apply that is still running. Should an engineer remove the lock so a laptop plan can proceed?
No. The owner metadata and active job indicate a live operation. Wait for its result and review the pipeline log. Consider backend recovery only if the run is confirmed ended, no process remains active, and the exact lock details are verified.
:::

:::warning Common pitfalls
- Retrying apply while another operation owns the lock. Find the owner and wait for a clear outcome.
- Removing a lock because a run is slow. Confirm the run has stopped and verify lock metadata first.
- Assuming a lock prevents manual console changes. It coordinates supported Terraform operations only.
- Treating `-lock=false` as a harmless troubleshooting option. It removes a safeguard against concurrent state writes.
- Assuming all backends offer the same locking guarantees. Check the exact backend capability.
- Ignoring workspace identity in a lock error. Confirm the lock protects the state you intended to use.
:::

:::exam-lens Exam focus
- Explain the purpose and scope of state locking.
- Recognize that locking depends on backend support and shared state identity.
- Distinguish a Terraform lock from cloud access control and change control.
- Describe a safe response to lock contention.
- Identify administrative lock removal and lock disabling as risk-bearing exceptional controls.
:::

## Summary

- Supported backends lock operations that could write state.
- A lock coordinates cooperating Terraform runs against the same state.
- Locks do not block console edits or validate a plan.
- Investigate the lock owner before retrying or removing a lock.
- Use administrative lock removal only after confirming the prior operation is no longer active.
