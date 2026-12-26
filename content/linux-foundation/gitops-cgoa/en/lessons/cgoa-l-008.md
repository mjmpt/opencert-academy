---
id: cgoa-l-008
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-4
lang: en
title: Trace desired state through repositories and artifacts
summary: Follow a managed change from its versioned source through a reconciler to the target system.
origin: ai-draft
sources:
- url: https://fluxcd.io/flux/concepts/
  title: Flux Core Concepts
  checked: '2026-12-13'
  expect:
  - Source Controller
  - Artifact
- url: https://argo-cd.readthedocs.io/en/stable/operator-manual/architecture/
  title: Argo CD Architectural Overview
  checked: '2026-12-13'
  expect:
  - Application Controller
  - Repository Server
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
A logistics company deploys a routing service to three Kubernetes clusters. During a release review, operators find that two clusters use the same Git repository but different paths, while the third consumes a packaged chart. The on-call team needs to determine which record controls each cluster and how to prove that a change reached the intended target.
:::

## What you need to know

### A state store describes intent

GitOps requires a durable, reviewable representation of desired state. The representation can be stored in Git, and its history identifies what changed, who approved it, and which revision is available. The source may contain plain manifests, Kustomize overlays, Helm configuration, or references to packaged content. The important property is traceability from a target to the exact desired configuration it consumes.

A repository is not necessarily a single environment. Teams often separate environments by directory, branch, repository, or a combination. A path-based design allows shared base configuration with environment overlays. It also introduces a need to understand inheritance: a production overlay may depend on common files elsewhere in the tree. When an incident occurs, inspect the fully selected configuration, not just the file that appears to mention the changed value.

An artifact is a fetched or built representation of source content that a controller can consume. Flux source controllers, for example, expose artifacts to other controllers. This can decouple fetching from applying. Argo CD's architecture includes a repository server that retrieves repository data and an application controller that compares desired manifests with live state. These are implementation choices; the exam objective is the relationship among source, controller, and target rather than memorizing a single tool's internal component names.

### Several records describe different things

The desired state record expresses intent. The observed target state records current conditions. A controller's status reports its view of fetching, rendering, comparison, and application. A deployment history or notification system can add operational context. These records overlap in time but answer different questions. “What was approved?” points to source history. “What is running?” points to the target. “What did the reconciler do?” points to controller status and events.

The source revision alone does not capture every runtime dependency. A referenced image tag may move if it is mutable. A chart repository can publish a changed artifact under a reused version. A controller may also use configuration from another source. Strong operational practice pins or verifies important dependencies according to the platform's policy and records artifact identity where available. Do not claim reproducibility merely because the top-level YAML is in Git.

### One logical system can have several state boundaries

A service may be represented by Kubernetes manifests, a Helm release, an external database request, and cloud resources provisioned by an operator. Different controllers can own each layer. The GitOps source might declare a custom resource, while a database operator manages the actual database. A cloud controller may translate another Kubernetes resource into cloud infrastructure. In an audit, distinguish the object directly reconciled by GitOps from the downstream system managed by another controller.

Boundaries should align with ownership and failure handling. A platform team can own cluster add-ons while an application team owns a namespace path. The path layout, application definitions, and access controls should make the ownership apparent. If several teams can modify the same production state, review protections and separation of duties matter. Git history is useful, but access policy determines who can change the authoritative record.

## How it works in practice

For the logistics release, build a trace for each target rather than assuming all three clusters use an identical flow. Start with the reconciler's configuration and status. Identify the source kind, repository or artifact location, selected revision, path or chart reference, and destination. Then compare that record with the target cluster and release evidence.

An operational trace can be written as:

```text
change request
  -> reviewed source revision
  -> source fetch or artifact build
  -> selected path or package
  -> reconciler comparison and apply
  -> target objects and health
```

For cluster one, the source may be a Git repository and a production path. For cluster two, the repository can be the same while a regional overlay changes values. For cluster three, a chart artifact may be the source of workload templates, with values supplied from a separate versioned configuration. In all cases, write down the combination of source identity and configuration that produces the target result. Avoid reducing it to a branch name because branches move.

Next, find the revision or artifact digest used by the controller. A commit identifier provides an immutable Git reference. A tag can be mutable unless the hosting policy prevents retagging. A chart version may identify a package, but teams should verify how their registry handles replacement and retention. Record what the controller actually resolved, not what the release ticket intended it to resolve.

Then inspect the reconciliation result. A fetch can succeed even when rendering fails. Rendering can succeed while the API rejects a resource. An apply can succeed while a readiness probe remains unhealthy. Each step has its own condition and evidence. Use the controller's documented status and target events to locate the failed stage. If the controller reports the new revision but the workload remains unhealthy, investigate application health rather than repeatedly changing source data.

| Question | Best evidence | Useful follow-up |
|---|---|---|
| What was approved? | Reviewed commit or immutable artifact reference | Verify repository protections and change request |
| What content was selected? | Controller source and path or package settings | Include overlays and external references |
| What did the controller observe? | Reconciliation conditions, events, and revision | Determine whether fetch, render, or apply failed |
| What is running now? | Target API objects and workload health | Compare actual values with the selected revision |

For a release with a mutable image tag, the manifest revision might remain unchanged while the image content changes. If policy requires precise traceability, use an immutable image reference or capture the resolved digest using the team's deployment tooling. Conversely, an image digest does not identify the source configuration or approval. A complete audit joins these records rather than treating one identifier as the whole release.

### Responding to an out-of-band edit

Assume an engineer uses a direct API command to change the routing service's replica count. The reconciler later changes it back. This is a visible divergence between actual and desired state. The operator should determine whether the edit was an emergency workaround, an approved new requirement, or an accidental change. For an approved steady-state change, update the authoritative source and review it. For a temporary workaround, document its expected lifetime and the action that will restore normal operation.

Pausing reconciliation can be a valid controlled response when continued changes would worsen an incident, but it transfers responsibility to operators. Record who authorized the pause, what resources it affects, and how normal reconciliation will resume. Do not disable an entire controller to preserve one emergency edit if a narrower mechanism exists. The behavior and scope of suspend, prune, or force options differ by tool and resource. Consult the corresponding product documentation before using them.

After the incident, reconcile source and target deliberately. Confirm the selected revision, check controller status, and verify target health. If the desired configuration is unchanged, remove the manual divergence under an approved plan. If intent changed, submit and review the new source. Close the incident only when operators can explain why the current target matches the chosen desired state.

```oca-lab
{
  "id": "gitops-cgoa-008-branch",
  "type": "branch",
  "title": "Trace the three cluster results",
  "prompt": "The ticket says release-candidate is deployed everywhere. West resolved commit 7c31a2 and is healthy. Central resolved 7c31a2 but its selected overlay sets three replicas. East fetched and rendered 7c31a2, then the API rejected the resource because namespace quota was exceeded. Choose the next evidence-led action at each stage.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "West is healthy. What should the responder record?",
      "choices": [
        {
          "label": "Record its resolved revision and target health, then leave it out of the failure remediation.",
          "verdict": "best",
          "outcome": "Evidence-led next step",
          "explain": "West already meets the expected health observation. Recording the exact revision and target state preserves useful comparison evidence without creating an unnecessary change.",
          "next": "second"
        },
        {
          "label": "Restart its controller and redeploy all regions to make the revision uniform.",
          "verdict": "avoid",
          "outcome": "Misdiagnosis or unsafe action",
          "explain": "The evidence shows no west failure. A broad restart would add risk and does not address central overlay intent or east quota."
        }
      ]
    },
    "second": {
      "prompt": "What should happen next for east?",
      "choices": [
        {
          "label": "Change the Git source reference because a successful fetch proves the repository revision is corrupt.",
          "verdict": "avoid",
          "outcome": "Misdiagnosis or unsafe action",
          "explain": "Successful fetch and rendering contradict a source retrieval diagnosis. The event names quota, which requires target-side investigation."
        },
        {
          "label": "Ask the quota owner to review current consumption and the rejected request, then retry only after an approved capacity change.",
          "verdict": "best",
          "outcome": "Evidence-led next step",
          "explain": "Fetch and render succeeded. The API rejection identifies target quota as the current blocker, so investigate that boundary and keep the retry scoped."
        }
      ]
    }
  }
}
```

### Worked case: three clusters, one misleading release label

At 09:12, the logistics change ticket says revision `route-2026.04` is live in all three regions. The west cluster reports a healthy routing deployment, the central cluster shows an older source revision, and the east cluster reports a successful fetch but a failed apply. The label in the ticket is not enough to explain these different observations. The responder collects the controller application record, source revision, selected path, artifact identity, and target events for each cluster before editing anything.

The west record resolves the label to commit `7c31a2` and path `clusters/west/routes`; its deployment has five ready replicas. Central resolves the same label to `7c31a2` but selects `clusters/central/routes`, where a regional overlay still sets three replicas. East fetched `7c31a2` and rendered the selected path, but its event says the API rejected a resource because the requested namespace quota was exceeded. These observations support three different stages: desired configuration selection, source freshness, and target admission. A single “deployment failed” label would hide the distinction.

The team considers three explanations. Perhaps the repository server cached an old branch tip. Perhaps a regional overlay intentionally keeps central smaller. Perhaps east has a controller defect. The resolved revision rules out the first explanation for central, while the path and overlay explain its value. East’s successful fetch and render, followed by a quota rejection, rule out source retrieval as the immediate cause. The operator checks the quota owner and current resource consumption under the change procedure. The platform owner approves a quota adjustment for east, while the application owner reviews whether central should move to five replicas. Neither decision is inferred from the west cluster’s health.

The release record is corrected to list each cluster’s resolved revision and path. The central overlay receives a reviewed change only after capacity evidence supports it. East is retried after the approved quota change, then the team checks readiness and service metrics. This case shows why a useful trace has multiple linked identifiers: a human label, a source revision, a selected configuration path, an artifact if applicable, and observed target evidence. Each answers a different question.

For the next incident, the on-call runbook records the minimal read-only collection: controller condition and timestamp, resolved revision, source and path, render result, target events, and current workload health. The sequence prevents premature retries. If the revision is stale, investigate source access or polling. If rendering fails, inspect the selected inputs and syntax. If apply is rejected, read the target’s reason and authorization boundary. If resources apply but remain unhealthy, move to scheduling, probes, dependencies, and application telemetry. The operator can then route the issue to the owner of the failing boundary instead of asking every team to redeploy.

:::predict At 09:12, west resolves commit `7c31a2` and is healthy, central resolves the same commit but selects an overlay with three replicas, and east fetched and rendered that commit but the API rejected its resource for quota. Which evidence should guide the first response in each region?
West needs a health observation, not a source change, because its target is already ready. Central needs review of the selected overlay and capacity intent, since its revision is current and its path explains the replica value. East needs quota and admission investigation because fetch and rendering succeeded. Treating all three as a stale-source incident would send the team toward the wrong boundary. Record the distinct evidence before retrying or changing desired state.
:::

:::warning Common pitfalls
- **Using a branch label as the full audit reference.** Record the resolved commit or artifact identity.
- **Checking only the repository root.** Include selected paths, overlays, values, and referenced packages.
- **Treating a successful fetch as a successful rollout.** Inspect rendering, application, and workload health stages.
- **Assuming the manifest identifies the exact running image.** Verify image immutability or resolved digest when required.
- **Confusing a custom resource with its provisioned service.** Identify the controller that owns each layer.
- **Leaving an incident pause undocumented.** Assign an owner and an explicit resume condition.
:::

:::exam-lens Exam focus
- Trace a desired configuration from its source to a managed target.
- Distinguish source history, artifacts, controller status, and observed state.
- Explain why paths, overlays, and package references affect the effective desired state.
- Recognize that downstream operators can manage resources created from GitOps declarations.
:::

## Summary

- A state store records desired intent, while the target reports observed conditions.
- Controllers can fetch source, render configuration, compare it, and apply changes as separate stages.
- A reliable audit identifies the resolved revision, selected configuration, reconciler, and target.
- Runtime health and immutable artifact identity may require evidence beyond a Git commit.
- Incident edits and pauses need a documented decision and a deliberate return to source control.
