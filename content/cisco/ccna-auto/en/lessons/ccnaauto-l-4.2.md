---
id: ccnaauto-l-4.2
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-4.4, ccnaauto-4.5, ccnaauto-4.6, ccnaauto-4.7]
title: "Test and package an application for deployment"
summary: "A Python inventory service is ready for a change window."
scenario: "A Python inventory service is ready for a change window. The team must run unit tests, build a container image, and promote the same tested artifact through a CI/CD pipeline."
sources:
  - url: https://developer.cisco.com/docs/network-automation-delivery-model/cicd/
    title: "CI/CD, Network Automation Delivery Model"
    checked: 2026-12-19
    expect: ["automated test and build system", "version control system"]
  - url: https://developer.cisco.com/codeexchange/github/repo/CiscoTestAutomation/pyats-docker/
    title: "pyATS Dockerfile and Scripts"
    checked: 2026-12-19
    expect: ["Dockerfiles and scripts", "specific version of pyATS"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A team has written a Python inventory service that queries a Cisco platform and produces a report for an upcoming change window. A developer can run it on a laptop, but the operations team needs a repeatable release. The pipeline should test the code, build a container image, and promote that exact artifact into the target environment.
:::

## What you need to know
### A CI/CD pipeline makes changes repeatable
Continuous integration (CI) combines code changes in a shared version-control workflow and runs automated checks. Continuous delivery or deployment (CD) moves a validated artifact through release stages. A pipeline commonly checks out a revision, installs pinned dependencies, runs style and unit tests, builds an artifact, scans it, publishes it to a registry, and deploys it to a test or production environment.

Each stage should have a clear input and output. Record the source revision, dependency versions, build configuration, and artifact digest. If the pipeline rebuilds separately for test and production, the two images may differ. Prefer promoting the tested artifact and changing environment-specific configuration outside the image. Require an approval or change-window gate before production when the organization needs one.

Automated checks do not prove every operational condition. Unit tests validate code behavior under controlled inputs. Integration tests exercise API contracts against a sandbox or lab. Deployment checks confirm the process starts, can reach required services, and reports health. A production rollout still needs scope validation, monitoring, and a recovery plan.

### Construct focused Python unit tests
A unit test checks a small piece of code in isolation. For an API client, separate request construction, response parsing, and business decisions so each can be tested without contacting a live controller. Inject a mock transport or fixture response. Test a valid device list, an empty list, missing fields, malformed JSON, HTTP errors, timeouts, and pagination boundaries.

Use assertions that state the contract. For a function that converts a device payload, assert the normalized identifier and hostname. For a request builder, assert the method, path, query parameters, and headers while ensuring secret values are not printed. Test both expected behavior and rejection of invalid input. A test that only asserts “no exception” can miss wrong scope or wrong data.

Keep unit tests deterministic. Do not depend on current time, an external API, or a particular device unless those values are fixed in the test. Use a fixture with representative data and include optional fields that may be absent. Avoid over-mocking implementation details so a harmless refactor does not break every test. Integration tests belong in a separate stage and use approved lab resources.

### Read a Dockerfile as a sequence of image-building instructions
A Dockerfile defines how to build a container image. `FROM` selects a base image. `WORKDIR` sets the working directory. `COPY` adds files from the build context. `RUN` executes build-time commands. `ENV` defines environment variables in the image. `EXPOSE` documents a port the application may listen on; it does not publish that port by itself. `CMD` supplies a default command, and `ENTRYPOINT` defines the executable behavior. Exact behavior depends on the instruction and how `docker run` overrides it.

The build context is the set of files available to the image build. Keep it small and exclude secrets, local virtual environments, caches, Git metadata, and unrelated files with a `.dockerignore` file. A secret copied into an image layer can remain recoverable even if a later layer deletes it. Pass runtime secrets through an approved secret mechanism, not a Dockerfile `ENV` or `ARG` intended to conceal a value.

Pin a base image to an appropriate version or digest, review its publisher, and rebuild to take security updates. Use a non-root runtime user when practical. Install only required packages, avoid leaving package-manager caches, and separate build-time dependencies from runtime dependencies when the design supports it. Image size affects transfer time and storage, but reducing size must not remove necessary certificate or runtime files.

### Use an image in a local development loop
Build the image from the intended context and assign a meaningful tag. Run it locally with only the required environment variables, ports, mounts, and permissions. A bind mount can make source changes visible during development, but production should use a built image rather than an arbitrary developer directory. Inspect container logs and exit status. Remove disposable containers and images when no longer needed, while retaining the artifact that will be tested or promoted.

Configuration should vary by environment without rebuilding the application image. Keep endpoints and non-secret settings in deployment configuration. Supply credentials at runtime from a secret store. The image should not contain a production token or a personal API key. Verify that the application validates its configuration and fails clearly when required values are absent.

Test resource limits and network access. A container that can reach every host or run as privileged has a larger impact if compromised. Publish only required ports and attach only necessary volumes. Confirm the container can resolve the API hostname, validate TLS certificates, and use the expected egress path. Local success does not prove that the production runner has the same DNS, firewall, or proxy behavior.

| Pipeline or container element | Purpose | Useful check |
| --- | --- | --- |
| Version-controlled revision | Identifies the input code | Record commit or immutable revision |
| Unit-test stage | Checks isolated behavior | Include errors, empty results, and boundaries |
| Image build | Packages the runtime | Review base, context, dependencies, and user |
| Registry artifact | Stores a versioned image | Promote by immutable digest |
| Runtime configuration | Supplies endpoint and secrets | Keep secrets out of the image |
| Deployment verification | Confirms operation in target environment | Check health, logs, network, and rollback |

### Promote through environments with evidence
Use a pipeline stage to deploy the image to a test environment and exercise a read-only API operation. Confirm logs are sanitized and health checks are meaningful. Record the artifact digest, environment, test result, and timestamp. After approval, deploy the same digest to production with production-specific configuration. Avoid rebuilding from a moving tag such as `latest` at each stage.

A rollback should identify the last known good artifact and the steps needed to restore configuration. Rolling back an image does not necessarily undo a network change the application already made. Keep application release recovery separate from changes performed through the API. Use feature flags or a dry-run stage when they help control behavior, but ensure that they do not bypass required authorization.

## How it works in practice
The pipeline checks out a reviewed commit, installs pinned Python requirements, runs unit tests with mocked Cisco responses, and builds an image tagged with the revision. It runs the image in a lab with a read-only token and confirms the inventory report. The artifact is pushed to a registry and identified by digest. During the approved window, the deployment system uses that same digest with production secrets supplied at runtime. A post-deploy health check confirms the service is working before the team closes the change.

:::warning Common pitfalls
- Testing only on a developer laptop and assuming the pipeline environment is identical.
- Rebuilding a different image for each environment instead of promoting one artifact.
- Copying credentials into a Dockerfile or build context.
- Assuming `EXPOSE` publishes a port or that a container has its own kernel.
- Testing only the happy path and ignoring empty, malformed, or timed-out API responses.
- Using mutable image tags without recording an immutable digest.
- Assuming image rollback reverses network changes already made by the application.
:::

:::exam-lens Exam focus
- Identify the major stages and artifacts in a CI/CD pipeline.
- Construct a unit test with controlled inputs and meaningful assertions.
- Interpret common Dockerfile instructions and build context behavior.
- Use a Docker image locally with runtime configuration and limited access.
- Promote a tested artifact and verify deployment health.
:::

:::predict During a reviewed deployment, a wrapper prints “request accepted” and exits with status zero. The sequence diagram shows a POST to a controller, a 202 response, then a later task-status GET. The wrapper never performs that GET. A teammate argues that the successful HTTP status proves the configuration is active; another points to the device diff, which remains unchanged six minutes later. The controller log shows a queued task identifier but no completion record. Which evidence should determine whether the change is complete, and what observation resolves the disagreement?
HTTP 202 and the queued task identifier show acceptance for asynchronous processing, not completion. The unchanged device diff is consistent with a pending or failed task and does not by itself identify why. Poll the returned task identifier using the documented status operation, inspect its terminal state and controller detail, then compare the device state. Report completion only when the task result and observed configuration agree.
:::

## Decision lab

```oca-lab
{
  "id": "ccnaauto-4-2-async-verify-branch",
  "type": "branch",
  "title": "Verify an asynchronous change",
  "start": "response",
  "nodes": {
    "response": {"prompt": "The controller returned HTTP 202 and task id T-884. The device diff is unchanged. What is the next check?", "choices": [
      {"label": "Poll T-884 through the documented task-status operation", "verdict": "best", "outcome": "Task state retrieved", "explain": "The response confirms queued work, so task status is the missing completion evidence.", "next": "result"},
      {"label": "Mark the change complete from the 202 response", "verdict": "avoid", "outcome": "Completion unproven", "explain": "Acceptance is not a terminal task result, and the device diff has not changed."}
    ]},
    "result": {"prompt": "T-884 reports failed because the controller rejected one unsupported field. What should the change owner do?", "choices": [
      {"label": "Remove the unsupported field only after checking the target model and revise the reviewed payload", "verdict": "avoid", "outcome": "Review required", "explain": "A blind payload edit can alter intent; confirm the supported schema and obtain the required review."},
      {"label": "Record the failure, correct the payload against the target model, rerun validation, and submit a reviewed retry", "verdict": "best", "outcome": "Controlled retry prepared", "explain": "This preserves the intended change while using the controller's explicit failure and schema evidence."}
    ]}
  }
}
```

## Summary
- CI/CD automates checks and moves a known artifact through release stages.
- Unit tests isolate code; integration and deployment tests cover other boundaries.
- Dockerfile instructions define an image build, while runtime configuration is supplied later.
- Keep secrets out of images, minimize privileges, and pin dependencies and images.
- Promote the tested image by digest and verify the deployed service.
