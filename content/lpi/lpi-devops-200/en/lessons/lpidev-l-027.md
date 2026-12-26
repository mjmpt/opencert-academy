---
id: lpidev-l-027
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.1
lang: en
title: Managing Kubernetes objects with deliberate kubectl changes
summary: Compare declarative manifests with imperative commands and verify changes before and after applying them.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/object-management/
  title: Kubernetes Object Management
  checked: '2026-12-13'
  expect:
  - Declarative object configuration
  - kubectl diff -f
  - kubectl apply -f
- url: https://kubernetes.io/docs/reference/kubectl/
  title: Command line tool kubectl
  checked: '2026-12-13'
  expect:
  - kubectl apply
  - kubectl get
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
A finance team requests a change to the memory limit of a reporting Deployment after a measured workload increase. The platform operator must determine how the object is managed, inspect the proposed manifest, apply only the approved change, and confirm the API accepted the resulting configuration.
:::

## What you need to know

### Objects and manifests

Kubernetes objects are records in the API. A manifest is a serialized description, commonly YAML, that identifies an API version, kind, metadata, and desired specification. The `kubectl` command family can create, inspect, update, and delete objects. Before applying a manifest, review its namespace, object name, labels, selectors, and full specification. A valid YAML document can still target the wrong cluster or have a broad operational effect.

Object management has declarative and imperative styles. A declarative workflow stores the intended object configuration in files and applies those files to the API. This gives reviewers a stable change artifact and supports repeatable reconciliation from version control. Imperative commands name an action and its parameters directly. They are useful for focused tasks and learning, but changes made only by command may be difficult to reproduce or reconcile with a repository-managed workload. Teams should follow the ownership model already used for each object.

`kubectl apply` is commonly used to create or update objects from configuration. It does not mean every field in a file should be casually overwritten. API validation, admission policies, authorization, and field ownership can affect the result. Inspect the response and then read the live object. `kubectl diff` can compare local configuration with the live object where supported and authorized. A diff is a review aid, not a transaction lock: another operator or controller can change the object before or after application.

### Safe mutation boundaries

A command's scope is determined by the current context, resource type, name or selector, and namespace. Write operations deserve explicit context and namespace flags. Avoid broad selectors for mutations unless the approved change explicitly covers every matching object. Use a single named object for a targeted scale or restart action. Commands like `delete`, `replace`, and `apply` have materially different behaviors; do not choose one based on a vague goal such as “refresh the app.”

Some resources are managed by controllers. Editing a generated Pod directly is usually not durable because its owning controller may recreate it from a template. For an application rollout, the intended change normally belongs in a Deployment or another owning workload object. Kubernetes labels and owner references help connect these objects. Inspect ownership before modifying a resource discovered through a Pod list.

| Method | Change record | Typical operational use |
|---|---|---|
| Versioned manifest and apply | Durable file and review history | Team-owned workload configuration |
| Imperative `kubectl` command | Command history or incident record | Narrow one-time operation under local procedure |
| Direct edit of generated Pod | Often conflicts with controller intent | Rarely the right workload configuration point |

## How it works in practice

The operator receives a reviewed manifest in the change branch. They inspect the current context and the exact resource before comparing the proposed file. The example uses a Deployment called `reporting` in a dedicated namespace.

```sh
kubectl --context=prod-east get deployment reporting -n finance -o yaml
kubectl --context=prod-east diff -f reporting-deployment.yaml
```

The first command captures the live object for comparison. Output can include annotations and fields added by API machinery or controllers, so reviewers should focus on the intended spec and metadata changes. The second command presents differences between the local configuration and live resources. If it shows unrelated labels, a different image, or a namespace mismatch, pause and correct the manifest before applying it. Review the memory request and limit together because they have different effects: requests inform scheduling, while limits constrain runtime resource use according to the resource's configuration and node behavior.

After approval, the operator applies the file with the same explicit context and checks the rollout and resulting object:

```sh
kubectl --context=prod-east apply -f reporting-deployment.yaml
kubectl --context=prod-east rollout status deployment/reporting -n finance
kubectl --context=prod-east get deployment reporting -n finance
```

A successful apply response means the API accepted the request. It does not establish that new Pods are Ready or that the application is healthy. `rollout status` observes rollout progression for the Deployment. The final `get` verifies the resource summary. If rollout status stalls, return to evidence gathering with `describe` and Pod logs rather than repeatedly applying the same file.

For an urgent one-time replica adjustment, an imperative command can be appropriate if local procedure permits it:

```sh
kubectl --context=prod-east scale deployment/reporting --replicas=4 -n finance
```

The operator should record why this action is temporary and follow up in the owning source repository if the intended steady state changed. Otherwise, a future declarative reconciliation may restore the old replica count. Never use a broad label selector for this action unless all matched workloads are intentionally in scope. Confirm the result by reading the named Deployment and the resulting Pods.

Before deleting an object, identify its owner and data implications. Deleting a Pod managed by a Deployment usually leads the controller to create a replacement, but it can still interrupt a process or discard ephemeral state. Deleting a persistent volume claim or namespace has broader effects. The command should match an approved plan, use explicit scope, and be followed by status checks. A dry-run mode can validate some request processing without persisting an object, but it cannot prove that a later live request will succeed or that controllers will converge as expected.

## Comparison

| Command pattern | Effect | Follow-up check |
|---|---|---|
| `diff -f` | Preview local-to-live differences | Review each changed field and target |
| `apply -f` | Submit declared configuration | Read live object and rollout status |
| `scale` | Set a workload replica count | Check desired and ready replicas |
| `delete` | Request object removal | Check owner behavior and dependent effects |

### Diagnostic follow-up

A reviewed manifest changes the reporting memory limit, but `kubectl diff` also shows a namespace change and a new image tag. The ticket only authorizes the resource adjustment. Treat the unrelated differences as a scope mismatch: confirm the explicit context and namespace, compare the local file with the approved change, and ask the owner to correct or separately authorize the other edits. After applying the approved file, remember that an accepted API request does not prove the rollout is ready. Check rollout status, the resulting Deployment, Pod conditions, and logs if progression stalls. Do not retry apply to make a confusing diff disappear. Preserve the diff and the final applied revision in the change record.

:::predict The diff for an approved memory adjustment also changes namespace and image. What should the operator do before applying, and what evidence is still needed after apply?
Pause and reconcile the context, namespace, and image changes with the approved request. Apply only the reviewed scope. Then check rollout progression, resulting object state, and Pod health because API acceptance alone does not establish a successful application rollout.
:::

:::warning Common pitfalls
- **Applying before checking the target.** Set an explicit context and namespace, then inspect the object identity.
- **Treating a diff as a lock.** Confirm the live result after applying because the cluster can change between operations.
- **Editing a generated Pod.** Modify its owner workload when the change is intended to persist.
- **Using imperative changes without follow-up.** Record temporary intent and update the durable source of truth when required.
- **Assuming API acceptance equals application health.** Check rollout status, readiness, and relevant logs.
- **Using broad selectors for a single-object task.** Name the resource directly unless the approved scope is intentionally a set.
:::

:::exam-lens Exam focus
- Recognize Kubernetes object identity fields and the role of a manifest.
- Compare declarative configuration with imperative management.
- Select safe `kubectl` commands for review, update, and verification.
- Understand why controller-owned resources should be changed through their owner.
:::

## Summary

- A manifest describes an API object and should be reviewed for target and scope.
- Declarative files provide a durable change record for team-managed resources.
- `diff` helps review, while `apply` submits a change and still needs verification.
- Controllers may recreate Pods from an owning workload's template.
- Check rollout and live status after any accepted mutation.
