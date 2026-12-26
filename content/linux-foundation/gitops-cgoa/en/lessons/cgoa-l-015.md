---
id: cgoa-l-015
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-principles-4
lang: en
title: Continuous reconciliation closes the drift loop
summary: Follow a controller as it compares cluster state with Git, corrects drift, and reports blocked changes.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Software agents continuously observe actual system state
  - attempt to apply the desired state
- url: https://fluxcd.io/flux/concepts/
  title: Flux core concepts
  checked: '2026-12-13'
  expect:
  - Reconciliation refers to ensuring that a given state
  - they will be promptly reverted
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Flux Kustomization
  checked: '2026-12-13'
  expect:
  - correcting any existing drift
  - The minimum value should be 60 seconds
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
A regional health provider uses Git to define the deployment and service settings for its appointment API. During an incident, an operator raises the live replica count with a manual command, but the repository still declares two replicas. The service recovers, then the platform controller returns the workload to two replicas. The team needs to understand this behavior and establish a safe path for emergency changes.
:::

## What you need to know

### Desired state and observed state

A declarative configuration describes the result the system should have. For a Kubernetes workload, that description may include the image, replica count, labels, resource requests, and service exposure. It does not have to prescribe every low-level action used to reach the result. A controller observes the live objects and compares them with the declarations it manages.

The comparison produces a difference, often called drift or an out-of-sync condition. Drift can arise from a manual edit, a separate automation system, an incomplete rollout, or a change in the source revision. Reconciliation is the repeated process of checking the difference and attempting to make the managed system match the desired state. The word “attempting” matters: a controller can be blocked by missing permissions, invalid manifests, unavailable dependencies, or an unhealthy target. A reconciler reports status and errors; it does not make every desired change succeed.

In GitOps, a software agent pulls declared state from a source and continuously observes actual system state. The agent performs the comparison and acts from the target environment or another authorized control plane. This changes the operational direction of deployment. A central build job need not hold credentials that push arbitrary changes into every cluster. The agent still needs carefully scoped access to the objects it manages, and source access must be protected.

### Reconciliation is a control loop

A control loop has an input, an observation, a comparison, an action, and a later observation. The desired state is the input. The controller reads the live state, calculates what differs, applies allowed changes, and checks again. The loop continues after a successful apply because a person or another process may change the system later.

A commit event can prompt a controller to fetch and apply new desired state. A periodic interval also detects changes that did not generate a source event, including drift caused by direct edits. In Flux, a Kustomization’s interval sets its inspection cadence; source and resource changes can trigger work outside that interval. Argo CD also refreshes applications and can automate sync. Its self-heal setting controls whether live changes that differ from Git prompt automated correction. The setting names and defaults differ between tools, so reason from the declared controller policy rather than assuming every GitOps installation behaves identically.

Reconciliation is bounded by the controller’s ownership and policy. A controller should not be expected to repair unrelated resources that are outside its inventory. Pruning is a separate consequential behavior: if a declared resource is removed from source, a tool may delete the previously managed object when pruning is enabled. Teams should explicitly review deletion policy, ownership boundaries, and safeguards for an empty or incomplete source.

### Feedback makes the loop operable

A useful loop returns evidence. Controller status can show the source revision observed, whether rendering succeeded, which objects were applied, and whether health checks passed. Logs and events help distinguish a source-access problem from a rejected API request or a workload that never became ready. Alerting should identify persistent failure or a stale revision, not merely report that the controller process is alive.

This feedback is essential during incidents. If a desired manifest is invalid, repeatedly retrying the same revision will not fix it. If a controller lacks authorization, increasing its retry frequency adds noise. If the running application is unhealthy despite a successful apply, inspect application health separately. A reconciler reports progress toward declared configuration; it is not a substitute for service-level monitoring or an incident decision.

## How it works in practice

The provider team represents its deployment as a Kustomization source in Git and assigns one controller ownership of the API namespace. The exact YAML schema depends on the selected tool, but the sequence is stable:

1. A reviewed commit changes the replica count from two to four.
2. The source controller retrieves the selected revision and makes its artifact available.
3. The deployment reconciler renders the configured path and compares its resources with the cluster.
4. It applies the replica change using its API permissions, then reports the observed revision and resource health.
5. A later manual edit to three replicas is detected as drift. If correction is enabled, the controller returns the live object to four.

For Flux, a Kustomization expresses source, path, interval, and pruning policy. A simplified excerpt looks like this:

```yaml
spec:
  interval: 5m
  sourceRef:
    kind: GitRepository
    name: appointment-api
  path: ./clusters/region-a/appointment-api
  prune: false
```

This excerpt illustrates configuration concepts, not a complete manifest. The source object and required metadata must also exist. A five-minute interval does not promise that every change waits five minutes: source revision events may be handled sooner. Do not copy a setting without checking the tool’s current schema and consequences. The team might choose a different interval based on load, urgency, and failure recovery requirements.

During the incident, the operator should not repeatedly edit the live replica count while the controller is correcting it. The team records the operational need, updates the repository through its emergency review path, and lets the reconciler apply the approved count. If a live-only intervention is necessary to stabilize an outage, the incident lead documents the temporary change, assesses whether automation will reverse it, and promptly records the intended state in Git. Suspending reconciliation can be appropriate for a bounded maintenance operation, but it creates a period in which the source no longer corrects drift. Define who can suspend it, how the pause is visible, and the resume check.

After the correction, verify both controller status and application health. Confirm that the intended revision is observed, the workload is ready, and the appointment API passes its service checks. If reconciliation remains blocked, inspect the controller’s condition and events, then correct the source, permissions, or dependency responsible. Do not hide a failed loop by changing alert thresholds.

### Comparison

| Situation | Reconciler response | Operator action |
|---|---|---|
| New valid Git revision | Fetch, compare, and apply declared changes | Review the revision and check rollout health |
| Manual edit to a managed field | Detect drift and correct it when policy enables correction | Make the durable change through the source workflow |
| Invalid manifest or denied API call | Report failure; desired state remains unapplied | Fix validation or access and inspect the next attempt |
| Resource removed from source | Delete only under the tool’s configured pruning behavior | Review ownership and deletion effects before enabling prune |
| Controller paused | Stop or limit reconciliation according to tool policy | Track the pause, perform bounded work, then resume and verify |

:::predict A deployment is at four replicas in Git, but the live object shows three. The reconciler reports the expected source revision, a successful apply, and a healthy workload; an operator says the third replica is intentional capacity relief. Which evidence should you inspect before deciding whether this is drift or an authorized temporary change?
The source and live replica count disagree, so the object is drifted relative to the declared state. A healthy apply shows convergence to that revision, not that the declaration is operationally correct. Check the incident record, change approval, controller ownership, and timestamped events. If relief was approved, record its intended count through the emergency source path and make live state converge to it. If it was not approved, restore declared state through reconciliation and investigate the manual edit. Avoid repeated live patches because they obscure evidence. Confirm the final observed revision, replica count, readiness, and service health.
:::

```oca-lab
{
  "id": "gitops-cgoa-015-drift-branch",
  "type": "branch",
  "title": "Resolve a replica drift incident",
  "prompt": "Use source, live state, controller status, and change evidence to choose a response.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Git declares four replicas; live state has three. Controller status says the expected revision applied and is healthy. An operator reports an incident reduction, but no approved change is recorded yet. What first?",
      "choices": [
        {
          "label": "Patch live state to four immediately and close the incident because Git is authoritative.",
          "verdict": "avoid",
          "outcome": "The mismatch is hidden before the incident decision is understood.",
          "explain": "Immediate correction may undo an authorized capacity action while evidence is incomplete. Confirm service risk and approval first."
        },
        {
          "label": "Capture live state and controller status, check the incident timeline and authorization, and route any approved temporary change through the emergency source workflow.",
          "next": "reconcile",
          "verdict": "best",
          "outcome": "Evidence and authority are established before changing desired state.",
          "explain": "A healthy apply only confirms convergence to the declared revision. The operator statement does not establish approval. Gather evidence, confirm ownership, then make durable intent explicit."
        }
      ]
    },
    "reconcile": {
      "prompt": "The lead confirms the reduction was approved and temporary. The window has ended and Git still declares four replicas. What completes the loop?",
      "choices": [
        {
          "label": "Record the temporary action and end condition, restore the approved count in Git, allow reconciliation, then verify revision, readiness, and service checks.",
          "verdict": "best",
          "outcome": "Declared state and operational evidence agree again.",
          "explain": "The temporary action had authority and an end. Updating source and checking controller plus application health closes the loop."
        },
        {
          "label": "Leave three replicas and silence the drift alert because the workload is healthy.",
          "verdict": "avoid",
          "outcome": "Source and live system remain inconsistent.",
          "explain": "Alert suppression removes feedback but does not resolve drift or preserve the approved decision."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a successful Git merge as a healthy deployment.** Check controller status and application health after the change.
- **Assuming reconciliation is an atomic transaction.** A set of objects can apply partially or fail health checks; inspect each reported condition.
- **Editing managed objects as a permanent workflow.** Put durable intent in the source, or the controller may undo the live edit.
- **Assuming every tool auto-corrects drift by default.** Verify its sync and self-heal configuration before an incident.
- **Enabling pruning without reviewing removals.** A missing manifest can represent an intended deletion or an accidental source omission.
- **Pausing the controller without a resumption owner.** Record scope and duration, then verify the source is applied after resumption.
:::

:::exam-lens Exam focus
- Explain how an agent compares actual state with declarative desired state and continuously attempts correction.
- Recognize drift as a difference between the managed live system and its declared source.
- Distinguish source revision handling from periodic inspection.
- Identify status, events, and health signals as feedback about a reconciliation loop.
- Account for ownership boundaries, failed applies, and deletion policy when predicting controller behavior.
:::

## Summary

- Reconciliation repeatedly observes, compares, acts, and reports.
- GitOps agents pull the declared state and operate within granted ownership and permissions.
- A controller can detect drift but cannot guarantee that a blocked change succeeds.
- Tool policies govern automated correction, retry behavior, suspension, and pruning.
- Durable operational changes belong in the source, followed by checks of controller and service health.
