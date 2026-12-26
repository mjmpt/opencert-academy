---
id: aiio-l-3.2
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-3.2]
lang: en
title: "Cluster orchestration and job scheduling essentials"
summary: "Explain schedulers, queues, resource requests, gang scheduling, priorities, and preemption for AI cluster jobs."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/
    title: "Workload Resources (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "memory", "data"]
  - url: https://kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "gpu", "memory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Large training jobs wait days while small test jobs occupy scattered devices, and a gang scheduled job starts half its workers then times out waiting for the rest. Users suspect favouritism and hardware shortage in equal measure. Your scheduling note must explain queue policy, whole job placement, priorities, and backfill so capacity arguments can be settled from policy rather than anecdotes.
:::

## What you need to know

### Core ideas for this decision

**Scheduler role**: The scheduler matches job requests for devices, memory, and placement against cluster capacity and policy, then starts and tracks work. It owns allocation decisions, while the orchestrator pieces such as Kubernetes own pod lifecycle on the allocated nodes. Separate allocation policy from pod lifecycle.

**Queues and quotas**: Queues group work by team or purpose with guaranteed shares, borrowing rules, and limits that keep one tenant from consuming the estate. Quota design is a governance decision expressed in scheduler configuration, not a favour granted in chat. Encode sharing policy in queues and quotas.

**Gang scheduling**: Distributed training needs all workers placed together, so gang scheduling starts the job only when the full device set is available. Without it, partial allocations waste devices on workers waiting for partners that may never arrive. Place distributed jobs as a gang or not at all.

| Mechanism | Decision it governs |
|---|---|
| Queue and quota | Who may use how much |
| Gang placement | All workers together or none |
| Priority and preemption | Who waits when capacity is scarce |
| Backfill | Which small jobs fill idle gaps |

### How the pieces fit together

**Priorities and preemption**: Priority classes let urgent work jump queues and, where policy allows, preempt lower priority jobs with checkpoint aware handling. Preemption without checkpoint discipline trades queue fairness for lost training hours. Pair preemption with checkpoint expectations.

**Backfill and utilisation**: Backfill slots small jobs into gaps that large queued jobs cannot yet use, raising utilisation without breaking gang promises. Backfill rules must respect reservations so small jobs never block the gang they were meant to fill around. Backfill inside reserved gang windows.

## How it works in practice

The policy sketch names the four decisions users argued about without vocabulary. The pod listing shows the resulting order and pending states that queue policy produces on this cluster.

```bash
cat <<'EOF'
scheduler-policy:
  queues: per-team-shares-and-limits
  gang: all-workers-or-none
  priority: classes-with-checkpoint-rules
  backfill: small-jobs-inside-reservations
EOF
kubectl get pods -n training --sort-by=.metadata.creationTimestamp | head -n 15
```

The waiting large jobs and the half started gang share one root cause: placement and queue policy were operating without being described to users. Gang scheduling prevents the partial allocation waste, quotas prevent silent hoarding, and backfill recovers utilisation inside reservations. Priority and preemption then handle genuine urgency, provided checkpoint behaviour makes interruption survivable. Publishing the policy turns scheduling disputes into configuration reviews, and the pending pod list becomes evidence about policy rather than proof of favouritism.

### Worked queue review: separate shortage from placement policy

Use a synthetic queue snapshot at 09:00. Team Atlas has requested an eight worker distributed training job. Three workers are running and five remain pending, while a second team has several short tests using devices in different nodes. The first question is not whether the cluster has eight GPUs in its inventory. The operator must determine what the scheduler has allocated, what it considers available, and whether the job is admitted under its queue and quota. A physical device can be healthy but unavailable because it is allocated, reserved, or excluded from placement.

For a distributed job that requires all workers together, the target policy is gang placement. The operator should inspect the scheduler's job state and the orchestrator's pod events to identify whether the job was admitted in pieces or was waiting for a full placement. If partial workers are already holding devices, stop treating the pending count as proof that the job is merely queued. The policy should release or prevent partial placement according to the scheduler's supported behavior, then let the gang start only when the full set can be placed. The verification is that the job has either a complete worker set or no allocated workers waiting for peers.

Next compare team shares and limits with the current allocation. A queue quota is a declared sharing policy, so the review should show each team's share, any borrowing rule, and which work is consuming the allocation. If Atlas is within its allowed share but cannot place a gang, the issue may be fragmentation or a reservation conflict. If it has exceeded its limit, changing priority alone is not a fair correction. The scheduler policy and its evidence should explain the wait in terms users can reproduce.

Backfill can use an idle gap while preserving a future reservation for the large job. It should not allow a small test to occupy a device needed by a promised gang window. The operator should compare the test's expected duration and placement with the reservation policy before allowing it to backfill. This is a policy question rather than an informal favor. If the test cannot finish within the gap or its placement blocks the reservation, it should wait.

Priority and preemption apply when urgency genuinely changes queue order. Before preempting a lower priority training run, confirm its checkpoint behavior and recovery expectations. A checkpoint that exists only in documentation but has not been tested does not prove that the run can resume with acceptable lost work. Record which class can preempt which other class, what checkpoint evidence is required, and who approves exceptions. The scheduler can then apply the same rule across teams.

After a policy correction, compare the next queue snapshot with the original evidence: pending reasons, worker placement, queue occupancy, reservations, and time to start. Do not claim improved utilization solely because more pods show `Running`; the distributed job must have its full worker set and make progress. Likewise, do not call the cluster undersized based only on one long wait. A policy-compliant wait, a quota limit, and a genuine shortage require different remedies. A clear queue policy makes those causes visible and allows capacity forecasts to use observed demand instead of anecdotal requests.

:::predict Evidence: all workers for a distributed job are requested, but only part of the group starts; remaining workers wait and the started workers hold devices idle. What policy should the scheduler enforce?
Use gang scheduling so the job starts only when its full worker set can be placed. Confirm the reservation and pending reason in scheduler or orchestrator evidence, then verify that no partial workers remain holding devices while waiting.
:::

```oca-lab
{
  "id": "nca-aiio-3.2-scheduling-evidence",
  "type": "branch",
  "start": "pending",
  "nodes": {
    "pending": {
      "prompt": "A distributed job has some workers running while the rest remain pending, leaving allocated GPUs idle. What is the best first policy correction?",
      "choices": [
        {
          "label": "Require gang placement so all workers start together or none do",
          "next": "preemption",
          "outcome": "The job no longer holds a partial allocation while waiting for its peers.",
          "verdict": "best",
          "explain": "The observed waste is partial placement of a distributed job, which gang scheduling addresses."
        },
        {
          "label": "Raise the job priority without changing placement policy",
          "outcome": "The job may still receive only a partial worker allocation.",
          "verdict": "avoid",
          "explain": "Priority affects ordering, but it does not ensure the full worker set is placed together."
        }
      ]
    },
    "preemption": {
      "prompt": "A high priority job needs capacity held by a lower priority training run. What should be confirmed before enabling preemption?",
      "choices": [
        {
          "label": "Checkpoint and recovery expectations for the lower priority run",
          "outcome": "Any interruption can be assessed against an agreed recovery process.",
          "verdict": "best",
          "explain": "Preemption can discard training progress unless checkpoint handling is defined."
        },
        {
          "label": "That preemption is enabled for every queue without exceptions",
          "outcome": "Jobs may lose progress without a documented recovery path.",
          "verdict": "avoid",
          "explain": "Broad preemption ignores workload recovery needs and queue policy."
        }
      ]
    }
  },
  "title": "Schedule a complete worker group"
}
```

:::warning Common pitfalls
- **Starting partial distributed jobs.** Scattered workers waste devices waiting for partners.
- **Sharing by unwritten habit.** Queues and quotas must encode the policy.
- **Preempting without checkpoints.** Interrupted jobs lose their progress.
- **Backfilling over reservations.** Small jobs must never block a promised gang.
- **Blaming hardware for policy waits.** Pending states often mean policy, not shortage.
:::

:::exam-lens Exam focus
Distinguish total free capacity from capacity available together. A distributed job may need a complete worker group before any worker can make progress. Check pending placement reasons and account for devices already held by waiting peers.
:::

## Summary

- Scheduler role: Separate allocation policy from pod lifecycle.
- Queues and quotas: Encode sharing policy in queues and quotas.
- Gang scheduling: Place distributed jobs as a gang or not at all.
- Priorities and preemption: Pair preemption with checkpoint expectations.
- Backfill and utilisation: Backfill inside reserved gang windows.
