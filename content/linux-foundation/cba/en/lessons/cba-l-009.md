---
id: cba-l-009
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.5
lang: en
title: Build a Backstage backend image from a prepared repository
summary: Prepare a Backstage backend bundle on the host and package it with the repository root as the Docker build
  context.
origin: ai-draft
sources:
- url: https://backstage.io/docs/deployment/docker/
  title: Building a Docker image (Backstage)
  checked: '2026-12-13'
  expect:
  - Building a Docker image
  - yarn build:backend
  - docker image build . -f packages/backend/Dockerfile
- url: https://backstage.io/docs/deployment/
  title: Deploying Backstage (Backstage)
  checked: '2026-12-13'
  expect:
  - Building a Docker image
  - Storing the Docker image on a container registry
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
A regional health network has a Backstage app that works on developer laptops, but its release pipeline produces an image that cannot start in staging. The backend bundle is missing because the pipeline runs the Dockerfile from the wrong directory. The platform engineer needs a repeatable build that includes production dependencies and configuration without copying the entire source tree into the runtime image.
:::

## What you need to know

### Image versus application build

A Docker image is a packaged filesystem and startup instruction set. Building an image does not automatically compile a Backstage application correctly. The application build must produce the backend artifacts that the Dockerfile expects. Backstage documents a host-build approach in which dependency installation, type generation, and backend bundling happen before Docker assembles the image. This approach can reuse host build caches and is usually faster than compiling every package inside Docker.

The host build sequence starts from the repository root. Install dependencies according to the checked-in Yarn configuration, run `yarn tsc` to generate type definitions, then run `yarn build:backend`. The backend bundle is produced under `packages/backend/dist`. The image Dockerfile then installs production dependencies from a skeleton archive and copies the runtime bundle and configuration. The build pipeline must preserve the outputs between these steps.

The toolchain versions must agree. Backstage warns that the Node version used on the host should match the Node version in the Docker base image. Native modules can otherwise compile against one runtime and fail under another. Pin the runtime image tag deliberately and use the same compatible Node release in CI. A moving tag makes builds harder to reproduce because the same source revision may later use a different base image.

### Build context and Dockerfile path

Docker has two distinct path inputs in the common command. The `-f` option identifies the Dockerfile. The final positional argument identifies the build context, which is the set of files Docker can access for `COPY` instructions. Backstage's generated backend Dockerfile lives in `packages/backend/Dockerfile`, but the context must be the repository root. The root contains `yarn.lock`, `package.json`, Yarn configuration, and other files required by the Dockerfile.

Run the build from the repository root using the documented pattern:

```sh
docker image build . -f packages/backend/Dockerfile --tag backstage
```

The dot is significant. If the context is `packages/backend`, the Dockerfile cannot copy root-level dependency files. A Dockerfile path does not change the context automatically. This distinction is a frequent cause of a build that works locally only because someone used a different command or prepopulated files in a package directory.

### Dependency layers and runtime contents

The host-build Dockerfile copies a repository skeleton first. That skeleton contains package manifests and lock information needed to install production workspaces. The backend bundle and configuration are copied later. This ordering allows Docker to reuse dependency layers when application code changes without changing dependency manifests. A good `.dockerignore` removes irrelevant content such as Git metadata, local dependency directories, and development-only files from the build context. It should not exclude a file that a later `COPY` instruction requires.

Production dependencies differ from development dependencies. The runtime image should include the packages needed to launch the backend, not every compiler and test package used during development. The generated Dockerfile uses Yarn workspace focusing to install production packages. If the application uses a native database module, its required operating-system libraries must also be present. The documented example installs SQLite libraries and notes that the step can be omitted when SQLite is not used. Match the operating-system packages to the app's actual database driver rather than copying the example blindly.

The generated Dockerfile switches to the unprivileged `node` user before creating the application directory. This limits process privileges at runtime. File ownership matters: copied files need to be readable by the runtime user. Backstage notes that BuildKit affects directory ownership in the generated build and that a root-owned directory can cause extraction failures. Treat ownership errors as build configuration problems, not as a reason to run the production process as root.

### Prerequisites and operational boundary

The Docker guide assumes a created Backstage app, an authentication provider, and a reachable PostgreSQL database. The default guest authentication provider is not intended for containerized environments. An image can build successfully while the deployed service remains unsuitable for real users. Build success proves that packaging steps completed. It does not prove that credentials, network access, database migrations, or authentication configuration are correct.

Keep runtime secrets outside the image. Configuration files copied into an image should contain non-secret settings. Inject credentials through the deployment platform's secret mechanism and scope access to the workload. Avoid logging environment values during pipeline troubleshooting. The image may be distributed to a registry with a wider audience than the production database, so embedding a password turns ordinary image access into credential access.

## How it works in practice

The network team uses a CI job on a pinned Node image. From the repository root it installs the locked dependencies, builds type definitions and then packages the backend. The pipeline checks that the bundle files exist before invoking Docker. A simplified sequence is:

```sh
yarn install --immutable
yarn tsc
yarn build:backend
docker image build . -f packages/backend/Dockerfile --tag registry.example.net/platform/backstage:build-184
```

The tag shown is an illustrative organization tag, not a Backstage requirement. A release pipeline should use an immutable revision identifier or digest for promotion. Rebuilding the same mutable tag later can overwrite what staging previously tested. The team records the source commit and image digest together so the deployment change can identify exactly what passed validation.

When a build fails at `COPY yarn.lock`, inspect the final context argument first. Confirm the command runs at the repository root and that the context is `.`. Then inspect `.dockerignore` and make sure it does not exclude required configuration. When package installation succeeds but startup reports a missing native library, compare the selected database driver with the operating-system packages in the runtime image. When startup cannot reach PostgreSQL, inspect deployment networking and secret injection separately from image construction.

After building, the team runs the image in a controlled environment and checks startup logs and an HTTP health path before promotion. The documentation gives a local port mapping example with port 7007. That is a smoke test, not a production exposure plan. Do not bind a test container to a public interface without access controls. Verify the app's configured listener, database connectivity, and auth provider in the same environment class used for staging.

### Compare build strategies

| Strategy | Where compilation occurs | Useful when | Main check |
|---|---|---|---|
| Host build | CI host before `docker build` | CI has Node and Yarn available, and dependency caching matters | Match Node versions and preserve generated bundle artifacts |
| Multi-stage Docker build | Intermediate Docker stages | The build must happen inside Docker or the CI host lacks the toolchain | Keep source available in build context and copy only runtime outputs forward |
| Separate frontend image | Frontend assets built and served separately | The organization has a distinct static frontend deployment | Account for changed configuration injection and app-backend behavior |

A multi-stage build can make the build environment self-contained, but Backstage describes it as typically slower than host builds. It uses separate stages for dependency skeleton, application compilation, and final runtime packaging. It requires a different `.dockerignore` because source files are needed during compilation. The host-build ignore rules cannot simply be reused without checking what the build stage copies.

### Worked case: the image builds but the backend cannot start

A release ticket asks for a backend image after a successful local compile. The build log shows that `yarn build:backend` completed, and Docker reports that the image was created. In the deployment environment, the container exits during startup. The team has three plausible explanations: the image omitted runtime files, the container cannot reach a required service, or the deployment supplied invalid configuration. The image build success proves only that the build steps completed. It does not prove that the runtime bundle contains every required file or that the deployment environment is ready.

The engineer compares the Dockerfile copy instructions with the generated backend output and checks the container’s startup error. A missing file error supports the packaging explanation. A connection refusal after the backend begins listening points toward the configured dependency endpoint or network path. A configuration parse error points toward the supplied config values. In this case, startup reports a missing generated backend bundle. The Dockerfile copied source package files but not the prepared output expected by its runtime command. The team corrects the build sequence and copy paths, rebuilds with the repository root as the intended context, and checks the image’s startup command against the generated artifact. The deployment then gets a fresh image reference. They do not “fix” the issue by adding unrelated host paths to the image, because that would make the build depend on files outside the declared context and conceal the missing preparation step.

:::predict The image builds, then exits with a missing generated bundle error. Which boundary should be inspected first?
Inspect the preparation sequence and Dockerfile copy paths for the expected runtime artifact. A successful image build does not prove the runtime bundle was included.
:::

:::warning Common pitfalls
- **Using the Dockerfile directory as context.** The backend Dockerfile needs root-level files. Keep the repository root as the context.
- **Skipping type generation.** Run `yarn tsc` before the backend build so generated definitions are available.
- **Building with a mismatched Node version.** Align the host runtime with the Docker base image to avoid native module incompatibility.
- **Copying local dependencies into the image.** Use the generated skeleton and production dependency workflow rather than assuming a developer's `node_modules` is portable.
- **Treating a successful image build as deployment validation.** Test auth, database connectivity, and runtime configuration in staging.
- **Embedding production credentials.** Inject secrets at deployment time and limit registry access.
:::

:::exam-lens Exam focus
- Distinguish the Dockerfile location from the build context and select the repository root for the documented backend image.
- Put dependency installation, type generation, and backend bundling in the correct host-build sequence.
- Explain why host and image Node versions must agree when native modules are present.
- Compare host and multi-stage builds by where compilation occurs and how source files enter the build.
- Identify authentication and database setup as prerequisites that image creation alone does not satisfy.
:::

## Summary

- The host build prepares dependencies, types, and the backend bundle before Docker assembles the runtime image.
- Backstage's backend Dockerfile is under `packages/backend`, while its build context is the repository root.
- A `.dockerignore` reduces context size but must retain every input required by the build.
- Match Node versions across host and image when native modules are used.
- Verify authentication, database access, configuration, and secrets in the deployment environment.
