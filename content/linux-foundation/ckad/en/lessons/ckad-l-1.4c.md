---
id: ckad-l-1.4c
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.4
lang: en
title: Ephemeral volumes for scratch and shared files
summary: Choose Pod-scoped storage for disposable data and understand which ephemeral
  volume types carry separate lifecycle rules.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/ephemeral-volumes/
  title: Ephemeral volumes (Kubernetes)
  checked: '2026-12-12'
  expect:
  - Ephemeral volumes are specified inline in the Pod spec
- url: https://kubernetes.io/docs/concepts/storage/volumes/
  title: Volumes (Kubernetes)
  checked: '2026-12-12'
  expect:
  - Kubernetes volumes provide a way for containers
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
A media team adds a thumbnailing sidecar to an API Pod. The API writes source files to a shared scratch directory, and the sidecar reads them before upload. The team does not need those temporary files after the Pod is removed, but both containers must see the same files while it runs. The change review must select the right ephemeral volume and explain why it is not a substitute for the API’s durable upload store.
:::

## What you need to know

### Pod volumes give containers a shared filesystem view

A volume belongs to a Pod and is mounted into one or more containers. Containers in the same Pod can share files through a volume even though their container filesystems are separate. A Pod-scoped volume is useful for handoff, scratch work, and files whose lifecycle should follow that Pod. The volume name is declared once under `spec.volumes`; each participating container mounts that name at its own path. The paths can differ while referring to the same underlying volume.

The common `emptyDir` volume is created when a Pod is assigned to a node. Its contents are available to containers in that Pod and are removed when the Pod is removed from the node. A container restart does not by itself remove the Pod, so `emptyDir` can outlive a container process restart. It does not survive replacement of the Pod. This distinction matters during node drains and controller rollouts: a replacement Pod starts with a new scratch directory.

### Memory-backed scratch has different pressure behavior

An `emptyDir` may use node-backed storage by default or use memory as its medium. A memory-backed directory consumes memory, and writes count against the memory limits of the writing container. It is not a free performance upgrade. Large temporary outputs can contribute to memory pressure and container termination. Use it for bounded temporary data whose size is understood, and set appropriate resource requests and limits for the workload.

Do not use a memory-backed volume as an accidental persistence layer. It has the same Pod lifetime boundary as other `emptyDir` volumes. It also creates a direct relationship between scratch growth and memory availability. For a renderer that creates short-lived thumbnails, a size limit can put a bound on local use, while monitoring must still show whether the application approaches that bound.

### Other ephemeral volumes have their own management model

Kubernetes also supports ephemeral volume sources with lifecycle behavior beyond `emptyDir`. Generic ephemeral volumes provide a claim template embedded in a Pod specification. The controller creates a PVC for the Pod, and that claim follows the Pod's lifecycle. This can request storage from a StorageClass while keeping the request coupled to an individual Pod. It differs from a standalone PVC that an application deliberately reuses across Pod replacements.

Some volume types expose configuration or data from outside the container image, such as ConfigMap, Secret, and projected volumes. They are mounted through the Pod volume mechanism, but their purpose is not general scratch storage. A Secret volume presents sensitive configuration; it is not a durable secret store. A ConfigMap volume presents non-confidential configuration. Choose the volume source by data ownership and lifecycle, not simply because all of them appear under `volumes`.

### Scheduling follows the volume source

A plain `emptyDir` is local to the node assigned to the Pod. If the Pod is rescheduled, its replacement receives a new directory. A PVC-backed volume may impose topology or attachment constraints based on the storage system. Generic ephemeral claims inherit the provisioning and scheduling characteristics of their StorageClass. These differences can affect startup time and placement. If the workload cannot tolerate losing scratch files, then those files are not actually scratch and need an explicit persistence design.

For shared work between a sidecar and an application container, both containers mount the same volume name. Each path and mount mode should be selected with care. Read-only mounts can protect an input side from accidental mutation. A sidecar that deletes files too early can race with the main process. Kubernetes supplies the shared path; the application team remains responsible for coordination, naming, and cleanup within that path.

## How it works in practice

The API writes generated thumbnails into `/work/out`; a sidecar reads that directory. The Pod contains both containers, so a single `emptyDir` can provide the shared transient workspace. Declare the volume once and mount it into both containers.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: thumbnail-api
  namespace: media
spec:
  containers:
    - name: api
      image: registry.example.invalid/media/api:v3
      volumeMounts:
        - name: work
          mountPath: /work/out
    - name: publisher
      image: registry.example.invalid/media/publisher:v2
      volumeMounts:
        - name: work
          mountPath: /incoming
          readOnly: true
  volumes:
    - name: work
      emptyDir:
        sizeLimit: 256Mi
```

The two path names differ, but both mounts show the same files. The publisher sees the directory read-only to reduce accidental edits. The size limit bounds the volume request; it does not create durable storage. Verify the Pod spec and inspect the containers after creation. A controlled test can create a marker file in the API container and read it in the sidecar, then remove the Pod and confirm the design does not rely on retaining that marker.

```bash
kubectl -n media apply -f thumbnail-api.yaml
kubectl -n media get pod thumbnail-api -o yaml
kubectl -n media exec thumbnail-api -c api -- sh -c 'printf sample > /work/out/check.txt'
kubectl -n media exec thumbnail-api -c publisher -- cat /incoming/check.txt
```

For each data path, identify its owner, retention need, and consumers before selecting a volume. If completed uploads must persist, write them to an external durable service or PVC-backed store. Do not silently promote scratch files into business records.

| Volume source | Data lifetime | Strong fit |
|---|---|---|
| `emptyDir` | Pod lifetime on its assigned node | Scratch files or container-to-container handoff |
| Generic ephemeral volume | Claim created for a Pod and tied to its lifecycle | Per-Pod provisioned block or filesystem storage that can be discarded with the Pod |
| PVC reference | Independent claim lifecycle, potentially reused after Pod replacement | Data the workload must retain beyond one Pod |
| ConfigMap or Secret volume | Configuration source projected into a Pod | Settings or credentials, not application data storage |

A rollout can create a new Pod while the old Pod is still terminating. Each Pod has a distinct `emptyDir`, so in-flight handoff data is not automatically transferred between revisions. If the sidecar must finish work across rollout boundaries, persist the queue or coordinate shutdown and drain behavior explicitly. The volume source alone does not provide application-level delivery guarantees.

:::predict The thumbnail publisher can read `/incoming/check.txt` while the API container remains running, but the file is absent after the Pod is recreated during a rollout. Does this show a broken shared mount or the expected `emptyDir` lifecycle?
It is the expected lifecycle. A successful read while both containers share the Pod confirms that their mounts refer to the same volume. Recreating the Pod creates a new `emptyDir`; the earlier file is not transferred. If the file must survive replacement, store it in a persistent system and keep scratch handoff separate.
:::

:::warning Common pitfalls
- **Assuming container restart means new scratch.** The Pod can remain while a container restarts; reason about Pod lifetime.
- **Assuming scratch survives rescheduling.** A replacement Pod gets a different `emptyDir`.
- **Treating a memory medium as unlimited.** It consumes memory and can affect container limits and node pressure.
- **Using a Secret or ConfigMap as a data directory.** Those sources are intended for configuration, not mutable work output.
- **Giving both containers writable access by default.** Read-only mounts can narrow what a helper container can change.
- **Calling temporary output durable because a sidecar reads it.** Shared visibility does not extend the volume lifetime.
:::

:::exam-lens Exam focus
- Select `emptyDir` when temporary files should last only for one Pod.
- Explain how multiple containers mount the same volume under different paths.
- Distinguish generic ephemeral claims from reusable PVCs.
- Account for memory-backed volume consumption and node placement.
- Identify when a scratch requirement is actually a durability requirement.
:::

## Summary

- A Pod volume is the sharing mechanism between containers in that Pod.
- `emptyDir` persists across a container restart but not Pod replacement.
- Generic ephemeral storage can provision a claim whose lifecycle follows a Pod.
- ConfigMap and Secret volumes expose configuration rather than durable application files.
- Treat every path as either scratch, configuration, or retained data.
