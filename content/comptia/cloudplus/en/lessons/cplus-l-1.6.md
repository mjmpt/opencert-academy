---
id: cplus-l-1.6
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.6]
lang: en
title: "Containers, orchestration and where container state lives"
summary: "Separates a stand-alone container from an orchestrated workload, shows how port mapping and volumes decide what a container can keep, and explains what an image registry supplies."
origin: ai-draft
sources:
  - url: https://docs.docker.com/get-started/docker-overview/
    title: "Docker overview (Docker Docs)"
    checked: 2027-01-02
    expect:
      - "what a container is, what an image is"
      - "where images come from"
  - url: https://docs.docker.com/engine/network/port-publishing/
    title: "Port publishing and mapping (Docker Docs)"
    checked: 2027-01-02
    expect:
      - "publishing container ports is insecure by default"
      - "only the docker host can access the published container port"
      - "map port 8080 on the docker host to tcp port 80"
  - url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "persistentvolume types are implemented as plugins"
      - "each pv contains a spec and status"
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "a deployment provides declarative updates for pods and replicasets"
      - "gradually scale down the old replicasets and scale up the new one"
  - url: https://docs.docker.com/registry/
    title: "Docker Registry (Docker Docs)"
    checked: 2027-01-02
    expect:
      - "served as the open-source implementation"
      - "automatically analyzed images pushed to acr registries"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Northport Newsroom photo loss

Northport Newsroom moved its editorial content system into containers last quarter. The build is reproducible, the staging stack starts in seconds, and the team is pleased until a restart drops every photo uploaded since the previous release. The photos were written inside the running container, not into a mounted volume, and the next release replaced that container. Meanwhile the platform lead wants the three site processes moved under an orchestrator before election coverage. Two questions are on the table: where should uploaded files live, and what does an orchestrator add that a single docker run command does not?

:::

## One process, one filesystem, one writable layer

A container is an ordinary process with its own view of the system: its own filesystem, its own process list, its own network interfaces and hostname, and optional limits on memory and CPU. It does not boot an operating system. Every container on a host shares that host's kernel, which is why it starts in about a second, and why a single machine can hold many of them. A virtual machine is the other trade: it carries a guest operating system and its own kernel, isolates more strongly, and costs more to start and to patch.

An image is the read-only package a container starts from: operating system files, runtime, dependencies, code, and the command to run. Images are immutable and built from layers. When a container starts, it reuses those layers and adds a thin writable layer on top. Everything the process writes lands in that layer. Delete the container and the layer goes with it. That single fact explains the newsroom's lost photos, and it is the first thing to check when a workload loses data on restart.

## Port mapping decides how the container is reached

Each container has its own network namespace, so a web server listening on port 80 inside the container is not reachable on port 80 of the host by default. Port mapping publishes one host port to one container port. The host forwards connections it receives on the published port to the container port.

Each row describes a different boundary. `127.0.0.1:8080:80` binds the published host port to the IPv4 loopback interface, so a remote host cannot reach it through that binding. By contrast, `8080:80` publishes on all host addresses by default and can expose the service beyond the host. A firewall may still block or allow packets, but it does not change which host address Docker bound. Binding to loopback is not a substitute for checking firewall rules, cloud security groups, or any separate proxy.

Use the local simulation to compare the safe bind with the broader publish. It does not start Docker or change a host firewall.

```oca-lab
{
  "id": "cloudplus-l16-docker-loopback",
  "type": "terminal",
  "title": "Publish a container port only to the local host",
  "prompt": "A developer needs local browser access to the container's port 80 on host port 8080. Publish the port only on IPv4 loopback.",
  "trademark": "Local simulated Docker command based on Docker documentation. Docker is a trademark of Docker, Inc. OpenCert Academy is not affiliated with or endorsed by Docker, Inc.",
  "promptText": "docker$",
  "hostTitle": "Simulated Docker shell",
  "inputLabel": "Command",
  "placeholder": "Enter the docker run command",
  "welcome": "Simulated shell only. No container is started and no host firewall is changed.",
  "envBadge": "Local simulation",
  "tasks": [
    {
      "id": "bind-loopback",
      "prompt": "Run nginx with host port 8080 bound only to 127.0.0.1 and mapped to container port 80.",
      "hint": "docker run --rm --name site -p 127.0.0.1:8080:80 nginx:stable",
      "accept": ["^docker run --rm --name site -p 127\\.0\\.0\\.1:8080:80 nginx:stable$"],
      "output": "SIMULATED: site listens on container port 80. Docker publishes host 127.0.0.1:8080 to that port. Remote interfaces are not bound.",
      "success": "The command binds the host side to IPv4 loopback. This limits reachability through this published port, but does not replace checking other firewall and proxy paths.",
      "diagnostics": [
        {
          "match": "^docker run --rm --name site -p 8080:80 nginx:stable$",
          "why": "Without a host IP, Docker publishes on all host addresses by default. Bind 127.0.0.1 explicitly for host-only access."
        }
      ]
    }
  ]
}
```

The simulation does not establish that a real firewall is correctly configured. It teaches the Docker binding only. Verify the actual host's publish settings and packet filters before exposing a service.

Read the pair left to right: host port first, container port second. The common mistake is to reverse them, or to map 8080:8080 when the image listens on 80. In an orchestrator the same idea appears as containerPort in the pod spec plus a Service that gives the pod a stable address. A Service gets its own cluster IP and DNS name, so other pods call a name instead of an address.

| Traffic source | Port mapping | What changes |
|---|---|---|
| Same host, testing | `127.0.0.1:8080:80` | Published port binds to IPv4 loopback |
| All host interfaces | `8080:80` | Can be reachable beyond the host, subject to network filters |
| Host port already in use | `127.0.0.1:8081:80` | The container port stays 80 |
| Orchestrator Service | containerPort 80 | Callers use the Service name |

## Ephemeral by default, persistent on purpose

Container storage falls into two camps. The writable layer is ephemeral: it belongs to one container instance and disappears when that instance is replaced. Anything that must outlive a restart, a reschedule, or a redeploy belongs in a volume.

Docker gives two ways to put data outside the container: a named volume that Docker manages, and a bind mount that maps a host path into the container. Kubernetes goes further with two API objects. A PersistentVolume represents storage in the cluster with a lifecycle of its own, independent of any pod that uses it. A PersistentVolumeClaim is a request for storage with a size and an access mode; the control plane binds the claim to a matching volume one to one.

That binding has consequences worth knowing. A claim stays unbound until a volume that satisfies it exists, so a cluster holding only 50Gi volumes will not satisfy a claim for 100Gi. Access modes matter as much as size: ReadWriteOnce permits read-write mounting by one node and can be used by multiple pods on that node; ReadOnlyMany and ReadWriteMany describe multi-node modes when the storage supports them; ReadWriteOncePod restricts mounting to one pod. Access modes primarily define matching and mount constraints, not a universal guarantee of concurrent write safety. A team that treats a claim as disposable can lose a database when its reclaim policy deletes the backing storage.

| Storage option | Survives container restart | Survives pod replacement | Typical content |
|---|---|---|---|
| Container writable layer | No | No | Temporary files, caches |
| Named volume or bind mount | Yes | Yes on the same host | Uploads, local state |
| PersistentVolume and claim | Yes | Yes, follows the claim | Databases, shared records |

## What an orchestrator adds to a stand-alone container

A stand-alone container is managed by hand: one docker run per instance, a script to restart it, and a person to notice when it died. That is acceptable for a build agent or a single internal tool. It stops being acceptable when several copies must run, when a release must not drop requests, and when a host failure must not take the service down.

Kubernetes describes the desired state in a Deployment. The Deployment owns ReplicaSets, the ReplicaSets own pods, and a controller moves the real state toward the declared one. A rolling update replaces pods gradually. The new ReplicaSet scales up while the old one scales down. Whether the service keeps answering depends on readiness checks, available capacity, and rollout settings such as maxUnavailable. The old ReplicaSet stays in the history, which can make rollback a revision change rather than a rebuild.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  labels: { tier: web }
  name: site
spec:
  replicas: 3
  selector:
    matchLabels: { app: site }
  template:
    metadata:
      labels: { app: site }
    spec:
      containers:
        - name: site
          image: registry.example.net/newsroom/site:2027.01
          ports:
            - containerPort: 80
          volumeMounts:
            - name: uploads
              mountPath: /var/lib/site
      volumes:
        - name: uploads
          persistentVolumeClaim:
            claimName: site-uploads
```

Three replicas here means three pods, each with its own writable layer. This example does not specify the claim's access mode or storage implementation. One shared claim can be mounted by multiple pods only when the volume's mode and driver support the placement. ReadWriteOnce allows multiple pods on the same node, not arbitrary multi-node mounting. If replicas can land on different nodes, use storage with a supported shared access mode or give each pod its own claim, for example through a StatefulSet. The Deployment itself does not make an application stateless or choose durable storage.

## Registries, repositories and tags

Images have to live somewhere a cluster can pull from. A registry is that service. A repository is a named group of images held in a registry, usually for a single application. A tag names one image in a repository, typically a version. A digest is a content hash that always means exactly those bytes, while a tag may later point at a different build.

The full name registry.example.net/newsroom/site:2027.01 carries all four parts: registry, namespace, repository, tag. Leave the registry out and the client uses its default, Docker Hub. Leave the tag out and the client uses latest, which is convenient in a demo and dangerous in production, because the next pull may return a different image. Pin a digest in production manifests if a rebuild under the same tag would be a problem.

| Part | Example | Purpose |
|---|---|---|
| Registry | registry.example.net | Stores images, controls who may pull |
| Namespace | newsroom | Groups repositories for a team |
| Repository | site | Holds versions of one application |
| Tag | 2027.01 | Names a version inside the repository |
| Digest | sha256:55fb... | Identifies exact content |

Registries differ in who may pull. A public repository is open to anyone; a private one requires an account or token with access. Cloud registries add scanning and lifecycle features on top. The open-source registry implementation now lives with the CNCF as Distribution, and Docker's registry page records that its native ECR and ACR scanning integrations retired on September 1, 2026. Whatever the registry, two controls matter: authentication for pull and push, and a retention rule that removes old tags before the storage bill grows.

:::exam-lens Ephemeral layer versus persistent volume

Objective 1.6 separates what a container can keep from what it cannot. Apply one rule: data written to the container's writable layer dies with that container, so any requirement to survive a restart, a reschedule or a redeploy means a volume or a claim. The common wrong turn is treating a container like a small virtual machine and expecting its disk to persist. A second wrong turn is assuming an orchestrator makes storage durable by itself: a Deployment schedules pods, while a PersistentVolumeClaim supplies storage and a reclaim policy decides what happens after deletion. If an option says a replaced pod keeps its files, reject it unless a volume is named.

:::

:::warning The tag that moved under you

A team pins site:latest in production and rebuilds the image every night. One morning two pods run different code from the same tag, because each node pulled at a different time. Nothing in the manifest changed, which makes the incident hard to see. Pin a version tag or, better, a digest, and let a pipeline promote a new digest through staging.

:::
