---
id: linux-l-2.6
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-2.6]
lang: en
title: "Containers on Linux: images, runtimes, and registries"
summary: "Explain container images and runtimes, run applications with Podman or Docker style workflows, and manage image lifecycle."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
  - url: https://www.comptia.org/en-us/certifications/linux/
    title: "CompTIA Linux+ Certification (CompTIA)"
    checked: 2026-12-09
    expect: ["Linux+", "XK0-006"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The development team asks the operations group to run a reporting tool on the server without installing its libraries system wide. The container plan must pull an image from a registry, inspect it, run it with a named volume for output, and prove the application inside the container can reach its configuration files. A security review in the same ticket asks what isolation a container does and does not provide compared with a virtual machine, and how images are updated and rolled back. The administrator must produce commands that a reviewer can run, including cleanup of stopped containers and unused images.

## What you need to know

### Core ideas for this ticket


**Images and containers**: An image is a layered, read only template stored in a registry and pulled to the host, while a container is a running instance created from an image with its own writable layer. Rebuilding or repulling an image does not alter running containers until they are recreated. Distinguish pull, create, and run in answers.

**Registries and tags**: A registry stores images by repository and tag, with the tag often named latest by default and specific version tags preferred for reproducible deploys. Pulling latest in production invites surprise changes, while pinning a version makes rollback a matter of rerunning the previous tag. Pin version tags for production containers.

**Runtimes and engines**: Podman runs containers without a central daemon and defaults to rootless operation, while Docker uses a daemon and a broad CLI that many tutorials assume. The container commands for pull, run, ps, logs, and exec are intentionally similar across both tools. Name the runtime present on the host first.

| Task | Podman or Docker form | Purpose |
|---|---|---|
| Pull image | pull with version tag | Fetch layers from registry |
| Run detached | run -d with name and volume | Start managed container |
| See output | logs container | Application stdout and errors |
| Enter container | exec -it container bash | Inspect running filesystem |

### How the pieces fit together

**Volumes and mounts**: Bind mounts map a host directory into the container at a chosen path, and named volumes are managed by the runtime for persistent data. Application data that must survive container replacement belongs in a volume or bind mount, not in the writable layer. Place persistent data in volumes.

**Inspection and logs**: docker ps or podman ps shows running containers, logs shows output with follow options, inspect shows configuration and mounts, and exec runs a command inside a running container. Logs answer application questions while inspect answers configuration questions. Use logs for output and inspect for configuration.

**Isolation limits**: Containers share the host kernel and isolate processes, filesystems, and networks through kernel features, while virtual machines emulate hardware and run separate kernels. A container therefore cannot run a different operating system kernel from the host. Do not present containers as full virtual machines.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Pull a pinned version tag, run the container detached with a named volume mounted at /data, then prove state with ps, read its logs, and inspect the volume path from inside.

```bash
podman pull registry.example.org/reporting/report:1.4.2
podman run -d --name report1 -v reportdata:/data registry.example.org/reporting/report:1.4.2
podman ps
podman logs report1
podman exec report1 ls -l /data
```

Pulling the explicit 1.4.2 tag makes the deployment reproducible and gives rollback a clear meaning: rerun the previous tag with the same volume. The run command names the container report1, mounts the named volume reportdata at /data so output survives container replacement, and starts detached so the administrator shell is not held by the application. podman ps confirms the container is running and shows its status and ports, while podman logs reveals whether startup errors came from the application or from missing configuration. exec with ls lists the mounted data path from inside the container, proving the volume mapping works rather than merely being declared. Cleanup belongs in the plan as podman stop and rm for the container, with image removal only after confirming no rollback need remains. Docker hosts use the same verbs with the docker CLI, so exam options that swap daemon based and daemonless details should be read carefully. The security note in the ticket should also state that containers share the host kernel, so patching the host kernel matters, images should come from trusted registries, and containers should not run as root inside unless the tool truly requires it. That nuance separates a correct scenario answer from a superficial one that treats containers and virtual machines as interchangeable.

## Common pitfalls

- **Pulling latest for production.** Pin a version tag so deploys and rollbacks are reproducible.
- **Storing data only in the writable layer.** Recreated containers lose it unless a volume or bind mount is used.
- **Confusing image and container.** Pull and build affect images, run creates containers from them.
- **Claiming kernel independence.** Containers share the host kernel, unlike virtual machines.
- **Leaving stopped containers and images forever.** Cleanup is part of the operational routine.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For containers on linux: images, runtimes, and registries, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Images and containers: Distinguish pull, create, and run in answers.
- Registries and tags: Pin version tags for production containers.
- Runtimes and engines: Name the runtime present on the host first.
- Volumes and mounts: Place persistent data in volumes.
- Inspection and logs: Use logs for output and inspect for configuration.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
