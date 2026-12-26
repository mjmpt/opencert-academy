---
id: cgoa-l-011
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-principles-1
lang: en
title: Describe the target, not a list of repairs
summary: Model an application environment as declarative desired state, then check whether the description covers
  the operational outcome.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - desired state expressed declaratively
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Kustomization (Flux)
  checked: '2026-12-13'
  expect:
  - pipeline for fetching, decrypting, building, validating and applying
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
A regional hospital group runs a patient scheduling service in Kubernetes. A change ticket asks the team to keep two application replicas available, expose the service only through the internal gateway, and use a particular container image. Previous operators followed a runbook of imperative commands. One missed a step during an overnight repair, leaving the live deployment with three replicas and an unreviewed public ingress. The platform team needs a description that states the approved outcome clearly enough for a controller and a reviewer to evaluate.
:::

## What you need to know

### Desired state is an outcome

Declarative configuration describes what should be true. It does not normally prescribe every low-level command needed to get there. A Kubernetes Deployment manifest can declare a replica count and a container image. The API server and controllers determine the sequence of operations that makes the cluster converge toward those fields.

This changes how an operator reasons about a change. The question is not simply, “Which command did the ticket ask me to run?” Ask instead, “What durable state does the approved service require, and how will the system know whether it has reached that state?” A declaration makes the target inspectable before it is applied. It also lets a later reconciliation compare that target with live observations.

Declarative does not mean complete by itself. A manifest can omit an important control, target the wrong namespace, or reference an image tag that moves. Reviewers must check scope, ownership, dependencies, security boundaries, and the implications of fields that are omitted. The controller can act only on the information and permissions it has.

### Separate intent from procedure

An imperative procedure might say: scale the Deployment to two, edit its image, remove the public Ingress, and restart the pods. That sequence records actions. If step three fails, the system may be left halfway through. A declarative description instead records the desired replica count, image, and exposure model together. The reconciler repeatedly observes the managed objects and attempts to make them match the declaration.

The distinction is not that imperative commands are always wrong. Commands are useful for diagnosis, emergency intervention, and one-time operations. The distinction is where the authoritative intent lives. If a command changes a managed field but the repository still describes the old value, the next reconciliation may undo the manual edit. A temporary intervention should therefore have an incident owner and an explicit path back to reviewed configuration.

### Express the relevant boundary

A good desired-state boundary includes objects the team intends to manage and excludes unrelated resources. For the scheduling service, that may include a Deployment, Service, and internal Ingress. It may not include a shared cluster DNS service owned by another group. Clear boundaries prevent accidental ownership overlap, where two controllers repeatedly change the same object or field.

Desired state also needs context. A replica count of two may be correct for a test namespace but insufficient for a production service under a stated availability objective. A Service without an appropriate network policy can still be reachable from an unintended source. The manifest should be reviewed with its environment, policy, and operational assumptions, not as isolated YAML.

Consider this simplified Deployment fragment:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: scheduler
  namespace: appointments
spec:
  replicas: 2
  selector:
    matchLabels:
      app: scheduler
  template:
    metadata:
      labels:
        app: scheduler
    spec:
      containers:
        - name: scheduler
          image: registry.example.invalid/scheduler:4.8.2
```

This expresses a desired count and image, but it does not express every service property. The selector must agree with the pod labels. The actual image registry, pull permissions, probes, resource requests, and network exposure require separate decisions. The example is a shape for reasoning, not a production-ready manifest.

### A declaration is not a guarantee

The declared target is an input to a control loop, not proof that the system has achieved it. A controller may lack permission, fail to fetch a source, reject invalid configuration, or wait for a dependency. A healthy status should be interpreted using the tool's documented meaning and supplemented with service-level checks where required.

Nor does declarative configuration make every field safe to change. Some changes can restart workloads, remove objects, or make a service unreachable. Review the diff and understand lifecycle effects. In particular, deletion behavior depends on the controller and its pruning or garbage-collection settings. Removing a manifest from source can be an operationally significant action.

| Record | What it describes | Main review question |
|---|---|---|
| Imperative runbook | Ordered operations to perform | What happens after a partial failure? |
| Declarative manifest | Target properties of managed objects | Is the target complete and correctly scoped? |
| Live cluster status | Current observed conditions | Does it satisfy the service's operational checks? |

## How it works in practice

The hospital platform team begins by translating the ticket into explicit, reviewable properties. They identify the namespace, Deployment, image version, replica count, Service, and internal-only exposure path. They check whether another team owns the gateway and agree on the object boundary before editing files.

Next, an engineer changes the manifests in a branch. A reviewer compares the proposed target with the service requirement and examines generated output. Automated checks can validate YAML shape and policy, but they cannot decide whether the selected image has been approved or whether two replicas meet the hospital's availability requirement. Those judgments remain part of the change review.

After merge, the GitOps agent fetches the configured source and builds or reads the declared resources. Flux documents its Kustomization as a pipeline that can fetch, decrypt, build, validate, and apply manifests. The controller applies the desired objects and reports reconciliation status. The operator then checks rollout health, ingress reachability from the intended network, and application-level scheduling behavior.

For a manual repair, the responder first records what changed and why. If the repair alters a managed field, the team decides whether to preserve it. If yes, they update the source through review. If no, they allow the controller to restore the declared value after confirming that restoration is safe. They do not assume that the repository automatically records a console or kubectl edit.

The team also plans for failed reconciliation. If the controller reports a build or permission error, the operator reads its conditions and events, fixes the source or access issue, then observes another reconciliation. Repeatedly applying commands by hand may hide the original cause and create a second source of intent. A controlled repair keeps the desired-state record and the live system aligned.

### Worked case: a drift alert with two plausible owners

A finance team receives an alert that a production namespace differs from its declared configuration. The dashboard highlights a changed service account annotation and a replica count that is lower than the repository value. The application owner says no release occurred. The platform engineer notes that a maintenance controller ran overnight. The security analyst suspects an unauthorized manual edit. Each explanation is plausible, and the diff alone does not identify who or what changed the live objects.

The incident lead captures the alert timestamp, managed resource names, current values, controller status, audit events available to the organization, and the source revision. The source revision is current and renders the expected annotation and replica count. An audit event attributes the annotation update to the approved maintenance identity. A separate event shows the replica reduction came from an autoscaling controller within its configured range. The observed difference has two causes, not one. Neither event currently supports the unauthorized-edit explanation.

The team checks ownership boundaries before forcing reconciliation. The annotation is managed by the platform policy and should return to its declared value. The replica count is intentionally adjusted by the scaling controller, so treating the live count as a simple unmanaged edit could cause repeated conflict. The application and platform owners verify how the GitOps controller handles that field and the scaling controller’s ownership. They correct the ownership configuration through the normal review process, then observe whether the alert clears without suppressing unrelated drift detection.

The case demonstrates that “drift” describes a difference, not a root cause. A direct human change, another controller, admission mutation, or an incomplete render can produce similar symptoms. Before applying a force or prune operation, identify the field manager or event source where available, compare source and live state, and establish which controller is authorized to own the field. Forceful correction can remove a legitimate controller-managed value or cause disruption. A narrow, evidence-based action is safer than treating every difference as unauthorized.

The incident ticket records the two field-level findings separately, the owners who approved the correction, the source commit, and the post-change status. The team retains the alert history because it shows when the mismatch appeared and whether the resolution was effective. If later events show a human identity changed another field without an approved ticket, that becomes a distinct security investigation. The evidence threshold should be the same: identify the actor or controller, establish the intended ownership, and preserve the relevant records before remediation.

:::predict At 02:10, the source revision is current. Audit records attribute an annotation change to the approved maintenance identity, while a scaling controller reduced replicas within its configured range. What is the safest first response to the drift alert?
Separate the two field changes and confirm ownership before forcing reconciliation. The annotation is platform managed, while the replica count is being managed by a scaling controller. Review field ownership and controller behavior, then correct only the configuration that has an approved owner and verify the resulting status. The available evidence does not support treating both differences as a single unauthorized manual edit.
:::

:::warning Common pitfalls
- **Writing only a sequence of commands.** Record the target properties so another operator can inspect the intended result.
- **Treating a manifest as a complete service specification.** Review policy, dependencies, probes, and network boundaries separately.
- **Assuming the controller succeeded because a commit merged.** Check reconciliation conditions and service health after applying.
- **Sharing ownership of the same fields.** Assign a clear controller or team owner to each managed boundary.
- **Editing live state without an incident record.** Capture the reason and reconcile the source promptly.
- **Assuming removal is harmless.** Check pruning and deletion behavior before removing a managed object from source.
:::

:::exam-lens Exam focus
- Identify declarative state as a description of the intended outcome.
- Distinguish an authoritative target from a sequence of manual operations.
- Evaluate whether a declaration is scoped to the correct managed objects.
- Recognize that reconciliation attempts convergence but can fail or remain incomplete.
:::

## Summary

- Desired state describes what managed resources should look like.
- Declarative configuration supports review and repeatable reconciliation.
- A manifest is only as useful as its scope, context, and correctness.
- Manual changes can create divergence when the source still declares an older target.
- Confirm controller status and application behavior after a change.
