---
id: cnpe-l-014
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-2.2
lang: en
title: Validate and operate Kubernetes pipeline rollouts
summary: Use Deployment behavior, probes, rollout status, and source-controlled configuration to make pipeline releases
  observable and recoverable.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-13'
  expect:
  - rolling update
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images (Kubernetes)
  checked: '2026-12-13'
  expect:
  - imagePullPolicy
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Automated Sync Policy (Argo CD)
  checked: '2026-12-13'
  expect:
  - automated sync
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
A healthcare scheduling service deploys to Kubernetes from a GitOps repository. A pipeline updates the image successfully, and Argo CD reports the new revision as synchronized. However, the application returns errors because new Pods pass process startup but cannot reach a required database. The on-call team needs to understand what a Deployment rollout guarantees, what health signals mean, and how to recover without creating configuration drift.
:::

## What you need to know

### A Deployment manages a changing Pod template

A Kubernetes Deployment describes a desired set of replicas and a Pod template. The Deployment controller creates and manages ReplicaSets so that the actual Pod population approaches the declared state. A change to the Pod template, such as a new image reference or environment value, creates a new rollout. Changing unrelated metadata on the Deployment object does not necessarily change the Pod template and therefore does not necessarily start a new ReplicaSet.

The default Deployment strategy is rolling update. It replaces old Pods with new ones over time instead of first deleting every old Pod. `maxUnavailable` and `maxSurge` shape how many Pods can be unavailable or added above the desired replica count during that transition. Their values must fit the service's capacity and availability needs. A deployment with too little available capacity can stall or reduce service headroom. A rollout strategy is not a substitute for application compatibility: old and new versions may run together while the rollout proceeds.

Before a schema or API change, consider whether both versions can operate at once. A database migration that removes a field used by the old version can break requests while old Pods remain. A safe staged change often adds a compatible field first, deploys code that can use either form, migrates data, and removes obsolete behavior in a later release. The pipeline can enforce checks, but platform engineers and application owners must define compatibility expectations.

### Readiness and process health separately

Kubernetes probes answer different operational questions. A startup probe allows slow-starting applications time to initialize before liveness and readiness checks take over. A liveness probe indicates whether restarting a container may help when it is stuck. A readiness probe indicates whether a Pod should receive normal Service traffic. If a readiness probe fails, the Pod can remain running while being removed from ready endpoints. That distinction helps a system avoid sending traffic to an instance that is not ready.

Probe design can create incidents if it tests the wrong thing. A liveness check that depends on a remote database may restart every application replica during a database outage. A readiness check can reasonably include a dependency if the service cannot serve without it, but it should have a defined timeout and failure behavior. A liveness check should generally focus on whether the process itself can make progress. Probe thresholds and delays are workload choices, not universal constants.

Readiness is not an end-to-end synthetic transaction. It tells Kubernetes whether the Pod should receive traffic according to the probe. It does not show whether an external user can authenticate, complete a booking, or receive a notification. Keep service-level indicators and real request monitoring alongside Kubernetes health. Delivery automation should wait for deployment signals and then check service behavior before promoting dependent components.

### Observe synchronization, rollout, and service outcome

In a GitOps system, synchronization compares the repository's desired objects with the cluster and applies differences according to policy. A synchronized status means the controller believes the applied resources match the desired source. It does not guarantee every Pod is ready or that business operations succeed. Similarly, a healthy Deployment condition is useful but does not detect every application defect.

Use layered evidence. First identify the Git revision and rendered manifests. Next inspect the Argo CD application state and any sync errors. Then inspect Deployment status, ReplicaSets, Pods, events, and container logs. Finally check metrics and service-level tests. The sequence narrows the failure: a sync error suggests an apply or permissions issue, a scheduling event suggests capacity or constraints, an image pull error suggests registry access or reference problems, and repeated readiness failure points toward application initialization or dependencies.

The `kubectl rollout status` command waits for the rollout condition to complete. It is useful in a pipeline, but a timeout needs a useful failure path. Do not make a pipeline pass merely because its wait command ended. Capture diagnostics, stop subsequent promotion, and notify the responsible service owner. A timeout is evidence of incomplete progress, not proof that Kubernetes is broken. Inspect the controller conditions and events before choosing a remediation.

### Rollback and GitOps source of truth

Kubernetes offers rollout history and undo commands for Deployments. In a source-controlled delivery model, however, changing only the live Deployment creates a mismatch: the GitOps controller may restore the newer declared state. The durable recovery action is usually to revert or update the configuration source, then let the controller reconcile the intended version. A manual rollback can be appropriate during an emergency, but it must be recorded and followed by a source change quickly enough to avoid reversal or confusion.

Rollback also has limits. It can restore a prior Pod template, but it cannot automatically reverse irreversible database changes or undo messages already sent to external systems. Before a release, know which state changes are reversible and prepare a compatible recovery plan. Store enough release metadata to identify the previous image digest, configuration revision, and migration state. If the previous version is no longer compatible, the right recovery may be a forward fix rather than a binary rollback.

### Compare rollout signals

| Signal | What it tells you | What it does not establish |
|---|---|---|
| Git revision accepted | Controller can read a source revision | Resources were applied successfully |
| Application synchronized | Desired and observed managed resources align | User transactions succeed |
| Deployment available | Required replicas meet the availability condition | No errors occur in all request paths |
| Pod readiness succeeds | Pod is eligible for Service traffic | Dependencies remain healthy indefinitely |
| Synthetic request succeeds | A tested path worked at that moment | Every tenant, region, or operation works |

These signals form a progression rather than interchangeable green lights. Teams should decide which are release gates and which are ongoing alerts. A low-risk internal service may use a shorter set of gates than a payment or health service. In either case, failure conditions need an owner and an action. A dashboard without a response path does not control release risk.

## How it works in practice

Assume the `appointments` Deployment has three replicas and a new image is committed in the environment repository. First review the rendered Pod template and confirm that the selector still matches the Pod labels. A selector mismatch can prevent the Deployment from managing the intended Pods. Then verify the resource requests and available cluster capacity, along with registry access and any required configuration references.

After merge, observe the source controller and then the workload:

```sh
kubectl -n clinic rollout status deployment/appointments --timeout=180s
kubectl -n clinic get deployment appointments
kubectl -n clinic get replicasets -l app=appointments
kubectl -n clinic get pods -l app=appointments -o wide
kubectl -n clinic describe deployment appointments
```

The timeout shown is an operational example, not a universal recommendation. The appropriate wait depends on startup and probe behavior. If the command times out, examine events and conditions before retrying. For Pods stuck in image pull, check the exact reference, registry availability, and pull credentials. For Pods pending, inspect resource requests, node capacity, taints, and scheduling constraints. For containers repeatedly restarting, inspect the prior container log and termination state.

For application-level validation, use a service-owned endpoint or synthetic check that exercises an important but safe path. A check might verify that a read-only health route returns the expected status and build version. Do not expose secrets or internal topology in a public health response. Correlate the response with the committed revision and image digest. If the service check fails, stop promotion even when the Deployment reports available replicas.

If the release is failing, the incident lead records the active Git revision, Deployment generation, and image IDs before changing anything. They decide whether to halt further automation, revert the environment repository, or use a forward fix. After the recovery change is committed, observe reconciliation again and confirm that the prior version is actually serving. Keep the failed release logs and diagnostic events with the incident record. This makes the pipeline useful as operational evidence rather than a sequence of green or red icons.

When a rollout completes normally, continue observing error rate, latency, saturation, and key user actions through the agreed observation window. A release can be technically available and still degrade service quality under load. A capacity test in a staging environment reduces uncertainty but cannot perfectly reproduce production traffic. Treat a rollback threshold as a policy decision based on service indicators, and make the decision path clear before a change window starts.

### Diagnostic follow-up: stop on a failed readiness gate

A new ReplicaSet is created and the Deployment reports available replicas, but the service-owned read-only health check returns errors for the candidate version. Treat the application check as a failed promotion gate even if Kubernetes reports availability. Capture the active Git revision, Deployment generation, image IDs, probe or endpoint result, and time window. Compare the candidate response with the previous stable version and inspect events and prior container logs. Do not expose secrets or internal topology while collecting health evidence.

If the candidate's readiness probes fail, examine startup, configuration references, image pull state, and resource placement. If probes pass but the read-only request returns errors, inspect application and dependency signals. Before restoring the previous version, check whether any data migration or worker change makes old and new versions incompatible. Use the incident lead's approved rollback or forward-fix decision, then verify the active revision and that the previous version is actually serving. Preserve failed release logs and reconciliation evidence.

:::predict The Deployment reports available replicas, but a safe service-owned check returns errors for the new version. Should promotion continue, and what evidence should be captured before recovery?
Do not continue promotion. Capture the Git revision, Deployment generation, image IDs, check result and time window, plus rollout events and relevant logs. Assess compatibility constraints and follow the approved rollback or forward-fix path, then verify the serving version.
:::

```oca-lab
{
  "id": "cnpe-l-014-release-health-gate",
  "type": "branch",
  "title": "Apply the release health gate",
  "prompt": "Choose the next action from rollout and service evidence.",
  "trademark": "Illustrative Kubernetes release administration exercise based on Kubernetes documentation. OpenCert Academy is independent of the Kubernetes project.",
  "start": "health",
  "nodes": {
    "health": {
      "prompt": "A new ReplicaSet is available, but a service-owned read-only check returns errors for the candidate. What should the operator do?",
      "choices": [
        {"label": "Continue promotion because Kubernetes reports available replicas.", "verdict": "avoid", "outcome": "The user-facing health gate is ignored.", "explain": "Workload availability does not prove that the service behavior meets its release check."},
        {"label": "Stop promotion and capture revision, generation, image IDs, check output, time window, events, and relevant logs.", "verdict": "best", "outcome": "The failed gate is preserved for a controlled recovery decision.", "explain": "Keep Kubernetes readiness and the service-owned check as distinct evidence.", "next": "recovery"},
        {"label": "Expose internal topology and credentials in a public health response for easier debugging.", "verdict": "avoid", "outcome": "The diagnostic response could disclose sensitive information.", "explain": "Collect internal evidence in approved logs and tickets. Health endpoints should not expose secrets or topology."}
      ]
    },
    "recovery": {
      "prompt": "The candidate check still fails. A data migration may have changed compatibility. What must be established before choosing a rollback?",
      "choices": [
        {"label": "Whether the previous version remains compatible with the current data and worker state, then use the incident lead's approved recovery path.", "verdict": "best", "outcome": "Recovery accounts for state compatibility and has an owner.", "explain": "Check migration and worker compatibility before restoring the previous revision. Verify which version serves after the recovery action."},
        {"label": "Rollback immediately without checking state, then close when the controller is green.", "verdict": "avoid", "outcome": "The recovery may conflict with a data or worker change.", "explain": "A green reconciliation state does not establish application compatibility or user-facing health."},
        {"label": "Edit the live Pod image and leave Git unchanged.", "verdict": "avoid", "outcome": "The controller may restore the declared desired state and the change is not traceable.", "explain": "Use the approved Git or incident recovery path and record any emergency manual repair back into source."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating sync as success for users.** Check rollout conditions and an application-level signal.
- **Using liveness to detect every dependency failure.** Avoid restart storms when an external service is down.
- **Assuming rollback reverses data changes.** Plan database compatibility and recovery separately.
- **Ignoring rollout capacity.** Check `maxUnavailable`, `maxSurge`, requests, and cluster headroom together.
- **Undoing only the live object in GitOps.** Change the declared source so reconciliation preserves the recovery.
- **Retrying a stalled pipeline without diagnosis.** Capture events and controller status to identify the failure mode.
:::

:::exam-lens Exam focus
- Explain when a Deployment creates a new rollout and how ReplicaSets participate.
- Choose readiness, liveness, and startup checks based on their distinct purposes.
- Diagnose the difference between source synchronization and workload or service health.
- Select a recovery action that restores both the cluster and its declared source.
:::

## Summary

- A Pod template update drives a Deployment rollout managed through ReplicaSets.
- Rolling updates replace Pods gradually, subject to availability settings and capacity.
- Readiness, liveness, and startup probes answer different health questions.
- GitOps synchronization is one layer of evidence, not proof of user success.
- Preserve source-of-truth consistency during recovery and account for irreversible state changes.
