---
id: ckad-l-1.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.1
lang: en
title: Building a reproducible image for a clinic scheduling service
summary: Image build inputs and runtime execution. Apply the pattern to a concrete
  Kubernetes workload and verify its runtime behavior.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A container image represents binary data
- url: https://kubernetes.io/docs/concepts/workloads/pods/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - a group of one or more containers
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
A regional clinic group has a scheduling API that works on a developer laptop but fails after a node replacement. The image was built from an unpinned base and relied on a file left in the build context. The release ticket requires a repeatable image, a smaller runtime surface, and a Kubernetes Pod that can pull the published artifact without inheriting build-time credentials.
:::

## What you need to know

### Build output and the cluster boundary

An image is the packaged filesystem and configuration used to create a container. A container is a running instance of that image with a process and runtime settings. Kubernetes accepts an image reference in a Pod specification and asks the node's container runtime to obtain it. The API server does not compile source or run a Dockerfile as part of Pod creation. Keep these steps distinct when diagnosing a deployment: the pipeline creates the artifact, a registry stores it, and the node pulls it.

The build context is the set of files the builder can access. Running a build from a repository root can expose far more data than the recipe needs. A `.dockerignore` file can exclude local credentials, editor state, test output, and version control data. Review the context rules with the Dockerfile. An ignored file may still enter through another build input, so do not treat one ignore pattern as a complete secret-management strategy.

A recipe uses instructions such as `FROM`, `COPY`, `RUN`, `WORKDIR`, `USER`, `ENTRYPOINT`, and `CMD`. `RUN` executes while building a layer. `ENTRYPOINT` and `CMD` shape the process launched later. This timing difference matters: putting a package installation in `RUN` changes the artifact, while setting an environment value in a Pod changes runtime configuration. A Pod command override can replace the image's process defaults, so inspect it when a container starts with an unexpected process.

### Layers, stages, and repeatability

Each build step contributes filesystem content or metadata. Removing a sensitive file in a later step does not erase its bytes from an earlier layer. Keep secrets out of the context and use the builder's secret-mount facility when a build genuinely needs private input. Avoid storing credentials in `ARG`, `ENV`, labels, or copied configuration. Those values can be exposed through image metadata, build records, or layers.

Multi-stage builds let a builder stage compile or assemble files, then copy selected outputs into a runtime stage. The final image need not contain compilers, package managers, or source trees. This reduces what is shipped and can simplify incident review. It does not automatically make the program secure. Verify that required certificates, data files, and shared libraries are present, and run the final artifact with the intended command before publishing.

Build repeatability depends on inputs beyond application source. A mutable base tag can resolve to a different image on a later build. Dependencies may also move if versions are not constrained. Pin inputs according to the team's release policy and record the source revision, recipe revision, builder details, and resulting artifact digest. A reproducible process means declared inputs are controlled; it is not a promise that every builder produces identical bytes unless the build is designed and checked for that property.

### References, tags, and pull behavior

An image reference usually names a registry, repository, and tag or digest. If the registry is omitted, the runtime applies the default registry rules for its implementation. Use a fully qualified reference in production manifests to avoid ambiguity. Tags help humans identify releases, but a registry may allow a tag to be moved. A digest identifies content by hash, so it is suitable when the rollout must select the tested artifact exactly.

The `imagePullPolicy` field controls when Kubernetes asks the runtime to pull. Kubernetes sets a default when the field is omitted, based on the image reference at object creation. Do not rely on an assumed default when the task requires a particular pull behavior. `Always` causes a registry check when starting a container, although cached layers can still be reused. `IfNotPresent` permits a local image to satisfy the request. `Never` requires the image to exist locally. The policy does not repair bad credentials, a misspelled repository, or a missing manifest.

For a private repository, the node needs an authentication path. A Pod can refer to an `imagePullSecret` in its own namespace, or a service account can provide pull secrets to Pods that use it. The secret must have the expected registry credential data and a reference available to that workload. A developer's successful pull says nothing about node access. Never copy a workstation token into a Dockerfile or commit it with a manifest.

### Pod status as evidence

When a Pod cannot start, inspect its state and events before looking at application logs. A container that has not been created cannot produce its normal process output. Events can distinguish an unknown image, denied access, unavailable registry, and other retrieval problems. `ImagePullBackOff` indicates repeated pull attempts are backing off; it is not a diagnosis by itself. Check the exact reference, namespace, secret attachment, registry route, and node conditions.

After the image is pulled, a different class of failure may appear. A bad command can produce `CrashLoopBackOff`; a failed readiness probe can leave a running process unready. These symptoms belong to later stages than image retrieval. Follow the evidence in order: Pod scheduling, pull event, container state, process logs, then readiness and service routing. This sequence keeps an image problem from being mistaken for an application defect.

### Deployment templates and release records

A Deployment stores a Pod template. Changing its image field changes the desired template, and the controller creates a new ReplicaSet to reconcile the change. The rollout strategy governs replacement behavior. A successful `kubectl apply` only confirms that the API accepted the object. Confirm the rollout and inspect the resulting Pods before closing the ticket.

The clinic pipeline should publish once after build and test, then promote that artifact by digest. Runtime settings such as the clinic endpoint can differ between test and production through configuration resources. The executable and its dependencies remain the same. Record the previous and new digest, manifest revision, rollout result, and relevant Pod events. This makes rollback a selection of a known artifact rather than an attempt to recreate old bytes from a branch.

## How it works in practice

The following manifest is a complete Kubernetes workload shape for a previously published clinic image. Replace the example registry and digest with values returned by the organization's build and registry process. The digest has the required `sha256:` form and 64 hexadecimal characters, but the sample value is deliberately not a deployable artifact. Validate the real digest before applying.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: scheduler
  namespace: clinic
spec:
  replicas: 2
  selector:
    matchLabels:
      app: scheduler
  template:
    metadata:
      labels:
        app: scheduler
    spec:
      containers:
        - name: api
          image: registry.example.org/clinic/scheduler@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
          imagePullPolicy: IfNotPresent
          ports:
            - name: http
              containerPort: 8080
```

Save the object as `scheduler.yaml`. Check that the selected namespace exists and that the image is accessible to its nodes. Apply and observe the controller:

```bash
kubectl apply -f scheduler.yaml
kubectl rollout status deployment/scheduler -n clinic
kubectl get pods -n clinic -l app=scheduler -o wide
kubectl describe pod -n clinic -l app=scheduler
```

If the Pods report a pull failure, read the event text and verify the full reference. For a private registry, confirm that the proper secret exists in `clinic` and that the Pod template or its service account references it. Do not switch to a mutable tag merely to make the error disappear. After containers start, check their readiness and logs. A manifest accepted by the API is only the first checkpoint.

The pipeline should also inspect the final image and test it using the same process shape as the Pod. Compare the source revision, recipe, base image, and final digest in the release record. If staging and production use different configuration, compare those injected values separately from the image identity.

| Choice | What it controls | Use it to answer |
|---|---|---|
| Build recipe | Files and defaults included in the image | How was this artifact assembled? |
| Tag reference | Human-readable registry label | Which release label is convenient to read? |
| Digest reference | Exact image content selected | Is production using the tested bytes? |
| Pull policy | When the runtime consults the registry | May a node use a local copy? |
| Pod event | Observed scheduling or pull outcome | Why has this container not started? |

:::predict The clinic scheduler Deployment has two Pods in `ImagePullBackOff`; the latest Pod event says `unauthorized: authentication required`, while the image reference is the recorded digest and another namespace can pull that same digest. Which evidence should the administrator check first, and what does it rule out?
Check whether the `clinic` namespace has the intended imagePullSecret and whether the Pod or its service account references it. The event indicates a registry authorization failure. The successful pull from another namespace supports that the digest exists, while the recorded reference makes a typo less likely. A namespace-scoped credential is not automatically available to this Pod. Confirm the secret type and repository access, then observe a fresh pull attempt and rollout. Do not change the digest or weaken the pull policy to mask an authorization problem.
:::

:::warning Common pitfalls
- Treating a Kubernetes manifest as a build recipe. Build and publish the image first, then set the Pod template reference.
- Copying the whole repository into the context. Restrict build inputs and exclude local files that are not needed in the artifact.
- Deleting a secret in a later image layer. Keep credentials out of layers from the beginning and use a supported secret mount for build-time access.
- Assuming a mutable release tag identifies immutable bytes. Deploy the recorded digest when exact artifact identity matters.
- Reading application logs while the runtime is still unable to pull the image. Start with Pod events and inspect process output only after container creation.
:::

:::exam-lens Exam focus
- Distinguish image construction from Pod execution and registry retrieval.
- Read a complete image reference and explain the role of tags and digests.
- Select or interpret an image pull policy without confusing it with authorization.
- Diagnose a Pod pull failure from its events and namespace-scoped credentials.
- Verify a Deployment rollout after changing its Pod template.
:::

## Summary

- A pipeline builds and publishes the image; a node runtime retrieves it for a Pod.
- The build context and layers determine which files can enter the artifact.
- A digest identifies image content more precisely than a movable tag.
- Pull policy affects retrieval behavior, while credentials and network access govern whether retrieval succeeds.
- Pod events show retrieval evidence; container logs apply after the process starts.
- A Deployment template change needs rollout verification and a recorded artifact identity.
