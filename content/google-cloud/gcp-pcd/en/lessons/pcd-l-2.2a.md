---
id: pcd-l-2.2a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-2.2]
lang: en
title: "Build and publish application containers with Cloud Build"
summary: "Create a repeatable build that tests source, constructs an image, and stores the result in Artifact Registry."
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-12-19
    expect: ["build config file", "Artifact Registry"]
  - url: https://cloud.google.com/build/docs/building/build-containers
    title: "Build container images with Cloud Build"
    checked: 2026-12-19
    expect: ["Dockerfile", "images field"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional bank builds a container from a developer laptop and uploads it to a shared registry. The image works in staging but cannot be rebuilt because the source revision and build commands were not recorded. The release manager moves the process to Cloud Build and Artifact Registry so each image can be traced to source and promoted through environments without being rebuilt differently at every stage.
:::

## What you need to know

### A build should be reproducible from source

Cloud Build runs builds based on a build configuration file. The configuration describes steps, images, environment, and artifacts. A trigger can start a build from a source repository event or a manual request. The build should identify the exact source revision and produce an immutable artifact that later deployment stages can reference.

A container build commonly uses a Dockerfile to define the image layers. Multi-stage builds can separate compile tooling from the runtime image. Keep the final image small and avoid copying test credentials or local configuration into it. Pin base images and dependencies according to the team's update policy. A reproducible build does not mean dependencies never change; it means the build inputs are recorded and updates are deliberate.

Cloud Build executes steps in containers. Steps can run tests, build images, and publish artifacts. The build service account needs permission to read source and write the target repository. Use a dedicated identity with only the permissions needed for the pipeline. A broad project role can allow an accidental or compromised build to modify unrelated resources.

### Artifact Registry is the artifact destination

Artifact Registry stores and manages build artifacts such as container images and language packages. Choose a repository format and location that match the workload and organization. Grant readers and writers access at the appropriate repository or project scope. Separate production artifacts from experimental images where policy requires distinct access.

Tag names such as `latest` are convenient labels, but they can move. A deployment should use a digest or another immutable reference when it must identify the exact image bytes. Record the image digest with the source commit and build ID. Promote the same digest from test to production rather than rebuilding from the same source and assuming the resulting image is identical.

### Build permissions and release permissions differ

The build identity compiles and publishes artifacts. The deployer identity updates runtime resources. They may be separate identities so a build step cannot deploy directly to production without approval. Use Cloud Build triggers and approval controls where appropriate, and restrict who can change the build configuration. A build file is executable code with the build identity's permissions.

Do not pass secrets as plain substitution values or print them during a build. Use the supported secret access pattern and grant the build identity only what is needed. Keep untrusted pull request builds from receiving production secrets. A container image should contain application code and runtime dependencies, not environment-specific credentials.

| Pipeline element | Responsibility | Control |
|---|---|---|
| Source revision | Defines application input | Record commit and repository identity |
| Build configuration | Defines steps and output | Review changes as executable pipeline code |
| Cloud Build identity | Executes build operations | Restrict source, registry, and secret access |
| Artifact Registry | Stores package or image | Use repository access policy and immutable digests |
| Deploy identity | Updates runtime resources | Separate from ordinary build permissions |

## How it works in practice

The team configures Cloud Build to run unit tests, build the image from the repository Dockerfile, and publish it to Artifact Registry. The image name includes a traceable tag, and the build output records the immutable digest. The test job runs before publication so a failed test cannot produce a release artifact.

```yaml
steps:
  - name: "python:3.12"
    entrypoint: "bash"
    args: ["-c", "python -m pip install -r requirements.txt && pytest"]
  - name: "gcr.io/cloud-builders/docker"
    args:
      - "build"
      - "-t"
      - "us-central1-docker.pkg.dev/$PROJECT_ID/app-images/orders:$COMMIT_SHA"
      - "."
images:
  - "us-central1-docker.pkg.dev/$PROJECT_ID/app-images/orders:$COMMIT_SHA"
```

The configuration is illustrative. The project validates the current Cloud Build schema and uses its approved builder images and test commands. The Cloud Build service account receives write access only to the intended repository. The deploy step runs under a separate release identity after approval.

After the build, the team records the commit, build ID, image digest, test results, and provenance data. Staging deploys that digest. After validation and approval, production deploys the same digest. If an issue occurs, operators can identify the exact image and roll back to the prior digest.

The Docker build should use a controlled context. Exclude local virtual environments, credentials, test dumps, and unrelated files with a `.dockerignore` file. A smaller context reduces build time and lowers the chance of copying data into an image. Review the final image contents as part of the pipeline, especially when source repositories contain generated artifacts or local configuration.

Build caches can shorten repeated builds, but cache reuse must not bypass tests or hide changed inputs. Confirm that dependency lock files and base image references participate in cache invalidation. The output should identify which build step produced the image and which source revision it used. If a build is manually rerun, it should still follow the same configuration and identity path as an automatic trigger.

The team also records build duration and cache behavior. A build that suddenly takes much longer can indicate a dependency source problem or an uncached step, while a build that completes too quickly may have skipped a test stage through a misconfigured condition. The release pipeline should fail when required tests are omitted. Use separate artifact repositories or labels for development and production release channels, then review the permission boundary between them.


```oca-lab
{
  "id": "gpcd-22a-image-promotion",
  "type": "branch",
  "title": "Promote the artifact that passed checks",
  "prompt": "Use build and release evidence to choose the promotion action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Staging passed tests for image digest A. The release tag now resolves to digest B, and the build record lists different commit revisions.",
      "choices": [
        {
          "label": "Stop promotion and identify the digest produced by the approved revision. Re-run checks if the intended artifact cannot be established.",
          "next": "decision",
          "verdict": "best",
          "outcome": "Promotion waits for the approved artifact identity.",
          "explain": "The tag and tested artifact no longer match, and the source revision differs. Promotion must be bound to immutable artifact evidence."
        },
        {
          "label": "Continue because the release tag string is the same in both environments.",
          "verdict": "avoid",
          "outcome": "A matching tag can conceal a different image.",
          "explain": "A tag can move while retaining its name. The test evidence applies to digest A, not automatically to digest B."
        }
      ]
    },
    "decision": {
      "prompt": "The build uses a cache and finishes much faster than usual. The log shows the test step was skipped by a changed condition.",
      "choices": [
        {
          "label": "Accept the build because the image was created successfully and the cache is enabled.",
          "verdict": "avoid",
          "outcome": "An image could ship without the required validation.",
          "explain": "Image creation does not establish test completion. Cache policy cannot replace required validation."
        },
        {
          "label": "Block publication, correct the build condition, and require the tests before publishing a new digest.",
          "verdict": "best",
          "outcome": "Publication depends on the required build checks.",
          "explain": "A fast build is not proof of failure by itself, but the log directly shows a required test did not run."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with Google."
}
```

:::warning Common pitfalls
- **Building release images on laptops.** Use a controlled, repeatable build service.
- **Deploying a mutable tag only.** Record and deploy an immutable digest.
- **Rebuilding separately for each environment.** Promote the same tested artifact.
- **Giving the builder project-wide administrator permissions.** Scope its artifact and source access.
- **Embedding credentials in a Docker image.** Fetch runtime secrets using the deployed identity.
- **Letting untrusted builds access release secrets.** Separate pull request and trusted release paths.
:::

:::exam-lens Exam focus
- Explain how Cloud Build executes a build configuration and produces artifacts.
- Select Artifact Registry as the repository for container images and packages.
- Identify why a digest gives a stable artifact reference.
- Separate build and deploy identities.
- Trace an image from source revision through test and deployment.
:::

### Evidence review

A reliable build record connects source, configuration, identity, and output. If a deployment ticket names only a mutable tag, an operator cannot prove which image bytes were tested. Record the commit and build identifier, then bind promotion to the resulting digest. Check that the build configuration used the intended source and that test steps ran before publication. A successful build status alone may be misleading if a conditional skipped tests or a trigger selected an unexpected branch. Compare the build log, configuration revision, and artifact metadata. Keep build and deployment permissions separate so publishing an image does not grant production release authority. Cache use can improve duration, but a cache must not conceal changed inputs. For incident work, compare a known previous image digest with the new one and preserve the rollback reference.

:::predict A release tag points to digest A in staging, then resolves to digest B when production deployment begins. Tests passed for A. Should the pipeline continue because the tag text is unchanged?
No. Stop promotion and bind the deployment to the tested immutable digest A. A mutable tag can move while retaining the same text. Record the discrepancy and investigate who or what updated the tag.
:::

## Summary

- Cloud Build turns source and configuration into a repeatable build process.
- Artifact Registry stores images and packages for deployment.
- Digests identify exact image content more reliably than mutable tags.
- The build service account should have narrow permissions.
- Promote the tested artifact instead of rebuilding it for production.
