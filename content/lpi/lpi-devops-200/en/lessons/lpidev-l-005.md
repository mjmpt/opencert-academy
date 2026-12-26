---
exam: lpi-devops-200
lang: en
id: lpidev-l-005
objective_ids:
- lpi-devops-200-701.2
level: Professional
title: Match cloud platform capabilities to workloads
summary: Map common cloud platform capabilities to open source building blocks and design a service architecture
  with clear state, network, and scaling boundaries.
audience: Linux administrators and developers designing deployable services.
goal: Choose platform components for compute, storage, networking, and orchestration while accounting for the work
  required to operate each one.
scenario: A media company must move a thumbnail service out of a single VM before a seasonal traffic increase. Images
  must survive worker replacement, and the deployment must scale without exposing its storage publicly.
topics:
- Cloud compute, storage, and network primitives
- Kubernetes and other open source counterparts
- Stateless workers and persistent data
origin: ai-draft
status: draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: DevOps Tools Engineer Exam 701 Objectives (LPI)
  checked: '2026-12-13'
  expect:
  - Standard Components and Platforms
  - cloud services
- url: https://kubernetes.io/docs/tutorials/
  title: Kubernetes Tutorials
  checked: '2026-12-13'
  expect:
  - Learn Kubernetes Basics
  - Kubernetes
- url: https://docs.docker.com/learn/paths/get-started-with-docker-containers/
  title: Get started with Docker containers
  checked: '2026-12-13'
  expect:
  - containers
  - volumes
exam_version: 2.0 (objectives 2.0.0)
---

:::brief Scenario
A media company receives uploaded product photos in bursts. A single Linux VM stores the files on its local disk and generates thumbnails in a background process. During the last campaign, the disk filled and the VM was replaced. The replacement restored the application but not the latest images.

The redesign separates request handling, durable object storage, and background compute. The team must understand the cloud building blocks and their open source counterparts. It also needs to keep the image store private while allowing workers to retrieve only the objects they need.
:::

## What you need to know

### Compute is a place to run work

A virtual machine provides a general operating system boundary. The team selects an image, configures the operating system, installs software, and manages much of the lifecycle. A container packages an application and its runtime dependencies into an image. A container runtime starts that image as an isolated process. Containers improve repeatability, but still depend on host capacity and suitable isolation.

A managed container platform or Kubernetes adds scheduling and desired-state control. The operator describes a workload and the platform attempts to maintain it. Kubernetes can replace failed Pods and distribute replicas according to workload settings. It does not decide whether the application is logically safe to retry, nor does it provide durable application data simply because the Pod restarts.

Serverless functions are another compute model. They run code in response to events or requests without the team managing a conventional server fleet. The event source, execution limits, identity, network access, and retry behavior still need configuration. An event-driven service should be idempotent or otherwise protect against duplicate delivery where the platform can retry work.

### Storage types solve different problems

Block storage presents a device that an operating system can format and mount. It suits filesystems and database volumes that expect block access. Object storage holds objects addressed through an API, usually with metadata and keys rather than a mounted POSIX filesystem. It suits uploads, backups, and static assets that can be retrieved through API operations.

A network file service exposes shared files through a filesystem protocol. It can help when applications require shared file semantics, but it introduces network availability and permissions considerations. A database stores structured records and supports query and transaction behavior. It is not interchangeable with object storage just because both can persist bytes.

The open source ecosystem provides components and protocols for similar needs. A team can run a distributed object store, a network filesystem, or a database itself. Those components still require durable disks, capacity planning, upgrades, credential management, monitoring, and recovery. The component name alone does not provide the cloud service's operational envelope.

### Networking defines reachability

Cloud networks commonly provide private address ranges, routing, firewall rules, load balancing, and name resolution. The team must identify which callers need each endpoint. A worker that fetches image objects should receive a narrow identity and network path. It should not receive administrative access to the entire account or storage namespace.

Open source alternatives such as Kubernetes Services and ingress controllers provide discovery and traffic routing inside a cluster. A Service gives a stable way to reach a changing set of Pods. An ingress or gateway can route external requests based on host or path rules. Correctness still depends on network policies, firewall configuration, TLS termination, and identity controls around the cluster.

### Separate durable state from replaceable workers

A stateless worker can be terminated and recreated without losing business data. It receives a job, reads an input object, writes a derived object, and reports completion. Its local filesystem is scratch space. Durable results belong in a storage service or database whose lifecycle is managed independently from the worker.

This separation makes horizontal scaling safer. If the queue grows, the team can add workers. If a node fails, another worker can process a job. The design must still prevent conflicting writes, handle partial failure, and retain enough metadata to know whether a job completed. A generated thumbnail should use a deterministic key or an explicit version record so retries do not create ambiguous results.

## How it works in practice

The architect draws the request path and labels each persistence boundary. A user sends an upload to an API. The API authorizes the upload and writes the source image to a private object bucket. It sends a queue message containing the object key and requested output dimensions. Workers consume queue messages and write thumbnails back to a derived prefix. A metadata database records status and the object keys. A content delivery layer serves approved outputs without granting public listing access to the source bucket.

The team deploys workers as a container image. Configuration such as queue address and bucket name comes from environment-specific configuration, while credentials come from a workload identity or secret mechanism. The image contains no cloud access key. A Kubernetes Deployment can declare replicas and resource requests. The worker process handles a termination signal, stops accepting new work, and acknowledges or releases an unfinished message according to the queue's documented semantics.

Before enabling autoscaling, the team chooses a measurable signal, such as queue depth or processing latency. CPU alone may not represent backlog if workers spend time waiting on network I/O. It sets a maximum replica count to protect downstream storage and database capacity. It then tests a backlog burst and verifies that retries do not duplicate or corrupt results.

For local development, the team can run the API, worker, and supporting open source services in containers. A compose file can describe multiple services and local volumes. The local setup is useful for repeatable integration checks, but it is not automatically equivalent to the production cloud network, identity system, object storage consistency behavior, or failure model. The deployment checklist records those differences.

A production test removes a worker Pod while it is processing a large image. The queue redelivers the unfinished task or the worker completes it safely before exit. A second test removes a node and confirms that the image objects remain available because they were not stored in the container's writable layer. Finally, the team restores the metadata database and retrieves a known source and derived object.

| Capability | Cloud platform example | Open source or portable counterpart | Operational boundary to check |
|---|---|---|---|
| General compute | Virtual machine service | KVM-based virtualization | Host patching, capacity, image lifecycle |
| Container scheduling | Managed Kubernetes service | Kubernetes distribution | Cluster upgrades, networking, identity |
| Durable object data | Object storage API | S3-compatible object store | Disk durability, replication, restore, permissions |
| Shared files | Managed network file service | NFS server or distributed filesystem | Availability, locking, permissions, backup |
| Message delivery | Managed queue | RabbitMQ or another queue service | Persistence, delivery guarantees, retry policy |


### Worked diagnostic: replacement workers cannot mount persistent data

After a worker pool replacement, new instances start but the application reports missing uploaded documents. Pod events show that the volume claim is pending in one namespace, while an older instance still has the expected mount. The application log alone could suggest a missing file, but the scheduler and claim state point to a storage attachment or provisioning path. First establish whether the claim is bound and which volume is attached before writing replacement data.

Record the namespace, workload revision, claim name, volume status, scheduling events, storage class, and mount result. Compare the affected workload with a healthy instance without copying or exposing user files. Check whether the workload's claim template or access mode changed and whether the storage class supports the expected topology. If the claim is bound but the mount fails, inspect node and volume attachment events. If it is unbound, inspect provisioning events and capacity. Do not delete a claim as a retry; deletion may remove the durable data depending on the storage policy.

When service returns, verify that the replacement can read known test records and that a controlled write persists through a restart. Confirm the backup and restore path independently. A running process is not proof of durable storage, and a mounted volume is not proof that the application is using the intended data.
:::predict Evidence: the replacement worker has no documents, its claim is Pending, and an older instance still has a mount. What evidence should be collected before changing storage resources?
Record the claim, workload, storage class, scheduling and provisioning events, and volume state. Check binding, topology, and access mode first. Do not delete the claim until its data-retention behavior is understood.
:::

:::warning Common pitfalls
- Saving important output in a container's writable layer. Put durable data in an independently managed service.
- Treating object storage as a mounted filesystem. Check the API and consistency behavior expected by the application.
- Scaling workers on CPU when queue backlog is the actual service risk. Choose a signal tied to work completion.
- Giving a worker broad cloud credentials for convenience. Scope identity to the required queue and object prefixes.
- Assuming a local multi-container setup reproduces production identity, network, and failure behavior.
- Calling a self-hosted object store equivalent to a managed service without planning disks, replication, upgrades, and restore operations.
:::

:::exam-lens Exam focus
- Match compute, block, file, object, database, and queue capabilities to their common workloads.
- Explain how containers and Kubernetes provide repeatable packaging and desired-state scheduling.
- Distinguish application state from replaceable compute instances and Pods.
- Recognize that an open source counterpart requires an operating model for the infrastructure beneath it.
- Evaluate network exposure and identity as part of the service architecture.
:::

## Summary

- Select a storage interface based on application access patterns, not just the need to retain bytes.
- Keep durable data outside replaceable containers and workers.
- Use scheduling and queue signals to scale work while protecting dependencies.
- Treat local development stacks as useful approximations with known production differences.
- Map each managed service to its remaining customer duties and recovery plan.
