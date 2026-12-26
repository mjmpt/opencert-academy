---
id: kcn-l-fund-4
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-4
lang: en
title: 'Containerization: images, containers, and Pods'
summary: Trace how an image becomes a running container and how container boundaries
  shape a Pod.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/
  title: Containers
  checked: '2026-12-12'
  expect:
  - container images
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images
  checked: '2026-12-12'
  expect:
  - ImagePullBackOff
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
A software company deploys a payment API from a container image built in its CI pipeline. A node replacement triggers a burst of image pulls, and one Pod remains in `ImagePullBackOff`. Another engineer proposes baking configuration secrets into a new image so that every replica starts identically. The incident review needs a clear model of images, containers, registries, and Pod-level configuration before changing the deployment process.
:::

## What you need to know

### An image is a packaged filesystem and metadata

A container image is a read-only template used to create containers. It includes a filesystem and metadata such as its default command and environment settings. Images are stored in registries and identified by a name, optionally with a tag or digest. A tag is a human-friendly reference that can be moved to another image. A digest identifies image content and is useful when a deployment requires a fixed artifact.

Kubernetes asks the node's container runtime to make the image available and create the container. A registry is not the runtime, and the kubelet does not itself execute the application process. In current Kubernetes setups, the kubelet communicates with a CRI-compatible container runtime. This separation helps explain why registry authentication, image download, runtime creation, and application startup are distinct failure points.

Image pull policy controls when Kubernetes asks the runtime to pull an image. `Always` causes a pull check when a container starts, though a runtime can reuse cached layers for unchanged content. `IfNotPresent` uses a local image when available and pulls when absent. `Never` requires the image to already exist locally. The effective default depends in part on the image reference when the Pod is created, so stating a policy explicitly avoids ambiguity in controlled deployments.

Tags such as `latest` are mutable and can make rollbacks or node-to-node behavior hard to reason about. A digest reference pins the content. The choice should reflect the release process: immutable references simplify reproducibility, while moving tags require deliberate controls and clear expectations about pulls and cached content.

### Containers share a Pod network context

A Pod is the smallest deployable unit in Kubernetes and can contain one or more containers. Containers in one Pod share the Pod network identity and can communicate through localhost. They can also share volumes mounted into each container. This makes a sidecar pattern possible, such as an application container and a helper that handles a closely coupled function.

Containers in separate Pods have separate network identities and do not share a filesystem merely because they run on the same node. They communicate through the cluster networking model and should exchange data through an explicit interface, such as a Service or shared storage. Splitting unrelated processes into separate containers in one Pod couples their scheduling and lifecycle. Put containers together when they are one operational unit, not just because the same team owns them.

A container is an isolated process environment, not a lightweight virtual machine with its own kernel. Containers on a node share the host kernel through the runtime's isolation mechanisms. This is why kernel compatibility and host configuration matter, and why containerization does not remove the need for node security updates.

### Configuration should be separate from the image

The image should represent the application artifact. Environment-specific settings can be supplied through Pod configuration, ConfigMaps, or Secrets, according to sensitivity and application needs. A ConfigMap is for non-confidential configuration. A Secret is intended for sensitive values, but its existence does not by itself guarantee that the value is encrypted in every storage path or protected from every authorized reader. Access control and cluster configuration still matter.

A writable container layer is generally ephemeral with the container instance. If data must survive container replacement, use an appropriate volume or external data service. Logs should normally be emitted in a form the platform can collect, rather than relying on an administrator to inspect an unbounded writable layer. Containerization works best when process lifecycle and persistent data are designed separately.

### Runtime errors occur at different stages

An image pull error occurs before the process can start. Common causes include a misspelled image reference, unavailable registry, missing credentials, or an inaccessible network path. `ImagePullBackOff` indicates Kubernetes is retrying after image retrieval failures with delays. It is not evidence that the application process crashed.

A container that starts and exits has crossed the image retrieval stage. Its command, environment, filesystem assumptions, or application behavior may be wrong. `CrashLoopBackOff` describes repeated container failures and restart delays. The state and events in `kubectl describe pod`, together with container logs, help separate these cases. Troubleshooting should follow the lifecycle instead of changing image pull settings at random.

## How it works in practice

A release pipeline publishes a versioned image. The Deployment refers to a digest and receives environment-specific configuration separately. This example uses a Secret reference for a credential, which avoids placing the value in the image manifest. The Secret still needs appropriate access and storage protections.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payment-api
spec:
  replicas: 2
  selector:
    matchLabels:
      app: payment-api
  template:
    metadata:
      labels:
        app: payment-api
    spec:
      containers:
      - name: api
        image: registry.example.net/payments/api@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
        imagePullPolicy: IfNotPresent
        env:
        - name: PAYMENT_MODE
          value: production
        - name: PROVIDER_TOKEN
          valueFrom:
            secretKeyRef:
              name: payment-provider
              key: token
        ports:
        - name: http
          containerPort: 8080
```

When a Pod is stuck, start with `kubectl describe pod <name>` and read the events. An image pull failure directs attention to the exact image reference, registry reachability, and pull credentials. If the image is present and the container exits, inspect `kubectl logs <name> -c api` and the previous instance with `--previous` when it has restarted. These commands answer different questions and should not be treated as interchangeable.

For a private registry, configure an appropriate image pull secret and reference it at the Pod level or through the ServiceAccount. Validate that the secret is in the Pod's namespace and that the image path is correct. Do not copy a production credential into a Dockerfile, image layer, command history, or lesson example. A rebuild does not reliably erase a secret already stored in an image layer.

## Comparison

| Item | Role | What it does not do |
|---|---|---|
| Image | Packaged application filesystem and metadata | It is not a running process |
| Registry | Stores and distributes images | It does not run containers |
| Container runtime | Retrieves and starts containers on a node | It does not schedule Pods across the cluster |
| Pod | Scheduling and network unit containing containers | It is not the same as a single image |
| ConfigMap or Secret | Supplies external configuration or sensitive values | It does not make a poorly protected cluster secure |

### Artifact handling across environments

A sound release pipeline builds an image once, scans and tests that artifact, then promotes the same content between environments. Rebuilding separately for staging and production can produce different bytes even when source control did not change. A digest makes the deployed artifact traceable to the tested image. Keep the source revision, build record, and digest together so an incident responder can identify exactly what ran.

The image should also have a deliberate base-image and update process. Containers share the node kernel, but their user-space filesystem comes from the image. Updating the base image and rebuilding is part of keeping application dependencies current. A running Pod does not automatically replace its image because a registry tag changed. The workload controller must create Pods from the updated specification, and the pull behavior must retrieve the intended content.

Keep configuration ownership clear. Non-secret values can be managed as ConfigMaps and changed through reviewed manifests. Sensitive values need narrower access and an appropriate rotation process. Avoid treating a Secret object as a complete secret-management strategy. A compromised identity with permission to read the object can still retrieve its contents.

:::warning Common pitfalls
- **Putting credentials in an image.** Image layers can persist and be copied. Inject credentials at runtime with appropriate controls.
- **Using a mutable tag for a reproducible release.** Prefer a digest when the exact artifact matters.
- **Treating `ImagePullBackOff` as an application crash.** Check pull events and registry access before inspecting process behavior.
- **Assuming containers in different Pods share localhost or files.** They have separate Pod contexts and need explicit communication or storage.
- **Persisting application state only in the writable layer.** Container replacement can discard that state; use an appropriate volume or service.
:::

:::predict After a scheduled rollout, one replica is Pending and two are Ready. The scheduler event reports that the requested memory cannot fit on any eligible node, while a node has lower observed usage than its allocatable total. Which values explain the discrepancy?
Compare the Pod’s effective memory request with each eligible node’s allocatable memory and already scheduled requests, then check placement constraints. Scheduling uses declared requests and allocatable capacity, not a momentary usage graph. Reduce the request only if measurements and the application owner justify it, or add suitable capacity.
:::

:::exam-lens Exam focus
- Explain the distinction among an image, registry, runtime, container, and Pod.
- Relate image pull policy and image references to artifact availability.
- Separate image retrieval failures from process startup failures.
- Identify when Pod-level shared networking or volumes support a sidecar design.
:::

## Summary

- Images package files and metadata; the runtime turns them into containers.
- A Pod groups containers that share scheduling and network context.
- Image references, pull policies, and registry access affect startup.
- Configuration should be supplied separately from the immutable artifact.
- Pod events and logs reveal which lifecycle stage failed.
