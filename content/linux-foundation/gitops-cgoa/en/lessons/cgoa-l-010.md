---
id: cgoa-l-010
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-5
lang: en
title: Recover safely when reconciliation is active
summary: Coordinate incident containment, source correction, and controller behavior during a rollback.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Software agents automatically pull the desired state declarations
  - continuously observe actual system state
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Flux Kustomization reconciliation
  checked: '2026-12-13'
  expect:
  - retryInterval
  - suspend
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD automated sync policy
  checked: '2026-12-13'
  expect:
  - Automatic Self-Healing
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
A logistics company deploys a new payment gateway configuration through its GitOps repository. Checkout errors rise, and an engineer temporarily changes a live Service selector to route traffic to the stable deployment. The controller soon restores the repository value, bringing the errors back. The incident lead must make the recovery durable and preserve a clear record of the temporary containment.
:::

## What you need to know

A reconciler repeatedly compares declared state with observed state and attempts to reduce the difference. That is why a live edit can disappear: the edit changed the cluster, but not the versioned declaration. GitOps rollback therefore needs coordination across three things: the desired configuration, the controller’s reconciliation behavior, and the system’s health. A command that changes only one of these may give short-lived relief or create a second source of truth.

First determine whether the unhealthy state is caused by the latest desired revision, an incomplete reconciliation, or an external dependency. A controller can report that it applied resources while the application remains unhealthy. Conversely, an application can serve traffic while a controller reports drift because an admission policy or another controller changed fields. Review the source revision, reconciliation conditions, workload readiness, service endpoints, and relevant application signals. Avoid assuming that the last commit caused the incident solely because its timestamp is recent.

Rollback can mean returning to an earlier application artifact, reversing a configuration change, failing over to a separate environment, or restoring data. These are distinct recovery actions. Choose the narrowest action that restores safe service and does not create unacceptable data or security risk. For a bad selector, a source correction may be sufficient. For a bad database migration, the team may need a tested restore or forward repair. For a compromised credential, going back to an old manifest could reintroduce the exposed secret. A rollback plan must account for the actual failure mode.

Controllers offer controls that affect reconciliation, but their semantics are not interchangeable. Pausing a Flux Kustomization prevents its reconciliation while suspended; resuming permits it again. In Argo CD, automated sync and self-healing policies affect whether changes are applied automatically. These are operational controls, not substitutes for correcting the source. Confirm the specific controller and resource behavior before using a control during an incident. Avoid broad cluster-wide suspension when one application is affected.

### Incident state map

| Condition | Immediate question | Durable action |
|---|---|---|
| Repository revision is wrong | Which reviewed revision has safe values? | Revert or correct the source and observe sync |
| Repository is right, live object differs | What actor changed the object? | Find the actor or policy and resolve the drift cause |
| Controller cannot fetch or apply | Is the source, credential, or permission failing? | Restore controller access, then verify the target revision |
| Application is unhealthy after successful sync | Does the application or dependency need recovery? | Roll back compatible artifacts or follow service recovery procedures |

## How it works in practice

The incident lead in the scenario records the live Service edit as containment, including the namespace, object, field, author, and time. The team verifies that the stable deployment has healthy pods and that its label selector is correct. They inspect the source manifest and identify the commit that pointed the Service at the failing version. Before editing, they check whether the new gateway configuration included other required changes, such as a secret reference or port update. This avoids restoring a selector that directs traffic to pods that cannot serve the current configuration.

A reviewer prepares a corrective commit that sets the source selector to the stable deployment, or reverts the specific faulty change if that is safe. The pull request links the incident and describes the observed impact, the intended route, and the verification steps. After merge, the controller applies the repository state. The operator checks both the controller’s applied revision and the Service’s endpoint set. A correct-looking manifest is not proof that traffic reaches healthy endpoints. Monitor checkout errors and a controlled request through the normal entry point.

If the source is correct but the controller is repeatedly overwriting a necessary emergency change, a narrow suspension may be considered under incident procedure. The incident lead must name the exact resource, owner, start time, and condition for resuming. During the pause, record a durable source correction and avoid unrelated changes to the same resources. Then resume and verify that the controller converges to the intended commit. A suspension with no owner or resume condition can leave production unmanaged after the incident.

In some workflows, a successful Git revert is not enough. The controller may be pinned to a tag, a branch, or a specific commit. A webhook may be delayed or unavailable. A source controller may be reporting authentication errors. Check whether the revision actually advanced. If it did not, investigate source and credentials instead of repeatedly changing application manifests. If it advanced but apply failed, inspect the reported resource and authorization error. Re-running the same commit without addressing the failure generally repeats the failure.

Access controls matter during this work. Limit who can merge the emergency correction and who can suspend a controller, and use the same identity and approval records as other production changes. Do not copy credentials into incident notes or manifests. If a temporary permission increase is required, record its owner and expiration, then remove it through the normal access procedure. These controls keep emergency recovery reviewable without delaying a clearly assigned operator.

After traffic stabilizes, preserve evidence and plan the forward correction. Identify whether the rollback will remain in place or whether a corrected deployment is required. Test the forward fix in an appropriate lower environment, and verify compatibility with the current data state. Document any manual action that is still present in the cluster and either codify or remove it. Compare the live state with the declaration after the controller resumes. Close the incident only when both the service owner and platform operator understand the residual risk.

```oca-lab
{
  "id": "gitops-cgoa-010-branch",
  "type": "branch",
  "title": "Resolve the pending rollout",
  "prompt": "The service source controller fetched the new revision. The reconciler applied six replicas. Four pods are ready and two are pending; scheduler events say insufficient memory. Existing pods are healthy. A node maintenance drain began shortly before the change. Choose the next safe action.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "What evidence should guide the first step?",
      "choices": [
        {
          "label": "Compare requested memory for six replicas with eligible capacity during the drain and confirm the finding with the capacity owner.",
          "verdict": "best",
          "outcome": "Evidence-led next step",
          "explain": "Pending pods and scheduler events identify placement capacity as the immediate boundary. Validate that evidence before changing the desired replica count.",
          "next": "second"
        },
        {
          "label": "Retry source retrieval and ask CI to rebuild the manifest.",
          "verdict": "avoid",
          "outcome": "Misdiagnosis or unsafe action",
          "explain": "Source retrieval and apply already succeeded. Repeating earlier stages cannot add eligible node memory."
        }
      ]
    },
    "second": {
      "prompt": "The capacity owner confirms the pool cannot support six replicas during the window. What is the next action?",
      "choices": [
        {
          "label": "Submit a reviewed source correction to the approved temporary replica count, then verify desired and ready counts plus service signals.",
          "verdict": "best",
          "outcome": "Evidence-led next step",
          "explain": "The temporary capacity decision becomes traceable desired state. Verify reconciliation and runtime behavior after the controller applies it."
        },
        {
          "label": "Delete the two pending pods manually and leave six replicas declared.",
          "verdict": "avoid",
          "outcome": "Misdiagnosis or unsafe action",
          "explain": "The controller can recreate them, while the declared demand remains unresolved. The source must reflect the approved capacity decision."
        }
      ]
    }
  }
}
```

### Worked case: a “successful” deployment that never converges

A campus platform team changes a service’s replica count from four to six during a scheduled enrollment window. CI reports that the manifest validation passed, the Git change merged, and the deployment job completed. Ten minutes later, the service still has four ready replicas and the dashboard shows intermittent errors. The incident channel has competing claims: the controller did not apply the revision, the cluster lacks capacity, or the application cannot start with the new setting. The team must locate the first stage where observed evidence diverges.

The responder reads the source controller status and finds that it fetched the new commit and produced an artifact. The reconciler reports that it selected the expected path and applied the Deployment update. The live Deployment now specifies six replicas, but two new pods remain pending. Scheduler events report insufficient memory on eligible nodes. Existing pods are ready, and application logs show no startup error for the pending pods because they have not been scheduled. These facts eliminate a stale source as the immediate cause and do not support changing application configuration.

The team checks the capacity report and confirms that a separate maintenance drain reduced available node capacity shortly before the rollout. A capacity engineer validates the node condition and the approved recovery choice. The service owner decides to restore four replicas through a reviewed source change until capacity returns. The controller applies that revision. The operator confirms four desired replicas, four ready replicas, and normalized request latency. The incident is not closed on the green controller status alone; target health and customer signals are also checked.

This resolution preserves the operational distinction between the requested change and its runtime feasibility. CI validation can establish that a manifest is structurally acceptable. It cannot prove that the target has enough memory, that admission policy will accept every object, or that the application will be healthy. Similarly, a successful apply means the API accepted an update, not that every replica became ready. A reliable report names the source revision, rendered result, apply condition, workload events, and service outcome.

The team also records the maintenance drain as a contributing condition and updates the next change review to include capacity evidence during node maintenance. It does not add a blanket rule that replica increases are unsafe. It adds a concrete check: compare requested resources for the additional replicas with allocatable capacity in the target pool and account for nodes unavailable in the approved window. That check addresses the evidence found in this incident while leaving unrelated services under their normal process.

:::predict The source controller fetched the new revision, the reconciler applied six replicas, and the Deployment shows six desired pods. Two pods are pending with scheduler events reporting insufficient memory; existing pods are healthy. What should the operator investigate first?
Investigate target capacity and the maintenance drain, because source retrieval, rendering, and API application have already succeeded. Pending pods have not started, so application logs cannot explain their scheduling state. Check requested resources against eligible node capacity, then follow the approved capacity or rollback decision. A source retry would repeat a successful stage and would not create memory on the target.
:::

:::warning Common pitfalls
- **Editing production repeatedly.** A reconciler may restore the source value, creating a loop between the operator and controller.
- **Suspending too broadly.** A broad pause removes automation from unrelated workloads and can hide further drift.
- **Assuming the source update was consumed.** Confirm the observed revision and reconciliation condition before diagnosing application behavior.
- **Using an old release without compatibility checks.** Schema, secrets, and external APIs may have advanced since that release.
- **Leaving emergency state undocumented.** The next operator needs to know which changes were temporary and how to return to managed operation.
:::

:::exam-lens Exam focus
The objective is terminology, so focus on the meaning of rollback in a reconciled system. Identify which part of the desired state must change and how the controller will respond. Distinguish correction of the source from pausing automation or patching a live object. A safe response also checks whether the controller observed the new revision and whether the application recovered. Exam scenarios may describe symptoms rather than name a GitOps tool, so reason from source, observed state, reconciliation, and health.
:::

## Summary

- Reconciliation explains why an unrecorded live edit may be replaced.
- Select recovery actions based on the failure, application dependencies, and data effects.
- Use controller suspension narrowly, with an owner and a clear resume condition.
- Verify the source revision, controller result, live resources, and application health.
- Record temporary containment and create a durable source correction before closing the incident.
