---
id: cnpa-l-022
exam: cnpa
objective_ids:
- cnpa-4.4
lang: en
title: Use operators to integrate services with Kubernetes
summary: Explain how a custom resource and controller encode service operations in a repeatable Kubernetes control
  loop.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
  title: Operator pattern
  checked: '2026-12-13'
  expect:
  - Operators are software extensions to Kubernetes that make use of custom resources
  - Operators follow Kubernetes principles, notably the control loop
  - linking controllers to one or more custom resources
- url: https://book.kubebuilder.io/reference/good-practices.html
  title: Good Practices
  checked: '2026-12-13'
  expect:
  - reconciliation loop needs to be idempotent
  - synchronizes resources until the desired state is achieved
- url: https://book.kubebuilder.io/getting-started.html
  title: Getting Started
  checked: '2026-12-13'
  expect:
  - controllers continuously observe the cluster
  - ensure that the actual state matches the desired state
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A regional healthcare software team runs a stateful reporting database on Kubernetes. Routine work includes creating the database, configuring backups, rotating certificates, and carrying out safe version upgrades. A generic Deployment can keep the database process running, but it does not encode the service-specific steps that operators perform during upgrades or recovery.
:::

## What you need to know

### Operator pattern

An Operator is a Kubernetes extension that combines custom resources with a controller to automate operational knowledge for a particular application or service. The custom resource describes an instance and its desired settings. The controller observes that object and related cluster state, performs actions, and updates status. Kubernetes remains the API and scheduling environment; the Operator supplies application-specific behavior.

A custom resource definition (CRD) registers a new kind with the API server. A custom resource (CR) is an instance of that kind. Installing a CRD alone only makes the API shape available. It does not create database pods, perform backups, or repair failures. The controller must be installed and running, have suitable permissions, and implement behavior for that kind.

The Operator pattern is a specialized use of controllers. A general controller can react to many resource types. An Operator usually captures domain-specific procedures that a knowledgeable human operator would otherwise carry out. Examples include creating storage claims, initializing a cluster, coordinating a database schema upgrade, or taking a backup before a destructive change. The scope varies by Operator. Do not assume every product supports every operational task.

### Reconciliation as a repeated process

The controller pattern is based on comparing desired and observed state. A reconcile pass reads an object and its dependencies, determines what differs, and takes the next safe action. The controller may create or update Kubernetes resources, call an external API, wait for a job, or report a blocked condition. It then returns. Watches, events, or requeue behavior cause more passes.

Reconciliation is not necessarily a single transaction. A database may take time to start, an external API may be unavailable, or a backup job may still be running. Status should communicate progress and conditions. When an action fails temporarily, retrying from a fresh observation is safer than assuming a previous partial action did not happen.

A reconcile function is idempotent: running it again with the same inputs converges toward the same intended state rather than duplicating side effects. Controllers must tolerate retries, restarts, duplicate events, and changes arriving while work is in progress. For actions that cannot safely be repeated, the controller needs a durable mechanism to record and verify progress.

### Operator versus ordinary workload controller

A Deployment controller ensures a declared number of matching Pods and updates them according to Deployment semantics. It does not understand what a database backup means or whether a schema migration must precede an application upgrade. An Operator can build on standard resources while adding these service-specific decisions. It does not replace core Kubernetes controllers; multiple control loops can cooperate.

Operators are also distinct from admission webhooks and one-shot jobs. A webhook validates or mutates API requests at admission time. A Job runs finite work to completion. An Operator continuously observes and reconciles ongoing desired state. An Operator may create Jobs as part of a larger process, but the Job alone is not the Operator.

### Scope, permissions, and lifecycle

An Operator needs permissions for the objects it watches and manages. Grant the narrowest RBAC permissions that support documented behavior. Some Operators also need external credentials or network access. Review these just as carefully as the custom resource schema. A resource field can indirectly trigger costly or disruptive actions, so control who can create and edit instances.

Deletion behavior requires special attention for stateful systems. Some Operators remove child resources when a custom resource is deleted. Others preserve external data, require a finalizer, or expose explicit retention settings. Read the product's documentation and test the behavior in a nonproduction environment. Never infer that deleting the custom resource is equivalent to uninstalling the controller, or that uninstalling the controller cleans up its managed objects.

Upgrades have two separate concerns: upgrading the Operator and upgrading the application it manages. The Operator version can change supported schema, defaulting, reconciliation behavior, and CRD definitions. The application version is usually declared on each custom resource or in a related field. Follow the compatibility and migration guidance for both. Back up the custom resources and service data according to the product's procedure before a change that could alter stored state.

### Choosing an existing Operator

Prefer a maintained Operator with a clear support and upgrade process when it meets the operational need. Check the publisher, source, release cadence, supported Kubernetes versions, permissions, install method, and documented cleanup behavior. Determine whether the project is supported by a vendor or community and whether its lifecycle matches your platform. A popular catalog listing does not establish that the code is suitable for a regulated environment.

## How it works in practice

Consider a database Operator that defines a `SampleDB` custom resource. The Operator documentation uses this pattern to illustrate a controller Deployment, controller code, and child resources such as PersistentVolumeClaims, a StatefulSet, and a configuration Job. The fields below are schematic and not a real vendor schema.

```yaml
apiVersion: databases.example.org/v1
kind: SampleDB
metadata:
  namespace: reporting
  name: monthly-reports
spec:
  version: "4.2"
  replicas: 3
  backupSchedule: "0 2 * * *"
```

The API server first checks that the CRD exists and that the object passes schema and admission validation. The Operator watches `SampleDB` objects. On reconciliation, it checks whether the expected child resources exist and match supported settings. It creates missing resources, adjusts owned fields where appropriate, and records status. The actual field names and values must come from the installed Operator's API documentation; this example only illustrates the relationship.

An operator handling an upgrade should not blindly change the StatefulSet image and stop. It may need to verify backup completion, check that the requested version transition is supported, start migration work, wait for health checks, and update status only after observing completion. The specific sequence belongs to the Operator's documented behavior. A platform engineer should inspect status, events, and logs and understand the rollback path before approving the custom resource change.

### Operational review sequence

1. Confirm the CRD and controller versions are compatible with the cluster and each other.
2. Read the schema and the Operator's documented behavior for creation, update, and deletion.
3. Check RBAC, service account, image source, external credentials, and network access.
4. Apply a small test custom resource in a nonproduction namespace and observe status and child objects.
5. Test an update, a controller restart, a temporary dependency failure, and the documented cleanup path.
6. Before production changes, capture the backup, maintenance, monitoring, and rollback plan.

## Comparison

| Mechanism | Main job | Repeats reconciliation over time | Example responsibility |
| --- | --- | --- | --- |
| Deployment controller | Maintain Pods matching a Deployment specification | Yes, for Deployment semantics | Replace a failed matching Pod |
| Operator | Manage a service using domain knowledge and custom resources | Yes | Coordinate backup-aware database upgrade |
| Admission webhook | Validate or mutate an API request | At admission | Reject a disallowed field value |
| Job | Run finite work to completion | No continuous desired-state loop by itself | Execute a migration task started by an Operator |

The incident record narrows the case to one reporting database. The custom resource has the requested version, the controller log says the transition is unsupported, the backup Job completed, and the StatefulSet still runs the prior image. A separate alert reports slow queries, which initially points toward a capacity issue. The controller condition and version compatibility record are stronger evidence: no new child workload was created. First identify the controller's blocked transition, then select a supported upgrade path and verify readiness. The branch below uses this evidence as a small decision exercise.

```oca-lab
{
  "id": "cnpa-022-operator-upgrade-triage",
  "type": "branch",
  "title": "Triage a blocked database Operator upgrade",
  "start": "transition",
  "nodes": {
    "transition": {
      "prompt": "The backup completed, the controller is Ready, and its condition names the requested version transition as unsupported. What should the on-call engineer do first?",
      "choices": [
        {
          "label": "Increase CPU and memory for the database because queries are slow",
          "outcome": "Capacity changes do not create the missing StatefulSet revision or resolve the rejected version transition.",
          "verdict": "avoid",
          "explain": "Slow queries are a competing symptom. The controller has already reported a specific lifecycle blocker."
        },
        {
          "label": "Check the documented supported upgrade path and the installed Operator version before changing the custom resource",
          "next": "recover",
          "outcome": "The team confirms the version pair is outside the documented transition path and avoids repeating a blocked reconcile.",
          "verdict": "best",
          "explain": "The explicit controller condition and completed backup point to compatibility, not a missing backup or controller outage."
        }
      ]
    },
    "recover": {
      "prompt": "The compatibility record confirms that the current Operator supports an intermediate application version first. Which recovery step preserves the documented lifecycle?",
      "choices": [
        {
          "label": "Apply the documented intermediate version, observe conditions and child resources, then proceed only after readiness",
          "outcome": "The upgrade follows the supported sequence and each reconcile result is checked before the next change.",
          "verdict": "best",
          "explain": "A staged transition respects the Operator contract and makes failure location observable."
        },
        {
          "label": "Patch the StatefulSet image directly to the final version and remove the custom resource",
          "outcome": "The controller's lifecycle logic is bypassed and the stateful service may be left unmanaged.",
          "verdict": "avoid",
          "explain": "Directly changing a child object can conflict with reconciliation and does not establish a safe migration."
        }
      ]
    }
  }
}
```

:::predict A database custom resource reports `Ready=False` after an image change. The CRD is still Established, the controller Pod is Ready, and events show a backup Job completed before the new StatefulSet was requested. Which evidence should you inspect next to distinguish an unsupported version transition from a stalled child workload?
Read the Operator's condition reason and events for this resource generation. A rejected transition should name the version constraint. If the controller accepted the change, compare the StatefulSet revision, Pod readiness and scheduling events. A completed backup establishes only that the earlier step ran.
:::

:::warning Common pitfalls
- Installing a CRD and expecting it to perform work. Install and verify the matching controller as well.
- Treating an accepted custom resource as a completed operation. Inspect conditions, events, and child resources for reconciliation outcome.
- Assuming reconciliation runs exactly once. Design and operate with retries, restarts, and repeated events in mind.
- Giving an Operator broad cluster permissions without checking its actual requirements. Review its RBAC and external credentials.
- Deleting a custom resource or uninstalling a controller without understanding data retention and cleanup. Test the documented lifecycle first.
- Confusing an Operator upgrade with an application upgrade. Review compatibility and migration procedures for both components.
:::

:::exam-lens Exam focus
- Recognize the combination of a custom resource and controller as the core of an Operator.
- Explain how reconciliation compares desired state with actual state and may require multiple passes.
- Distinguish an Operator from a built-in Deployment controller, an admission webhook, and a one-time Job.
- Evaluate service-specific actions such as backups, upgrades, and recovery as responsibilities beyond simple Pod placement.
- Consider controller availability, permissions, status reporting, version compatibility, and deletion behavior when integrating an Operator.
:::

## Summary

- An Operator packages service-specific operational knowledge in a controller linked to custom resources.
- A CRD defines an API kind, while a running controller gives instances behavior.
- Reconciliation repeats until observed state matches desired state or the controller reports a blocker.
- Idempotence and clear status make retries and failures safer to operate.
- Review permissions and lifecycle semantics before granting users access to an Operator API.
- Operator and managed application upgrades have separate compatibility and recovery concerns.
