---
id: ghactions-l-002
exam: github-actions
objective_ids:
- gha-author-2
lang: en
title: Pass typed inputs and secrets to reusable workflows
summary: Define dispatch inputs and reusable workflow contracts that keep release configuration and credentials
  explicit.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
  - You can configure your workflows to run when specific activity on GitHub happens
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A workflow is a configurable automated process made up of one or more jobs
  - You must create a YAML file to define your workflow configuration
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
A software company has six product repositories that release the same signed package format. Each repository needs a manual release workflow, but the security team wants the signing steps maintained in one central workflow. The caller must pass a release channel and a signing credential without copying the implementation into every repository. A failed release should be traceable to the caller's selected values and the called workflow's contract.
:::

## What you need to know

### Manual inputs are a user interface

A workflow can declare `workflow_dispatch` inputs for a person or automation operator to supply at run time. The input definition can specify a description, required status, default, and type. Choice inputs constrain the UI to listed values. Booleans and numbers express non-text data more accurately than an unvalidated string. Inputs help explain the intended operation, but they do not prove that the caller is authorized to perform it.

When a manually dispatched workflow runs, it exposes inputs through the `inputs` context. For backward compatibility, the `github.event.inputs` context also exists, but boolean values through that older context are represented as strings. Prefer the `inputs` context when the declared type matters. Validate values at the point where they affect a deployment, file path, or command. Do not splice a free-form input directly into shell syntax.

### A reusable workflow has a contract

A reusable workflow is a YAML workflow file that declares `workflow_call` under `on`. It resides directly in `.github/workflows`; subdirectories there are not supported for reusable workflow files. The called workflow declares its accepted inputs and secrets. Inputs have types and can be marked required. A caller invokes it as a job with `uses`, rather than calling it as a step.

The caller passes ordinary configuration through `with`. It passes secrets through `secrets`, either by naming each secret or, in supported organization or enterprise contexts, using `inherit`. Named passing makes the interface explicit and helps a reviewer see which credentials cross the workflow boundary. A secret omitted by the caller can resolve to an empty value, so required declaration and runtime validation both matter. The `required` declaration checks whether a value was passed; it does not guarantee that the stored secret is populated.

A reusable workflow can use environment secrets by setting an environment on a job in the called workflow. The caller cannot attach the `environment` keyword to the reusable-workflow call job. This matters when an environment supplies a secret with the same name as an organization or repository secret: the environment-level value takes precedence in the job that selects that environment. Keep the owning environment visible in the called workflow so reviewers can understand which protection rules apply.

Secrets should be passed only to the workflow that needs them. Avoid `secrets: inherit` when a small named interface will do. Inheritance is convenient for tightly controlled workflows inside an organization, but it makes the set of available credentials less obvious at the call site. A reusable workflow is code reuse, not an automatic trust boundary. Anyone allowed to modify the called workflow may affect how its inputs and secrets are used.

| Data | Declare in called workflow | Pass from caller | Typical use |
|---|---|---|---|
| String input | `type: string` | `with` | Release channel or artifact name |
| Boolean input | `type: boolean` | `with` | Enable a controlled optional check |
| Numeric input | `type: number` | `with` | Bounded retry count or version component |
| Secret | Under `workflow_call.secrets` | `secrets` | Signing token or deployment credential |
| Environment secret | Select environment on called job | Pass only if caller owns the value | Credential governed by environment rules |

### Keep contracts stable

Treat the reusable workflow declaration as an API. Give inputs names that describe meaning, document allowed values, and avoid using one input for unrelated behavior. Changes to required inputs can break all callers. When a contract changes, search dependent repositories, update callers deliberately, and consider a compatibility period. Pin a remote reusable workflow to a stable ref appropriate to your change-control process. A moving branch reference can change behavior without a caller edit.

Treat each declared input as part of a versioned interface. Give it a clear name, type, description, required status, and a conservative default when omission is safe. Boolean and choice inputs reduce ambiguity compared with an unrestricted string, but they do not replace validation in the workflow that consumes them. A caller can pass a syntactically valid value that is still unsafe for a deployment target. Reusable workflow inputs are declared under `workflow_call`; callers provide them through `with`. Secrets use a separate mapping and should be passed only when the called workflow requires them. Avoid forwarding an entire secret context without reviewing the contract. If a workflow change renames an input or changes its meaning, update all callers together or introduce a compatible transition. During review, compare the declaration, caller values, and the receiving job's permissions so the interface remains understandable and bounded.

## How it works in practice

The release workflow accepts a constrained channel and calls a central workflow. The central file declares the input and secret it needs. In production, the caller should pass a secret stored at the suitable repository or organization scope, while the called deployment job selects the protected environment.

```yaml
name: Release package
on:
  workflow_dispatch:
    inputs:
      channel:
        description: Release channel
        required: true
        type: choice
        options: [candidate, stable]
jobs:
  publish:
    uses: acme/automation/.github/workflows/publish.yml@v2
    with:
      channel: ${{ inputs.channel }}
    secrets:
      signing_key: ${{ secrets.PACKAGE_SIGNING_KEY }}
```

The called workflow might declare:

```yaml
name: Publish package
on:
  workflow_call:
    inputs:
      channel:
        required: true
        type: string
    secrets:
      signing_key:
        required: true
jobs:
  sign:
    runs-on: ubuntu-latest
    environment: package-production
    steps:
      - name: Validate release channel
        env:
          CHANNEL: ${{ inputs.channel }}
        run: |
          case "$CHANNEL" in
            candidate|stable) ;;
            *) echo "Unsupported channel" >&2; exit 1 ;;
          esac
      - name: Sign release
        env:
          SIGNING_KEY: ${{ secrets.signing_key }}
        run: ./scripts/sign-and-publish.sh
```

The called workflow validates the channel again because the reusable workflow may have other callers besides this manual entry point. The secret enters the signing step through an environment variable rather than being embedded into a command string. The called job's environment applies its protection rules and environment-scoped values. In an actual pipeline, the signing program must avoid printing the secret and must consume it through a supported secure mechanism.

Before enabling the workflow, review access to both repositories and the remote ref. Confirm the reusable workflow is available at the selected version and that the caller has permission to use it under organization policy. Validate the required secret exists at the intended scope. Run a non-production test with a harmless credential, and inspect logs for accidental value exposure. The example shows a version tag for clarity; stronger supply-chain control may pin to a full commit SHA.

When a caller fails, diagnose its contract in order. Check that the called file declares `workflow_call`, that `uses` points to the correct repository path and ref, and that every required input has the declared type. Then check whether secrets were passed by the expected name. Finally inspect job permissions and environment protection. This sequence separates syntax problems from missing values and policy blocks.

:::predict Evidence: six repositories pass `channel` from a `workflow_dispatch` choice and call a shared `workflow_call` workflow; the called job declares `signing_key` required, but one caller reports an empty value. What should the maintainer inspect?
Answer: compare the caller’s `secrets.signing_key` mapping with the called workflow’s declared secret name and verify the secret exists at the intended scope; do not print or broadly inherit credentials.
:::

```oca-lab
{
  "id": "ghactions-l-002-reusable-contract",
  "type": "branch",
  "title": "Trace the reusable release contract",
  "prompt": "Use the synthetic release call and secret declaration. Keep configuration and credentials on their intended channels.",
  "start": "call",
  "nodes": {
    "call": {
      "prompt": "The caller has a typed `channel` choice and invokes `publish.yml` as a job. It passes `channel` through `with` and a signing credential through `secrets`. Which contract shape is valid?",
      "choices": [
        {
          "label": "Call the workflow as a job with `uses`, map the ordinary value under `with`, and map the named credential under `secrets`.",
          "verdict": "best",
          "outcome": "The caller and reusable workflow have an explicit, reviewable interface.",
          "explain": "A reusable workflow call is a job boundary, not a step invocation.",
          "next": "secret"
        },
        {
          "label": "Invoke the reusable workflow as a step and place both values in `env`.",
          "verdict": "avoid",
          "outcome": "The caller does not use the supported reusable workflow call shape.",
          "explain": "A called workflow is invoked at the job level with `uses`, `with`, and `secrets`."
        }
      ]
    },
    "secret": {
      "prompt": "The called workflow declares required secret `signing_key`, but the release job receives an empty value. The caller maps `PACKAGE_SIGNING_KEY` under a different key. What should be checked next?",
      "choices": [
        {
          "label": "Map the caller value to the declared `signing_key`, confirm the secret exists at the intended scope, and keep it out of logs.",
          "verdict": "best",
          "outcome": "The named secret contract can be satisfied without exposing the value.",
          "explain": "A required declaration does not prove that the configured secret is populated."
        },
        {
          "label": "Use `secrets: inherit` for every available credential and print the value to debug the mismatch.",
          "verdict": "avoid",
          "outcome": "Unneeded credentials become available and the secret is exposed.",
          "explain": "Pass only the needed secret by name and never print it."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling a reusable workflow as a step.** It is invoked as a job with `uses`, and accepts `with` and `secrets` at the job level.
- **Passing all secrets by habit.** Name only the credentials required by the workflow unless inheritance is justified and controlled.
- **Assuming `required: true` guarantees a nonempty secret.** It verifies declaration at the call boundary, not the secret store's value.
- **Interpolating free-form input into a shell line.** Validate allowed values and pass data through quoted environment variables.
- **Putting the reusable file in a nested directory.** Store it directly under `.github/workflows`.
:::

:::exam-lens Exam focus
- Identify the declaration and invocation sides of a reusable workflow.
- Match input types and pass values with `with`.
- Pass secrets deliberately and explain the effect of inherited secrets.
- Recognize that environment protection belongs to a job in the called workflow.
- Trace failures to a missing declaration, type mismatch, absent secret, or protection rule.
:::

## Summary

- `workflow_dispatch` presents operator-supplied inputs for a manual run.
- A reusable workflow declares `workflow_call` and is invoked as a job.
- Inputs and secrets have separate contracts and are passed with different keywords.
- Required secret declarations do not prove that the stored value is nonempty.
- Validate input, minimize credential exposure, and review the trustworthiness of the called ref.
