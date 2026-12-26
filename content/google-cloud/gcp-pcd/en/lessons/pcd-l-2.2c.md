---
id: pcd-l-2.2c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-2.2]
lang: en
title: "Promote the same image digest through release environments"
summary: "Use Artifact Registry repositories and immutable digests to promote tested images without creating a different production build."
origin: ai-draft
sources:
  - url: https://cloud.google.com/artifact-registry/docs/docker/pushing-and-pulling
    title: "Push and pull images"
    checked: 2026-12-19
    expect: ["retrieve container images", "Docker or Podman"]
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-12-19
    expect: ["Artifact Registry", "build config file"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A product team tests a container tagged `release-candidate` in staging. Before production, another pipeline rebuilds the same Git commit with a newer base image and overwrites the tag. The new image passes no staging test, but the deployment job sees the familiar tag and proceeds. The release engineer changes the promotion process to pin the digest and record which repository holds each artifact.
:::

## What you need to know

### Tags are labels, digests identify content

Container image tags are human-readable references that can point to an image manifest. A tag can be moved to another image. A digest identifies content by its hash and is a stable reference to the exact image manifest. For a production release, use the digest that passed tests and policy checks.

Artifact Registry repositories store images in a chosen region or multi-region location. Repository configuration affects access, network locality, and administration. Keep repository locations consistent with workload deployment and organizational requirements. A repository can separate teams or environments, but duplication should not obscure which artifact is authoritative.

When a container image is pushed, record the full image name and digest from the build output. A deployment specification can refer to `LOCATION-docker.pkg.dev/PROJECT/REPOSITORY/IMAGE@sha256:...`. This prevents a mutable tag from silently changing the deployed bytes. Tags remain useful for navigation, but the digest should anchor release evidence.

### Promotion should preserve the tested artifact

Promotion means taking the same built artifact through validation stages, not rebuilding it independently at every stage. Rebuilding can change dependency resolution, base image content, build tools, timestamps, or generated files even if the application source commit is unchanged. Build once from a defined input, test the digest, then deploy that digest to staging and production.

Some organizations copy or promote artifacts between repositories. If so, verify that the destination digest matches the tested source digest and that provenance remains available or is re-attested according to policy. A copy operation should not turn into an untracked rebuild. Record source and destination repository paths in the release log.

### Repository access should follow pipeline roles

The build service account needs permission to write images to the build repository. Deployment identities need permission to read the selected artifact. Developers may need read access to development images but should not be able to overwrite a production release image without review. Repository-level IAM can support narrower access than broad project permissions.

Retention and cleanup rules should not delete images needed for rollback, audit, or legal retention. Keep the currently deployed image and a defined set of prior release digests. Test cleanup policies against nonproduction repositories before applying them to release artifacts. An image that is missing at rollback time can turn an application incident into a recovery incident.

| Reference | Mutable? | Use |
|---|---|---|
| Tag such as `staging` | Yes | Human navigation and discovery |
| Commit tag | Usually treated as stable, but still mutable | Traceable label if overwrite is prevented |
| Image digest | No, content-addressed | Exact deployment and verification reference |
| Repository location | Configuration choice | Access, locality, and lifecycle boundary |

## How it works in practice

Cloud Build builds the image and publishes it to Artifact Registry. The pipeline captures the digest and stores it with the build ID, source commit, provenance, and test results. Staging deploys by digest. After the change owner approves the test results, production deploys the same digest. The deployment record contains the image digest rather than only the `release-candidate` tag.

```sh
gcloud run deploy orders-api \
  --image=us-central1-docker.pkg.dev/PROJECT_ID/release/orders@sha256:IMAGE_DIGEST \
  --region=us-central1
```

The command illustrates deployment by digest. Confirm the current `gcloud run deploy` options for the service and target. The deployment identity requires permission to deploy the service and read the artifact. The build identity does not need broad production runtime permissions merely to publish the image.

The promotion job checks that the digest in the deployment request matches the digest that passed staging. It verifies provenance and scan evidence for that digest. After deploying, the job reads the service's reported image reference and compares it with the approved value. The release manager records the prior digest for rollback and confirms that Artifact Registry retention will preserve it.

If a later hotfix is needed, the team creates a new build with a new digest. It does not overwrite the old image content. The new digest passes tests and policy again. If a release must roll back, the team deploys the retained previous digest, checks startup and health, and records the rollback event.

Release records should include both human-friendly labels and immutable values. A ticket can list the source commit, build ID, repository path, digest, provenance result, vulnerability status, and target environment. The digest is the join key across build, testing, policy, and deployment logs. If a production incident points to a deployment, the operator can locate its exact build evidence without guessing which `latest` tag was current.

Repository cleanup policies should be tested with rollback requirements. A short retention period may remove a previous digest while it is still the fastest recovery option. Keep a clear distinction between disposable developer images and promoted release images. If artifacts are copied across repositories, verify digest integrity and access to their evidence before deleting the source copy.

If a production deployment must use a different regional repository, copying the image should preserve its digest. The team should verify this after the copy and ensure the production deployment identity can read the destination repository. A regional copy can improve artifact availability and deployment locality, but it does not change application configuration or prove the image was rebuilt safely. Keep provenance tied to the content and record the promotion action.

### Resolve the competing evidence

A staging record names digest sha256:7ac1, while production requests sha256:91bd under the same tag. A repository copy and a rebuild after testing are both plausible. Compare manifests, build IDs, provenance, and test records. A differing digest means staging evidence does not establish what production will run. Promote the staged digest or test and approve the other artifact. A matching source commit is insufficient because base images and dependencies can change. Record the approved digest, repository path, and deployment identity in the change ticket.

During review, ask the release owner to show the exact digest in the staging deployment record and the production request. If the registry path changes, retain the copy operation and destination read check. This makes the promotion auditable after tags move.

:::warning Common pitfalls
- **Deploying a mutable tag after testing another image.** Pin the tested digest.
- **Rebuilding separately for production.** Promote the same artifact that passed staging.
- **Assuming a tag is immutable because it contains a commit ID.** Enforce or verify overwrite prevention.
- **Giving every developer write access to release repositories.** Restrict production artifact mutation.
- **Deleting all previous images during cleanup.** Retain rollback and audit artifacts.
- **Failing to verify the deployed image reference.** Compare runtime state with the approved digest.
:::

:::predict A production request has the staging tag but another digest. Does staging evidence suffice?
No. The tag can refer to different builds. Promote the exact digest tested in staging, or verify the new digest through the same review and testing process before release.
:::

:::exam-lens Exam focus
- Distinguish mutable tags from immutable image digests.
- Explain why the same artifact should move through test and production environments.
- Identify separate writer and reader permissions for Artifact Registry.
- Validate provenance and deployment evidence against one digest.
- Preserve known-good images for rollback.
:::

## Summary

- A digest identifies exact image content; a tag is a movable name.
- Build once and promote the tested digest across environments.
- Use repository-level permissions for build, read, and release roles.
- Retain current and prior deployment artifacts for recovery.
- Verify that the runtime uses the digest approved by the release gate.
