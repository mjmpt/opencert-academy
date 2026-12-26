---
id: pcd-l-3.1a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-3.1]
lang: en
title: "Deploy source code to Cloud Run with a repeatable release"
summary: "Choose source-based deployment or a container image, then verify the built revision, identity, region, and configuration."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/deploying-source-code
    title: "Deploy from source to Cloud Run"
    checked: 2026-12-19
    expect: ["deploy from source", "Cloud Build"]
  - url: https://cloud.google.com/run/docs/deploying
    title: "Deploying to Cloud Run"
    checked: 2026-12-19
    expect: ["container image", "revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A small nonprofit maintains a Python enrollment API. The service is currently copied from a developer's laptop to a virtual machine, and no one knows which dependency version is running. The team wants managed HTTPS, automatic scaling, and a deployment that can be repeated from a source revision without hand-maintaining a cluster.
:::

## What you need to know

### Cloud Run can build supported source or run a supplied image

Cloud Run services are request-driven resources with an HTTPS endpoint. A service can be deployed from source using a supported language build process, or from a container image. Source deployment can reduce the setup needed for a small application, while an explicit container gives the team control over the build environment and system packages. Choose based on runtime requirements and the need to control image contents.

Source-based deployment still creates a build artifact. The build process and source revision should be traceable. For repeat releases, use Cloud Build or a reviewed pipeline rather than an individual's interactive deployment command. Record the source commit, build output, and service configuration. If native libraries or custom OS dependencies are needed, verify that the source build path supports them or build a container explicitly.

A Cloud Run service consists of revisions created from deployment configuration. A revision captures an immutable deployment state for the image and settings. Updating code or configuration creates a new revision. The service can route traffic to revisions. This supports gradual rollout and rollback, but only if the previous revision and its dependencies remain usable.

### Configure the service contract before deployment

The application must listen on the port provided by the runtime configuration and handle HTTP requests. It should not depend on local files persisting across instances. Instances can be added or removed as demand changes, and local writable storage is not durable. Store durable state in a managed datastore or object store.

Set the runtime service account explicitly. Application code should use that identity to access Google Cloud APIs. Do not rely on the deployer's user identity or package credentials in the container. Configure ingress and authentication based on the caller. A public API and an internal service have different exposure requirements.

Set region based on user and data location, service availability, and dependency topology. Configure CPU, memory, request concurrency, timeout, min and max instances, and environment values based on tested workload behavior. Avoid copying development environment variables into production without review. Keep secrets in Secret Manager or another approved secret system.

### Source deployment and image deployment have different tradeoffs

Source deployment is convenient when a supported build path meets the application's needs. It can build and deploy source with fewer manual steps. An image deployment is preferable when the team must control OS packages, base layers, multi-stage builds, image scanning, or provenance. In either case, the release should produce a traceable artifact and apply configuration consistently.

Do not treat deployment success as application readiness. Verify health, API behavior, dependency access, and request latency after deployment. A revision may start but fail when it tries to read a secret or connect to a database. Add a smoke test with a synthetic request and monitor logs and metrics during rollout.

| Deployment input | Use when | Verify |
|---|---|---|
| Source directory | Runtime is supported by source build and minimal image control is needed | Build output, dependency lock, generated revision |
| Container image | OS dependencies or controlled image layers are required | Digest, vulnerability results, provenance |
| Manual console change | One-time diagnostic or approved emergency | Record and reconcile configuration into source |
| CI pipeline | Repeatable staging and production release | Source revision, identity, region, and rollout result |

## How it works in practice

The team pins Python dependencies, adds a health endpoint, and verifies that the application listens on the configured port. It deploys to a nonproduction Cloud Run service from a repository revision. The runtime identity can read only the test datastore and one required secret. The pipeline records the service URL and revision name after deployment.

```sh
gcloud run deploy enrollment-api \
  --source=. \
  --region=us-central1 \
  --service-account=enrollment-runtime@PROJECT_ID.iam.gserviceaccount.com \
  --no-allow-unauthenticated
```

The flags illustrate a source deployment and a private service configuration. Exact authentication options depend on the caller and current Cloud Run interface. The team separately configures invoker access for the intended client. It does not publish an authenticated API by simply setting a service account on the runtime.

After the deploy, the team calls the service with an authorized synthetic request. It checks response status and schema, logs, latency, and datastore access. A deployment pipeline repeats the same source and settings for staging, then uses a reviewed production target. A container-based application would instead build and promote a pinned image digest.

If the deployment fails, the release owner checks build logs, revision readiness, runtime identity, secret access, and network settings. If the new revision is unhealthy, traffic remains on the previous revision or is moved back using the release plan. The fix is committed and redeployed rather than left as an undocumented console change.

If the organization needs source provenance, connect source deployment to a reviewed repository trigger and inspect the produced build evidence. Do not rely on an interactive `gcloud run deploy --source` command as the only record of what entered production. A documented source build is easier to reproduce than a developer's untracked local tree. The team should verify what source directory and revision were sent to the build service, and prevent secrets or local files from entering the build context.

When a service depends on a VPC, database, or secret, test those paths before routing user traffic. A deployment can be healthy while every request fails on the first downstream call. Use a staged environment with comparable IAM and network configuration. Record the service URL and revision identifier in the release log, then compare the deployed configuration with the intended template after rollout.

### Resolve the competing evidence

A source build succeeds, but requests still show an old configuration marker. The build may have used another branch, or traffic may still target an older revision. Compare source commit and build logs with revision details, service configuration, and traffic allocation. A green build proves an artifact was produced, not that intended traffic reaches it. Record source commit and build identity for source deployment, or image digest for a supplied image. Verify the active revision with a harmless request and expected version marker. Change one variable at a time to locate build, configuration, or routing errors.

```oca-lab
{
  "id": "gcp-pcd-source-revision-check",
  "type": "branch",
  "title": "Trace a Cloud Run revision",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "Build succeeded, but the live response has the old version marker.",
      "choices": [
        {
          "label": "Compare source commit and build output with active revision and traffic allocation.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The live revision can be tied to the intended source.",
          "explain": "Build evidence and live revision evidence identify whether the fault is input, configuration, or routing."
        },
        {
          "label": "Rerun the same build repeatedly and assume success means production is updated.",
          "verdict": "avoid",
          "outcome": "Production may still route to the earlier revision.",
          "explain": "Repeated builds can create more artifacts without proving which revision receives requests."
        }
      ]
    },
    "verify": {
      "prompt": "The new revision exists but has no traffic. Release approval covers a small pilot. What should the operator verify?",
      "choices": [
        {
          "label": "Use the build completion time as proof of pilot traffic.",
          "verdict": "avoid",
          "outcome": "The pilot could still have zero requests.",
          "explain": "Build completion does not assign requests to a revision."
        },
        {
          "label": "Send the approved share to the new revision and compare its version marker and error rate with the previous revision.",
          "verdict": "best",
          "outcome": "The pilot checks the revision that actually served requests.",
          "explain": "The traffic split explains why the build succeeded while responses stayed unchanged."
        }
      ]
    }
  }
}
```

A revision can exist without receiving requests. Include the revision identifier in the change record and verify an observable response after traffic moves. If configuration contains secret references, confirm the revision can resolve them without exposing values in logs.

:::warning Common pitfalls
- **Assuming source deployment avoids a build artifact.** Trace and validate the generated image and revision.
- **Using a developer's identity at runtime.** Attach a dedicated service account.
- **Storing state in the container filesystem.** Use durable external storage.
- **Leaving an API public by default.** Choose ingress and invoker policy deliberately.
- **Deploying without a smoke test.** Verify dependency access and real request behavior.
- **Changing production only in the console.** Reconcile approved configuration into source control.
:::

:::predict A Cloud Run build succeeds, but requests show the old version marker. What evidence comes first?
Compare source revision, build output, service configuration, active revision and traffic allocation.
:::

:::exam-lens Exam focus
- Choose source deployment or a container image based on runtime control needs.
- Explain revisions as deployed configuration snapshots.
- Set a runtime identity distinct from the deployer.
- Configure region, port, authentication, and resource limits deliberately.
- Validate the service after deployment with a real request and telemetry.
:::

## Summary

- Cloud Run deploys a request-driven service from source or a container image.
- Builds and revisions should be traceable to reviewed source and configuration.
- Runtime identity, ingress, and invoker access are separate choices.
- Durable state belongs in managed storage, not a disposable instance filesystem.
- Test the live service and retain a rollback path after deployment.
