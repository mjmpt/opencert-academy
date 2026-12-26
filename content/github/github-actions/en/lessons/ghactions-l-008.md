---
id: ghactions-l-008
exam: github-actions
objective_ids:
- gha-author-8
lang: en
title: Evaluate expressions without exposing secrets
summary: Separate workflow expression processing from runner execution and keep untrusted input out of scripts.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/expressions
  title: Expressions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You need to use specific syntax to tell GitHub to evaluate an expression rather than treat it as a string
  - You can evaluate expressions in workflows and actions
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "use contexts with expressions to perform initial processing before the job is routed to a runner for execution"
  - "When using the whole github context, be mindful that it includes sensitive information such as"
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "credentials being used within workflows have the least privileges required"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Scenario
A software vendor accepts pull requests from community contributors and runs tests on each proposal. A workflow embeds the pull request title directly inside a shell command to label a test report. A crafted title could alter the command, and the team also wants a job condition based on changed metadata without starting a runner unnecessarily.
:::

## What you need to know

### Expressions are evaluated by Actions

An expression combines literals, context references, operators, and functions. The expression syntax `${{ ... }}` tells GitHub Actions to evaluate the content. The result can populate supported workflow keys or be passed into a runner environment. Some positions such as an `if` conditional recognize expressions without the wrapper, but use the documented syntax for the particular key. A plain string that resembles an expression is not automatically evaluated in every location.

Expression evaluation and shell execution occur at different stages. GitHub can evaluate a job-level `if` condition before routing that job to a runner. The runner later executes each `run` script in its shell. Contexts available during workflow processing let a condition select work before machine allocation. Shell variables, by contrast, are available only once a process is running. Therefore a value suitable in a job condition is not necessarily a shell environment variable, and a shell variable cannot make a pre-run job decision.

Context availability also varies by workflow key. A step condition can use information about the job, steps, and other permitted contexts, while another key may support a narrower set. Check the context availability table rather than guessing. Missing context properties can evaluate to an empty string, which can quietly change a condition. Test assumptions with safe, non-secret values and make conditions explicit.

### Expressions are not a shell sanitizer

An expression can insert data into a workflow field, but that does not make the inserted text safe for a command interpreter. Pull request titles, branch names, labels, commit messages, and other event fields may be controlled by an untrusted contributor. If an expression inserts one of these values directly into a `run:` script, the runner parses the resulting script as shell code. Quoting inside the original YAML may not protect against content that was interpolated before the shell sees the script.

A safer pattern moves untrusted data into an environment variable and refers to the variable using shell quoting. The shell then treats the expansion as a value rather than parsing it as new source syntax. Validate the value against the format the task needs. For example, if a downstream tool accepts only a short label, reject newlines and unexpected characters before using it. Avoid writing the value into a command argument through unsafe concatenation.

### Handle secrets through narrow paths

The `secrets` context exposes secrets made available to a workflow, subject to GitHub's event and repository rules. Do not print a secret or the complete `github` context, which includes token-related information. Pass a secret only to the step or action that needs it, with minimum token permissions. Do not put secret values in job outputs, artifacts, cache keys, command-line diagnostics, or generated summaries.

Forked pull request workflows typically do not receive ordinary repository secrets, with documented exceptions and controls. Do not design a security boundary around a contributor's promise not to modify a branch. A privileged event such as `pull_request_target` requires special care because it can run with base repository context and permissions. Never check out and execute untrusted pull request code in a privileged context with write credentials available. Separate untrusted validation from privileged operations, then gate deployment through a protected event and environment.

| Decision point | Safer approach | Reason |
|---|---|---|
| Decide whether a job should start | Use an allowed context in the job condition | Actions evaluates it before runner work |
| Use an untrusted title in a script | Pass via `env`, quote, then validate | Keeps data out of generated shell source |
| Authenticate a deployment | Scope a secret or token to the required step | Reduces exposure to unrelated code |
| Process a contributor pull request | Run least-privilege validation without secrets | The contributor controls workflow inputs and code |

## How it works in practice

The vendor needs a report label derived from a pull request title. It should not interpolate the title into shell syntax. Instead, map the value to an environment variable and quote its use. A small script can validate allowed characters and emit the accepted label as data. The example uses Python only as a step utility and does not execute contributor code with credentials.

```yaml
name: Pull request checks
on: pull_request

jobs:
  test:
    if: github.event_name == 'pull_request'
    runs-on: ubuntu-latest
    steps:
      - name: Validate report label
        env:
          PR_TITLE: ${{ github.event.pull_request.title }}
        run: |
          python3 - <<'PY'
          import os
          import re
          title = os.environ.get("PR_TITLE", "")
          if not re.fullmatch(r"[A-Za-z0-9 .:_-]{1,80}", title):
              raise SystemExit("pull request title is not a valid report label")
          with open("report-label.txt", "w", encoding="utf-8") as report:
              report.write(title + "\n")
          PY
```

The expression is evaluated while Actions prepares the step environment. The runner starts Python with `PR_TITLE` as data. Python reads the value from the environment, validates its character set and length, then writes a file. No part of the title becomes Python source or shell syntax. A production workflow should also decide whether multi-line or Unicode titles are acceptable for its reporting system. The validation must match that system's actual input contract.

Suppose a later deployment job needs a cloud credential. Do not add that secret to this test job merely because the same workflow contains both tasks. Use a protected environment, required reviewers where appropriate, narrow `permissions`, and an explicit dependency on successful checks. Make the deployment job run only for the approved branch or release event. If the workflow handles untrusted changes, keep the test path free of privileged credentials and do not let an untrusted artifact become executable deployment input without verification.

### Parse-stage review

When reviewing a workflow, classify each value by where it is consumed. A value in a job-level condition is evaluated by Actions before runner assignment. A value in `env` is resolved for the job or step and becomes part of the runner environment. A value inside `run` ultimately reaches the configured shell. A value passed as an action input is interpreted by that action according to its metadata and implementation. The same context expression can therefore have different security consequences depending on its destination.

Trace every untrusted value from source to use. Check event payload fields, workflow dispatch inputs, and outputs from previous jobs. Ask whether the value is merely compared, displayed, used as a path, or interpreted as code. If a value controls a path, constrain it to a known directory and reject traversal forms. If a value appears in a command, use an environment boundary and shell quoting, then validate it. If it selects a deployment target, compare it against a fixed allowlist instead of accepting arbitrary user text.

:::predict Evidence: a pull request title is copied into a `run:` script using `${{ github.event.pull_request.title }}`, while a job-level `if` checks `${{ github.event.pull_request.draft }}`. Which value is evaluated before runner allocation, and what must change before the title reaches a shell command?
Answer: The job-level `if` is evaluated by Actions before the job is routed to a runner. Pass the title through an environment variable, quote its shell expansion, and validate it for the label format before use.
:::

:::warning Common pitfalls
- **Assuming every `${{ }}` field runs on the runner.** Identify the workflow key and evaluation stage before relying on a value.
- **Putting a title or branch directly into `run:`.** Pass it as data through an environment variable and quote it in the shell.
- **Treating quoting alone as input validation.** Apply a format and length check that matches the consumer.
- **Printing a context object to debug one field.** Log a safe, specific field and exclude tokens and secrets.
- **Passing deployment credentials to pull request checks.** Keep untrusted validation least privileged and separate privileged deployment.
- **Believing secret masking makes disclosure harmless.** Masking is a log safeguard, not permission to transmit or persist the secret.
:::

:::exam-lens Exam focus
- Distinguish expression evaluation by GitHub from command execution on a runner.
- Identify contexts available before a job is dispatched and consult per-key availability.
- Recognize direct interpolation of untrusted event data into shell source as injection risk.
- Choose environment variables, quoting, and input validation for safe data handling.
- Scope secrets and token permissions to the smallest required workflow step.
:::

## Summary

- `${{ ... }}` marks expression evaluation in supported workflow positions.
- Job conditions can run before a runner is assigned, while shell commands run on the runner.
- Context availability is key-specific, so verify the documented table.
- Keep attacker-controlled values out of generated scripts; pass, quote, and validate them as data.
- Limit secrets and permissions, especially when workflows process untrusted pull requests.
