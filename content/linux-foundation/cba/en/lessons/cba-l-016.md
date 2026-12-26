---
id: cba-l-016
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-2.3
lang: en
title: Prepare a Backstage release for production
summary: Build a deployable image, separate environment configuration, validate prerequisites, and promote a reviewed
  release.
origin: ai-draft
sources:
- url: https://backstage.io/docs/deployment/docker/
  title: Building a Docker image (Backstage)
  checked: '2026-12-13'
  expect:
  - The default Guest auth provider is not intended for use in containerized environments
  - A Postgres database setup that you are able to connect to
  - yarn build:backend
- url: https://backstage.io/docs/conf/
  title: Static Configuration in Backstage
  checked: '2026-12-13'
  expect:
  - The base app-config.yaml is required by default
  - Configuration is validated using JSON Schema definitions
- url: https://backstage.io/docs/deployment/
  title: Deploying Backstage (Backstage)
  checked: '2026-12-13'
  expect:
  - Building a Docker image
  - Storing the Docker image on a container registry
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
A software company has a working Backstage instance in a developer namespace, and a release ticket requests a production deployment before a quarterly service launch. The image builds on a laptop, but production uses a different Node.js base image, an identity provider, and PostgreSQL managed by another team. The release manager needs a reproducible build and a promotion checklist that catches environment gaps before the production change window.
:::

## What you need to know

### Treat the image as a release artifact

A container image packages the application components needed to run a release. The Backstage deployment overview describes a common path: build an image, store it in a container registry, reference it from a Kubernetes Deployment, and apply that Deployment to a cluster. The registry gives the deployment system a stable artifact reference. A production workflow should tie that reference to a reviewed source revision and should avoid using a mutable tag such as `latest` as its only identity.

The Backstage Docker guide describes a host build and a multi-stage Docker build. The host build can be faster and can make dependency caching more efficient. In that workflow, install dependencies, generate TypeScript definitions, and build the backend package before creating the image. The guide cautions that these commands should use the same Node version as the Docker base image because a mismatch can cause native modules to fail at runtime. A green build on a developer workstation is not enough if its runtime differs from the deployed image.

The image must also have production prerequisites. The Docker documentation calls out an authentication provider and a reachable PostgreSQL database. The default Guest authentication provider is not intended for containerized environments. Teams should configure their supported identity integration and verify its callback URLs, credentials, and network path before deployment. Database connectivity must be confirmed from the runtime environment, not only from a developer laptop.

### Configuration changes across environments

Backstage configuration uses YAML. The base `app-config.yaml` is required by default. Local development may use `app-config.local.yaml`, while environment-specific files can be selected using `BACKSTAGE_ENV`. Multiple environment names are comma-separated, and non-local files are loaded before local files. This means that a local override may take precedence in a developer setup, while a production deployment should make its selected inputs explicit and repeatable.

Configuration may include values from environment variables or files. The documentation advises using environment variables sparingly, commonly for temporary overrides or small tweaks that allow one artifact to be reused. Configuration is shared between frontend and backend, so a value such as `backend.baseUrl` is defined once where appropriate. A JSON Schema assembled from the app and plugins validates configuration. The `backstage-cli config:check` command can check a configuration against that schema before promotion.

Keep secrets out of the image and source repository. Use the organization’s approved runtime secret delivery approach. Separate non-sensitive environment settings from credentials so a reviewer can inspect endpoint choices without exposing passwords. Be deliberate about frontend-visible configuration: a configuration schema controls which values are available to the frontend, and backend-only values should remain backend-only.

| Release concern | Build or source stage | Runtime or promotion stage |
| --- | --- | --- |
| Node version | Match the Docker base image during build | Run the image tested with that runtime |
| Dependencies | Install from the locked project dependency set | Do not rebuild ad hoc inside a production pod |
| Configuration | Validate required keys and schema | Select the production environment inputs explicitly |
| Authentication | Add the intended provider to the application | Verify the provider works at the production URL |
| Database | Confirm the required driver and configuration | Test network access and credentials from the deployed environment |

## How it works in practice

The release engineer starts with a reviewed commit and the Node version used by the selected Docker base image. A representative host build sequence from the Backstage guide is:

```sh
yarn install --immutable
yarn tsc
yarn build:backend
```

The immutable install uses the repository’s dependency lock information rather than silently accepting changed dependency resolution. The TypeScript step generates definitions consumed by the backend build. CI then builds the Docker image using the project’s documented Dockerfile pattern and pushes the image to the company registry. The exact registry command depends on the platform and is intentionally kept in the team’s pipeline configuration.

Before deployment, the engineer assembles the production configuration with the intended base file and environment selection. For example, when a deployment requires production-specific configuration, it can set `BACKSTAGE_ENV=production` and provide `app-config.production.yaml` through its deployment process. The files should be validated as a combined configuration, including plugin-specific schema. A practical check is:

```sh
backstage-cli config:check --config app-config.yaml --config app-config.production.yaml
```

The command form can vary with CLI version and project scripts, so the release process should use the installed project CLI and confirm its supported flags. The goal is to catch invalid keys or values before the image reaches production. It is not a substitute for checking whether endpoints, permissions, and credentials are correct for the environment.

The change request records the image digest, source revision, configuration revision, and rollout owner. The deployment manifest references the selected image and the expected configuration and secret inputs. During the window, the operator confirms the new pods started, checks application logs, visits the configured public URL, signs in through the production identity provider, and opens a backend-backed feature. If the deployment fails, the owner can return to the last known image and configuration set using the cluster’s normal rollout process. The database migration and compatibility implications must be considered separately before any rollback.

A common release failure occurs when the image starts but cannot reach PostgreSQL. The operator should inspect the configured endpoint, service routing, network policy, secret mount or environment reference, and database availability. Avoid placing a password in a command-line argument that might be retained in shell history or process listings. Use the team’s secret mechanism and test connectivity without disclosing the value in logs.

Another failure occurs when the application is reachable but users receive an authentication error. Compare the configured public URL, identity provider callback, and runtime configuration with the actual production hostname. A staging callback should not be assumed to work in production. Keep environment differences in reviewed configuration and deployment inputs, rather than rebuilding an otherwise identical app with manual edits in the production cluster.

### Worked release review: one image behaves differently in staging

A release ticket proposes promoting image `portal:2026.12.4` from staging to production. Staging starts successfully with a test identity provider. In production, the container starts and then authentication fails. One engineer suspects that the image was built incorrectly. Another proposes rebuilding it with production credentials included so the environments behave identically. The release record shows that both environments use the same image digest, and the production logs identify the default Guest provider as active. The image itself is therefore not the leading explanation. Runtime configuration and authentication setup differ by environment.

The release owner checks the build artifact, source revision, and backend build output, then compares only the non-secret configuration keys across staging and production. They confirm that the production deployment omitted the intended auth configuration. Credentials remain external and are supplied through the approved runtime mechanism. The team corrects the environment configuration, deploys the same reviewed image digest again, and tests sign-in using an approved production test account. The change record tracks the configuration revision and test result, not credential contents.

This resolution preserves the image as a repeatable artifact. Rebuilding separately for production would make it harder to determine whether a code or configuration change fixed the issue. Embedding credentials would expose them to anyone able to inspect or redistribute the image. A staging success is useful evidence about the artifact, but it cannot prove that production-specific identity settings, database connectivity, or external endpoints are correct. Promotion needs both artifact identity and environment checks.

A useful release checklist names the artifact digest, source revision, build result, configuration source, database prerequisite, authentication provider, and rollback target. The operator should be able to explain what changed between environments without treating every difference as a code change. If a failure starts after promotion, preserve the failed revision and logs long enough to compare the actual runtime settings. Do not silently rebuild under the same mutable tag and call that a rollback.

:::predict Staging and production run the same image digest, but only production reports that the Guest provider is active. What should the release owner compare first?
Compare the effective non-secret authentication configuration and how production receives it. The shared digest makes a build difference less likely, while the log identifies a runtime provider. Correct the managed environment configuration, retain credentials outside the image, and verify sign-in after promotion.
:::

:::warning Common pitfalls
- **Building with a different Node version from the image base.** Align build and runtime versions to avoid native module failures.
- **Deploying the default Guest provider.** Configure an authentication integration intended for the deployment.
- **Promoting an image without a reachable PostgreSQL service.** Confirm connectivity and credentials from the production runtime.
- **Putting credentials in source or image layers.** Deliver secrets at runtime using the approved mechanism.
- **Assuming config schema validation proves operational correctness.** Also verify URL, identity, network, and access settings.
- **Using untracked manual edits in the production cluster.** Promote a recorded image and configuration revision through the normal delivery process.
:::

:::exam-lens Exam focus
- Identify the build, registry, and cluster deployment stages in a production release.
- Explain why the Node version used for the build should match the Docker base image.
- Recognize authentication and PostgreSQL as prerequisites for a containerized Backstage app.
- Describe environment-specific configuration loading and schema validation.
- Distinguish configuration validation from an end-to-end production acceptance check.
:::

## Summary

- Build a known artifact from a reviewed revision and promote it through a registry.
- Match the build Node version to the Docker base image.
- Configure a deployment-ready authentication provider and a reachable PostgreSQL database.
- Select production configuration explicitly and validate it with the app and plugin schemas.
- Verify login and a backend-backed feature after rollout, then keep the prior release available for recovery.
