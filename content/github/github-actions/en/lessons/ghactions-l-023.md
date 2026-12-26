---
id: ghactions-l-023
exam: github-actions
objective_ids:
- gha-actions-4
lang: en
title: Workflow commands inside an action
summary: Use workflow command syntax and environment files to report annotations, mask values, and pass outputs
  safely.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-workflows/workflow-commands-for-github-actions
  title: Workflow commands for GitHub Actions
  checked: '2026-12-13'
  expect:
  - add-mask
  - GITHUB_OUTPUT
- url: https://docs.github.com/en/actions/creating-actions/creating-a-composite-action
  title: Creating a composite action
  checked: '2026-12-13'
  expect:
  - GITHUB_OUTPUT
  - composite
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
A platform team maintains a composite action that validates deployment metadata. A malformed release identifier should produce a useful annotation in the caller's run, while a generated digest must be available to a later step. The action also handles a short-lived value that must not appear in logs. The team needs to use the runner's command interface without confusing log text, step outputs, and persistent environment settings.
:::

## What you need to know

### Commands are a runner protocol

GitHub Actions workflow commands let a running step communicate with the runner. Many commands are written to standard output in a defined form, such as `::warning::message`. The runner interprets that syntax while processing the step's output. A normal line that does not match a workflow command remains ordinary log text. This means command strings are operational input to the runner, not decorative formatting.

A command may create a warning or error annotation, group related log lines, add a value to the mask list, or alter runner state for later steps. An annotation can include file and line metadata so a maintainer can reach the relevant source. Do not send untrusted text directly into the command structure. Newlines or command delimiters in a value can change how the runner interprets it. Validate the value, encode or escape it as documented, and keep the command's control fields separate from user supplied content.

### Standard output commands and environment files

Workflow commands written to stdout are convenient for immediate reporting. Environment files provide a clearer interface for values that persist beyond the current process. The runner exposes paths such as `GITHUB_OUTPUT` and `GITHUB_ENV` to a step. Writing a name and value to the output file makes a step output available to workflow expressions. Writing a name and value to the environment file makes it available as an environment variable to subsequent steps in the job. The current process does not gain a newly written environment variable retroactively.

These mechanisms have different scope. A step output is addressed through the step identifier and can be consumed by later steps or jobs when the workflow explicitly maps it. An environment variable is ambient state for later steps in the same job. Prefer an output when the value is a result that should be visible in the workflow graph. Prefer an environment file for job-local configuration needed by following commands. Neither mechanism automatically transfers data to another job.

### Masking is a log control

The `add-mask` command asks the runner to redact a value when it appears in subsequent log output. It does not encrypt a value, restrict which process can read it, or remove it from files and artifacts. Register a sensitive value before any command might print it. Avoid printing secrets in the first place, and use the repository or environment secret mechanism for credentials. Masking is a defense against accidental log disclosure, not a substitute for access control.

Workflow command values also need careful handling when they can contain newlines. GitHub documents delimiter-based forms for multiline values in environment files. A delimiter must not occur by itself in the value. For arbitrary data, use a file or another encoding rather than relying on a guessed delimiter. Keep generated files out of artifacts unless they are meant to be retained.

### Composite action boundaries

A composite action runs its own sequence of steps, but those steps execute as part of the caller's job. The action can set outputs through its metadata and a step output. The caller then references the action step's output using the normal `steps` context. This explicit path makes the data flow reviewable. If an action emits a value only through `GITHUB_ENV`, the caller may see it in later job steps, but the action interface is less obvious and harder to reuse safely.

A reusable action should document which outputs it provides, their format, and whether values can contain sensitive data. It should not silently turn a failed validation into a successful-looking output. Use a nonzero exit status for a failure that should stop the action, and an annotation when a human needs context. These signals have separate purposes: status controls the run, while an annotation explains the issue.

## How it works in practice

Suppose a composite action receives a validated release label, computes a digest, and warns when an optional changelog is absent. Its metadata declares an output and maps it to an internal step output:

```yaml
name: Validate release metadata
description: Check release inputs and expose a digest
inputs:
  release-label:
    description: Validated release label
    required: true
outputs:
  digest:
    description: SHA-256 digest for the validated metadata
    value: ${{ steps.check.outputs.digest }}
runs:
  using: composite
  steps:
    - id: check
      shell: bash
      env:
        RELEASE_LABEL: ${{ inputs.release-label }}
      run: |
        if [[ ! "$RELEASE_LABEL" =~ ^[A-Za-z0-9._-]+$ ]]; then
          echo "::error title=Invalid release label::Use letters, digits, dot, underscore, or hyphen."
          exit 1
        fi
        digest="$(printf '%s' "$RELEASE_LABEL" | sha256sum | cut -d' ' -f1)"
        printf 'digest=%s\n' "$digest" >> "$GITHUB_OUTPUT"
        echo "::notice title=Metadata checked::Release label passed validation."
```

The caller uses the action as a normal step and can read the declared output:

```yaml
- id: metadata
  uses: ./.github/actions/validate-release
  with:
    release-label: ${{ github.ref_name }}
- name: Record digest
  run: printf 'Validated digest: %s\n' "$DIGEST"
  env:
    DIGEST: ${{ steps.metadata.outputs.digest }}
```

The input enters the shell through an environment variable rather than being interpolated into shell source. The validation narrows accepted characters before using the label. The output value is generated by a digest command, then appended to the runner-provided output path. The action's metadata maps the internal step result to the public action output. A caller can use that value in a later step, but a separate job would need a job output mapping.

If the action discovers a credential, it should avoid including it in an annotation or command string. Registering a mask before any possible diagnostic can reduce accidental disclosure, but the better design is to keep the value out of logs entirely. Treat annotation messages as user-visible run data. Include enough operational context to fix the issue without exposing tokens, private URLs, or payloads.

A failure should be deliberate. In the example, invalid input emits an error annotation and exits with status 1. The runner records a failed step, and later steps follow their normal conditional rules. A warning annotation alone would not fail the run. Conversely, exiting with an error but no explanation can leave a maintainer with an opaque failure. Pair the appropriate control signal with concise diagnostic context.

### Choosing a communication method

| Need | Mechanism | Scope and caution |
|---|---|---|
| Explain a recoverable issue | `::warning::` annotation | Visible in logs and annotations; sanitize inserted text |
| Stop an invalid operation | Nonzero process exit, optionally `::error::` | Controls step result; error annotation supplies context |
| Return a result from a step | `GITHUB_OUTPUT` | Explicit step output; map it for later job use |
| Configure later steps in this job | `GITHUB_ENV` | Applies to subsequent steps, not the current process |
| Reduce accidental log exposure | `::add-mask::` | Redacts logs, does not secure files or processes |

:::predict Evidence: a composite action must return a generated digest to a later step, annotate a malformed release label, and handle a short-lived sensitive value without exposing it in logs. Which runner mechanisms have the correct scope?
Answer: validate and fail the malformed label, write the digest to `GITHUB_OUTPUT`, and keep the sensitive value out of logs; `add-mask` can reduce accidental log disclosure but is not access control.
:::

```oca-lab
{
  "id": "ghactions-l-023-workflow-command-safety",
  "type": "branch",
  "title": "Return action results without exposing control data",
  "prompt": "Use synthetic release metadata and log evidence. Separate action status, output transport, and secret handling.",
  "start": "label",
  "nodes": {
    "label": {
      "prompt": "The action receives `release-label` containing a newline followed by workflow-command-looking text. The value is not a valid release label. What should the action do?",
      "choices": [
        {
          "label": "Write the raw value to standard output inside an annotation and continue.",
          "verdict": "avoid",
          "outcome": "The value can affect runner command interpretation and the invalid operation continues.",
          "explain": "Validate and safely encode command content before sending it to the runner."
        },
        {
          "label": "Validate the label against the allowed format, emit a concise error annotation with safe text, and exit nonzero before using the value.",
          "verdict": "best",
          "outcome": "The invalid input fails deliberately without becoming runner command syntax.",
          "explain": "Untrusted text must not be inserted directly into a workflow command.",
          "next": "digest"
        }
      ]
    },
    "digest": {
      "prompt": "For a valid label, a later caller step needs the generated digest, and the action briefly receives a credential. Which handling is appropriate?",
      "choices": [
        {
          "label": "Print the credential once, register a mask afterward, and put the digest in `GITHUB_ENV` for any future job.",
          "verdict": "avoid",
          "outcome": "The credential may already be exposed and the environment file does not transfer data across jobs.",
          "explain": "Registering a mask later cannot protect earlier output; use outputs for explicit results."
        },
        {
          "label": "Write the digest to `GITHUB_OUTPUT`, keep the credential out of logs, and use `add-mask` only as an additional accidental-disclosure safeguard.",
          "verdict": "best",
          "outcome": "The result is an explicit action output and the credential is not intentionally logged.",
          "explain": "Masking redacts later log output but does not secure files or processes."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a warning as a failure.** An annotation communicates severity to a person; use the process exit status to fail the step.
- **Writing to `GITHUB_ENV` and expecting the current shell to change.** The runner applies the setting to later steps. Set a shell variable directly when the same process needs it.
- **Assuming an output crosses jobs automatically.** Map the step output through the job's outputs and consume it through `needs`.
- **Printing a secret and relying on masking.** Prevent disclosure at the source. Masking is only a log safeguard and has ordering and format limits.
- **Embedding input in shell source.** Pass values through environment variables, validate them, and quote expansions.
- **Using a fixed multiline delimiter for arbitrary content.** The delimiter can collide with data. Select a safe delimiter or use a file-based approach.
:::

:::exam-lens Exam focus
- Distinguish stdout workflow commands from environment-file communication.
- Explain the scope of step outputs and environment variables.
- Choose an annotation and exit status that match the operational result.
- Describe what masking does and why it does not replace secret protection.
- Identify unsafe command construction involving untrusted values.
:::

## Summary

- Workflow commands are interpreted by the runner while it processes step output.
- `GITHUB_OUTPUT` exposes an explicit step result; `GITHUB_ENV` configures later steps.
- Composite action metadata can publish a step output as a stable caller interface.
- Annotations explain results, while exit status controls success or failure.
- Masking reduces accidental log exposure but does not secure the underlying value.
