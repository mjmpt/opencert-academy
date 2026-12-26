---
id: awsdop-l-005
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-2
lang: en
title: Configure CodeBuild test reports and preserve evidence
summary: Connect test execution, report discovery, and result retention in CodeBuild.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - automating unit tests and code coverage
  - measuring application health based on application exit codes
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
  title: Test reports in AWS CodeBuild
  checked: '2026-12-13'
  expect:
  - create reports in CodeBuild
  - A report expires 30 days after it was created
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: '2026-12-13'
  expect:
  - report-group-name-or-arn
  - 'version: 0.2'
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
A healthcare software team runs unit tests in AWS CodeBuild after every merge. The build log shows that a command completed, but reviewers cannot see which test cases failed or whether coverage changed. Audit staff also need test evidence after the console report has aged out. The platform engineer must configure reports, preserve raw results for the required retention period, and ensure the build status still reflects a failed test.
:::

## What you need to know

### A report is structured test evidence

CodeBuild can create reports with details about tests executed during a build. AWS documents unit, configuration, and functional tests as examples. The testing framework creates a report file, and the buildspec tells CodeBuild where to find it and which format it uses. Supported formats include JUnit XML, NUnit XML, NUnit3 XML, TestNG XML, Cucumber JSON, and Visual Studio TRX formats. The report group organizes reports from repeated runs so a team can troubleshoot failures and view trends such as failure rates.

The report is not the test runner. Your build commands still need to execute the tests and produce a supported result file. If the file path or report format is wrong, the underlying test command may have run while the report remains unavailable. Treat report discovery as a separate configuration check. In a pull request, confirm both that a failing test makes the build fail and that the report exposes the individual failing case.

A report group can be named in the buildspec, and CodeBuild creates it when a report is generated if it does not already exist. A buildspec can also identify an existing report group by ARN. Reports help diagnose one execution, and a series of reports can show trends. Keep the report name stable for the logical test suite. Creating a different group for every commit fragments the evidence and makes comparison harder.

### Retention and raw result export

The CodeBuild test report has a 30-day viewing period. If the organization must keep test results longer, the documentation describes exporting raw result files to an Amazon S3 bucket. The report group specifies bucket information for that export, and the CodeBuild service role needs permission to upload there. This is a separate access decision from whether a developer can view the report in the console.

Retention requirements should distinguish the short-term report view from retained raw files. Confirm the bucket, lifecycle policy, encryption controls, and access permissions with the organization’s records policy. A report that disappears after its documented period may be appropriate for routine diagnostics, but it does not satisfy a longer evidence requirement by itself. Retaining raw files also does not automatically make them easy to search, so define a naming and indexing approach that associates the output with project, revision, and build run.

### Buildspec responsibilities

A buildspec is a YAML collection of build commands and related settings. The default source-controlled filename is `buildspec.yml` at the source root, though project and action configuration can point elsewhere. The buildspec includes phases for commands and may include a `reports` section that describes report files. The `version` field identifies the buildspec format; AWS recommends version `0.2` when possible.

Commands return exit codes to the build environment. A test framework that reports failures but exits successfully can create a misleading green build. Verify the framework’s exit behavior, especially when wrapping tests in shell pipelines or scripts. The build should fail when a required check fails, while post-test steps should still collect logs or report files where possible. Keep cleanup and evidence collection from accidentally masking the original failure.

CodePipeline’s CodeBuild action runs buildspec commands in a CodeBuild container. Its input artifacts are available to those commands, and its output artifacts can be handed to later actions. An alternate buildspec can be configured for one action execution, which means the pipeline configuration itself can change what commands run. Limit who can modify the pipeline or override the buildspec, and store the intended buildspec in a trusted, reviewable location.

## How it works in practice

A Java service uses a test runner that writes JUnit XML to `target/surefire-reports/`. The buildspec invokes the test command and points a report group to the XML files. The code below is a pattern; adjust the report file path to match the actual test runner output and repository layout.

```yaml
version: 0.2
phases:
  build:
    commands:
      - mvn test
reports:
  unit-tests:
    files:
      - target/surefire-reports/TEST-*.xml
    file-format: JUNITXML
```

Before enabling the stage as a merge gate, run a known passing test and a controlled failing test in a nonproduction branch. Verify that both builds end with the expected status. Open the report and confirm the test case name and failure detail appear. A configuration that merely archives XML as a generic artifact may preserve bytes, but it does not create the structured CodeBuild report view. If the report does not appear, inspect the build log, working directory, test output path, and report format configuration.

For retention beyond the report’s viewing period, configure a report group with the approved S3 destination and allow the CodeBuild service role to write there. Keep the role limited to that bucket or prefix where the policy design permits. Run a test build, then verify the exported raw file exists and is readable by the intended evidence reviewers. Do not solve an access problem by granting the build role broad access to unrelated buckets.

Create a run record that captures the Git revision, pipeline execution, test report group, and output artifact identifier. A report without source context is hard to connect to the change it validated. If the pipeline has multiple input artifacts, set the intended primary source so CodeBuild reads the expected buildspec and source directory. Verify output artifact identifiers match those declared by subsequent pipeline actions.

The team also handles partial test failures. Test commands should exit nonzero when required assertions fail. A `finally` command or a later diagnostic process can upload logs, but it must not convert a failed required test into success. Separate optional diagnostics from required gates, and label them accordingly. That preserves a simple operational rule: a green gate means the required checks completed and passed, while diagnostics provide more context about a failed run.

## Comparison

| Evidence mechanism | What it provides | Retention or use |
|---|---|---|
| Build log | Command output and execution context | Useful for immediate troubleshooting |
| CodeBuild test report | Structured test cases, status, and failure detail | Report view expires after 30 days |
| Exported raw result file | Original machine-readable result data | Can be retained in S3 without report expiry |
| Pipeline artifact | Files passed to later actions | Useful for tested packages and downstream stages |

### Following one report to its source

A build runs a unit test command that writes `reports/unit.xml`. The buildspec report group must point to that generated file and use the expected report format. The operator checks the command exit status, the report path, the CodeBuild report result, and the retained build logs. If the command passes but the report is absent, the team fixes discovery before using the report as audit evidence. The test command and report configuration are different responsibilities: one creates results, and the other tells CodeBuild how to find and publish them. The pipeline should fail when test execution fails, while the report helps reviewers inspect individual cases and trends. Retention also matters. The team exports longer-lived evidence to its approved record system when the CodeBuild report lifetime does not meet its audit window.

:::predict Evidence: A CodeBuild run exits successfully, but the report group contains no new test report. The buildspec points to a report path that differs from the generated filename. Should the pipeline treat this as verified test evidence?
No. Correct the report discovery path and rerun the build. A successful command does not prove that the configured report was found or retained.
:::

:::warning Common pitfalls
- **Assuming the test command creates a CodeBuild report automatically.** Configure report files and format in the buildspec.
- **Using a stale or incorrect output path.** Confirm the runner’s actual working directory and generated filenames.
- **Keeping only the console report for a long audit period.** Export raw result files to an approved S3 bucket when longer retention is required.
- **Forgetting the service role’s upload permission.** Test the report export with the project role and scope it to the approved destination.
- **Allowing a wrapper to hide a failing exit status.** Test both passing and failing cases before enforcing the gate.
- **Changing the buildspec through an unreviewed override.** Restrict pipeline configuration changes and use a trustworthy source location.
:::

:::exam-lens Exam focus
- Match a supported test-result format and file path to a CodeBuild report configuration.
- Distinguish report generation from the test runner and from generic artifact storage.
- Account for the 30-day report viewing period and use S3 export for longer raw-result retention.
- Preserve failure status while collecting useful diagnostics.
- Understand that the CodeBuild pipeline action executes buildspec commands in its container.
:::

## Summary

- CodeBuild reports add structured test details to build execution evidence.
- The buildspec names report files and format, while the test runner produces those files.
- Test reports are viewable for 30 days; export raw data to S3 for longer retention.
- The CodeBuild service role needs permission for configured S3 exports.
- Validate exit status and report discovery using both passing and failing test runs.
