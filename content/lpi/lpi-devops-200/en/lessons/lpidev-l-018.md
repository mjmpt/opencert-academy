---
id: lpidev-l-018
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.1
lang: en
title: Connect containers to networks and persistent storage
summary: Choose container networks and mounts according to communication and data lifecycle needs.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: Exam 701 objectives (Linux Professional Institute)
  checked: '2026-12-13'
  expect:
  - Understand Docker networking concepts
- url: https://docs.docker.com/engine/network/
  title: Networking overview (Docker Docs)
  checked: '2026-12-13'
  expect:
  - containers can communicate with each other using container IP addresses or container names
- url: https://docs.docker.com/engine/storage/
  title: Docker storage overview
  checked: '2026-12-13'
  expect:
  - Volumes are persistent storage mechanisms managed by the Docker daemon
- url: https://docs.podman.io/en/latest/markdown/podman-run.1.html
  title: podman-run manual
  checked: '2026-12-13'
  expect:
  - If a volume with that name does not exist, it is created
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
A regional retailer runs a web front end and a small catalog database as separate containers during a migration rehearsal. The front end must reach the database without exposing the database port to office users, and catalog records must remain after the database container is replaced. The team must choose network and storage attachments that match those requirements.
:::

## What you need to know

### Container networks

A network attachment gives a container a path for communication. The default network behavior depends on the engine and operating mode. Docker Engine provides a default bridge on Linux, and operators can create user-defined bridge networks for groups of containers. Containers attached to the same user-defined bridge network can use container names for communication through Docker's embedded DNS behavior. This is more manageable than embedding changing container IP addresses in application settings.

Create a network and attach related containers to it explicitly when the design calls for an isolated application segment:

```sh
docker network create catalog-net
docker run -d --name catalog-db --network catalog-net catalog-db:3.1
docker run -d --name catalog-web --network catalog-net -p 8080:8080 catalog-web:5.0
```

The front end can address the database by its container name on the shared network, using the database's listening port. The exact port and protocol depend on the application image and its configuration. The `-p` option publishes a container port through the host. Publish only the service that needs to be reached from outside the application network. The database does not need a published host port merely because another attached container needs to reach it.

A published port is a path from the host network into a container service. Consider the host interface, firewall rules, and intended clients. Binding to a specific host address can limit exposure compared with publishing broadly, but the surrounding host and network controls still matter. `EXPOSE` metadata in an image documents a port expectation; it does not itself publish that port. Do not confuse an image declaration, an internal network connection, and a host port mapping.

Podman also supports named networks and network selection on containers. Its defaults and networking implementation can vary with rootless versus rootful mode and installed version. Check `podman network ls`, `podman network inspect`, and the applicable manual. Avoid copying a Docker assumption into a Podman deployment without checking how name resolution and port forwarding work in that environment.

### Volumes and bind mounts

A volume is storage managed separately from a container's writable layer. A named volume is useful when application data must persist across container replacement. It can also be attached to a different container during a controlled migration. A bind mount maps a host path into a container and is useful when the operator intentionally needs to expose a particular host directory, such as read-only configuration or a development source tree.

Use a volume for database data where the engine-managed lifecycle is appropriate. Use a bind mount when the host path itself is part of the design. Both require care: a writable mount lets container processes change the mounted data, and an incorrect path can expose more host content than intended. Restrict permissions and mount read-only when the workload only needs to read files. For sensitive data, also consider host access controls, backups, encryption requirements, and ownership mapping.

Container filesystems hide underlying image paths when a mount is attached at the same target. If a volume is mounted over a directory containing files in the image, those image files are obscured while the mount is present. This can make a correctly running image appear to have missing configuration or application files. Inspect the mount destination before diagnosing the image itself.

A named volume can be reused after a container is removed, but persistence does not equal backup. A volume on one host may still be lost with host failure, operator error, or storage failure. Define backup, restore, retention, and migration procedures separately. Before deleting volumes, identify their consumers and confirm the data owner has approved the lifecycle change.

### Network and storage decisions

| Need | Suitable mechanism | Operational check |
| --- | --- | --- |
| Container-to-container service access | Shared user-defined network | Confirm both attachments and service name resolution |
| Access from outside the host | Published port | Restrict intended host interfaces and firewall access |
| Database files across container replacement | Named volume | Verify backup and restore plan |
| Host-managed configuration path | Bind mount, often read-only | Confirm exact source path and permissions |
| Temporary scratch data | Container layer or temporary mount | Confirm that loss on replacement is acceptable |

## How it works in practice

During the rehearsal, create the network and named volume before starting the database. Explicit setup helps distinguish a missing resource from a container startup problem:

```sh
docker network create catalog-net
docker volume create catalog-data
docker run -d --name catalog-db \
  --network catalog-net \
  --mount source=catalog-data,target=/var/lib/catalog \
  catalog-db:3.1
```

The target path shown is an example and must match the database image's documented data directory. Start the front end on the same network and publish only its application port:

```sh
docker run -d --name catalog-web \
  --network catalog-net \
  -p 127.0.0.1:8080:8080 \
  catalog-web:5.0
```

This binds the example host port to loopback for a local rehearsal. Production access may require a reverse proxy or a different interface binding under the organization's network design. Test from the intended client location. A successful request from the host alone does not establish that the service is appropriately reachable from a remote segment.

Inspect attachments before troubleshooting connectivity or data:

```sh
docker network inspect catalog-net
docker volume inspect catalog-data
docker inspect catalog-db
```

If the web container cannot resolve the database name, verify that both containers are on the intended user-defined network and that the application uses the correct database port. If data appears absent after replacement, verify that the replacement mounted `catalog-data` at the correct target. Do not initialize a new empty volume over the old data without confirming the source and recovery plan.

Podman can use named volumes with `-v catalog-data:/var/lib/catalog` or structured `--mount` syntax, subject to the installed version's options. On SELinux systems, access labels and mount options may affect whether a container can read or write a bind mount. Diagnose an access denial by checking labels and the relevant Podman documentation rather than broadly disabling host security controls. For shared directory access, select the appropriate labeling behavior based on whether one or multiple containers need access.

### Worked diagnostic: separate name resolution from data persistence

The web container reports that it cannot resolve `catalog-db`, while `docker network inspect` shows the database attached to `catalog-net` and the web container attached only to the default network. The database does not need a published host port to serve its peer container. Attach or recreate the web service according to the reviewed deployment definition so both containers share the intended user-defined network, then test name resolution and the application connection. In a separate replacement test, if records appear absent, inspect the replacement container's mount source and target before initializing data. A named volume can persist beyond a container, but only when the replacement mounts the correct volume at the documented database path. Keep backup and recovery checks separate from this connectivity test.

```oca-lab
{
  "id": "lpidev-l-018-network-storage",
  "type": "branch",
  "title": "Separate container connectivity from data persistence",
  "prompt": "Diagnose the network path, then verify the data mount independently.",
  "start": "network",
  "nodes": {
    "network": {
      "prompt": "The web container cannot resolve `catalog-db`. Inspect shows the database on `catalog-net`, while the web container is on the default network. What should be changed?",
      "choices": [
        {
          "label": "Publish the database port to every host interface so the web container can find it.",
          "verdict": "avoid",
          "outcome": "Keep the database internal while correcting network membership",
          "explain": "The web container is on a different network. Publishing the database port would add host exposure without attaching the web peer to `catalog-net`."
        },
        {
          "label": "Attach or recreate the web container through the reviewed definition so both containers share `catalog-net`, then test the service name.",
          "next": "storage",
          "verdict": "best",
          "outcome": "Attach the web peer to the database network",
          "explain": "Both containers need the intended shared network for the database name to resolve. Recreate or attach through the reviewed definition, then test the internal path."
        }
      ]
    },
    "storage": {
      "prompt": "After replacing the database container, records appear absent. The old named volume still exists. What should be checked before initializing a database?",
      "choices": [
        {
          "label": "Inspect the replacement's mount source and target and confirm it uses the intended existing volume and image data path.",
          "verdict": "best",
          "outcome": "Reattach the existing volume at the database data path",
          "explain": "The volume still exists, so inspect the replacement's source and target before initialization. The image's documented data path determines where the existing records must be mounted."
        },
        {
          "label": "Delete the old volume and create a fresh one so the replacement starts cleanly.",
          "verdict": "avoid",
          "outcome": "Preserve the old catalog volume until recovery is verified",
          "explain": "Deleting the volume could remove the only copy of the records. Confirm ownership and backup or restore evidence before considering destructive cleanup."
        }
      ]
    }
  },
  "trademark": "Illustrative, simulated container network and storage exercise."
}
```

:::predict `catalog-db` is running and attached to `catalog-net`, but `catalog-web` is attached only to the default network and cannot resolve the database name. Should the operator publish the database port to the host?
Not for this evidence. Put both containers on the intended shared network using the reviewed definition, then test the service name and database connection. Host port publication is a separate exposure decision. For persistent data, verify the named volume and mount target independently.
:::

:::warning Common pitfalls
- **Publishing every service port.** Publish only the service requiring host access.
- **Using container IP addresses as long-lived configuration.** Prefer service names on a user-defined network where supported.
- **Assuming `EXPOSE` opens a host port.** Configure an explicit publish mapping when host access is required.
- **Keeping database files only in the writable container layer.** Use a persistent mount with a backup plan.
- **Mounting over an image directory without checking its contents.** The mount can obscure files already present in the image.
- **Removing a named volume as ordinary cleanup.** Verify ownership, consumers, and recovery evidence first.
:::

:::exam-lens Exam focus
- Select a network attachment for communication among related containers.
- Distinguish internal communication from publishing a host port.
- Choose between named volumes and bind mounts from the data ownership requirement.
- Explain why persistent storage still needs backup and recovery controls.
- Identify mount path and access-label issues during container troubleshooting.
:::

## Summary

- Networks define communication paths; published ports expose selected container ports through a host.
- A shared user-defined network supports service communication without publishing every service.
- Named volumes can outlive containers and support persistent application data.
- Bind mounts expose specific host paths and require careful access controls.
- Persistence is not a substitute for backup, restore, or data-retention procedures.
