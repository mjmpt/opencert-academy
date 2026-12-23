---
id: lfcs-l-007
exam: lfcs
objective_ids:
- lfcs-operations-deployment-7
lang: en
title: Run containers with controlled access to host data
summary: Select an engine workflow, configure a container, and expose persistent data with appropriate access controls.
origin: ai-draft
sources:
- url: https://docs.podman.io/en/latest/markdown/podman-run.1.html
  title: podman-run manual (Podman)
  checked: '2026-12-13'
  expect:
  - "Run a process in a new container"
  - "its own file system, its own networking, and its own isolated process tree"
- url: https://docs.podman.io/en/latest/markdown/podman-volume.1.html
  title: podman-volume manual (Podman)
  checked: '2026-12-13'
  expect:
  - podman volume is a set of subcommands that manage volumes
  - Create a new volume.
- url: https://docs.podman.io/en/v5.4.2/markdown/podman-inspect.1.html
  title: "podman inspect reference, Podman 5.4.2"
  checked: '2026-12-23'
  expect:
  - "ImageName"
  - "low-level information"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Persist data for a rootless status service
A small hosting provider needs to run a new status dashboard on a Linux server that already hosts customer services. The dashboard must restart after maintenance and retain its database when the container is replaced. The change ticket also requires the service to run without broad host privileges and provides a rollback path.
:::

## Container storage, privileges and lifecycle

### Container engine and image

A container engine manages images, containers, networks, and storage. An image is a packaged filesystem and metadata used to create containers. A container is a running process with a filesystem view and isolation settings. It shares the host kernel, so it is not a virtual machine with a separate kernel. This distinction matters when selecting host kernel features and assessing the impact of a compromised process.

Podman provides daemonless container management and supports rootless use. A rootless invocation runs under a regular host account and uses a user namespace where configured. Container root is mapped within that namespace; it should not be confused with unrestricted host root. Rootless operation reduces the authority of the engine process, but it does not make an unsafe bind mount or exposed secret harmless. Docker Engine is another common engine and normally uses a daemon. The LFCS objective asks you to configure an engine and manage containers, so be ready to inspect installed tools, images, running containers, logs, and restart behavior rather than assume a specific distribution package name.

A registry reference should identify the intended image source and version. A mutable tag such as `latest` can point to different content later. For a repeatable service, select a reviewed version or digest according to local policy, and record where it came from. Pulling an image obtains its layers before starting the process. Do not put registry credentials directly in shell history or service unit files. Use the engine's supported login mechanism and protect its credential store.

### Lifecycle and persistence

A container can be created, started, stopped, inspected, and removed. Removing a container removes its writable container layer. Data that must survive replacement belongs in a named volume or a deliberate host bind mount. Named volumes are managed by the engine and are often simpler for application data. Bind mounts give the operator a specific host path and are useful when host-side backup or inspection is required. In either case, check ownership, permissions, available capacity, and SELinux labeling before starting the workload.

Container networking is also an explicit operational choice. Port publishing exposes a container port through a host port. A process listening only inside the container is not automatically reachable from every host interface. Review the intended binding address and firewall policy. Avoid host networking unless the workload has a documented need, because it removes a useful network boundary and can create port conflicts.

### Least privilege and service management

Run an application as its intended non-root user when the image supports it. Avoid `--privileged`; it grants broad access and weakens isolation. Add only a capability that the workload demonstrably requires. Restrict writable host paths and avoid mounting sensitive locations such as the host root filesystem. Resource controls can limit CPU or memory consumption, though support can depend on the host's cgroup configuration and rootless mode. A container restart policy and a boot-time service manager solve different lifecycle problems: the engine policy governs a container after engine actions, while systemd can order and supervise a host service unit. Use the mechanism documented for the distribution and engine version.

| Storage choice | Appropriate use | Operational check |
|---|---|---|
| Named volume | Application state managed by the engine | Inspect volume name, backup, ownership and label |
| Bind mount | A specific host directory must be shared | Confirm path, write access, label and backup scope |
| Container writable layer | Disposable cache or temporary runtime files | Expect data to disappear when the container is removed |

## Run and inspect the status container

The hosting provider first creates a dedicated service account and confirms that rootless Podman works on the host. A rootless service may need subordinate UID and GID mappings on the distribution. The operator tests these prerequisites before the change window instead of discovering them during outage recovery.

```sh
podman login registry.example.net
podman pull registry.example.net/ops/status-ui:2.4
podman image ls
podman volume create status-data
podman volume inspect status-data
```

The registry and image name above are illustrative. In production, use the approved registry reference. The volume inspection confirms that the named storage exists and shows its engine-managed details. The operator records the image identifier and volume name in the ticket. Secrets are supplied through an approved secret mechanism, not embedded in this example command.

Start the service with only the required port and data mount. The application is assumed to listen on port 8080 inside the container. The host publishes it on 127.0.0.1:8080 so a local reverse proxy can reach it without exposing the port on every interface.

```sh
podman run -d --name status-ui \
  --publish 127.0.0.1:8080:8080 \
  --volume status-data:/var/lib/status:Z \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=32m \
  registry.example.net/ops/status-ui:2.4
```

The `:Z` option requests a private SELinux label for the mounted content on systems using SELinux-aware container storage. It is not a general permission fix for every shared directory. If multiple containers must share a path, evaluate the engine's shared-label option and verify its consequences. The read-only root filesystem helps prevent writes to image paths; the application must still have writable locations explicitly provided. Check the image documentation before using these restrictions because some applications require additional writable paths.

After launch, verify state and service behavior rather than treating a zero exit status as proof of health.

```sh
podman ps --filter name=status-ui
podman logs --tail 50 status-ui
podman inspect status-ui
curl --fail http://127.0.0.1:8080/health
```

If the health endpoint fails, compare logs, port mapping, volume permissions, and application configuration. Do not immediately switch to privileged mode. If the application writes to the wrong directory, fix its configuration or mount target. If the label is wrong, correct the labeling approach and inspect audit messages. If a port is already in use, identify the listener and revise the approved mapping instead of stopping an unrelated service.

For an update, pull and review the intended image, then recreate the container using the same volume. Keep the prior image identifier and change record until the service is accepted. A rollback recreates the container from the previous approved image while preserving the database volume. Back up the volume using a tested procedure before a database migration, because retaining the volume does not protect it from application-level schema changes or corruption.

The Podman 5.4.2 inspect reference includes a Go template example for `ImageName`. Apply that field to the status service and compare the reported reference with the intended source. A matching mutable tag still cannot identify exact image content. Record the approved image identifier or digest separately when precise rollback matters. Use a typed inspection command when a volume and a container share the same name. The output below is simulated for the illustrative registry and service name.

```console
$ podman container inspect --format '{{.ImageName}}' status-ui
registry.example.net/ops/status-ui:2.4
```

```oca-lab
{
  "id": "lfcs-007-status",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Check the container image source",
  "prompt": "Read-only terminal simulation for Podman 5.4.2.",
  "promptText": "[learner@status ~]$",
  "hostTitle": "learner@status:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation for Podman 5.4.2.",
  "tasks": [
    {
      "id": "inspect-image",
      "prompt": "Inspect status-ui and print only the image name.",
      "hint": "Use podman container inspect with --format and the ImageName field shown above.",
      "accept": [
        "^podman\\s+container\\s+inspect\\s+--format\\s+(?:'\\{\\{\\.ImageName\\}\\}'|\\\"\\{\\{\\.ImageName\\}\\}\\\")\\s+status-ui$"
      ]
    }
  ],
  "commands": {
    "podman container inspect --format {{.ImageName}} status-ui": "registry.example.net/ops/status-ui:2.4"
  }
}
```

## Host paths, labels and port binding

- **Writing persistent data only into the container layer.** Removing or recreating the container discards that layer. Mount a named volume or a deliberate host directory for state.
- **Publishing a port on all interfaces by habit.** Bind to the required address and verify firewall policy. A local reverse proxy often needs only loopback access.
- **Using `--privileged` to solve a file permission problem.** Diagnose UID mapping, path permissions, and SELinux labels first. Broad privilege changes expand the consequences of a container compromise.
- **Treating a rootless engine as a complete security boundary.** Review host paths, secrets, capabilities, network exposure, and kernel sharing even when the process runs as an unprivileged user.
- **Assuming image tags never change.** Record the selected version or digest and re-review image provenance before an update.
- **Deleting an old container before recording its configuration.** Inspect the settings and retain the image and run configuration needed for recovery.

:::exam-lens Image, container and persistent data
- Distinguish an image from a container and identify which data persists after container removal.
- Choose between named volumes and bind mounts based on ownership and host administration requirements.
- Inspect container state, logs, ports, and configuration to locate a startup failure.
- Reduce exposure by using least privilege and limiting published ports and host mounts.
- Describe an update and rollback that preserve application data while changing the image.
:::

## Prove the service and its storage are correct

- Containers isolate processes and filesystems while sharing the host kernel.
- A named volume or bind mount preserves data beyond the container writable layer.
- Rootless operation and least privilege reduce risk, but do not replace configuration review.
- Publish only the required host port and limit writable host paths.
- Verify logs, inspection output, health, and persistent storage after each lifecycle change.
