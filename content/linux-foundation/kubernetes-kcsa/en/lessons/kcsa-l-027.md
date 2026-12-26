---
id: kcsa-l-027
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-4.2
lang: en
title: Persistence after a workload restart
summary: Trace how an intruder can regain execution through surviving workloads, credentials,
  or storage, and choose controls that remove the foothold.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/
  title: Kubernetes Security
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments
  checked: '2026-12-13'
  expect:
  - desired state
  - ReplicaSet
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes
  checked: '2026-12-13'
  expect:
  - Lifecycle of a volume and claim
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
A regional healthcare provider isolates a compromised API Pod after an alert shows unexpected outbound traffic. A new Pod appears minutes later with the same image and service account, and the behavior returns. The incident lead needs to distinguish normal controller recovery from an attacker’s durable foothold, then remove the source without destroying required patient records.
:::

## What you need to know

### Persistence means surviving a cleanup action

Persistence is an attacker’s ability to regain access or execution after an operator removes an obvious process or Pod. In Kubernetes, a Pod is usually replaceable. A Deployment, StatefulSet, DaemonSet, Job, or another controller can create Pods to match its desired state. Therefore, deleting a Pod is often a restart action, not remediation. The controller may recreate the same compromised workload because its template still describes it.

An attacker may also seek a durable path through a stolen credential, a modified workload template, a scheduled task, an exposed management path, or data written to storage that survives Pod replacement. The threat model asks what survives the specific response step. Rebooting a node, deleting one Pod, and recreating a namespace have different effects. Do not equate “the process stopped” with “the access path is gone.”

### Trace the control path and the access path

Start with ownership. Inspect the Pod’s owner reference and identify the managing controller. Then inspect the controller’s template, related ConfigMaps and Secrets, service account, mounted volumes, and recent changes to those objects. A suspicious Pod can be the symptom of a changed template or of legitimate reconciliation from an unsafe desired state. The API audit trail, deployment history, and image digest help establish who or what changed the source.

Separate persistence from availability. A controller restoring replicas is normal resilience behavior. It becomes a security concern when the desired template contains unauthorized code, a risky identity, or an unexpected mount. Similarly, a PersistentVolume is not inherently malicious. It is a storage object whose lifecycle can outlast an individual Pod. Determine what data is present and who can mount or modify it before deciding whether to retain or retire it.

### Credentials and identity can outlive a Pod

A compromised process may read credentials available to its identity or environment. Removing the process does not automatically revoke every external token or rotate every credential it could have accessed. Review Kubernetes RBAC bindings for the service account and identify external systems that accept credentials issued or stored for the workload. Revoke or rotate exposed credentials through their owning systems, then remove excessive permissions and verify the replacement workload uses the intended identity.

The security objective is containment with evidence. Preserve relevant logs and object manifests under incident procedures before deletion. Avoid copying Secret values into tickets or shell history. Kubernetes security guidance recommends least privilege for API access and careful handling of credentials. Apply those principles to both the cluster identity and external services reached by the workload.

### Persistence paths and corresponding evidence

| Possible foothold | What may survive Pod deletion | Evidence to inspect |
|---|---|---|
| Compromised controller template | New replicas inherit the image, command, or mounts | Deployment or StatefulSet template and change history |
| Unauthorized workload object | Controller or scheduled workload recreates execution | Owner references, Jobs, CronJobs, DaemonSets, namespace inventory |
| Stolen service account access | Credential may be usable by another process | RoleBindings, ClusterRoleBindings, audit events, token consumers |
| Persistent storage modification | Data can remain after a Pod is replaced | PVC and PV relationships, mounted paths, application records |
| Node-level foothold | Other Pods on an affected node may be exposed | Node integrity, runtime telemetry, rebuild evidence |

These are investigation categories, not proof that a particular cluster supports a specific attack technique. Confirm each path from observed objects, logs, and the platform’s runtime configuration. A container boundary can reduce exposure but does not replace host and control-plane monitoring.

## How it works in practice

A response team finds that `payments-api-7c8c9` is owned by a ReplicaSet, itself owned by a Deployment. The Pod is not a standalone workload. Deleting it would cause the ReplicaSet to create a replacement from the Deployment template. The team first captures metadata and relevant logs, then checks the Deployment’s image digest, command, service account, mounts, and last approved change.

Use read-only inspection first. These commands show the ownership chain and selected configuration without printing Secret values:

```sh
kubectl get pod payments-api-7c8c9 -n payments -o yaml
kubectl get rs -n payments -o wide
kubectl get deployment payments-api -n payments -o yaml
kubectl get rolebinding,serviceaccount -n payments
kubectl get pvc -n payments
```

The team compares the current template with the signed release record. It finds an unapproved image reference and a service account bound to a broad role. The incident lead preserves the relevant audit events, then disables the exposed release path and revokes an external API credential through its issuing system. A reviewed Deployment update restores the approved image and intended service account. The team checks that the controller converges to the approved replica set and watches for unexpected object creation.

If a volume may contain attacker-written files, do not immediately delete its claim. First determine whether the volume holds required records, whether snapshots or forensic copies are authorized, and what the storage reclaim behavior is. A claim deletion and a backing volume deletion are separate lifecycle decisions. Keep the volume isolated from new workloads until its contents and retention needs are understood. After evidence preservation, rebuild from a trusted source where practical rather than trusting a filesystem that may contain altered executables or startup scripts.

Finally, validate access paths. Check whether the compromised service account could create workloads, read Secrets, or modify the controller template. Review audit records for those verbs and resources. Reduce access to the minimum needed, rotate credentials, and test that the deployment pipeline still functions with the narrower role. Add monitoring for changes to workload templates and unusual workload creation. The goal is to make recurrence visible and remove the attacker’s ability to restore the foothold.


Storage lifecycle decisions should be reviewed with the application owner and storage operator together. Confirm backup coverage, restore permissions, encryption responsibilities, and the reclaim behavior before deleting a claim. A successful mount proves access, but it does not prove that retained data can be restored or that deletion meets retention policy.

## Case review

Trace the control path from the Deployment to its ReplicaSet and Pod, then trace the access path from the process to mounted data and API credentials. Keep evidence for each layer: owner references, template, image identity, Pod events, volume mounts, service account settings, and relevant logs. The same symptom can have competing causes, such as a manual recreation or controller reconciliation. The owner reference and matching template help distinguish them. A lasting response changes the source that recreates the workload and verifies the new instance, while any credential rotation follows the organization’s dependency and incident process.



During the review, compare the replacement Pod with the prior Pod rather than relying on its name. A controller-generated name can change while the workload template remains identical. The owner reference, labels, image reference, service account, and mounted volumes provide stronger continuity evidence. A new Pod that has the same template and returns immediately after deletion supports reconciliation as the explanation. If the owner reference points elsewhere or the image differs, keep those alternatives open and check the deployment history before attributing the event to the same source.

The resolution should have separate checkpoints. First preserve incident records and coordinate any isolation with the workload owner. Next correct the controller-managed configuration and review the image and credential exposure. After rollout, inspect the replacement Pod and compare its effective settings with the approved change. Finally, check service health and confirm the old credential is no longer usable when rotation is required. This sequence avoids treating a successful rollout as proof that every exposed credential or persistence path has been addressed.

:::predict Evidence: a deleted Pod reappeared with the same image and mounted service account token. The Deployment template still references both. What does the replacement tell you, and where must remediation be made?
The replacement is consistent with the controller restoring its declared desired state. Deleting the Pod did not fix the source. Review and correct the Deployment template and image, then address token exposure and verify the replacement Pod’s identity and mounts. Preserve incident evidence and coordinate containment with the service owner.
:::

:::warning Common pitfalls
- **Deleting only the Pod.** Its controller may recreate the same unsafe template. Identify and correct the owning workload first.
- **Assuming the image tag proves what ran.** Compare immutable image identity and release evidence rather than relying only on a mutable tag.
- **Treating a persistent volume as disposable.** Establish data retention and reclaim behavior before deleting claims or backing storage.
- **Rotating only the Kubernetes token.** A process may have exposed credentials accepted by external systems. Rotate them with their issuers.
- **Removing evidence too early.** Preserve logs and object metadata under incident procedures before changing state.
- **Confusing reconciliation with compromise.** Replica recreation is expected controller behavior; investigate why the desired template is unsafe.
:::

:::exam-lens Exam focus
- Recognize why deletion of a Pod may not remove persistence when a controller still declares it.
- Trace identity, workload templates, and storage as separate possible footholds.
- Choose evidence sources that establish how a workload returned.
- Distinguish a Pod’s lifecycle from the lifecycle of associated persistent data.
:::

## Summary

- Persistence describes a path that survives a particular cleanup action.
- Controllers recreate Pods from desired templates, including unsafe ones until corrected.
- Credentials can remain useful outside the lifetime of the compromised process.
- Storage may outlive Pods, so investigate its contents and lifecycle before deletion.
- Preserve evidence, remove the source, rotate exposed credentials, and validate recurrence controls.
