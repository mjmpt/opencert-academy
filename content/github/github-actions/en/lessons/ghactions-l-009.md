---
id: ghactions-l-009
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-9
lang: en
title: Editing workflows with schema-aware tools
summary: "Use editor completion and YAML validation to catch workflow structure errors before pushing changes."
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow
  expect:
  - workflow editor
  - GitHub Marketplace sidebar
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  expect:
  - workflow syntax
  - "A workflow is a configurable automated process made up of one or more jobs"
  checked: '2026-12-13'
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
A medical software company has moved its release workflow into `.github/workflows/release.yml`. A developer adds a deployment step, but a misspelled key and a wrongly nested `with` block mean the intended setting is ignored or rejected. The platform engineer needs a review process that catches structure errors before a release run and still checks behavior in GitHub.
:::

## What you need to know

### Workflow files have a defined shape

GitHub Actions reads YAML workflow files from `.github/workflows`. The workflow syntax defines accepted top-level keys, event definitions, jobs, runners, steps, conditions, permissions, and action inputs. YAML parsing only proves that indentation and scalar syntax form a YAML document. It does not prove that `on` is a supported trigger, that `runs-on` belongs under a job, or that an action accepts a particular input.

Treat validation as layers. A YAML parser catches malformed YAML. A schema-aware editor can offer completions and flag keys that do not fit the workflow schema. GitHub's workflow editor adds product-aware conveniences, including action discovery in the Marketplace sidebar. GitHub then validates a workflow when it processes the repository. A successful editor check is useful feedback, not proof that the job will run successfully with real permissions, secrets, runner software, or event payloads.

### Use editor hints as navigation, not authority

In the GitHub web interface, opening a workflow file for editing exposes workflow editing features. The Marketplace sidebar lets an author search for actions and inspect installation syntax. The action listing and its metadata describe inputs and outputs. A suggested action step is a starting point: check the repository, maintainer, release reference, permissions, and required inputs before adopting it.

A local editor can provide YAML language support and workflow schema completion when configured for GitHub Actions. The schema helps identify common structural mistakes and suggests valid keys. Completion may be context sensitive. For example, `permissions` at workflow scope has a different reach from permissions on one job. A tooltip may describe the shape of an input but cannot establish that the action is trusted or that the selected version is safe.

### Separate syntax validity from operational correctness

A workflow can be valid and still be wrong for the ticket. `pull_request` may run on a different set of changes than `push`. A step can use a valid action but request an unnecessary token permission. An expression can refer to a context that is unavailable for that event. A job can pass on a hosted runner but fail on a self-hosted runner with different software. Review the intended event, the execution identity, permissions, runner, action references, and data flow after structural validation.

Use the run logs to resolve behavior that static hints cannot answer. Confirm which workflow file ran, which event triggered it, which jobs were skipped, and which step failed. For a syntax failure, return to the file annotation or validation message and compare the affected nesting with the workflow syntax reference. Do not repair a valid workflow by adding keys from an unrelated YAML document or an action metadata file.

### Validation sources compared

| Tool or source | Useful feedback | What it cannot establish alone |
|---|---|---|
| YAML parser | YAML grammar and indentation | GitHub-specific keys or runtime behavior |
| Schema-aware editor | Workflow-shaped keys and completions | Action trust, secrets availability, or runtime success |
| GitHub workflow editor | Repository editing and Marketplace discovery | That suggested actions meet local security policy |
| GitHub run | Actual event, runner, permissions, and step outcomes | That the workflow is well designed for future events |

## How it works in practice

A release engineer starts with a small workflow and validates the nesting before committing. `permissions` is deliberately limited to the job that publishes a package. The editor can suggest keys after the author types `jobs`, `steps`, or `uses`; the official syntax page remains the source for exact behavior.

```yaml
name: Package
on:
  workflow_dispatch:
jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - name: Check out source
        uses: actions/checkout@v6
      - name: Build package
        run: ./scripts/build.sh
```

The author checks that every step is inside the job, that the runner is assigned to the job, and that the trigger is intentional. In GitHub's editor, they can browse an action and inspect its installation syntax. If selecting an action, they verify its accepted `with` inputs in its metadata or documentation rather than assuming a completion item is a security review.

The pull request review then asks whether `workflow_dispatch` is the correct release gate, whether a human approval or protected environment is needed, and whether `contents: read` is enough for the steps shown. After merge, the operator triggers a controlled run and checks the run summary and logs. A red validation annotation points to a file-level issue; a failed step points to runtime behavior. The distinction keeps the team from trying random indentation changes when the real issue is a missing permission or unavailable secret.

For an editor warning, first identify its source. A YAML diagnostic concerns YAML structure. A schema diagnostic concerns a key or value shape. A GitHub validation message may reflect GitHub's current workflow rules. A linter may enforce local conventions beyond GitHub's minimum. Record which check is required in the repository so contributors do not treat one editor's optional extension as the only gate.

### A practical review sequence

For each change, compare the editor feedback with the file location and the intended behavior. If a diagnostic appears under a job, check the job keys and their indentation before changing expressions. If the editor offers a value, confirm that the value is valid for this exact key. A runner label, an event name, an action reference, and an action input are different kinds of values even though each appears as a YAML scalar.

Keep the pull request small enough to review. A workflow change should identify its event, jobs, permissions, and any newly introduced actions. Reviewers can then compare the schema shape with the security effect. For example, adding a deploy action may require an environment and a token permission, while changing a test command may need neither. The editor cannot determine whether that permission is appropriate for the repository's deployment process.

When GitHub displays an annotation, capture the file path and line before editing. Check for indentation drift caused by moving a whole step or job. Then inspect adjacent keys: YAML may parse a misplaced block while interpreting it as a different mapping than intended. Reopen the diff after correction. The final review should read the resulting structure, not merely confirm that an error message disappeared.

For team consistency, document the required checks in the contribution guide. A repository may run a linter or a workflow validator in continuous integration, while authors use editor completions during drafting. These checks complement each other. The CI result gives reviewers repeatable evidence from the submitted revision, and the editor shortens the feedback loop while the author is typing. Neither removes the need to inspect actual run results after a change affects runtime behavior.

:::predict Evidence: the YAML parser accepts a workflow, but the editor flags `with` at the same indentation as `uses`; the run history has no new attempt. Which check should guide the first correction, and what evidence would be needed to diagnose runner behavior?
Answer: Use the workflow schema or GitHub validation to correct the action input nesting. There is no runner behavior to inspect until a run starts; then use its event, job, and step logs to diagnose execution.
:::

```oca-lab
{
  "id": "ghactions-l-009-editor-validation",
  "type": "branch",
  "title": "Separate workflow structure from run behavior",
  "prompt": "A synthetic release change has a clean YAML parse but a workflow-shaped editor diagnostic. Follow the evidence before changing the workflow.",
  "trademark": "Illustrative GitHub Actions learning exercise using synthetic team evidence.",
  "start": "diagnostic",
  "nodes": {
    "diagnostic": {
      "prompt": "The diagnostic marks `with` beside `uses` instead of nested under the step. No run is listed for this revision. What should the reviewer inspect first?",
      "choices": [
        {
          "label": "Inspect the workflow schema and nesting around the action step, then compare the corrected structure with the syntax reference.",
          "verdict": "best",
          "outcome": "The review addresses the product-specific structure error before expecting a runner log.",
          "explain": "A YAML parse does not validate GitHub workflow keys or their placement.",
          "next": "run-evidence"
        },
        {
          "label": "Change the runner label because the workflow has no run entry.",
          "verdict": "avoid",
          "outcome": "The edit targets execution before there is evidence that a job was dispatched.",
          "explain": "A missing run and a failed runner step are different states; first resolve the workflow validation diagnostic."
        }
      ]
    },
    "run-evidence": {
      "prompt": "After the nesting is corrected, GitHub records a run and the build step fails with a missing tool message. Which evidence now answers the operational question?",
      "choices": [
        {
          "label": "Use the run event, selected runner, and failed step log to check the tool requirement against that runner environment.",
          "verdict": "best",
          "outcome": "The investigation moves from static structure to the environment that actually executed the step.",
          "explain": "A run log can show which step began and what the runner reported."
        },
        {
          "label": "Keep editing the YAML indentation until the tool appears on the runner.",
          "verdict": "avoid",
          "outcome": "A structural edit cannot establish or install the missing runner software.",
          "explain": "Once execution begins, use the run evidence to distinguish schema issues from runtime requirements."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a green YAML parse as workflow validation.** Check GitHub-specific keys with a workflow schema or GitHub validation.
- **Assuming completion proves an action input exists.** Confirm the action metadata and pinned revision.
- **Copying Marketplace syntax without review.** Inspect the source repository and local policy before adding the step.
- **Confusing a schema warning with a runtime failure.** Use the run log to identify whether execution began.
- **Giving a whole workflow broad permissions for one step.** Place the narrow permission at job scope when possible.
:::

:::exam-lens Exam focus
- Distinguish YAML parsing from workflow-aware validation.
- Identify where GitHub's workflow editor and Marketplace sidebar help author a workflow.
- Use metadata and syntax references to confirm suggested keys and action inputs.
- Recognize that static validation does not test runner behavior or secret availability.
:::

## Summary

- GitHub Actions workflow files use a product-specific YAML schema.
- Editor completion helps with structure but does not assess trust or runtime outcomes.
- Use action metadata and workflow syntax references to verify details.
- Confirm real behavior in the run summary and logs after validation.
