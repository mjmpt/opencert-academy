---
id: cgoa-l-003
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-2
lang: en
title: Declarative descriptions define the target
summary: Describe managed outcomes as explicit properties that can be reviewed and compared with observed state.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - desired state expressed declaratively
  - versioned and immutable
- url: https://fluxcd.io/flux/concepts/
  title: Flux Core Concepts
  checked: '2026-12-13'
  expect:
  - state specified in one or more Git repositories
  - Reconciliation refers to ensuring that a given state
- url: https://argo-cd.readthedocs.io/en/stable/
  title: Argo CD Documentation
  checked: '2026-12-13'
  expect:
  - compares the current, live state against the desired target state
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
A regional health network operates a patient portal in three Kubernetes clusters. During a scheduled maintenance window, a team member manually scales the production deployment from four replicas to two to reduce pressure on a saturated database. The immediate incident resolves, but the platform team needs a safe way to preserve that decision and make the intended replica count clear to every cluster operator.
:::

## What you need to know

### A description of an outcome

A declarative description states the result a system should maintain. It names properties such as the number of application replicas, the container image, a service port, or the labels that connect a service to its pods. It does not usually prescribe the sequence of low-level actions needed to create or update each object. An agent or controller interprets the description and performs operations that move the managed system toward it.

This distinction is about the form of intent, not the file format. YAML is often used for Kubernetes objects, but YAML alone does not make a workflow declarative. A YAML document that lists a sequence of imperative commands is still a procedure. Conversely, another structured format can express desired state if a tool interprets it as a target configuration.

A useful declarative record is specific enough to evaluate. “Keep the portal healthy” is an objective, but does not state a desired replica count, resource limit, or health-check behavior. “Run four replicas of image registry.example.invalid/portal:5.8.2 with these labels” is a more precise description. It can be reviewed and compared with what the cluster reports. The description still depends on a valid schema, accessible image, available capacity, and authorization. Declarative intent is not a guarantee of success.

### Desired state and observed state

Desired state is the state described by the approved configuration. Observed state is what the system or an agent currently sees in the managed environment. A controller can compare those two views and take corrective action. A user interface can also display the difference. The description itself does not perform that comparison; an operating component must read it and have permission to act.

The word “desired” does not mean that every value in the world belongs in one repository. A team defines a boundary around what it manages. The deployment manifest may own the replica count and image, while a separate database team owns database settings. If two independent controllers claim the same field, their actions can conflict. Clear ownership is part of an effective declarative design.

### Declarative and imperative instructions

An imperative procedure says which operation to execute next. For example, an operator might run a command to set the replica count to two, then later run another command to restore it to four. Each operation can be appropriate for a controlled task, but the commands alone may not explain the lasting target. A declarative object instead records that the approved target is four replicas. A reconciliation process can keep trying to make actual state match that target.

Neither style is universally wrong. Imperative actions are useful for diagnosis, one-time maintenance, and carefully controlled emergency response. The risk arises when a temporary command changes a managed field but the declarative source retains a conflicting value. The next reconciliation can restore the source value. The operational record must say whether the exception is temporary, accepted, or a proposed change to the lasting target.

### Declarative does not mean unchanging

A desired state changes through an authorized change. A reviewer edits the source, checks the diff, and approves a revision. The new revision represents a new target. “Immutable” in the GitOps principles concerns version history and traceable versions, not a rule that configuration can never be updated. A versioned history lets a responder identify which revision was intended at a particular point and propose a deliberate correction if a change causes harm.

A controller may report that it cannot reach the target. For instance, a request for six replicas may be valid but impossible while cluster capacity is exhausted. The declaration remains a statement of intent; status and events help explain why reality differs. Operators should not silently rewrite the target to match a temporary limitation unless that is the reviewed decision.

## How it works in practice

The health network decides that production should run four portal replicas after database capacity is restored. The team manages this Deployment through a repository path watched by its GitOps controller. The following example illustrates desired configuration; the image name is illustrative and must be replaced with an approved registry reference.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: patient-portal
  namespace: portal
spec:
  replicas: 4
  selector:
    matchLabels:
      app: patient-portal
  template:
    metadata:
      labels:
        app: patient-portal
    spec:
      containers:
      - name: web
        image: registry.example.invalid/portal:5.8.2
        ports:
        - name: http
          containerPort: 8080
```

First, the change owner confirms the namespace, workload, approved image, and resource capacity. Second, the owner updates the manifest in a branch and opens a review. The reviewer checks that the selector matches the pod template labels and that the replica change is intentional. Third, an authorized merge makes the revision available to the controller. Fourth, the controller reads the updated source and attempts to apply it. Finally, the team checks workload status and relevant events to see whether actual state converged.

If the controller still reports two replicas after the source says four, the declaration has not itself repaired the problem. The team checks whether the controller can access the repository, whether the correct path and cluster are selected, whether another controller owns the field, and whether the workload can schedule. The team records the outcome rather than assuming that a successful Git merge proves deployment success.

The emergency reduction requires a deliberate follow-up. If two replicas are still the approved target, the repository should record two and the team should review that change. If the reduction was temporary, restore four through the source after the database issue clears. A manual scale command can help during the incident, but source ownership and reconciliation determine the continuing target. Communicate the temporary action to the on-call engineer so that automatic correction is understood rather than mistaken for a second outage.

### Compare instruction styles

| Style | Example intent | What an operator must track |
|---|---|---|
| Imperative | Set replicas to two now | Command order, target cluster, and later restoration |
| Declarative | Keep four replicas in the approved configuration | Source revision, controller status, and field ownership |
| Mixed with unclear ownership | Command sets two while source says four | Which action is temporary and which target is authoritative |

:::predict gitops-cgoa-003: During the maintenance window, production was manually scaled from four replicas to two and database pressure fell. The committed manifest still declares four, and the next reconciliation restores four. Which action makes the operational intent durable?
Treat the manual scale as a useful incident intervention and verify that the improvement is supported by database and application evidence. If two replicas are the approved steady state, update the declarative source through review and observe its rollout. If the reduction is temporary, document its scope and expiry and restore the approved declaration deliberately. The live value alone is not a durable statement of intent because the controller continues to apply the declared value.
:::

:::warning Common pitfalls
- **Treating a manifest as self-applying.** A file does nothing until a controller or operator reads it and has permission to act.
- **Assuming the format determines the model.** YAML can contain imperative steps. Inspect what the tool interprets, not only the syntax.
- **Using vague intent.** A statement such as “keep the service healthy” cannot be compared directly with observed fields.
- **Editing production by hand without a follow-up.** Record whether the change becomes the lasting target or is only an emergency exception.
- **Assuming merge equals convergence.** Check the target cluster, controller status, and workload events after a revision is accepted.
- **Letting two owners manage the same field.** Assign ownership or define a clear boundary before enabling correction.
:::

:::exam-lens Exam focus
- Identify a declarative description as a record of intended outcomes or properties.
- Distinguish that description from the sequence of operations used to achieve it.
- Explain that desired and observed state are different until some process compares them.
- Recognize that versioned declarations can change through reviewed revisions.
:::

## Summary

- Declarative configuration describes a target state rather than a required command sequence.
- A controller or operator must interpret the description and take action.
- Observed state may differ because of capacity, access, conflicting ownership, or failed operations.
- Version history helps teams review changes and understand which target was approved.
- Temporary imperative actions need an explicit resolution in the managed source.
