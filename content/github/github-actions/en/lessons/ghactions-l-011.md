---
id: ghactions-l-011
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-11
lang: en
title: Move build results safely between workflow jobs
summary: Choose outputs for small values and artifacts for files, then consume each through the correct job or step
  boundary.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/store-and-share-data
  title: Store and share data with workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use artifacts to share data between jobs in a workflow
  - Passing data between jobs in a workflow
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - output values used by other actions
  - GITHUB_OUTPUT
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
A software company builds a command line tool on every pull request. The test job calculates a release label and produces a package, while a later publish job needs both. The current workflow tries to read a file directly from the earlier runner and fails because each job receives a separate runner environment.
:::

## What you need to know

### Three different boundaries

A step runs inside a job on a runner. Its process can create files that later steps in the same job can see. A later step can also receive a small named output from an earlier step, provided the producer writes that value to the runner provided `GITHUB_OUTPUT` file and the workflow maps it into a step output. Steps do not share shell variables automatically. A new shell process does not inherit variables that existed only in a previous process.

Jobs are stronger boundaries. GitHub schedules jobs independently, often on different machines. A file in one job's workspace is not automatically present in another job. For a small string, declare a step output and expose it as a job output. A dependent job can then read it through the `needs` context. For files such as compiled packages, test reports, or screenshots, upload an artifact and download it in the consuming job. The artifact is stored for the workflow run and can be retrieved by another job.

These mechanisms solve different data shapes. Outputs are convenient for short metadata: a version, a boolean decision, or a generated image name. Artifacts hold file contents and directory trees. Do not try to move a large package through an output string. Do not expect an artifact download to create a named expression value without an explicit step that reads the file and sets an output.

### Step output and job output

Within a step, append a `name=value` line to the file named by `GITHUB_OUTPUT`. The runner reads that file after the step and exposes the value under the step's `outputs` context when the step has an `id`. A later step in the same job can refer to `steps.<id>.outputs.<name>`. To cross a job boundary, the producing job must map a step output under `jobs.<job_id>.outputs`. A consumer job must depend on that producer with `needs`, then use `needs.<job_id>.outputs.<name>`.

The job dependency does two things: it orders the jobs, and it makes the producer's declared outputs available to the consumer. It does not copy files. An output is a string value. Treat it as data, not shell code. If a value will be inserted into a shell command, quote and validate it for that use. Never place credentials or other sensitive values in a job output simply because the syntax permits it. Outputs can appear in workflow metadata and logs.

### Artifacts and retention

Artifacts are uploaded files associated with a workflow run. A downstream job can download them, including after switching runner machines. Give artifacts descriptive names when a run contains multiple files. Use explicit paths so the upload step does not accidentally capture unrelated workspace content. Download to a known directory and inspect the resulting layout before using the files. A glob or directory can preserve a structure that matters to a packaging command.

Artifacts are useful for passing a build product to a deployment job, retaining diagnostic output, and sharing test reports. They are not a substitute for a cache. An artifact is a workflow output that a later job or person may consume. A cache accelerates work by reusing data across runs when a key matches. If a build must publish exactly what tests validated, upload the tested package as an artifact and deploy that artifact. Rebuilding independently in the publish job can produce a different file.

Artifact retention can be set on upload and is also subject to repository or organization retention settings. Choose a duration that matches the operational need and policy. Short-lived test results may not need the same retention as a release package. Do not assume a workflow artifact is an archival system or that it persists forever. A release asset or external package repository may be a more appropriate long-term distribution location.

### Environment files

GitHub provides runner file paths such as `GITHUB_OUTPUT` for a step's outputs and `GITHUB_ENV` for environment variables used by subsequent steps. Writing a value to `GITHUB_ENV` does not change the current process's environment. It updates the environment for later steps in that job. Neither file creates cross-job state by itself. For job-to-job communication, map an output or transfer an artifact.

For multiline values, the environment-file format supports a delimiter form. A delimiter must not occur on a line by itself in the value. For arbitrary data, writing a file and uploading it is safer than building a fragile multiline output. A value from an untrusted pull request should not be treated as a command or interpolated directly into a script.

## How it works in practice

A release workflow can compute a version in a preparation job, then build a package and send both the package and version to a publish job. This compact example shows the output mapping and artifact transfer. Action references in production should follow the repository's pinning policy.

```yaml
jobs:
  prepare:
    runs-on: ubuntu-latest
    outputs:
      release_label: ${{ steps.label.outputs.release_label }}
    steps:
      - id: label
        run: echo "release_label=2.4.0" >> "$GITHUB_OUTPUT"

  build:
    needs: prepare
    runs-on: ubuntu-latest
    steps:
      - run: mkdir -p dist && printf 'package data\n' > dist/tool.txt
      - uses: actions/upload-artifact@v4
        with:
          name: cli-package
          path: dist/tool.txt

  publish:
    needs: [prepare, build]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: cli-package
          path: dist
      - name: Show inputs
        run: printf 'Publishing %s from %s\n' '${{ needs.prepare.outputs.release_label }}' 'dist/tool.txt'
```

The preparation job declares an output and maps the step's named output to it. The build job uploads a file; it does not need to be the same job that calculates the label. The publish job waits for both jobs. It retrieves the artifact by name and reads the label from `needs.prepare.outputs`. This makes the dependency graph and data transfer explicit. In a real release, verify the artifact and label against the release policy before publishing.

For data that should remain within one job, an output is often simpler than creating and uploading an artifact. For example, a test step might calculate a boolean string and a later step can conditionally run a report upload. The producer needs an `id` so that the later step can address its output. If the value is generated from user-controlled input, validate it before using it as a path, option, or command argument.

| Requirement | Mechanism | Scope and typical content |
|---|---|---|
| Pass a version string between jobs | Job output | Small metadata exposed through `needs` |
| Pass a compiled archive to deployment | Artifact | Files associated with the workflow run |
| Make a variable available to later steps | `GITHUB_ENV` | Job-local environment for subsequent steps |
| Reuse dependencies across separate runs | Cache | Performance data selected by a cache key |

:::predict Evidence: step `label` writes `release_label=2.4.0` to `GITHUB_OUTPUT`, the `prepare` job maps `steps.label.outputs.release_label`, and `publish` declares `needs: [prepare, build]`. What carries the label and what carries the package file?
Answer: The declared job output carries the small label through `needs.prepare.outputs.release_label`. The uploaded artifact carries the package file and must be downloaded by the consumer job.
:::

```oca-lab
{
  "id": "ghactions-l-011-boundary-transfer",
  "type": "branch",
  "title": "Choose the transfer for each workflow boundary",
  "prompt": "A synthetic build pipeline must deliver a label and a tested package to a later job. Match each data type to an explicit mechanism.",
  "trademark": "Illustrative GitHub Actions learning exercise using synthetic team evidence.",
  "start": "label",
  "nodes": {
    "label": {
      "prompt": "The `prepare` step has `id: label` and writes `release_label=2.4.0` to `GITHUB_OUTPUT`. The `publish` job needs this string. What must the workflow declare?",
      "choices": [
        {
          "label": "Read `steps.label.outputs.release_label` directly from the publish job.",
          "verdict": "avoid",
          "outcome": "The consumer references a step context belonging to another job.",
          "explain": "Cross-job access uses a mapped job output through the `needs` context."
        },
        {
          "label": "Map the step output as a `prepare` job output and list `prepare` in the consumer's `needs`.",
          "verdict": "best",
          "outcome": "The short value is explicitly exposed across the job boundary.",
          "explain": "A step output is scoped to its job until the producing job maps it for a dependent consumer.",
          "next": "package"
        }
      ]
    },
    "package": {
      "prompt": "The build job also produces `dist/cli.tar.gz`, which the publish job must deploy. Which transfer matches the file content?",
      "choices": [
        {
          "label": "Upload the selected package as an artifact, then download that named artifact in the publish job.",
          "verdict": "best",
          "outcome": "The exact run-produced file is transferred to its consumer.",
          "explain": "Artifacts carry files between jobs; job outputs carry small string values."
        },
        {
          "label": "Write the archive bytes as a job output and interpolate them into the publish command.",
          "verdict": "avoid",
          "outcome": "A file is forced into a metadata channel that is not designed to transport its contents.",
          "explain": "Use an artifact for the package and reserve outputs for values such as a version label."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming the next job inherits the workspace.** Jobs can run on separate machines. Upload and download files when crossing that boundary.
- **Writing to `GITHUB_OUTPUT` without a step ID.** The runner records output values, but the workflow has no convenient step name through which to reference them.
- **Declaring a step output but not a job output.** A downstream job cannot use a step context from another job. Map it in the producing job and declare the dependency.
- **Using an output for a binary file.** Outputs carry strings. Upload the package as an artifact and pass only its name or related metadata as an output.
- **Treating `GITHUB_ENV` as cross-job storage.** It affects later steps in its job. A dependent job needs an explicit output or artifact transfer.
- **Uploading a broad directory without checking its contents.** Build directories can contain temporary or sensitive files. Select the intended paths and retention deliberately.
:::

:::exam-lens Exam focus
- Choose a job output for a small value that another dependent job needs.
- Choose an artifact when a workflow must transfer one or more files between jobs.
- Trace the producer step output through the job output mapping into `needs`.
- Distinguish environment-file behavior from artifact storage and caching.
:::

## Summary

- Steps share a job runner, but separate jobs should be treated as separate workspaces.
- `GITHUB_OUTPUT` records a step output, and job outputs expose selected values to dependent jobs.
- Artifacts carry files between jobs and remain attached to a workflow run for configured retention.
- `GITHUB_ENV` updates later steps in the same job, not other jobs.
- Make transfer paths, artifact names, data sensitivity, and retention explicit.
