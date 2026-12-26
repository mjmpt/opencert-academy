---
id: cba-l-010
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.5
lang: en
title: Promote and troubleshoot Backstage container builds
summary: Choose between host and multi-stage image builds, diagnose context and layer failures, and promote a verified
  image by digest.
origin: ai-draft
sources:
- url: https://backstage.io/docs/deployment/docker/
  title: Building a Docker image (Backstage)
  checked: '2026-12-13'
  expect:
  - Multi-stage Build
  - docker image build -t backstage .
  - --progress=plain
  - --no-cache
- url: https://backstage.io/docs/deployment/
  title: Deploying Backstage (Backstage)
  checked: '2026-12-13'
  expect:
  - Storing the Docker image on a container registry
  - Referencing the image in a Kubernetes Deployment YAML
  - Applying that Deployment to a Kubernetes cluster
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
A university developer platform team builds Backstage in CI, pushes an image to its registry, and deploys it to a test cluster. The new image starts locally but fails in the cluster after a dependency update. CI logs only show the last Docker layer, while developers disagree about whether to rebuild without cache or change the Dockerfile. The release owner needs a diagnostic sequence that distinguishes build-context, dependency, and runtime failures.
:::

## What you need to know

### Select the build strategy intentionally

Backstage documents a host build and a full multi-stage Docker build. In the host approach, CI installs dependencies and builds the backend before invoking Docker. This is often faster because the host can cache dependencies efficiently. The Dockerfile then packages the already-built backend into an image. This design makes artifact handoff important: the image build must receive the generated skeleton and bundle at the expected paths.

A multi-stage Docker build performs dependency installation and compilation inside intermediate stages. The first stage creates a package skeleton for dependency caching. A later stage installs dependencies, copies application source, generates types, builds the backend, and expands the skeleton and bundle. The final stage copies runtime files and production dependencies. Only the final stage is intended to be the deployable image. This separates build tools and source compilation from runtime packaging, though the exact contents depend on the Dockerfile.

Use the multi-stage approach when the build environment cannot provide the required Node toolchain or organizational controls require compilation inside the container build. Use host build when CI already provides the compatible toolchain and its dependency cache is reliable. Neither approach removes the need to inspect outputs, pin inputs, and test the resulting runtime image.

### Context, ignore files, and cache behavior

A Docker build context determines which files are available to `COPY`. The host-build guide expects the repository root as context. The multi-stage guide also places its Dockerfile at the repository root and copies the project source. Its `.dockerignore` should exclude generated output and local dependencies that are unnecessary or could contaminate the build, while retaining application source. The host and multi-stage approaches have different needs. Reusing the wrong ignore file can make a required source directory disappear from the build.

Docker layer caching depends on instruction order and inputs. The documented pattern copies package manifests before source files, then installs dependencies. If manifests are unchanged, that dependency layer can be reused while application source changes. If a lockfile or package manifest changes, dependency installation must run again. A cache hit is not itself suspicious; the question is whether the layer inputs accurately represent the dependency state.

The `--no-cache` flag forces layers to rebuild. It is useful when you need to confirm that cached build output is not masking a defect, but routine use throws away useful caching. The `--progress=plain` flag exposes verbose build output that can reveal the failing command when grouped output hides details. Use diagnostic flags to answer a specific question. Do not combine every flag reflexively and then accept a slower build without learning what failed.

### Build failures and runtime failures

A failure during `COPY` often points to the context path, an incorrect source path, or `.dockerignore`. A failure in `yarn install` can point to lockfile mismatch, network access, registry configuration, or incompatible package metadata. A failure during `yarn tsc` or backend bundling belongs to the application build. A container that builds but exits at runtime may instead lack a runtime library, configuration, auth provider, or database connectivity.

Separate those stages in logs and in incident reports. Record the command, source revision, image tag or digest, and failing stage. Avoid changing the Dockerfile before identifying the stage. For example, clearing cache will not fix a missing `app-config.production.yaml` if the Dockerfile's copy pattern never matches a file. Likewise, replacing a base image may hide rather than explain a dependency mismatch.

Backstage's deployment overview describes a common progression: build an image, store it in a container registry, reference it from a Kubernetes Deployment manifest, and apply that Deployment to a cluster. The flow has independent checks. A successful image build does not prove the registry credentials work. A successful push does not prove the Deployment references the intended artifact. A rollout that starts does not prove Backstage can authenticate users or reach its database.

### Image identity and configuration

Tags are convenient labels, but a mutable tag can point to different image contents over time. During promotion, tie the tested image to an immutable digest or an organization-controlled immutable tag policy. Promote the same artifact from test to production rather than rebuilding from source after approval. Keep the source revision, build metadata, and deployed image identity available to the operator.

Keep environment-specific secrets outside the image. Non-secret configuration may be packaged when the deployment design calls for it, but credentials belong in the target platform's secret facility. A production image copied to a registry should not expose database passwords to anyone who can pull it. Restrict registry and deployment permissions separately because they govern different actions.

## How it works in practice

The team first identifies the last successful image and the exact source revision for the failure. It checks whether the failing job ran the host build commands or a multi-stage build. For a host build, it verifies `yarn install --immutable`, `yarn tsc`, and `yarn build:backend` completed and that the Docker stage received the bundle. It confirms the command's context is the repository root. For a multi-stage build, it checks that the source tree is not excluded and that the intended Dockerfile is at the root.

If Docker's output hides the failing instruction, the team reruns a diagnostic build with plain progress. It uses a clean cache only if the failure might result from stale layer inputs:

```sh
docker image build . -f packages/backend/Dockerfile \
  --tag backstage:diagnostic \
  --progress=plain
```

If evidence suggests a stale cache, repeat with `--no-cache`. Compare the resulting failing command and dependency resolution with the cached run. Do not push this diagnostic tag to the production repository. The diagnostic image is disposable and should not be used for promotion.

The team classifies the problem. A missing file at `COPY` means inspect build context and ignore rules. A native module load error means compare Node versions and operating-system libraries. A backend configuration error means inspect the runtime config path and secret injection. A database connection timeout means check cluster networking and database service availability. Each finding points to a different owner and remediation, preventing a generic “Docker is broken” response.

After a successful build, CI runs the image in a test environment, verifies startup, confirms the backend responds, and checks database and auth integration. The image is then pushed to the registry. The deployment manifest references the approved image identity. A release reviewer checks that the manifest points to the tested digest and that the expected configuration and secrets are available. Rollback uses the previously recorded image identity rather than a rebuild from an older branch.

### Compare troubleshooting actions

| Symptom | First evidence to inspect | Appropriate action |
|---|---|---|
| `COPY` cannot find a root manifest | Final context argument and ignore file | Set context to repository root and restore required inputs |
| Dependency layer fails | Lockfile, registry access, Yarn configuration | Reproduce install with the same locked inputs |
| Build output is too terse | Docker build logs | Add `--progress=plain` and identify the failing instruction |
| Suspected stale cached layer | Layer inputs and prior build comparison | Retry with `--no-cache` as a targeted diagnostic |
| Image exits after deployment | Container logs and runtime configuration | Check libraries, auth, database, and injected settings |

### Worked case: distinguish a stale layer from a bad artifact

During a maintenance window, a rebuilt image still reports the old backend behavior. The pipeline log contains a successful build, and the registry has a new tag. The incident channel offers two explanations: Docker reused a stale layer, or the deployment still runs the previous image. A third possibility is that the source change did not enter the build context. These causes require different evidence. First compare the running workload’s image reference with the reference produced by the release. A mutable tag can point to a new image while an existing workload continues using a previously resolved image. Next inspect the build output and context to confirm the changed source file was included. Only then is cache behavior a strong candidate.

For this case, the deployment manifest still names the previous digest. The image build was correct, but promotion did not update the workload reference. The operator updates the manifest to the verified digest, applies the change through the normal deployment path, and confirms the running workload reports that same identity. The behavior then matches the source change. A no-cache rebuild would have consumed time and produced another image without addressing the stale deployment reference. Cache controls are useful when evidence points to a cached build input; image identity checks are the right first step when the registry and runtime disagree. Keep the build log, digest, manifest revision, and rollout result together so the next reviewer can follow the artifact from build to runtime.

:::predict The rebuilt image exists, but users see old behavior. What evidence separates a stale deployment from a stale build layer?
Compare the running workload reference with the newly built image digest first. If they differ, correct promotion before changing cache settings.
:::

```oca-lab
{
  "id": "cba-l-010-image-promotion",
  "type": "branch",
  "title": "Trace an image from build to runtime",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A newly built image exists, but the running service shows old behavior. Which check comes first? Evidence: The running workload references an older digest than the release build recorded.",
      "choices": [
        {
          "label": "Update the deployment reference to the verified digest and confirm the running workload uses it.",
          "outcome": "The new digest appears on the first replica.",
          "verdict": "best",
          "explain": "The runtime reference proves promotion is stale. A cache rebuild does not change the digest already used by the workload.",
          "next": "verify"
        },
        {
          "label": "Run a no-cache rebuild before checking which digest is deployed.",
          "outcome": "The running digest has not changed.",
          "verdict": "avoid",
          "explain": "A second build cannot promote the existing release."
        }
      ]
    },
    "verify": {
      "prompt": "Requests alternate between old and new behavior. One replica still runs the old digest. What do you check?",
      "choices": [
        {
          "label": "Mark the release complete after the first successful response.",
          "outcome": "Some requests still reach the old version.",
          "explain": "The response only verifies the replica that served that request.",
          "verdict": "avoid"
        },
        {
          "label": "Inspect rollout status and readiness for each replica before declaring success.",
          "outcome": "The remaining old replica is identified.",
          "explain": "A single updated replica cannot establish that the rollout finished.",
          "verdict": "best"
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Switching strategies without evidence.** Identify the failing stage before migrating from host build to multi-stage.
- **Reusing one ignore file for both strategies.** Host packaging and source compilation require different context contents.
- **Using no-cache on every build.** Reserve it for investigating a cache hypothesis; it can slow normal CI.
- **Treating a registry push as a successful deployment.** Verify the manifest reference, rollout, and runtime dependencies separately.
- **Promoting a mutable tag that has been overwritten.** Record and deploy the tested image digest or enforce immutable tags.
- **Putting secrets into layers.** Supply credentials at runtime and limit registry pull permissions.
:::

:::exam-lens Exam focus
- Compare host compilation with compilation in a multi-stage Docker build.
- Use context and `.dockerignore` reasoning to diagnose missing files during image creation.
- Explain what plain progress and no-cache flags contribute during troubleshooting.
- Trace the workflow from image build through registry, Deployment manifest, and cluster application.
- Separate image packaging failures from authentication, database, and runtime configuration failures.
:::

## Summary

- Host and multi-stage builds differ primarily in where dependency installation and compilation occur.
- Build context and `.dockerignore` determine which project files Docker can copy.
- Plain progress reveals build instructions; no-cache helps test a cache-specific hypothesis.
- Registry push, manifest update, and cluster rollout are distinct checkpoints.
- Promote the same verified image identity and inject secrets through the runtime platform.
