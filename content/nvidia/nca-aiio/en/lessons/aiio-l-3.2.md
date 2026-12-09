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

## Scenario

Large training jobs wait days while small test jobs occupy scattered devices, and a gang scheduled job starts half its workers then times out waiting for the rest. Users suspect favouritism and hardware shortage in equal measure. Your scheduling note must explain queue policy, whole job placement, priorities, and backfill so capacity arguments can be settled from policy rather than anecdotes.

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

Work in a fixed order: confirm the symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because AI infrastructure reports different layers at once. A GPU can be present yet unused, a pod can be ready yet the training job can still fail, and a switch port can be up while the fabric route is wrong. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a driver setting that is not saved, a MIG profile that is not requested by the workload, or a route present only in one node will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the other GPUs in the node, the other jobs in the queue, or the other tenants on the same fabric.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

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

## Common pitfalls

- **Starting partial distributed jobs.** Scattered workers waste devices waiting for partners.
- **Sharing by unwritten habit.** Queues and quotas must encode the policy.
- **Preempting without checkpoints.** Interrupted jobs lose their progress.
- **Backfilling over reservations.** Small jobs must never block a promised gang.
- **Blaming hardware for policy waits.** Pending states often mean policy, not shortage.

## Exam focus

- For cluster orchestration and job scheduling essentials, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Scheduler role: Separate allocation policy from pod lifecycle.
- Queues and quotas: Encode sharing policy in queues and quotas.
- Gang scheduling: Place distributed jobs as a gang or not at all.
- Priorities and preemption: Pair preemption with checkpoint expectations.
- Backfill and utilisation: Backfill inside reserved gang windows.
