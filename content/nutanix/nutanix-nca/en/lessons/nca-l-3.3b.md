---
id: nca-l-3.3b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-3.3]
lang: en
title: "Recover safely from a partial LCM update"
summary: "Use task evidence, fresh inventory, and supported recovery guidance when an update stops before the planned state."
scenario: "An LCM update fails while applying a component package. The change window is nearly over, and the application owner asks whether the team should retry. The administrator must establish the actual component state before choosing recovery."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/life-cycle-manager
    title: "Nutanix Life Cycle Manager"
    checked: 2026-12-18
    expect: ["automatically identifies available updates", "automated dependency management", "automates pre-upgrade health checks"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-life-cycle-manager
    title: "Nutanix Life Cycle Manager Datasheet"
    checked: 2026-12-18
    expect: ["Upgrade Pre-Checks", "health, capacity, and version compatibility"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An LCM update fails while applying a component package. The maintenance window is nearly over, and the application owner asks whether the team should retry before users return. The task view shows an error but does not make it clear whether the component changed. You need to establish the actual state, understand the recovery options, and choose a safe stopping point.
:::

## What you need to know

### A failed task can leave a changed system

An update workflow can contain inventory, prerequisite checks, component actions, and post-update validation. A failure at one stage does not prove that earlier stages made no changes. The system might have updated one component, restarted a service, or completed one step before another step failed. Treat the displayed task status as evidence of the workflow result, not a complete statement about every installed version.

Preserve the task identifier, target cluster, component, stage, timestamp, error, and any available output. Record whether the task failed before execution, during a component action, or during a later validation. These details guide the next check and help support distinguish a prerequisite issue from a partial update.

### Refresh inventory before deciding to retry

LCM inventory identifies component versions and available updates. After an interrupted operation, run a fresh inventory using the supported workflow. Compare current versions with the planned source and target versions. Do not rely on an inventory collected before the failure. The system state may have changed during the task.

Review dependencies and compatibility again. A component that reached the target version may change the valid path for another component. The earlier plan can become stale. Check whether LCM now proposes a different order or prerequisite. If the inventory cannot complete or results are ambiguous, do not force the update forward to save time.

### Use recovery guidance instead of repeated attempts

The error details and current inventory help classify the failure. Determine whether it is a network or download problem, a prerequisite or compatibility issue, a component operation failure, or a post-check result. Use the vendor procedure for that failure class. Some cases may need a corrected prerequisite, a new inventory, additional diagnostics, or vendor support. Do not infer the recovery step from the component name alone.

Before retrying, verify whether the failed operation is safe to repeat and whether the system is at a supported state. If the recovery guidance is unclear, stop and escalate with the task output and version inventory. Repeating the same action without new evidence can obscure the original error or create a harder-to-recover state.

### Protect the maintenance boundary

The maintenance window is a constraint, not a reason to skip checks. If there is not enough time to complete a supported recovery and validate the application, stop at a safe state and notify the change owner. Keep workloads on healthy hosts and avoid starting overlapping maintenance. The organization may choose a new window after assessing service impact and remaining work.

Document what is known, what remains uncertain, and what condition blocks continuation. For example, “the LCM task failed during the firmware stage. Fresh inventory shows the target component version. Health checks pass, but the application owner has not completed validation.” This is more useful than “upgrade failed” because it names the actual state and next owner.

| Failure evidence | What to establish | Safe next action |
|---|---|---|
| Failure before a component action | Whether prerequisites or connectivity blocked execution | Resolve the finding, refresh inventory, then re-plan |
| Failure during component update | Installed version and component state | Preserve output and follow component recovery procedure |
| Failure after update during validation | Whether target versions are present and health is acceptable | Review checks and service state before any retry |
| Inventory cannot complete | Whether current versions can be established | Stop update work and escalate with task evidence |
| Window is ending | Whether a supported recovery and validation can finish safely | Stop at a safe point and reschedule remaining work |

## How it works in practice

For the interrupted update, do not select Retry until the state is understood.

1. Save the LCM task identifier, cluster, component, failure stage, timestamp, and full error output.
2. Check active tasks and alerts to make sure another operation is not changing the same cluster.
3. Run a fresh inventory and record actual installed versions and available updates.
4. Compare the inventory with the original plan. Review new dependencies and compatibility findings.
5. Read the recovery guidance for the specific failure stage. Identify whether the next action is remediation, re-inventory, supported retry, or support escalation.
6. Confirm that the remaining maintenance window allows the action and all post-update checks.
7. If safe continuation is not possible, pause, document the current state, and agree on a new window.
8. After recovery, verify versions, cluster health, alerts, and an application level check with the owner.

Suppose the task failed during download and a new inventory confirms that the component remains at its original version. That suggests the component action did not complete, but the operator still needs to follow the documented download or connectivity recovery path. Do not assume a retry will work while the same download issue remains.

Suppose the component version reached the target but a post-check failed. Do not reinstall the update automatically. Review the specific check output, cluster health, and workload impact. If the platform is at the target version and the failing check points to an unrelated condition, document the relation and follow the supported process. If the check indicates a platform issue, keep the change open and escalate.

After the final state is stable, update the change record with the failed task and recovery, rather than replacing it with only the successful retry. The failure explains why the maintenance took longer and may matter if the same issue recurs. Keep evidence concise but sufficient for another operator to reconstruct the sequence.

If the maintenance window ends while support is reviewing the output, define who owns the cluster state until the next window. Record whether workloads remain available, whether alerts need active monitoring, and which actions are prohibited before recovery is complete. Inform the application owner about any service limitation. This interim state is part of the change, not an informal pause. The next operator should receive the task output, current inventory, and explicit restart criteria.

:::predict An LCM task failed during a component action, and a fresh inventory shows one version changed from the original plan. Is retrying the same task justified?
No. Preserve the task output, compare actual versions with the plan, and follow recovery guidance for the partial state. Retry only after confirming the supported next step.
:::

```oca-lab
{
  "id": "nca-l-3.3b-branch",
  "type": "branch",
  "title": "Recover from the interrupted update",
  "start": "state",
  "nodes": {
    "state": {
      "prompt": "The update failed during a component action. Fresh inventory shows one component at the target version and another unchanged. What is the next step?",
      "choices": [
        {
          "label": "Retry the original update immediately because one component is unchanged.",
          "verdict": "avoid",
          "outcome": "Pause and correct the decision.",
          "explain": "A blind retry ignores the changed component state and may use an invalid sequence."
        },
        {
          "label": "Preserve task output, review dependencies, and follow recovery guidance for the actual mixed state.",
          "verdict": "best",
          "outcome": "Proceed to evidence review.",
          "explain": "The operation partially changed the system, so the original plan may be stale. Recovery must use current evidence.",
          "next": "window"
        }
      ]
    },
    "window": {
      "prompt": "Inventory is current, but the supported recovery procedure cannot finish with post-checks before the window closes. What should happen?",
      "choices": [
        {
          "label": "Continue the update and omit post-checks to meet the window.",
          "verdict": "avoid",
          "outcome": "Pause and correct the decision.",
          "explain": "Without validation, the team cannot establish a safe final state or service impact."
        },
        {
          "label": "Stop at a safe state, document versions and alerts, assign monitoring, and schedule the remaining work.",
          "verdict": "best",
          "outcome": "Proceed to evidence review.",
          "explain": "The time limit does not remove the need for supported recovery and validation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming a failed task made no changes.** Compare a fresh inventory with the original plan.
- **Retrying before identifying the failure stage.** Read the task output and recovery guidance first.
- **Using stale inventory after a partial operation.** Refresh versions and dependencies.
- **Continuing because the maintenance window is almost over.** Stop if safe recovery and validation cannot finish.
- **Overwriting the failed task record after recovery.** Preserve both failure and final outcome in the change history.
:::

:::exam-lens Exam focus
- Distinguish task status from actual installed component state.
- Use a fresh inventory to check versions after an interrupted update.
- Review dependencies and recovery guidance before retrying.
- Stop or escalate when the state is uncertain or the window cannot support safe validation.
:::

## Summary

- A partial LCM task can change one or more components before reporting failure.
- Preserve task evidence and establish current versions with fresh inventory.
- Recheck dependencies and use recovery guidance for the failure stage.
- Do not repeat an operation without resolving its cause and confirming safe state.
- Record the failure and recovery so the change history remains useful.
