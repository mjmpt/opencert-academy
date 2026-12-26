---
id: awsdop-l-002
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-1
lang: en
title: Build repeatable pipelines with scoped access
summary: Configure build actions, buildspecs, and secret access without placing credentials in source or logs.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Setting up build processes
  - Managing build and deployment secrets
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: '2026-12-13'
  expect:
  - A buildspec is a collection of build commands
  - We strongly discourage the storing of sensitive values in environment variables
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
A healthcare software team has a CodePipeline that invokes CodeBuild to compile a service and package a migration bundle. Builds work on one engineer's workstation but fail intermittently in the managed environment. The buildspec also contains a temporary database password copied during troubleshooting. The release manager needs deterministic build steps and a safe way for the build to retrieve credentials only when required.
:::

## What you need to know

### What belongs in the build

A build action performs controlled work on an input revision. AWS CodeBuild reads a buildspec, a YAML collection of commands and related settings. By default, a repository buildspec is named `buildspec.yml` at the source root, though a project can point to another path. The file can define phases such as install, pre_build, build, and post_build, along with reports and artifacts. A buildspec should express the steps needed to produce the result and should be reviewed as code.

Determinism starts with declared inputs. Pin or otherwise control compiler and dependency versions, use a known build image, and avoid downloading unreviewed scripts from mutable locations during a release. These are engineering controls, not a guarantee that every external dependency is immutable. Separate build output from diagnostic output. Configure the artifacts that downstream actions need, and reports that help assess test results. A successful command exit code indicates the command completed according to its own behavior; it does not prove that a test suite covered the necessary risks.

A CodeBuild project has a service role that grants the build environment access to AWS resources. Keep this identity distinct from the CodePipeline service role. The pipeline role orchestrates actions and artifacts; the CodeBuild role grants build-time access such as reading a particular secret or publishing an image. If the build does not need to modify infrastructure, its role should not have deployment permissions. Where a build must publish an artifact, restrict write access to the intended repository or bucket and avoid broad resource wildcards when resource-level controls are available.

### Secret retrieval and log exposure

Do not put passwords, tokens, private keys, or long-lived AWS credentials in source files or plain text project variables. CodeBuild supports references to AWS Systems Manager Parameter Store and AWS Secrets Manager values in the build environment or buildspec. The build role needs permission to retrieve the selected values, and encrypted parameters may also require the relevant decrypt permission. Keep access narrowly scoped by secret ARN or parameter path. Retrieval permission is an authorization to disclose the value to the build process, so only trusted branches and controlled build definitions should receive it.

Secret masking in logs is not a substitute for keeping secrets out of logs. AWS notes that masking matches the exact stored value. If a command transforms a secret, such as encoding it or concatenating it into another string, the transformed output may not be masked. Avoid shell tracing around secret use, do not print environment dumps, and ensure tools do not echo credentials in errors. Prefer short-lived credentials or role-based service access over static keys wherever the integration supports it. Rotate a secret if it appears in logs or source history.

Build environment variables have precedence rules. Values supplied when starting a build can override project-level values, and project-level values can override values in a buildspec. This matters when debugging a pipeline: inspect the effective configuration and overrides rather than only the file in Git. AWS also reserves environment names beginning with `CODEBUILD_`, so projects should not define their own values with that prefix. Avoid using `PATH` incorrectly; a replacement value may discard the image's existing path rather than append to it.

| Build concern | Recommended control | Operational reason |
|---|---|---|
| Build commands | Versioned buildspec reviewed with source | Changes to the process are auditable |
| Dependencies | Declared versions and controlled sources | Reduces unexplained variation between runs |
| AWS access | Dedicated least-privilege CodeBuild role | Limits impact of compromised build steps |
| Sensitive values | Secrets Manager or Parameter Store references | Avoids plaintext in source and project settings |
| Outputs | Explicit artifact and report paths | Makes downstream inputs and test evidence clear |

## How it works in practice

A service repository can keep its build instructions at the root and declare phases and outputs. A simplified example is:

```yaml
version: 0.2
phases:
  install:
    commands:
      - ./ci/install-tools.sh
  pre_build:
    commands:
      - ./ci/check-dependencies.sh
  build:
    commands:
      - ./ci/test.sh
      - ./ci/package.sh
artifacts:
  files:
    - build/release.zip
```

The commands are examples from the team's own repository, not AWS built-ins. The build image must contain the shell and tools those scripts need. Keep scripts idempotent where possible so a retry does not corrupt a shared resource. Do not use the build to make uncontrolled production changes as a side effect of packaging.

If a test integration needs a password, store it in an approved secret store and map a build variable to the secret reference. Ensure only the required secret can be read by the project role. The application test should pass the value directly to the test process without printing it. The build logs should show command names, outcomes, and non-sensitive diagnostics. Review the buildspec, role policy, project environment settings, and start-build overrides together when investigating an unexpected credential or configuration value.

A common failure is a build role missing access to a parameter. Check the build phase and its error first, then verify the exact secret name, region, account, and role policy. Do not solve the issue by granting unrestricted secret access to every build. Another common failure is an artifact path mismatch: the build succeeds, but a later action receives no expected file. Match artifact declarations to files actually created and test the pipeline using the same build image and source shape as the production project.

For release assurance, capture the source revision, project image, build identifier, test reports, and artifact identifier. A package that passes in a developer shell but fails in CodeBuild is evidence that the environments differ. Compare runtime versions, environment variables, network access, and dependency resolution. Correct the declared build environment instead of introducing undocumented manual steps. That makes later rebuilds more predictable and improves incident investigation.

:::predict Evidence: A CodeBuild project fails after a developer adds a token to a buildspec environment variable. The build log shows no token, but the value is stored as ordinary configuration. Is the value safe to keep there?
No. Remove it from ordinary environment configuration, rotate it if it may have been exposed, and retrieve the secret through an approved secret store with narrowly scoped project access.
:::

```oca-lab
{
  "id": "awsdop-002-branch",
  "type": "branch",
  "title": "Choose the next release control",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The build role can read a secret, but the build log contains a command that prints its environment. What is the next action?",
      "choices": [
        {
          "label": "Keep the command because the project is private.",
          "verdict": "avoid",
          "outcome": "The credential can remain in retained logs.",
          "explain": "Project visibility does not make log output an appropriate secret channel."
        },
        {
          "label": "Remove the output, rotate the exposed value, and restrict secret access to the project role.",
          "verdict": "best",
          "outcome": "The credential is no longer printed and its access is bounded.",
          "explain": "A secret store does not protect a value that the build deliberately writes to logs.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The build also needs permission to publish one staging artifact. Which scope should the owner grant?",
      "choices": [
        {
          "label": "Grant the project role access to the staging artifact location and required operation only.",
          "verdict": "best",
          "outcome": "The build can publish its output without unrelated access.",
          "explain": "The role should match the action responsibility."
        },
        {
          "label": "Grant administrator access so future builds do not fail.",
          "verdict": "avoid",
          "outcome": "The build identity gains unrelated authority.",
          "explain": "Convenience does not justify broad permissions."
        }
      ]
    }
  }
}
```

### A scoped build secret

A packaging build needs read access to a private dependency registry. The project uses a dedicated service role and retrieves the credential at runtime from the configured secret store. The role can read that one secret, while a separate deployment role can update only the staging service. The buildspec names the secret reference and runs the package command, but does not print the value or place it in source control. The project owner reviews build logs and environment settings after a failed run because shell tracing or diagnostic output can reveal values even when the configuration itself is protected. When the credential rotates, the secret value changes centrally and the build definition remains unchanged. This keeps credential lifecycle separate from application revisions and limits the impact of a compromised build identity.

:::warning Common pitfalls
- **Placing credentials in buildspec YAML.** Store sensitive values in a secret service and reference them through scoped role permissions.
- **Assuming masking prevents every leak.** Transformed or concatenated values may not match the stored secret string.
- **Granting the build role deployment administrator access.** Use separate roles and grant only the publishing or retrieval permissions needed.
- **Ignoring build overrides.** Start-build values can take precedence over project and buildspec values.
- **Declaring artifacts that are not created.** Confirm the output path and downstream action input names.
:::

:::exam-lens Exam focus
- Explain how CodeBuild uses a buildspec and produces artifacts or reports.
- Separate pipeline orchestration permissions from build-time permissions.
- Select Parameter Store or Secrets Manager references for sensitive values.
- Diagnose configuration drift between project settings and repository instructions.
:::

## Summary

- A buildspec defines commands and settings that CodeBuild runs for a build.
- Keep build instructions versioned and make their inputs explicit.
- Use the CodeBuild role for narrowly scoped access to resources and secrets.
- Plain environment variables and logs can expose sensitive values.
- Verify effective overrides and artifact paths when a pipeline behaves unexpectedly.
