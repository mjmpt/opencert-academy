---
id: cka-l-2.1b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.1]
lang: en
title: "Rolling back Deployments and reading rollout history"
summary: "Undo failed rollouts with kubectl rollout undo, inspect revision history, and pause rollouts safely."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-11
    expect: ["Debugging"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A canary image passes readiness but returns wrong responses under real traffic. The release manager needs the previous version back within minutes, not a rebuild. kubectl rollout history shows revision three as the bad release and revision two as healthy. Undo returns to revision two through the same rolling machinery. Rollback fluency separates calm incidents from panicked rebuilds.

## What you need to know

### History preserves every rollout revision

Each template change creates a revision recording the ReplicaSet snapshot. kubectl rollout history lists revisions with change causes when recorded via annotations or set commands. Revision numbers increase monotonically and rollback itself creates a new revision pointing at old template state. The controller retains revisionHistoryLimit ReplicaSets by default ten, bounding etcd and object clutter. History is the audit trail connecting releases to running templates. Teams that annotate change causes make history readable during incidents months later.

History is release audit evidence. Annotate change causes while details are fresh.

### Undo replays a known good template

kubectl rollout undo deployment/name returns to the previous revision. --to-revision=N targets a specific revision when previous is not the healthy one. Undo runs a normal rolling update toward the old template, respecting strategy and readiness gates. Pods do not teleport; convergence still takes readiness time. The scenario undoes to revision two after revision three fails business probes despite container health. Watching rollout status confirms old pods return and endpoints stabilise. Undo is safer than hand-editing images because it restores the entire recorded template including resources and probes.

Undo restores whole templates, not just images. Prefer it over manual image edits.

### Pausing freezes a rollout mid-flight

kubectl rollout pause stops controller progression mid-rollout, useful for inspecting a half-updated fleet or debugging probe failures before completion. Resume continues toward the target template. Pause does not roll back; it freezes. Combined with undo, pause lets administrators stabilise a mixed fleet while deciding. Deployment status conditions show Progressing with pause markers. Exam tasks may pause, inspect ReplicaSets, then resume or undo, a sequence testing controller state literacy rather than command memorisation.

Pause freezes, undo reverts. Confusing them wastes incident minutes.

### Failed rollouts stall on conditions

Progress deadline exceeded conditions mark rollouts whose ReplicaSets cannot converge, usually image pull errors, probe failures, or unschedulable pods. kubectl rollout status blocks until timeout in pipelines, surfacing the stall. Describe output lists reasons and pod events explain causes. Fixing probes or images lets the same rollout continue; undoing abandons it. The scenario trace shows readiness probe timeouts caused rollout stall, and undo was chosen because the application change itself was wrong. Condition literacy decides fix-forward versus roll-back under pressure.

Deadline conditions tell you progress stopped. Pod events tell you why.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the faulty canary rollback, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the faulty canary rollback as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Roll back a faulty release and verify the previous template serves traffic again.

1. Record change cause annotations for release quality deployments.
2. Deploy a faulty image with a broken application response.
3. Read rollout history and identify the last healthy revision.
4. Undo to that revision and watch rollout status converge.
5. Verify endpoints serve correct responses and history shows the rollback revision.

```bash
kubectl rollout history deployment/api
kubectl rollout history deployment/api --revision=2
kubectl rollout undo deployment/api --to-revision=2
kubectl rollout status deployment/api
kubectl get rs -n production
```

History identifies revision two as the healthy template before any rollback command runs. Undo targets that revision explicitly because revision three was faulty, not merely latest. Rollout status watches convergence through readiness gates. ReplicaSet listing confirms old template pods scaled back to full desired count, proving service restoration.

| Command | Effect | When to use |
|---|---|---|
| rollout history | List revisions and causes | Before any rollback decision |
| rollout undo | Return to previous template | Faulty release in production |
| rollout undo --to-revision | Target specific revision | Previous revision also unhealthy |
| rollout pause/resume | Freeze or continue rollout | Inspecting mixed fleets |

## Common pitfalls

- **Manual image rollback edits.** Whole templates drift from recorded state. Use undo.
- **Undo without reading history.** Previous may also be bad. Identify healthy revisions first.
- **Expecting instant pod swaps.** Rollbacks converge through probes. Watch status settle.
- **Ignoring change-cause annotations.** History becomes archaeology later. Annotate at release time.
- **Pausing instead of undoing faults.** Frozen bad templates still serve traffic. Revert decided faults.

## Exam focus

- Inspect rollout history and change causes.
- Undo Deployments to previous or specific revisions.
- Pause and resume rollouts for inspection.
- Diagnose stalled rollouts from conditions and events.

## Summary

- The faulty canary rollback comes first: read current cluster state before changing anything.
- **History preserves every rollout revision**: Each template change creates a revision recording the ReplicaSet snapshot.
- **Undo replays a known good template**: kubectl rollout undo deployment/name returns to the previous revision.
- **Pausing freezes a rollout mid-flight**: kubectl rollout pause stops controller progression mid-rollout, useful for inspecting a half-updated fleet or debugging probe failures before completion.
- **Failed rollouts stall on conditions**: Progress deadline exceeded conditions mark rollouts whose ReplicaSets cannot converge, usually image pull errors, probe failures, or unschedulable pods.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
