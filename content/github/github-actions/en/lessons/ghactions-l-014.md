---
id: ghactions-l-014
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-2
lang: en
title: Expand YAML anchors and aliases in workflows
summary: Follow documented YAML anchors and aliases in GitHub Actions workflows and review their effects across jobs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations
  title: Reusing workflow configurations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - YAML anchors and aliases
  - repeats that content in another location
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow syntax
  - jobs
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
A platform team inherits a workflow that defines a shared environment map in one job and references it from two other jobs. During an incident review, one job appears to use a production URL even though the value is defined near a test job. The reviewer must follow the YAML alias and confirm the effective value before deciding what configuration the workflow presents to that job.
:::

## What you need to know

### Anchors and aliases reuse YAML nodes

An anchor is introduced with `&name` on a YAML node. An alias uses `*name` to refer to that node. GitHub documents anchors and aliases as a way to reduce repeated workflow configuration. For example, an environment mapping can be anchored in one job and reused as the `env` value in another job. GitHub's documented workflow examples also show an entire job mapping anchored in one job and reused by another job.

An alias refers to the same YAML value in the document structure. It is not a literal string such as `"*shared"`, and it does not call another workflow. When reviewing an alias, locate the matching anchor and read the complete value it names. For a mapping, account for every key and value in that mapping. For a scalar such as a runner label, follow the alias to the scalar text. GitHub Actions supports documented anchor and alias use in workflow files, but you should use the forms described in GitHub Docs and validate workflow-specific fields as well.

Anchors are useful when repeated values should stay identical. If two jobs need the same environment variables or same job configuration, an alias can make the shared definition easier to maintain. When jobs need different values, separate explicit definitions may be clearer than trying to make a shared node serve several purposes. Reviewers should be able to identify where a shared value comes from without relying on a separate YAML processing tool.

### Keep workflow syntax distinct from general YAML features

YAML is a general data serialization format and tools may implement additional YAML features or application-specific conventions. A general-purpose YAML parser accepting a document does not establish that GitHub Actions accepts every construct in that document as workflow syntax. In particular, do not depend on the YAML merge key `<<` to compose job mappings in a GitHub Actions workflow. The GitHub documentation for workflow reuse documents anchors and aliases, with examples of aliasing an environment map or an entire job. It does not document merge-key composition as a supported workflow pattern.

This boundary matters in review and in training examples. A workflow containing `<<: *defaults` may be accepted by a generic YAML tool, but that is not sufficient evidence that the GitHub Actions workflow processor supports the construct. Prefer the documented alias patterns. If a team needs a job setting to vary, define a distinct job mapping or use a documented workflow feature that fits the requirement. If a repository relies on syntax that GitHub does not document for workflows, replace it with explicit fields or a documented alias form before treating the workflow as portable.

Do not confuse YAML anchors with reusable workflows or composite actions. An anchor and alias reuse a node inside one workflow document. A reusable workflow is a separate workflow file called from a job with `uses`; it has input, secret, permission, and access rules. A composite action packages steps in an action that a job step invokes. These are different reuse boundaries, and their run details and configuration contracts differ.

### Resolve values in workflow context

YAML alias resolution tells you which value is present in the parsed structure. It does not by itself tell you the final value of every GitHub expression inside that structure. Expressions such as `${{ secrets.DATABASE_URL }}` are evaluated by GitHub in the context where the workflow or job runs. Review permissions, contexts, secrets, and environment protection separately from the mechanics of the alias.

When a job receives an aliased environment mapping, inspect the variables it receives and then determine whether their values are literals or expressions. Check which context is available where an expression appears. Do not copy secret values into a committed workflow to make an example look complete. Use a secret reference where appropriate, and verify that the job has the required token permissions and environment access. An alias can reduce duplicated source text, but it does not grant permissions or make a secret available to a job that could not otherwise access it.

## How it works in practice

The example follows GitHub's documented environment-anchor pattern. The second job reuses the anchored mapping as written. Both jobs receive the same two environment entries, subject to normal GitHub expression evaluation and each job's permissions.

```yaml
name: Verify
on: [pull_request]
jobs:
  unit:
    runs-on: ubuntu-latest
    env: &test_env
      API_BASE: https://staging.example.invalid
      LOG_LEVEL: info
    steps:
      - run: ./test-unit.sh

  integration:
    runs-on: ubuntu-latest
    env: *test_env
    steps:
      - run: ./test-integration.sh
```

To review `integration`, find the `&test_env` definition and copy the mapping mentally or in a review note. Its `API_BASE` is the staging URL and its `LOG_LEVEL` is `info`. The alias applies to the whole mapping. It does not select only the first entry, wait for a reusable workflow call, or pass the alias text as a variable value. If the team later needs a different API base for integration, define the needed value explicitly using GitHub-supported workflow syntax instead of assuming that a general YAML merge feature can modify the aliased map.

GitHub also documents reusing an entire job with an anchor and alias. A reviewer should then inspect all fields included in that job node, including `runs-on`, `timeout-minutes`, `env`, and `steps`. Reusing a whole job means both job definitions start from the same configuration. It does not combine the job with a second mapping through a merge key. Keep job identifiers distinct and consider whether running the same steps twice is actually the intended behavior.

A practical review record can list the source anchor, each alias location, and the value each job receives. For example:

| Job | Shared value | Relevant review |
|---|---|---|
| `unit` | `API_BASE` is the staging URL | Confirm the test endpoint is intended |
| `integration` | Same `API_BASE` and `LOG_LEVEL` through `*test_env` | Confirm both variables are appropriate for the integration job |

When an anchor changes in a pull request, search the full workflow file for the anchor name and every alias. Inspect the workflow revision at the commit under review rather than a different copy from the default branch. Then run the repository's workflow validation and inspect the resulting run when the change is exercised. Parsing is useful for catching syntax errors, while review of effective values establishes the change's scope and intent.

:::predict Evidence: a workflow uses a YAML anchor to reuse a job fragment, but the editor parses the document while a reviewer sees the expanded alias place a key in an unexpected job location. What does successful parsing establish, and what should the reviewer verify next?
Answer: Successful parsing establishes valid YAML syntax, not correct GitHub workflow structure or behavior. Inspect the expanded mapping against the workflow schema and confirm the resulting job configuration in GitHub validation.
:::

:::warning Common pitfalls
- Treating an alias as a literal string. Follow `*name` to the matching `&name` and expand the referenced YAML value.
- Assuming a generic YAML parser proves that a workflow construct is supported by GitHub Actions. Use the documented anchor and alias patterns and validate GitHub-specific syntax.
- Using `<<` as a workflow merge mechanism. Do not rely on merge-key behavior for GitHub Actions workflow configuration.
- Reviewing only the job where an anchor is defined. Search every alias because a shared change can affect several jobs.
- Confusing anchors with reusable workflows or composite actions. Identify whether reuse stays within one YAML document, calls another workflow file, or invokes an action.
- Assuming that an alias grants secrets or permissions. Resolve the YAML value, then review expression context, token permissions, and environment access.
:::

:::exam-lens Exam focus
- Identify the anchor definition and determine which node an alias references.
- Expand documented environment-map and whole-job aliases to describe the reused values.
- Trace all aliases when reviewing a change to a shared anchor.
- Distinguish supported GitHub Actions anchor and alias patterns from generic YAML features that are not documented as workflow syntax.
- Distinguish YAML node reuse from reusable workflows and composite actions.
:::

## Summary

- `&name` defines an anchor, and `*name` aliases the anchored YAML node.
- GitHub documents alias reuse for environment mappings and whole job configurations.
- A generic YAML parser accepting a construct does not prove that GitHub Actions supports it as workflow syntax.
- Do not depend on the YAML merge key `<<` in GitHub Actions workflows.
- Review every alias, then validate the effective GitHub fields, expressions, permissions, and secret access.
