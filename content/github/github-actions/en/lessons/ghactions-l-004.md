---
id: ghactions-l-004
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-4
lang: en
title: Workflow commands and environment scope
summary: Pass computed values safely between steps and jobs using environment files, outputs, and artifacts.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.needs
  - if conditional
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions
  checked: '2026-12-13'
  expect:
  - GITHUB_ENV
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
A logistics company has a workflow that builds a container image and runs an integration test. The test discovers the image tag from the current commit, but the next step prints an empty value. A second workflow step needs a generated release note fragment. The administrator must distinguish a step-local shell variable from a value intentionally passed to later work, and decide whether the value belongs within one job or across jobs.
:::

## What you need to know

### Environment scopes

GitHub Actions supports workflow, job, and step `env` mappings. A workflow-level variable is available throughout the workflow, a job-level variable applies to that job, and a step-level variable applies only while that step executes. When names overlap, the most specific applicable scope wins. This gives a job a way to override a general default and a step a way to narrow a value further.

The `env` context lets expressions read custom variables in supported workflow fields. Once a step runs on a runner, its shell uses the platform's environment syntax: `$NAME` in Bash and `$env:NAME` in PowerShell. These are separate evaluation environments. A runner variable cannot be used in a job-level `if` because the runner has not started when GitHub decides whether to dispatch that job. Use a context available to the condition, such as `vars` or a job output, when orchestration needs a value.

Default environment variables supplied by GitHub are not all available through the `env` context because they are not defined by the workflow's `env` key. The `github` context exposes event and repository metadata for expression use. In shell commands, many default variables are available directly in the runner environment. Choose the documented interface for the field being populated rather than assuming contexts and process variables are interchangeable.

### Workflow commands and environment files

Workflow commands let a running action or shell step communicate instructions to the runner. GitHub uses environment files for several of these operations. Writing a name and value to the path in `GITHUB_ENV` makes that environment variable available to subsequent steps in the same job. The step that writes the entry does not receive the new value through that mechanism; it must use its current shell variable if it needs the value immediately.

A typical Bash producer might append a line to the file named by `GITHUB_ENV`, then a later step reads the exported value. The file path is provided by the runner. Do not hard-code an assumed runner temp path. Likewise, use the appropriate syntax for PowerShell when a workflow runs on Windows. The mechanism is designed for later steps in the job, not as a cross-job transport.

Outputs serve a different purpose. A step with an `id` can set an output, and a job can expose an output derived from that step. A downstream job can then access it through the `needs` context, provided it declares the producer in `needs`. Outputs suit small values such as a calculated image tag or a deployment target. For a file, directory, or large test report, use artifacts. These mechanisms communicate different kinds of data and should not be confused.

### Scope is also a security boundary

An environment variable is not automatically secret. A value placed in a plain `env` mapping may appear in logs if a command prints it. Store credentials in GitHub Secrets and expose them only to the step or job that needs them. Avoid passing a secret through an output or writing it into an artifact. Scope short-lived sensitive values narrowly and avoid debugging commands that dump the full environment.

Expressions and shell interpolation also have different trust boundaries. If untrusted input is inserted directly into a `run` script, it may become shell syntax. Prefer passing values through an environment variable and quoting them safely in the script. A workflow command that writes dynamic content to an environment file must also account for delimiters and newlines; a multiline value requires the documented delimiter format and a delimiter that cannot occur in the value.

## How it works in practice

The image builder computes a tag from the commit SHA. A shell variable is available within the current step, but a separate step process cannot inherit it merely because both steps are in the same job. The builder writes the value to `GITHUB_ENV`, and the following step receives it. If a later job needs the tag, define a step output and then a job output instead.

```yaml
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - name: Calculate image tag
        run: |
          image_tag="${GITHUB_SHA::12}"
          echo "IMAGE_TAG=$image_tag" >> "$GITHUB_ENV"

      - name: Run integration test
        env:
          REGISTRY: ghcr.io/example
        run: ./scripts/test-image.sh "$REGISTRY:$IMAGE_TAG"
```

Here the tag becomes available to the second step, not retroactively to the first. `GITHUB_SHA` is a runner-provided variable, and the script uses Bash syntax because the sample runs on Ubuntu. If the workflow uses PowerShell, its environment syntax differs. Keep generated values restricted to the consumers that need them rather than promoting every temporary value to workflow scope.

For cross-job use, the design changes. The producer step needs an `id`; it writes an output using the documented output mechanism. The job maps that step output to a named job output. A dependent job can read it with `needs.build.outputs.image_tag`. This is metadata transfer. If the consumer must inspect the image archive itself, publish or push the image to a registry or transfer the relevant file as an artifact.

Before merging, validate the value path end to end. Identify who creates it, which process owns it, its scope, and whether it is a scalar or a file. Then inspect the exact syntax for the runner shell. A successful echo does not prove that the following job can access the value, and a value present in the Actions expression context may not be a shell variable unless it is explicitly mapped.

### Choosing a communication method

| Need | Mechanism | Reach |
|---|---|---|
| Static configuration | `env` mapping | Workflow, job, or step according to placement |
| Computed value for later steps | `GITHUB_ENV` | Subsequent steps in the same job |
| Small value from one job to another | Step output mapped to job output | Dependent jobs through `needs` |
| File or directory between jobs | Artifact upload and download | Jobs that explicitly transfer it |

### Trace a value from producer to consumer

When a value appears empty, first identify where it is created and which process needs it. A Bash variable such as `image_tag` belongs to the shell process that calculated it. A later step is a separate process, so the variable is not automatically inherited just because the steps share one job. Writing the value to the runner-provided `GITHUB_ENV` file makes it available to subsequent steps in that job. The writing step can still use its current variable, but it should not expect the environment-file entry to change its own environment retroactively.

A later job is a different boundary. Use an identified step output and map it to a job output when the consumer needs a small value such as a tag. Declare the producer in the consumer's `needs` so ordering and access are explicit. If the consumer needs image bytes, a report, or another file, transfer that artifact or use an image registry. A scalar output is metadata, not a file transport.

Keep the value's trust and sensitivity in the same review. A commit-derived tag is data, but if a value comes from an event or dispatch input, pass it through a mapped environment variable and quote it in shell code rather than interpolating it into script text. Do not write credentials to `GITHUB_ENV`, job outputs, or artifacts. Record the producer, consumer, scope, and type so another maintainer can diagnose an empty value without dumping the runner environment.

:::predict Evidence: the first Ubuntu step computes `image_tag` from `GITHUB_SHA` and appends it to `GITHUB_ENV`; a later step in the same job reads it, but a separate job needs the tag too. What transport is required at each boundary?
Answer: `GITHUB_ENV` makes the value available to later steps in the same job; for the separate job, expose a step output as a job output and declare the producer in `needs`.
:::

```oca-lab
{
  "id": "ghactions-l-004-value-scope",
  "type": "branch",
  "title": "Move a computed image tag safely",
  "prompt": "Use the synthetic producer and consumer evidence. Choose a mechanism that matches both value type and scope.",
  "start": "steps",
  "nodes": {
    "steps": {
      "prompt": "A Bash step calculates `image_tag` and writes it to `GITHUB_ENV`; the next step in the same job sees it. A separate job also needs the tag. What is the correct cross-job design?",
      "choices": [
        {
          "label": "Map an identified step output to a job output and declare the producer in the consumer job’s `needs`.",
          "verdict": "best",
          "outcome": "The small scalar value crosses the job boundary through declared metadata.",
          "explain": "`GITHUB_ENV` reaches later steps in the same job, not another job.",
          "next": "type"
        },
        {
          "label": "Assume the runner environment is shared by every job in the workflow.",
          "verdict": "avoid",
          "outcome": "The separate job cannot rely on the producer’s runner process.",
          "explain": "Jobs use separate runner execution contexts."
        }
      ]
    },
    "type": {
      "prompt": "A different consumer now needs the image archive bytes, not just the tag string. Which mechanism should carry that value?",
      "choices": [
        {
          "label": "Put the archive bytes into a job output and treat it like the tag.",
          "verdict": "avoid",
          "outcome": "A metadata output is used for the wrong data type.",
          "explain": "Use artifacts or a registry when a later job needs file content."
        },
        {
          "label": "Publish or transfer the image through a registry or artifact mechanism, then have the consumer retrieve it explicitly.",
          "verdict": "best",
          "outcome": "The file content is transferred through a mechanism intended for artifacts.",
          "explain": "Job outputs are suited to small values, not file or directory transport."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Expecting a shell assignment to persist between steps.** Each step runs in its own process. Write the value to `GITHUB_ENV` for later steps in that job.
- **Expecting `GITHUB_ENV` to cross job boundaries.** It does not. Publish a job output for a small value or an artifact for files.
- **Using `$NAME` in PowerShell.** PowerShell reads environment variables with `$env:NAME`; match the runner shell.
- **Using runner variables in orchestration expressions.** A job condition is evaluated before runner startup. Use a supported context or job output.
- **Treating a plain environment variable as protected secret storage.** Use the Secrets context for credentials and limit where they are exposed.
:::

:::exam-lens Exam focus
- Compare workflow, job, and step environment scopes and their precedence.
- Explain why a value written through `GITHUB_ENV` appears only in subsequent steps of that job.
- Select step and job outputs for small cross-job values.
- Distinguish outputs from artifacts when data is a file.
- Recognize the boundary between GitHub expression evaluation and shell expansion.
:::

## Summary

- `env` scope follows where the mapping appears, with narrower values taking precedence.
- Runner shell variables and Actions contexts are evaluated at different stages.
- `GITHUB_ENV` passes values to subsequent steps in one job.
- Outputs carry small values across declared job dependencies; artifacts carry files.
- Credentials belong in secrets and should be exposed only to required work.
