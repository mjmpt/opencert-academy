---
id: lpidev-l-011
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.4
lang: en
title: Preserve build evidence between pipeline jobs
summary: Separate source, build outputs, test reports, caches, and release artifacts in a multi-job workflow.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  checked: '2026-12-13'
  expect:
  - A workflow is a configurable automated process made up of one or more jobs
  - To run jobs sequentially, you can define dependencies on other jobs
- url: https://docs.github.com/en/actions/tutorials/store-and-share-data
  title: Store and share data with workflow artifacts
  checked: '2026-12-13'
  expect:
  - Use artifacts to share data between jobs in a workflow and store data once that workflow has completed
  - The output of building and testing your code often produces files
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
A small payment processor runs tests in separate Linux and Windows jobs. The Linux job builds a command line tool, but the Windows job cannot find the executable because each job receives a separate workspace. An engineer “fixes” the issue by rebuilding in every job, while the release job later downloads an unlabelled file from an old run. The team needs an explicit way to pass the intended output and its test evidence through the workflow.
:::

## What you need to know

### Jobs do not share files by assumption

A workflow describes automated jobs and their steps. Jobs may run on different workers, at different times, and in parallel. Their filesystems are not a shared durable workspace unless the platform specifically provides one and the workflow configures it. A job that checks out source can rebuild a result, but independent rebuilds can vary if dependencies, compiler versions, or external inputs are not controlled.

An artifact is a named output that a workflow uploads for later use or inspection. Build archives, test reports, coverage results, and deployment bundles are common examples. A later job can download an artifact created by an earlier job. That transfer is explicit, making the dependency visible and allowing the workflow to fail if the required output is absent.

A cache serves a different purpose. A cache can speed repeated work by reusing data such as downloaded dependencies. It is an optimization, not the authoritative output of a build. A cache can be evicted, be unavailable to a job, or contain entries keyed for another environment. The build must still work when the cache is empty. Do not deploy a cache entry as if it were the release bundle.

### Provenance and repeatability

A release package should be traceable to a source revision, build environment, and pipeline result. Record the commit identifier and, where applicable, a version or digest with the package. Use immutable identifiers when another job consumes an output. A moving label such as `latest` can point to a different file by the time the release job runs.

Build once and promote the same output through later checks when practical. If each environment rebuilds independently, the development build that passed tests may differ from the production package. Promotion means taking a previously validated artifact and moving it to another stage or repository while preserving its identity. It does not mean skipping environment-specific validation, such as a deployment smoke check.

Artifacts also support diagnosis. A test report can show which case failed; a coverage report can help find untested paths; a binary can support reproduction. Retention should reflect the purpose and storage constraints. Keep release packages according to release policy, and short-lived diagnostic outputs only as long as needed. Avoid including secrets or private data in artifacts because authorized artifact readers may not be the same people who can read the original runtime environment.

### Testing layers and evidence

A build succeeding means the toolchain produced output. It does not show that the application behaves correctly. Unit tests check small pieces quickly. Integration tests exercise components together, often with databases, message brokers, or service dependencies. End-to-end tests validate a user-visible flow but tend to cost more and can be more sensitive to environment problems. Static analysis and formatting checks identify other classes of defects. A sound pipeline uses checks suited to risk, rather than treating one test type as a substitute for all others.

Keep test reports separate from deployable files. A release upload should have a narrow allowlist of expected outputs. A broad wildcard can accidentally include logs, environment files, private test fixtures, or a stale package. Inspect the contents before publication and configure appropriate artifact access and retention.

## How it works in practice

A team builds once, uploads the package, and then lets a deployment job download it. In this GitHub Actions example, `needs` establishes that the deployment job waits for the build job. The artifact name identifies the expected output rather than relying on an incidental workspace file.

```yaml
name: verify-and-release
on:
  push:
    branches: [main]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test package
      - uses: actions/upload-artifact@v4
        with:
          name: service-bundle
          path: dist/service.tar.gz
  deploy:
    needs: build
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: service-bundle
      - run: ./deploy.sh service.tar.gz
```

This compact example omits environment protections and cloud authentication. In production, the team limits the deployment job to an approved environment, uses a scoped identity, validates the archive, and retains the commit identifier alongside release records. The artifact path and the deploy command must agree about where the downloaded file appears. If the artifact action or workflow syntax changes, consult current vendor documentation and update the reviewed file.

For a cross-platform test matrix, build a portable package once if the build truly produces a platform-neutral artifact. If the output is platform-specific, build each target explicitly and give every artifact a distinct name that includes the operating system and architecture. The test job should consume the correct target. A matrix that overwrites a single artifact name may cause one platform’s output to replace another’s or make collection ambiguous.

When a job fails to find a file, inspect its working directory, artifact upload path, job dependency, and download destination. Do not add a blind retry before establishing whether the file was ever created. When the deployed version appears stale, compare the commit and artifact identity in the workflow run with the version running in the environment. This separates artifact transfer errors from deployment configuration errors.

### Classifying pipeline files

| Item | Purpose | Failure or absence behavior |
|---|---|---|
| Source checkout | Supplies a revision to a job | Job must select the intended commit |
| Build artifact | Carries an output to later jobs | Required consumer should fail if missing |
| Test report artifact | Preserves diagnostic evidence | Does not itself prove all tests passed |
| Dependency cache | Reduces repeated download or compile work | Build must remain correct when cache misses |


### Worked diagnostic: a passing report is paired with the wrong package

The release job reports that Linux and Windows checks passed, but the package manifest identifies commit `a42f91e` while the test report names `a42f90b`. The archive checksum is stable across two downloads, so the transfer is repeatable; the source relationship is still unclear. A file with a valid checksum is not necessarily the file that the passing job tested. Do not repair this by renaming the archive or attaching the passing report to it.

Pause publication and preserve the workflow run identifiers, both commit IDs, artifact name, digest, upload and download paths, and test report. Inspect the build job's checked-out revision and whether the artifact was uploaded by that same run. Confirm the deployment job depends on the intended build job and consumes that artifact by an unambiguous name. If the artifact came from another run, identify how that reference was selected and correct the workflow so the consumer fails when the required current-run output is missing. Keep the original artifacts and logs for the incident record.

After the pipeline change, rerun against one commit and verify the evidence chain: the checked-out revision, test report, package metadata, and artifact digest all belong to the same run. Then confirm a missing artifact or mismatched run cannot proceed to publication. This tests both the expected path and the failure gate. Retain the report and package according to their separate roles, and avoid placing credentials or private test data in either artifact.
:::predict Evidence: the package metadata names commit `a42f91e`, but the passing test report names `a42f90b`. What should be preserved and checked before release?
Hold publication. Preserve the run IDs, commits, artifact name and digest, and report. Verify which revision produced the package and make the consumer require the artifact from that validated run.
:::

```oca-lab
{
  "id": "lpidev-l-011-match-artifact-to-test",
  "type": "branch",
  "title": "Match a package to its test evidence",
  "prompt": "Follow the artifact identity evidence before allowing publication.",
  "start": "mismatch",
  "nodes": {
    "mismatch": {
      "prompt": "The passing report names commit `a42f90b`, while package metadata names `a42f91e`. What should the release owner do first?",
      "choices": [
        {
          "label": "Rename the package and attach the passing report so the release record is complete.",
          "verdict": "avoid",
          "outcome": "The source mismatch is hidden rather than explained.",
          "explain": "A report must not be assigned to an artifact built from another revision."
        },
        {
          "label": "Download the package again and publish it if the checksum matches.",
          "verdict": "avoid",
          "outcome": "A stable digest proves repeatable bytes, not that those bytes passed the named tests.",
          "explain": "Keep artifact identity and test evidence linked to the same run and revision."
        },
        {
          "label": "Hold publication and preserve run IDs, commits, digest, upload path, and report while tracing the producing job.",
          "verdict": "best",
          "outcome": "The release remains blocked until its evidence chain is known.",
          "explain": "Establish which checked-out revision produced the artifact and report before correcting workflow references.",
          "next": "gate"
        }
      ]
    },
    "gate": {
      "prompt": "The mismatch came from a stale artifact reference. What should the revised pipeline prove before publication?",
      "choices": [
        {
          "label": "That the package consumer can use any artifact with the expected filename.",
          "verdict": "avoid",
          "outcome": "A stale artifact could still be selected.",
          "explain": "A filename is not a unique run or source identity."
        },
        {
          "label": "That the consumer downloads the named output from the current validated run and blocks when it is missing.",
          "verdict": "best",
          "outcome": "The dependency is explicit and absence prevents publication.",
          "explain": "Verify the checked-out commit, report, package metadata, and digest together."
        },
        {
          "label": "That the cache contains a package from a recent run.",
          "verdict": "avoid",
          "outcome": "A cache is not authoritative release evidence.",
          "explain": "Use a named artifact produced and validated by the intended workflow run."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming the next job inherits files.** Explicitly upload and download outputs or rebuild under controlled inputs.
- **Deploying a cache entry.** Use an artifact produced by the current validated run as the release input.
- **Using ambiguous artifact names.** Include a meaningful component and target when multiple outputs exist.
- **Publishing broad directory globs.** Enumerate release files and inspect archives for secrets and unrelated data.
- **Rebuilding after approval.** Promote the tested package or make the later build a separately validated result.
- **Keeping outputs indefinitely.** Set retention according to whether the file is diagnostic, intermediate, or an official release.
:::

:::exam-lens Exam focus
- Explain how jobs exchange build outputs and reports.
- Distinguish an artifact from a dependency cache.
- Identify the provenance needed to connect a release to its source.
- Choose checks that provide evidence beyond compilation.
:::

## Summary

- Independent jobs need an explicit way to share files.
- Artifacts carry named workflow outputs; caches only accelerate repeat work.
- Release evidence should identify the source revision and package being promoted.
- Use narrow artifact paths and appropriate retention and access controls.
- A test report informs diagnosis but does not replace a successful gate.
