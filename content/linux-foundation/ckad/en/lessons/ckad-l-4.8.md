---
id: ckad-l-4.8
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.8
lang: en
title: Constrain containers with security contexts
summary: Constrain containers with security contexts.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container (Kubernetes)
  checked: '2026-12-12'
  expect:
  - allowPrivilegeEscalation
  - capabilities
  - readOnlyRootFilesystem
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-12'
  expect:
  - The Pod Security Standards define three different policies
  - Restricted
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
A catalog worker has been moved to a non-root UID during a maintenance window. It now fails to create temporary files, while its health endpoint remains responsive. The image writes cache data under `/var/cache/catalog`; the team must preserve the identity restriction and restore only the required write path.
:::

## Configure controls at the correct level

A security context places Linux process and container restrictions in a Pod specification. Some controls are set for the Pod and supply defaults to its containers. Others belong to an individual container because different processes can need different settings. The exam task is often to amend a manifest while preserving the application behavior, so first identify which process needs the restriction and which paths it must still write.

Pod-level fields include `runAsUser`, `runAsGroup`, `runAsNonRoot`, `fsGroup`, and `seccompProfile`. Container-level fields include `allowPrivilegeEscalation`, `readOnlyRootFilesystem`, `privileged`, and `capabilities`. A container-level setting can override applicable Pod defaults. Do not copy every field to both places without understanding its scope. Inspect the admitted Pod when defaults or admission mutation may affect the final object.

`runAsUser` selects the numeric UID for the process. `runAsGroup` sets its primary group. `runAsNonRoot: true` is a safety check that prevents the container from starting when the effective identity is root; it does not select a particular UID by itself. A manifest may choose a UID explicitly or rely on image metadata, but the image's files must be readable and writable as required by that identity. `fsGroup` can affect group access to supported mounted volumes. It does not recursively fix every permission inside an image, and volume behavior depends on the volume type and driver.

## Reduce privilege without breaking the process

Linux capabilities divide certain privileged operations into named permissions. A container does not need broad root privilege just because one operation fails. `capabilities.drop: ["ALL"]` removes capabilities, and a narrow `add` list can restore a capability required by a known operation. Many applications need none. For example, binding a port below 1024 may require `NET_BIND_SERVICE`, depending on the runtime and application configuration. Changing interfaces or routes is a different operation and may require other capabilities; test the precise need instead of adding a catch-all set.

`allowPrivilegeEscalation: false` prevents a process from gaining privilege through mechanisms such as set-user-ID executables. Kubernetes also treats this control as related to Linux `no_new_privs`. It is not a substitute for dropping unneeded capabilities, choosing a non-root identity, or preventing writes to the filesystem. `privileged: true` is a much broader setting that should not be used to make an unexplained error disappear.

A read-only root filesystem makes the container's image filesystem read-only. It does not make all mounts read-only. If the program writes cache files or temporary conversion output, mount an explicit writable volume at the required directory. Keep that writable area small and identify it in the Pod design. A writable `emptyDir` is appropriate for ephemeral scratch data; it disappears when the Pod is removed. Persistent results belong on an appropriately managed persistent volume, not in an accidental writable layer.

A seccomp profile constrains system calls. `RuntimeDefault` selects the container runtime's default profile. It is a useful baseline when supported, but it is not a universal application compatibility guarantee. A profile that blocks a required call can cause confusing startup or runtime errors. Diagnose the denied operation and test the profile with the workload. Seccomp does not set file permissions, grant API access, or control network policy.

## Pod Security Admission

Pod Security Standards define Privileged, Baseline, and Restricted profiles. Pod Security Admission can enforce, audit, or warn about a selected profile for a namespace, often with a version label to pin policy expectations. Restricted imposes a set of requirements, including controls on privilege, identity, capabilities, seccomp, and other fields. Passing one check such as `runAsNonRoot` does not prove that the entire Pod satisfies Restricted.

An admission rejection occurs before the workload starts. Read the message and identify the specific field or policy requirement. The safe correction might be to set an explicit seccomp profile, drop capabilities, set a non-root UID, or remove a prohibited setting. Do not change namespace enforcement to a weaker level merely to get one Pod accepted. Admission acceptance also does not prove that the application runs correctly or that every writable mount is safe; it establishes only that the object passed the configured admission checks.

## Worked example: media conversion Deployment

The media processor writes temporary output only under `/work`, requires no special capability, and can run as UID 10001 with group 10001. This Deployment makes the image root read-only and supplies an ephemeral work directory. The runtime default seccomp profile and disabled escalation further limit process behavior.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: media-converter
  namespace: media
spec:
  replicas: 2
  selector:
    matchLabels:
      app: media-converter
  template:
    metadata:
      labels:
        app: media-converter
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001
        runAsGroup: 10001
        seccompProfile:
          type: RuntimeDefault
      containers:
      - name: converter
        image: registry.example.invalid/media/converter:v3
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop: ["ALL"]
        volumeMounts:
        - name: work
          mountPath: /work
      volumes:
      - name: work
        emptyDir: {}
```

The registry reference is illustrative and must be replaced with a real approved image. Before rollout, check that the image starts as UID 10001 and that `/work` is the only required writable path. If startup fails while creating a cache under `/root/.cache`, moving the cache to `/work/cache` is preferable to making the root filesystem writable. If the application writes to another path, determine whether that path is genuinely required and provide a narrow mount with suitable ownership. Do not silently add capabilities to address a filesystem permission error.

Apply the manifest through the controller, then wait for the Deployment rollout. Inspect the resulting Pod's stored securityContext and volume mounts. Use `kubectl exec` where permitted to check the process UID and write behavior; a successful manifest submission alone cannot demonstrate either. Review events and container logs for `permission denied`, blocked system calls, or image assumptions. If the cluster's Pod Security Admission rejects the Pod, compare the policy version and reported requirement with the requested controls. Change the narrow field responsible and repeat the rollout check.

## Compare control responsibilities

| Control | Primary effect | Does not establish |
|---|---|---|
| `runAsUser` / `runAsGroup` | Selects process UID and primary GID | Correct ownership for every image and mounted file |
| `runAsNonRoot` | Rejects an effective root identity | A specific non-root UID or a complete restricted profile |
| `allowPrivilegeEscalation: false` | Blocks privilege gain through process execution paths | Removal of current capabilities or filesystem writes |
| `capabilities.drop` | Removes selected Linux capability rights | Read-only storage or syscall filtering |
| `readOnlyRootFilesystem` | Prevents writes to the container root filesystem | Read-only behavior for separately mounted volumes |
| `seccompProfile` | Filters system calls | File permissions, API authorization, or network access |
| Pod Security Admission | Checks objects against namespace policy at admission | Runtime correctness after the Pod has been admitted |

:::warning Common pitfalls
- **Setting only `runAsNonRoot`.** Select or confirm the effective UID and ensure image permissions support it.
- **Assuming `fsGroup` repairs image directory ownership.** Check whether the affected path is a mounted volume or part of the image.
- **Equating escalation control with capability removal.** Configure both according to their separate effects.
- **Making the root filesystem read-only without mapping write paths.** Give required scratch data a dedicated writable mount.
- **Adding a capability to solve a file ownership problem.** Verify the failed operation before changing process privilege.
- **Treating admission success as proof of safe runtime behavior.** Confirm the process identity, writes, and application logs after rollout.
:::

:::exam-lens Exam focus
- Place fields at Pod or container scope according to their documented behavior.
- Distinguish UID selection from the `runAsNonRoot` guard.
- Use capability dropping and escalation controls as separate restrictions.
- Preserve required writes through explicit mounts when the root filesystem is read-only.
- Interpret Pod Security Admission messages and verify the resulting Pod.
:::

## Summary

- Pod and container security contexts apply controls at different scopes.
- Process identity, capabilities, escalation, filesystem access, and seccomp solve different problems.
- Read-only roots can coexist with narrowly mounted writable scratch space.
- Pod Security Admission enforces a profile at object admission.
- Verify the admitted Pod and application behavior after rollout.

:::predict A container now runs as UID 10001 and has a read-only root filesystem. It exits with a permission error while writing `/var/cache/catalog`; the image previously wrote there as root. Is the UID setting or filesystem setting the stronger explanation, and what evidence resolves it?

The read-only root filesystem directly explains a write failure at that path. Check the container security context and mount list, then provide a dedicated writable volume at the required cache path if the application needs it. Keep the non-root identity and verify ownership and a successful write after rollout.
:::

```oca-lab
{
  "id": "ckad-security-context-write-path",
  "type": "branch",
  "title": "Restore one required write path",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The non-root worker is healthy except for cache writes. The Pod has a read-only root filesystem. Pick the next evidence step before changing the security context.",
      "choices": [
        {
          "label": "Inspect the exact denied path, effective UID, and mounted volumes in the live Pod.",
          "verdict": "best",
          "outcome": "You can identify the filesystem backing the cache.",
          "explain": "This establishes whether the failure is the read-only root or path ownership. If evidence confirms the cache path is missing a writable mount, continue to node two.",
          "next": "resolution"
        },
        {
          "label": "Set `privileged: true` and restart the Pod.",
          "verdict": "avoid",
          "outcome": "The container gains permissions unrelated to caching.",
          "explain": "This grants broad privilege without proving the cause and weakens the intended restriction."
        }
      ]
    },
    "resolution": {
      "prompt": "The process runs as UID 10001. `/var/cache/catalog` is on the read-only root and no volume is mounted there. What change fits the evidence?",
      "choices": [
        {
          "label": "Make the entire root filesystem writable and run as UID 0.",
          "verdict": "avoid",
          "outcome": "Both the UID restriction and read-only root are lost.",
          "explain": "This removes both controls and exceeds the demonstrated application need."
        },
        {
          "label": "Add a dedicated writable volume at `/var/cache/catalog`, preserve non-root execution, and verify a cache write.",
          "verdict": "best",
          "outcome": "The cache has its own writable path.",
          "explain": "A narrow writable mount addresses the observed path while retaining the identity and root filesystem restrictions."
        }
      ]
    }
  }
}
```
