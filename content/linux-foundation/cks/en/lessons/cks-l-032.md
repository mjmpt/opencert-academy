---
id: cks-l-032
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-5.1
lang: en
title: Building a smaller runtime image
summary: Remove build tools and unused files from the shipped container image while retaining runtime
  requirements.
origin: ai-draft
sources:
- url: https://docs.docker.com/build/building/multi-stage/
  title: Multi-stage builds (Docker Docs)
  checked: '2026-12-13'
  expect:
  - leaving behind everything you don't want in the final image
  - You can selectively copy artifacts from one stage to another
- url: https://docs.cloud.google.com/service-mesh/docs/enable-optional-features-in-cluster
  title: Distroless and debug image options (Google Cloud)
  checked: '2026-12-13'
  expect:
  - you may override the imageType by using the following pod annotation
  - the image type of a deployment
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
A software company reviews a payment API image after a vulnerability assessment finds compilers, package managers, test fixtures, and unused utilities in the production container. The service needs only its compiled server and a small set of runtime assets. The release team must reduce unnecessary components without breaking startup, losing security updates, or making incident diagnosis impossible.
:::

## What you need to know

### Why a smaller image changes risk

A container image packages the application and the filesystem it needs to run. A general-purpose build image often includes compilers, headers, shells, package managers, test tools, and libraries used only during compilation. Shipping all of those components expands the amount of software that must be inventoried, updated, and defended. It can also leave tools available after an application process is compromised.

Reducing footprint means removing components that the runtime does not need. It is not a substitute for patching or vulnerability review. A small image can still contain an outdated vulnerable library, an unsafe application, or an untrusted artifact. Image minimization should be paired with a maintained base, reproducible build inputs, scanning, and a process that rebuilds after relevant updates.

A key technique is a multi-stage build. Each `FROM` starts a separate stage. The build stage can contain the compiler and dependencies needed to produce the application. The final stage begins from a runtime base and copies only the selected artifacts. The build tools do not enter the final image unless the Dockerfile explicitly copies them.

### Choose runtime contents deliberately

Start with an inventory of what the process actually opens and executes: the application binary, shared libraries, certificates, timezone data, templates, migration files, and required configuration. Include only required runtime assets. A compiled binary may still depend on libc or another shared library. A binary that works in the builder can fail in a minimal final stage if those runtime dependencies are absent.

The `scratch` image is empty and can suit a statically linked program that needs no other filesystem content. It is not a universal smallest-image answer. An application may require certificates for outbound TLS, a non-root identity, locale or timezone data, or dynamic libraries. If those are missing, the image may build successfully but fail at runtime. Select the least complex base that meets the application’s verified requirements.

Distroless images provide language-focused runtime images without a conventional shell or package manager. Their reduced contents can make interactive debugging less convenient. Google documents separate debug variants for cases where a shell is needed during investigation. Debug images should be controlled and used deliberately; they are not a reason to include debugging tools in every production artifact.

### Layers and build context

Image size and contents depend on both the base image and the build steps. A large file copied into one layer and deleted in a later layer can still remain in the earlier layer. Avoid copying source trees, credentials, local caches, or test output into the build context when the image does not need them. Use a `.dockerignore` file to prevent accidental inclusion and keep build inputs explicit.

Multi-stage builds create a boundary between compile-time and runtime material, but the boundary only works if the final stage copies a deliberate set of outputs. Copying an entire builder directory defeats the purpose. Review the final image contents and inspect its layers after changes. Compare image size as one signal, not as the only success criterion.

Base selection has a maintenance trade-off. A minimal base reduces included packages but may have different libc behavior, package update processes, or operational tooling than the development base. Pinning a tag or digest improves repeatability, while a fixed old digest can prevent fixes from arriving automatically. Establish a controlled update process that advances the base and rebuilds the application after evaluating the new artifact.

### Comparison

| Runtime approach | Benefits | Trade-offs to verify |
|---|---|---|
| Full builder image as runtime | Familiar tools and libraries are present | Carries compilers, package managers, and unrelated files |
| Multi-stage plus standard slim runtime | Separates build tools and keeps common runtime utilities | Still requires package updates and dependency review |
| Distroless runtime | Omits shell and package manager in standard images | Debugging differs; confirm libraries, certificates, and update process |
| `scratch` | Empty starting filesystem | Suitable only when all required runtime files are supplied or unnecessary |

## How it works in practice

The release team builds a Go service. The builder compiles the binary, and the final stage contains the executable and certificate bundle. Pin approved base references and verify the artifact.

```dockerfile
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/payments-api ./cmd/server

FROM scratch
COPY --from=build /out/payments-api /payments-api
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
USER 65532:65532
ENTRYPOINT ["/payments-api"]
```

This final stage assumes the binary is statically linked and that the certificate file exists in the builder at the shown path. Those assumptions must be checked for the actual Go toolchain image and build settings. If the service uses DNS, time zones, templates, or dynamically linked libraries, test whether the runtime needs additional files. Do not copy the whole builder filesystem to make a failing test pass; identify the missing dependency and add only what is required.

The `USER` setting expresses a non-root runtime identity, but the application must be able to read its files and write only to intended locations. In a Kubernetes deployment, filesystem permissions and security context also matter. The image’s user declaration does not replace cluster policy. Build a test image, run it with production-like configuration and a read-only root filesystem when compatible, and verify startup, health checks, outbound TLS, and graceful shutdown.

Before merging, compare the proposed artifact with the current release. Record its compressed and unpacked sizes, inspect the layer history and file inventory, and run the approved image scanner. Look for compilers, package managers, shells, source files, test credentials, and unexpected writable directories. Confirm that vulnerability findings are resolved or documented through the organization’s process. A smaller byte count with a critical stale library is not a safe result.

The team then exercises the exact final image in a staging namespace. It checks startup logs, readiness, certificate validation, and a representative request. Because a `scratch` runtime has no shell, debugging uses application logs, ephemeral diagnostic tooling approved for the environment, or a separately built debug variant. The production digest and debug digest must be clearly distinguished so an operator does not deploy the diagnostic artifact by mistake.

For a Distroless option, choose the correct language and runtime variant, then validate the executable path and runtime libraries. Google notes that standard images lack shell access and describes debug image variants. The team can use a debug variant during a controlled investigation, but the normal deployment remains on the production image that passed the release checks. It also tracks upstream image updates and rebuilds on the same cadence as other base images.

### Release checklist

A release record should connect source revision, builder image, dependency lock information, final base reference, artifact digest, scan result, and staging outcome. The build should be repeatable from reviewed inputs. If a security update changes the base, rebuild and retest instead of patching a running container interactively. Immutable deployment practices make the new artifact reviewable and allow a known digest to be redeployed if rollback is required.

```oca-lab
{
  "id": "cks-l-032-branch-lab",
  "type": "branch",
  "title": "Runtime image release",
  "prompt": "Staging starts but cannot resolve its service name. Choose a safe next step.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "Staging starts but cannot resolve its service name. Choose a safe next step.",
      "choices": [
        {
          "label": "Compare resolver configuration and runtime files with the known working image; add a verified minimal dependency, then retest the exact digest.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Build/runtime separation is retained",
          "explain": "A narrower image still needs its required runtime files. Diagnose the resolver failure before adding content."
        },
        {
          "label": "Copy the entire builder filesystem into the runtime stage.",
          "verdict": "avoid",
          "outcome": "Unneeded build tools return",
          "explain": "Copying the builder defeats the image boundary and does not identify the missing requirement."
        }
      ]
    },
    "resolution": {
      "prompt": "The corrected image passes DNS and readiness checks. What evidence belongs in its release record?",
      "choices": [
        {
          "label": "Record source revision, builder and runtime references, final digest, file inventory, scan result, and staging outcome.",
          "verdict": "best",
          "outcome": "The artifact is traceable",
          "explain": "These fields connect reviewed inputs to tested content."
        },
        {
          "label": "Approve from the smaller byte count and mutable tag alone.",
          "verdict": "avoid",
          "outcome": "Size does not establish safe contents or runtime behavior, and a tag can move.",
          "explain": "Evidence cannot identify shipped content"
        }
      ]
    }
  }
}
```

:::predict The candidate image is 74 MB smaller and contains /payments-api plus CA certificates, but staging reports DNS lookup failures while startup succeeds. What should the release engineer investigate first?

Compare resolver behavior and required runtime files with the working image, then add only a verified dependency or choose a compatible maintained base and retest the exact image digest.
:::

:::warning Common pitfalls
- **Using the smallest possible base without dependency analysis.** Verify libraries, certificates, data files, and runtime behavior.
- **Copying the builder wholesale.** Copy only named runtime outputs from the build stage.
- **Treating a small image as automatically secure.** Scan, patch, and verify provenance and application dependencies.
- **Deleting files in a later layer.** Exclude unnecessary content before it enters the image layers.
- **Forgetting base maintenance.** Track updates and rebuild after relevant fixes.
- **Keeping a shell solely for convenience.** Use logs and controlled debug tooling while keeping production content minimal.
:::

:::exam-lens Exam focus
- Explain how multi-stage builds exclude build-time dependencies from the final image.
- Choose a runtime base according to actual binary and asset requirements.
- Recognize the security and operational trade-offs of shell-less images.
- Distinguish footprint reduction from image patching, scanning, and artifact trust.
- Verify the deployed artifact and its update path after reducing contents.
:::

## Summary

- Smaller runtime images carry fewer unnecessary files and tools into production.
- Multi-stage builds separate compilation dependencies from runtime contents.
- `scratch` and Distroless are useful only when their runtime requirements fit the application.
- Minimal images still need a clear patch and rebuild process.
- Inspect and scan the final artifact, then test the exact digest in staging.
- Maintain a controlled debug path without deploying debug contents by accident.
