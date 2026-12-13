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

## Scenario

A logistics company deploys a new payment gateway configuration through its GitOps repository. Checkout errors rise, and an engineer temporarily changes a live Service selector to route traffic to the stable deployment. The controller soon restores the repository value, bringing the errors back. The incident lead must make the recovery durable and preserve a clear record of the temporary containment.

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

## Common pitfalls

- **Editing production repeatedly.** A reconciler may restore the source value, creating a loop between the operator and controller.
- **Suspending too broadly.** A broad pause removes automation from unrelated workloads and can hide further drift.
- **Assuming the source update was consumed.** Confirm the observed revision and reconciliation condition before diagnosing application behavior.
- **Using an old release without compatibility checks.** Schema, secrets, and external APIs may have advanced since that release.
- **Leaving emergency state undocumented.** The next operator needs to know which changes were temporary and how to return to managed operation.

## Exam focus

The objective is terminology, so focus on the meaning of rollback in a reconciled system. Identify which part of the desired state must change and how the controller will respond. Distinguish correction of the source from pausing automation or patching a live object. A safe response also checks whether the controller observed the new revision and whether the application recovered. Exam scenarios may describe symptoms rather than name a GitOps tool, so reason from source, observed state, reconciliation, and health.

## Summary

- Reconciliation explains why an unrecorded live edit may be replaced.
- Select recovery actions based on the failure, application dependencies, and data effects.
- Use controller suspension narrowly, with an owner and a clear resume condition.
- Verify the source revision, controller result, live resources, and application health.
- Record temporary containment and create a durable source correction before closing the incident.
