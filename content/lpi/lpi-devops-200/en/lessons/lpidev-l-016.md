---
id: lpidev-l-016
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.1
lang: en
title: Images, registries, and the container runtime
summary: Trace how an image becomes a running container and keep image selection repeatable.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: Exam 701 objectives (Linux Professional Institute)
  checked: '2026-12-13'
  expect:
  - Understand the Docker and Podman architecture
- url: https://docs.docker.com/engine/
  title: Docker Engine overview
  checked: '2026-12-13'
  expect:
  - The daemon creates and manages Docker objects
- url: https://docs.docker.com/engine/containers/run/
  title: Running containers (Docker Docs)
  checked: '2026-12-13'
  expect:
  - The image reference is the name and version of the image.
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
A small software company is moving its nightly report service from a hand-maintained virtual machine to containers. The operations ticket asks why two hosts started different application versions even though both run a container named `report`. The team needs to distinguish the image, the container instance, and the runtime that creates and manages it, then make the deployment reproducible.
:::

## What you need to know

### Engine, image, and container

Docker Engine provides the machinery for building and running containers. Its daemon manages objects such as images, containers, networks, and volumes. The Docker CLI sends commands to that engine. Podman exposes many familiar container operations through its own command line and can run containers without a long-running central daemon. Similar command names do not make every implementation detail identical, so consult the relevant product documentation when behavior matters.

An image is a packaged, read-only template used to create containers. It contains a filesystem assembled from layers and metadata such as the default command, environment, and working directory. A container is a runtime instance created from an image. It has a writable layer associated with that instance, plus its process and runtime configuration. Two containers can be created from the same image and have different names, port mappings, environment values, mounts, or network attachments.

The name `report` identifies a container to an operator. It does not identify the exact image contents. A mutable tag such as `reports:stable` is a convenient label, but a publisher can move that tag to a different image. If one host pulls before a tag update and another afterward, they may run different content while their configuration looks identical. Use controlled tags and, for deployments requiring immutable selection, record a digest. A digest identifies image content; a tag is a human-readable reference that can be reassigned.

### Registries and trust

A registry stores and distributes images. An image reference commonly includes a registry host, repository path, and tag. For example, `registry.example.net/ops/report:2.4.1` separates the publishing authority, project path, and version label. Keeping these fields visible in a deployment review makes it easier to catch an accidental public image or an unexpected repository before launch. `docker pull` retrieves an image, while `docker image ls` lists locally available images. Before using a third-party image, establish who publishes it, whether the registry and repository are expected, and how the organization verifies provenance. A successful pull proves that the client obtained content. It does not prove that the content is appropriate for production.

Keep credentials out of shell history, Dockerfiles, source control, and image layers. Authenticate using the supported client login flow and an appropriate credential helper or short-lived credential mechanism. Do not copy a developer's personal registry configuration to a shared server. Access should follow the least privilege needed to pull or publish the intended repository.

A Dockerfile is a text recipe for building an image. The build context is the set of files made available to the builder. Keep it narrow and use `.dockerignore` to exclude local caches, credentials, test output, and unrelated files. The context matters because an excluded file cannot be copied into an image, while an accidentally included secret can persist in an image layer even after a later deletion instruction. Image construction and image operation are related, but a runtime operator still needs to know what image reference is being launched.

### Container identity and runtime configuration

At creation, the operator selects an image and can supply runtime options. These may include a container name, environment values, published ports, a network, mounts, a restart policy, and a command override. The image provides defaults; command-line settings can alter selected runtime behavior. Record the chosen settings in a deployment file or managed command rather than relying on a remembered terminal invocation.

A container's writable layer is useful for transient runtime changes, but it is not a safe place for application records that must survive replacement. Removing and recreating a container can discard that layer. Use a volume or bind mount for data with a separate lifecycle. Keep the distinction clear during incident response: a rebuilt image replaces application software, while a data volume should be handled according to its retention and backup plan.

## How it works in practice

The report team selects an organization-owned image repository and checks the exact reference before rollout. These commands illustrate inspection without launching an application:

```sh
docker pull registry.example.net/ops/report:2.4.1
docker image ls --digests registry.example.net/ops/report
docker image inspect registry.example.net/ops/report:2.4.1
```

The example hostname is illustrative. In production, use the approved registry. Compare the selected reference, digest, labels, and entrypoint with the change record. To start a named instance for a controlled test, pass options explicitly:

```sh
docker run --name report-test \
  --env REPORT_MODE=preview \
  registry.example.net/ops/report:2.4.1
```

The process may exit after generating its report. `docker ps -a` then shows the stopped container, and `docker logs report-test` displays its standard output and error. The container still exists until removed. That makes its configuration and exit status inspectable. A new `docker run` creates another container; it is not a restart of the stopped object. Use `docker start report-test` when the intent is to start that existing container with its original configuration.

For Podman, use the corresponding local image and container commands, such as `podman pull`, `podman image ls`, `podman run`, and `podman ps -a`. Confirm options against the installed Podman version and its manual pages. Avoid assuming that a flag has the same defaults under rootless and rootful operation. An administrator should check execution identity and storage location as well as the visible command.

### Image and instance comparison

| Item | Image | Container |
| --- | --- | --- |
| Role | Read-only template for creation | Running or stopped instance of a template |
| Typical identity | Repository plus tag or digest | Name or container ID |
| Main change path | Pull or build a replacement image | Recreate with chosen runtime settings |
| Persistent records | Image layers are not application data storage | Writable layer is tied to container lifecycle |

### Worked diagnostic: verify the artifact before launching it

The release record names `registry.example.net/ops/report:2.4.1`, but the image list shows a digest that differs from the approved digest. The tag is a readable reference and may not identify immutable content. Do not start the candidate based on its tag alone. Inspect the local image's digest, labels, and entrypoint, then compare the resolved artifact with the approved registry record and source revision. If the identity does not match, pause the test and ask the release owner to reconcile the artifact record. Only after the exact image is confirmed should the operator create a named test container with reviewed settings. This isolates an artifact-selection problem from a runtime configuration or application failure.

:::predict The approved record for `report:2.4.1` contains one digest, but `docker image ls --digests` shows another for that tag. Is the tag enough to proceed with a test launch?
No. Inspect the image reference and digest and compare them with the approved release record. Resolve the mismatch with the release owner before launch. The tag alone does not establish that the local image is the approved content.
:::

:::warning Common pitfalls
- **Using a mutable tag as proof of identical content.** Record a digest or enforce a controlled promotion process.
- **Treating a container name as its software version.** Inspect the image reference and digest attached to that container.
- **Assuming a stopped container disappeared.** Check all containers with `ps -a` before creating another instance.
- **Putting credentials in a Dockerfile.** Supply credentials through approved runtime or build secret mechanisms.
- **Sending an unnecessarily large build context.** Exclude local files and secrets with a reviewed `.dockerignore`.
:::

:::exam-lens Exam focus
- Distinguish an image from a container created from that image.
- Explain how a registry is used to retrieve and share images.
- Recognize why a tag may not be a stable content identifier.
- Identify runtime settings that belong to a container instance.
:::

## Summary

- The engine manages runtime objects, while the CLI requests operations.
- An image is a template; a container is one instance with runtime settings.
- A registry provides image distribution, not an automatic trust decision.
- Digests support precise content identification when tags can move.
- Container writable layers should not hold data that must outlive the instance.
