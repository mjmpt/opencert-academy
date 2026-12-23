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
  - url: https://docs.podman.io/en/v5.4.2/markdown/podman-volume-inspect.1.html
    title: "Podman 5.4.2 volume inspect reference"
    checked: 2026-12-23
    expect:
      - "Inspect named volume and display its Driver and Scope field"
  - url: https://docs.podman.io/en/v5.4.2/markdown/podman-image-inspect.1.html
    title: "Podman 5.4.2 image inspect reference"
    checked: 2026-12-23
    expect:
      - "Repository digests for the image"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Deploy a reporting tool without changing host libraries
The development team asks the operations group to run a reporting tool on the server without installing its libraries system wide. The container plan must pull an image from a registry, inspect it, run it with a named volume for output, and prove the application inside the container can reach its configuration files. A security review in the same ticket asks what isolation a container does and does not provide compared with a virtual machine, and how images are updated and rolled back. The administrator must produce commands that a reviewer can run, including cleanup of stopped containers and unused images.
:::

## Images, containers, registries and named volumes

### Image layers and runtime isolation

**Images and containers**: An image is a layered, read only template stored in a registry and pulled to the host, while a container is a running instance created from an image with its own writable layer. Rebuilding or repulling an image does not alter running containers until they are recreated. Distinguish pull, create, and run in answers.

**Registries and tags**: A registry stores images by repository and tag, with the tag often named latest by default and specific version tags preferred for reproducible deploys. Pulling latest in production invites surprise changes, while pinning a version makes rollback a matter of rerunning the previous tag. Pin version tags for production containers.

**Runtimes and engines**: Podman runs containers without a central daemon and defaults to rootless operation, while Docker uses a daemon and a broad CLI that many tutorials assume. The container commands for pull, run, ps, logs, and exec are intentionally similar across both tools. Name the runtime present on the host first.

| Task | Podman or Docker form | Purpose |
|---|---|---|
| Pull image | pull with version tag | Fetch layers from registry |
| Run detached | run -d with name and volume | Start managed container |
| See output | logs container | Application stdout and errors |
| Enter container | exec -it container bash | Inspect running filesystem |

### Mounts, networking and registries

**Volumes and mounts**: Bind mounts map a host directory into the container at a chosen path, and named volumes are managed by the runtime for persistent data. Application data that must survive container replacement belongs in a volume or bind mount, not in the writable layer. Place persistent data in volumes.

**Inspection and logs**: docker ps or podman ps shows running containers, logs shows output with follow options, inspect shows configuration and mounts, and exec runs a command inside a running container. Logs answer application questions while inspect answers configuration questions. Use logs for output and inspect for configuration.

**Isolation limits**: Containers share the host kernel and isolate processes, filesystems, and networks through kernel features, while virtual machines emulate hardware and run separate kernels. A container therefore cannot run a different operating system kernel from the host. Do not present containers as full virtual machines.

## Inspect the deployed image and its output volume

Pull a pinned version tag, run the container detached with a named volume mounted at /data, then prove state with ps, read its logs, and inspect the volume path from inside.

```bash
podman pull registry.example.test/reporting/report:1.4.2
podman run -d --name report1 -v reportdata:/data registry.example.test/reporting/report:1.4.2
podman ps
podman logs report1
podman exec report1 ls -l /data
```

The version tag identifies the intended release for this example. Record the approved image digest when exact reproduction and rollback are required. The run command names the container report1, mounts the named volume reportdata at /data so output survives container replacement, and starts detached so the administrator shell is not held by the application. podman ps confirms the container is running and shows its status and ports, while podman logs reveals whether startup errors came from the application or from missing configuration. exec with ls lists the mounted data path from inside the container, proving the volume mapping works rather than merely being declared. Cleanup belongs in the plan as podman stop and rm for the container, with image removal only after confirming no rollback need remains. Docker hosts use the same verbs with the docker CLI, so exam options that swap daemon based and daemonless details should be read carefully. The security note in the ticket should also state that containers share the host kernel, so patching the host kernel matters, images should come from trusted registries, and containers should not run as root inside unless the tool truly requires it. That nuance separates a correct scenario answer from a superficial one that treats containers and virtual machines as interchangeable.

### Inspect the volume without exploring the host data directory

Podman 5.4.2 documents `podman volume inspect` and its output template. Adapt the official example to the report output volume to print the volume driver and scope. The strings in the simulation represent a locally managed named volume. They confirm properties of the Podman volume, while the application's actual read and write access still needs a check from inside the container.

```console
$ podman volume inspect --format '{{.Driver}} {{.Scope}}' reportdata
```

Named volumes belong to the owning engine context. A rootless user can see a different namespace of volumes than a Podman command launched by root. Run every inventory command under the identity that launched `report1`. When the name resolves but the data appears empty, first compare operator identity, volume driver and configured container mount destination. Avoid inspecting a host path guessed from another machine's storage defaults.

An image tag is a convenient reference and can move. Use a digest recorded at approval time when the change must reproduce the selected image content, and keep the previous approved digest with the rollback instructions. Podman's image inspect output includes repository digests. Confirm that the approved repository and platform apply to the target host before selecting a specific digest. These checks do not replace the site's image signature or provenance policy.

For a migration test, create a small report in the approved volume, record its path, and replace the disposable container using the same volume reference. Run the new container under its intended identity and confirm that it can read the prior report and create a new output file. If the application modifies a database schema, an older image can be incompatible with the new state. Test and document that rollback condition separately. Data preservation and image replacement are separate operations, so avoid removing the named volume during routine container cleanup.

```oca-lab
{
  "id": "linuxplus-2-6-report-volume",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Read the driver and scope of the report volume",
  "prompt": "Read-only terminal simulation of a rootless Podman 5.4.2 volume.",
  "promptText": "[learner@report-volume ~]$",
  "hostTitle": "learner@report-volume:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation of a rootless Podman 5.4.2 volume.",
  "commands": {
    "podman volume inspect --format {{.Driver}} {{.Scope}} reportdata": "local local"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Print the driver and scope of reportdata.",
      "hint": "Use the Podman format example above.",
      "accept": [
        "^podman\\s+volume\\s+inspect\\s+\\-\\-format\\s+'\\{\\{\\.Driver\\}\\}\\s+\\{\\{\\.Scope\\}\\}'\\s+reportdata$"
      ]
    }
  ]
}
```

## Mutable tags and misidentified data paths

- **Pulling latest for production.** Pin a version tag so deploys and rollbacks are reproducible.
- **Storing data only in the writable layer.** Recreated containers lose it unless a volume or bind mount is used.
- **Confusing image and container.** Pull and build affect images, run creates containers from them.
- **Claiming kernel independence.** Containers share the host kernel, unlike virtual machines.
- **Leaving stopped containers and images forever.** Cleanup is part of the operational routine.

:::exam-lens Container state and persistent data
Distinguish an image tag, repository digest, running container and managed volume. Test the service and its output separately from container state.
:::

## Verify output survives replacement

- Images and containers: Distinguish pull, create, and run in answers.
- Registries and tags: Pin version tags for production containers.
- Runtimes and engines: Name the runtime present on the host first.
- Volumes and mounts: Place persistent data in volumes.
- Inspection and logs: Use logs for output and inspect for configuration.
