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
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments, rollback and revision retention (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["revisionHistoryLimit", "You cannot rollback a paused Deployment"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_history/
    title: "kubectl rollout history"
    checked: 2026-12-23
    expect: ["--revision"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_undo/
    title: "kubectl rollout undo"
    checked: 2026-12-23
    expect: ["--to-revision", "--dry-run"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Release incident: readiness passed, but checkout returns errors
The `checkout` Deployment in `stage` has three available replicas after revision 12. A smoke request using a real test order returns an application error. The release reviewer approves restoring the template from the known working revision 11. The ticket also asks you to preserve the failure evidence, prevent the deployment pipeline from undoing the recovery, and show that the test order succeeds afterward.
:::

## Identify what changed before choosing a revision

First read the active kubeconfig context and the Deployment in the namespace named in the ticket. Take a copy of the active template configuration and note the current image and release annotations. Follow the Deployment to its ReplicaSets if the active image is unclear. Compare the incident event time with the rollout and the pipeline job. A successful rollout proves that the controller reached its rollout conditions. It cannot prove that a new application build behaves correctly on all requests.

Use `kubectl rollout history` to see which revisions are available for this Deployment. Then inspect a candidate revision with `--revision`. The result describes the stored Pod template. Image names, environment entries and volume references can distinguish two releases even when their change-cause text is empty. The change-cause comes from an annotation, so it is only as good as the release process that maintains it. Use the ticket or repository to confirm that the candidate template previously passed the relevant functional test.

Kubernetes keeps revision history in old ReplicaSets. `revisionHistoryLimit` controls old ReplicaSet retention. The default is ten. Cleanup occurs after a Deployment completes, so a failed series of rollouts can leave more ReplicaSets temporarily. A setting of zero removes old history after cleanup. If the required revision is gone, use the approved manifest from source control and verify the image and configuration that still exist. Picking the next lowest revision number without this evidence can reintroduce a different fault.

| Evidence | What it establishes | What to check next |
|---|---|---|
| `kubectl rollout history` | Available revisions of the target Deployment | Inspect the chosen revision's template |
| `kubectl rollout status` | Progress of the Deployment rollout being watched | Send an application-level test request |
| `kubectl get replicasets` | Replica counts and readiness by template | Compare template images and active endpoints |
| Pipeline logs and manifest repository | The desired state the delivery system applies | Make the recovery durable in that source of truth |

## Restore the selected Pod template

The Kubernetes [Deployment rollback example](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/#rolling-back-a-deployment) demonstrates a selected revision with `--to-revision`. These commands adapt the example to the `checkout` Deployment in `stage`. The names and revision numbers are illustrative. In an authorized lab, substitute a known Deployment and revision. The history commands are reads. The undo command without `--dry-run` changes the Deployment and may replace Pods.

```bash
kubectl config current-context
kubectl -n stage rollout history deployment/checkout
kubectl -n stage rollout history deployment/checkout --revision=11
kubectl -n stage rollout undo deployment/checkout --to-revision=11 --dry-run=server
kubectl -n stage rollout undo deployment/checkout --to-revision=11
kubectl -n stage rollout status deployment/checkout --timeout=2m
```

The dry run lets the API validate the request without persisting the update. It does not exercise Pod startup, image pulls, migration compatibility or readiness. Review the intended revision before sending the real request. If your deployment tool continuously applies the bad version, coordinate the rollback with its operator or apply the corrective change through that tool. An otherwise successful manual recovery can be overwritten by the next synchronization.

An undo restores the old Pod template through a new rollout. It does not restore all the fields on the Deployment or other objects in the namespace. If the team scaled to five replicas before rollback, do not assume undo resets the count to three. Check the count separately against the incident plan. If the old Pod template refers to the same mutable ConfigMap name, the replacement Pods still use the current ConfigMap. If a database migration changed the schema, undoing the template does not revert that schema. Confirm compatibility or use the application's approved data recovery procedure before sending requests to the older build.

:::predict Revision 11 referenced `checkout-settings`. Revision 12 changed the contents of that ConfigMap without changing its name. Does undo restore the old configuration values?
No. Undo restores the stored reference in the old Pod template. The ConfigMap is a separate API object. Restoring its values requires the approved configuration revision too.
:::

## Use pause for an intentional group of changes

Pausing a Deployment is useful when you want to prepare several Pod template changes before starting their rollout. Editing the paused template does not trigger a new rollout until you resume. This is different from preventing a GitOps controller or release job from editing the Deployment. Coordinate those tools separately, and do not assume pause removes traffic from Pods or undoes a change already visible to clients.

If the Deployment is already paused, Kubernetes does not let you roll it back until it resumes. Inspect any template edits queued while paused, since resuming can start rolling them out. Work with the release owner to establish which template should be applied and the order of the recovery. During a failure, avoid using pause as a substitute for checking which ReplicaSet is serving endpoints and which rollout changes exist. If the reason is `ProgressDeadlineExceeded`, capture it and investigate the underlying condition. Kubernetes reports that condition to clients and controllers, but it does not automatically undo the deployment.

## Verify rollout completion and application recovery separately

Observe the Deployment in the same context and namespace after undo. Confirm the desired, updated and available replica counts against the ticket. Inspect the active template's image field rather than assuming a revision number stayed the same. A rollback to a template recorded as revision 11 can appear as a later revision in current history. If the image can change behind a tag, a visible matching tag is weaker evidence than checking the expected image digest used by the running Pods.

If rollout status waits and expires, read the current Deployment condition and see whether the returned Pods can start and become ready. For example, an older approved image may have been removed from the registry. A digest recorded in the original release tells you which artifact is missing. Changing the probe to make an unavailable image appear healthy cannot fix the problem. Restore the artifact through the registry process or coordinate another known compatible release.

After the expected Pods are available, send the same test order that failed before recovery. Record the request path, result and time without copying customer information into the incident ticket. Check that the release source now reflects the recovered template and that the pipeline will not immediately recreate the failed revision. These checks cover separate parts of the recovery: desired state, deployed state and actual application behavior.

:::exam-lens Match the command to the requested result
Use `history --revision` to inspect a known rollout, `undo --to-revision` to reapply a stored template, and `status` to observe convergence. Read the resulting template and replica status in the target namespace. A question about restoring a named ConfigMap or database state requires a separate operation.
:::
