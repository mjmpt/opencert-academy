---
id: lpidev-l-023
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.3
lang: en
title: Publish images with controlled tags and registry access
summary: Name, authenticate, push, and verify OCI images while preserving an auditable relationship between source
  and digest.
origin: ai-draft
sources:
- url: https://docs.docker.com/build/building/best-practices/
  title: Building best practices (Docker Docs)
  checked: '2026-12-13'
  expect:
  - Choose the right base image
  - Use multi-stage builds
- url: https://docs.docker.com/build/building/secrets/
  title: Build secrets (Docker Docs)
  checked: '2026-12-13'
  expect:
  - docker build --secret
  - Build arguments and environment variables are inappropriate for passing secrets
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
A medical scheduling vendor has a release ticket for its appointment service. The build passed tests, but the deployment team cannot tell whether `stable` refers to the tested image or a later push. A developer also used a personal registry account from a shared workstation. You must define an image naming and publication path that ties the tested artifact to a controlled repository and a traceable content digest.
:::

## What you need to know

### OCI image reference components

An OCI image reference tells a client where to find an image and which repository reference to request. A common form is `registry.example.net/health/appointments:3.8.2`. The hostname identifies a registry endpoint. The path identifies a namespace and repository. The suffix after the colon is a tag. When no registry host is written, Docker interprets the reference using its default registry behavior. Avoid relying on implicit defaults in release automation because an omitted registry can send a push to an unintended destination.

Tags are labels maintained by registry operations. They are useful for humans and automation, but a tag can be moved to another manifest. A digest is content-addressed and identifies a manifest by hash. A team can retain a readable release tag and deploy the digest that the registry reports after publication. This gives operators a memorable release name and an exact artifact identity. Do not assume a tag is immutable unless the registry enforces that policy.

A manifest can describe a platform-specific image or a multi-platform image index. A client selects the matching image from an index. Verify intended architectures and tests for each platform. A successful push proves registry acceptance, not that the intended source revision was built.

### Authentication and authorization

Registry authentication establishes which account or workload is making a request. Authorization determines which repositories and actions that identity can access. Build systems should use a dedicated identity with only the permissions needed to push the target repository. Human accounts should not share passwords. Use the organization's approved secret store or credential helper, rotate credentials according to policy, and revoke them when a runner or account is retired.

Docker's login command stores credentials through its configured credential mechanism. On systems without a credential helper, credentials may be stored in a local configuration file in encoded form. Encoding is not encryption. A shared workstation or persistent CI runner therefore needs suitable account and filesystem controls. Never place registry passwords in a Dockerfile or commit them to source control.

### Build secrets and publication credentials

Build-time credentials and push credentials serve different steps. A build may need temporary access to a private dependency. A push needs permission to upload an image. Docker documents secret and SSH mounts for exposing build secrets to a build instruction. A secret mount is available temporarily to that instruction, but the build process could still copy the secret into an output layer. Review the command that consumes the secret and ensure it does not write credentials into build artifacts.

`ARG` and `ENV` are not secret channels. Build arguments may appear in metadata, provenance, or image history. Environment variables persist in containers instantiated from the image. A secret that enters a layer may remain recoverable even if a later instruction deletes the file, because image layers are additive. If a secret is exposed, revoke it and rebuild after removing the unsafe path. Deleting the visible file from the final layer does not invalidate the credential.

### Release evidence

A dependable release record joins the source revision, build configuration, test results, scan report, registry destination, tag, digest, and publication identity. The digest is useful for deployment because it names the artifact that was reviewed. A tag alone may resolve differently later. Provenance and signing systems can add verifiable evidence, but they must be configured and validated; a label such as `verified=true` has no cryptographic meaning by itself.

Image publication should follow a deliberate promotion process. Build and test once, publish to a controlled location, then promote or deploy the same content by digest. Rebuilding separately for each environment can produce different artifacts if dependencies, base images, or build inputs changed between runs. Where policy requires rebuilding, record the changed inputs and rerun appropriate checks.

## How it works in practice

A CI job builds the service after tests pass. The workflow supplies a short-lived push credential from its secret provider, logs in to the intended registry, pushes a version tag, and records the resulting digest in the release metadata. Example commands are shown for an authorized environment. The placeholder credential is deliberately not included.

```sh
docker build -t registry.example.net/health/appointments:3.8.2 .
docker login registry.example.net
docker push registry.example.net/health/appointments:3.8.2
docker image inspect registry.example.net/health/appointments:3.8.2
```

The build command uses an explicit hostname and repository path. Before pushing, CI should verify that the source revision is the approved release commit and that tests and image scanning refer to the same build output. Login must run in a controlled environment. Do not paste credentials into a command argument that may be logged by the runner. Prefer the credential integration supported by the CI platform, and ensure the job masks secret output.

After the push, retrieve the registry digest using the registry interface or an approved client. The exact command differs among registries, so use the registry's documented API or tool. Store a record such as repository, tag, digest, source revision, and build run identifier. Deploy by digest when exact artifact identity matters. A human readable tag can remain in release notes, while the deployment manifest uses the immutable content reference supported by the runtime.

When a private dependency is needed during a build, BuildKit supports a secret mount. The following illustrates the pattern; the secret source is provided by the trusted build environment.

```dockerfile
# syntax=docker/dockerfile:1
FROM alpine:3.21 AS fetch
RUN --mount=type=secret,id=repo_token \
    TOKEN="$(cat /run/secrets/repo_token)" && \
    ./fetch-private-dependency.sh "$TOKEN"
```

The example is intentionally not a complete application build. The script must avoid printing the token and must not save it in output files. The caller passes the secret using the supported `docker build --secret` option. Limit the secret to the required repository and revoke it if exposure is suspected. Secret mounts reduce accidental persistence, but they do not make an unsafe build command safe.

| Reference or control | What it provides | Limitation to remember |
|---|---|---|
| Release tag | Readable pointer for a release | May move unless registry policy prevents it |
| Digest | Exact content identity | Harder for people to remember and review visually |
| Registry login | Authenticated client identity | Authentication does not grant least privilege automatically |
| Build secret mount | Temporary secret exposure to a build step | A command can still leak or copy the secret |
| Image scan report | Findings against identified components | Results depend on database and package detection |

For an incident involving an overwritten tag, first identify the digest currently deployed and compare it with the approved release record. Quarantine or restrict the suspect repository if needed. Determine which identity pushed the changed tag through registry audit logs. If a credential was misused, revoke it and review other actions by that identity. Then republish only after source, build, and scan evidence point to the intended artifact. Do not silently retarget a production tag and claim the original release was restored without verifying its digest.

### Worked diagnostic: reconcile registry evidence with the release record

A production workload runs a digest that no longer matches the digest recorded for its release tag. The registry audit shows that the tag was updated after the release job, but the ticket contains no matching source revision or build identifier. Do not repoint the tag and call the release restored. Compare the deployed digest, release metadata, CI build record, and registry audit identity. If the push was unauthorized, revoke the credential through the approved process and review its other actions. Quarantine or restrict the suspect artifact as policy requires, then publish only after source, test, and scan evidence identify the intended build. Record the immutable digest beside the readable tag so later incidents can distinguish a moved pointer from a changed artifact.

:::predict The deployed image digest differs from the release record, and registry audit shows a later tag update with no matching approved build. Should the operator move the tag back and close the incident?
No. Identify the deployed and approved digests, review the registry audit and CI source/build records, and investigate the pushing identity. Revoke a suspected credential through the approved process. Republish only when source, test, and scan evidence verify the intended artifact, then record its digest.
:::

:::warning Common pitfalls
- **Leaving the registry host implicit.** Use the fully qualified registry and repository in release commands.
- **Treating a tag as permanent identity.** Record the pushed digest and deploy that exact content where possible.
- **Using a personal account in CI.** Create a scoped workload identity with only the required repository permissions.
- **Passing tokens through build arguments.** Use a secret mount for build-time access and keep push credentials in the CI secret integration.
- **Assuming successful push means a valid release.** Verify source revision, tests, scan, destination, and digest.
- **Deleting a leaked credential file in a later layer.** Revoke the credential and rebuild because earlier layers may retain the secret.
:::

:::exam-lens Exam focus
- Parse registry host, repository path, and tag from image references.
- Explain the difference between mutable tags and content digests.
- Select safe authentication and authorization practices for publication.
- Recognize why build arguments and environment variables are unsuitable for secrets.
- Describe how scanner output and release records relate to an exact image.
:::

## Summary

- Explicit image references reduce the chance of publishing to the wrong registry.
- Tags provide readable names, while digests identify exact image content.
- Registry permissions should be scoped to the identity and repository that need them.
- Secret mounts reduce persistence risk but cannot compensate for a build command that leaks secrets.
- A release record should connect source, tests, scan results, tag, and digest.
