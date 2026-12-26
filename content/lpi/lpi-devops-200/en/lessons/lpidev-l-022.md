---
id: lpidev-l-022
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.3
lang: en
title: Build a reproducible OCI image with a Dockerfile
summary: Structure build instructions, control context inputs, and produce a runtime image that contains only required
  files.
origin: ai-draft
sources:
- url: https://docs.docker.com/build/building/multi-stage/
  title: Multi-stage builds (Docker Docs)
  checked: '2026-12-13'
  expect:
  - Each FROM instruction can use a different base
  - selectively copy artifacts from one stage to another
- url: https://docs.docker.com/build/building/best-practices/
  title: Building best practices (Docker Docs)
  checked: '2026-12-13'
  expect:
  - Choose the right base image
  - Use multi-stage builds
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
A regional software company receives a ticket because its API image grew from 90 MB to 1.4 GB after a build-tool update. The runtime team also finds source files and test fixtures inside the deployed image. You need a repeatable Dockerfile that compiles the service, copies only its executable into a runtime stage, and makes the build inputs reviewable.
:::

## What you need to know

### Image, container, and build context

An image is an immutable template assembled from filesystem layers and configuration. A container is a running or stopped instance created from that template. Building an image evaluates a Dockerfile against a build context. The context is the set of files available to the builder, commonly the directory supplied as the final argument to `docker build`. A broad context can send unnecessary source, local credentials, caches, or test data to a remote builder. Keep it narrow and use `.dockerignore` to exclude material the build does not need.

The Dockerfile is a sequence of instructions. `FROM` selects a base and begins a stage. `WORKDIR` sets the working directory for later instructions. `COPY` transfers selected context files into the stage. `RUN` executes a build-time command. `ENV` sets runtime environment defaults in the image configuration. `ARG` supplies a build parameter, but it is not a safe place for secrets because values can be visible in metadata or history. `EXPOSE` documents an intended listening port; it does not publish that port on the host. `CMD` supplies default command arguments, while `ENTRYPOINT` defines the executable that the container starts.

Each instruction contributes to the resulting build graph. Reordering steps can change cache reuse. For example, copying a frequently changed source file before installing stable dependencies can invalidate the dependency step on every source edit. Place stable inputs earlier when that ordering preserves correctness. Caching is an efficiency feature, not a guarantee of trusted output. A clean or isolated build may still be needed to investigate a suspected compromised cache.

### Stages and runtime contents

A multi-stage Dockerfile has more than one `FROM`. Build stages may include compilers, package managers, headers, and test tools. A later stage can copy a selected artifact from a named earlier stage. The final image then omits build tools and intermediate files. Naming stages with `AS` is clearer than referring to them by numeric index, especially when a file changes over time.

The runtime base must provide the libraries and operating-system facilities the application needs. A minimal base can reduce the amount of software present, but a binary built against incompatible libraries may fail at startup. Choose a trusted base maintained for the required runtime, and test the resulting image in the same architecture and runtime conditions expected in production. Smaller is useful when it also remains supportable and compatible.

### OCI names and tags

An image reference can identify a registry, namespace, repository, and tag. For example, `registry.example.net/payments/api:2.4.1` names an image repository and a tag. A tag is a human-readable reference and can be moved to another image. A digest identifies image content by cryptographic hash and is suitable when deployment policy requires an immutable reference. Teams often publish a human-readable release tag and record the digest returned by the registry for deployment evidence.

Registry authentication should use a credential helper or a short-lived access method provided by the organization. Do not copy credentials into a Dockerfile, build argument, source tree, or image label. Restrict who can push release tags, and separate development repositories from production repositories when access policy requires it.

### Scanning and image risk

An image scanner compares operating-system packages and application dependencies with vulnerability data. A result depends on the scanner database, package identification, and the image contents at scan time. A clean scan is not proof that software has no vulnerabilities. Establish severity and exploitability policy, keep the report linked to the exact digest, and rescan when the database or image changes. Scanners complement provenance review, patch management, and least-privilege runtime configuration.

Container isolation shares a host kernel. A container image is not a separate virtual machine boundary. Risk can arise from vulnerable packages, malicious build inputs, overly broad runtime privileges, exposed secrets, or an untrusted base. Build and runtime controls address different stages: a scanner checks known component issues, while runtime policies limit what a process can do if compromised.

## How it works in practice

The service repository contains `cmd/api`, a Go module, and a test suite. The team runs tests in CI, builds a release binary in a builder stage, and copies that binary to a small runtime stage. The example pins the builder major and minor version for repeatability; a real service should also use an approved base-image update process and record the resolved image digest.

```dockerfile
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
```

The first copy includes dependency manifests before application source. When source changes but module files do not, the dependency download step may remain cacheable. `CGO_ENABLED=0` is appropriate only if the application and its dependencies support a static binary. The final base and binary combination must be tested rather than assumed. The runtime stage receives only `/out/api`; it does not inherit the builder stage filesystem.

Create a context policy before building:

```text
.git
.env
*.log
coverage/
tmp/
```

Save those entries in `.dockerignore`. Then build, inspect, and run locally:

```sh
docker build --pull -t registry.example.net/payments/api:2.4.1 .
docker image inspect registry.example.net/payments/api:2.4.1
docker run --rm -p 8080:8080 registry.example.net/payments/api:2.4.1
```

`--pull` asks Docker to attempt to pull a newer version of the referenced base image. It does not by itself pin that base to an immutable digest. The team should review base updates and use digest references where reproducible input identity is required. `docker image inspect` reports image configuration and metadata. A smoke test checks startup and the expected service behavior, but it does not replace unit, integration, or security tests.

After CI signs off on the candidate, authenticate to the registry and publish the selected tag:

```sh
docker login registry.example.net
docker push registry.example.net/payments/api:2.4.1
docker image inspect registry.example.net/payments/api:2.4.1
```

Use an interactive or credential-helper-backed login in an authorized environment. Avoid recording a password in shell history. Capture the pushed digest from the registry or deployment system and attach it to the release record. If the scanner reports a high-severity issue, determine which package and layer introduced it, rebuild from a fixed base or dependency, and scan the resulting digest again. Do not treat retagging an unchanged image as remediation.

| Choice | Use it when | Operational consequence |
|---|---|---|
| Single-stage build | The runtime genuinely needs all installed tools | Larger image and broader package surface |
| Multi-stage build | Build tools are not needed to run the service | Copy only required runtime artifacts |
| Mutable release tag | People need a readable version label | Record the resolved digest for exact identity |
| Digest reference | Deployment must identify exact content | Updating requires an explicit digest change |

### Worked diagnostic: trace an image finding to its content

A scanner reports a critical library issue against `worker:5.7.0`, but the registry has several copies of that tag and the running workload records a digest. Match the finding to the deployed digest before deciding whether the service is affected. If it matches, trace the package to the base image or dependency input, update that input through review, rebuild, test, and scan the resulting digest. Do not treat a non-root setting as a package fix or remove scanner metadata to make the report disappear. If the finding has no available fix, record the digest, exposure assessment, compensating controls, owner, and review date in a narrow exception. The image identity, test result, scan timestamp, and deployment reference should remain linked so the next operator can verify what was accepted.

:::predict A critical finding names `libexample` in tag `worker:5.7.0`, but the deployed workload references a digest and the registry has multiple tag copies. What must be established before choosing a remediation?
Match the report to the exact deployed digest. If affected, trace the component to its build input, update and rebuild through review, then test and rescan the new digest. If no fix exists, document a narrow, owned, time-bound exception rather than suppressing by tag.
:::

:::warning Common pitfalls
- **Sending the whole workstation context.** Exclude credentials, local output, and irrelevant files with `.dockerignore`.
- **Putting a token in `ARG` or `ENV`.** Use a build secret mount when a build step must access a secret, and avoid persisting it in layers.
- **Assuming `EXPOSE` opens a host port.** Publish a port with runtime configuration such as `-p` when required.
- **Using `latest` as a production identity.** Prefer a controlled release tag and capture its digest.
- **Copying a dynamically linked binary into an incompatible minimal base.** Verify required libraries and run the actual artifact in the target environment.
- **Treating a scanner result as a complete security assessment.** Review provenance, update cadence, runtime privilege, and the exact scanned digest.
:::

:::exam-lens Exam focus
- Read Dockerfile instructions and distinguish build-time from runtime effects.
- Explain why `.dockerignore` limits unwanted context files.
- Identify when multi-stage builds reduce final runtime contents.
- Parse registry, repository, and tag components in an OCI image name.
- Describe what an image scanner can and cannot establish.
:::

## Summary

- A Dockerfile describes how an image is built from a context and base image.
- A named build stage can compile software while the final stage contains only runtime files.
- Tags help people refer to releases; digests identify exact content.
- Build credentials must not be baked into layers, arguments, or environment defaults.
- Scanning is one control in a wider image security process.
