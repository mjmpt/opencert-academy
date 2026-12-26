---
id: ghactions-l-036
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-4
lang: en
title: Scope the workflow token to the job
summary: Understand the per-run GITHUB_TOKEN, grant only the needed repository permissions, and select a GitHub
  App or PAT when its authority is insufficient.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/authenticate-with-github_token
  title: Use GITHUB_TOKEN for authentication in workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "Use the permissions key in your workflow file to modify permissions for the GITHUB_TOKEN"
  - minimum required permissions
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - permissions
  - "The permissions are then adjusted based on any configuration within the workflow file"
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
A documentation repository has one workflow that checks links and another that labels issues submitted through a support form. The link checker only needs repository contents, while the labeling job must write issues. The security team discovers both jobs inherit broad token access and asks for a clear explanation of the built-in `GITHUB_TOKEN`, its lifecycle, and a least-privilege permission design.
:::

## What you need to know

### The token's role and lifetime

`GITHUB_TOKEN` is a GitHub App installation access token made available to a workflow job for interacting with GitHub. GitHub creates a token for the workflow run, and its permissions can be configured through the workflow's `permissions` key. It is not a permanent credential to store in repository files or copy between runs. Treat it as sensitive while the job is running. Do not print it, place it in an artifact, or use it for an unrelated service.

The token represents the GitHub Actions app in the repository context, with the permissions allowed by repository or organization policy and the workflow's requested scope. This differs from a personal access token (PAT), which is a credential associated with a user account and has access based on that user's grants and the token's configured scope. A PAT can outlive an individual workflow run and may provide access beyond the single repository. A PAT is sometimes needed for a supported operation that `GITHUB_TOKEN` cannot perform, but it creates a credential lifecycle to manage and should not be the default substitute.

### Permissions at workflow and job scope

Use `permissions` to define access. At workflow level, it sets a baseline for jobs. A job-level map can give a particular job its required access. When you specify permissions, any permission not listed is set to `none`. This makes a short explicit list easier to audit than an implicit broad set. Common permission areas include `contents`, `issues`, `pull-requests`, `checks`, and `packages`, each with read or write access where supported.

For example, checking out repository code generally needs `contents: read`. Creating an issue label requires `issues: write`. A job should not receive `contents: write` merely because it uses the token, and granting `write-all` hides which capabilities it actually needs. A workflow-wide minimum can serve as a safe default, with a specific job given additional access only for its operation. Organization or repository settings can impose additional restrictions; a workflow cannot grant authority that policy denies.

An action can access the token through the `github.token` context even if the workflow does not explicitly pass it as an input. Therefore, reviewing only visible `with: token` fields is not enough. Consider all actions and scripts that execute in the job, because they may be able to use the job token. Keep untrusted third-party code out of jobs with write permission, and pin and review actions under the repository's supply-chain policy.

### Choosing between GITHUB_TOKEN and a PAT

Prefer `GITHUB_TOKEN` for operations within the current repository when its permissions cover the task. Its job-level scope and workflow integration reduce the need to create and rotate a manually stored credential. Use a GitHub App installation token or PAT only when a specific required operation or cross-repository design calls for broader access that the built-in token cannot provide. Grant that credential only the repositories and permissions needed, store it as a secret, and plan rotation and revocation.

A PAT is not simply a stronger form of `GITHUB_TOKEN`. It is a different credential with a different owner, lifetime, and permission model. A PAT may have user-linked authority and remain valid outside the run, so accidental disclosure can have a wider impact. If a workflow requires access to another repository, evaluate a GitHub App installation token or narrowly scoped fine-grained PAT according to the organization's policy. Do not broaden all workflow jobs just to accommodate one integration.

## How it works in practice

The documentation checker reads tracked files. The labeler reads repository metadata and updates an issue. The team grants read-only content access at workflow level, then grants issue write access only to the labeling job. The token is passed to the GitHub CLI using an environment variable, which avoids embedding the secret value in the command text.

```yaml
name: Repository maintenance
on:
  workflow_dispatch:
permissions:
  contents: read
jobs:
  check-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/check-links.sh
  label-issue:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      issues: write
    steps:
      - name: Add support label
        env:
          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: gh issue edit 42 --add-label triaged
```

The workflow-level permissions make the default access read-only for contents. The second job's explicit map contains the extra `issues: write` authority it needs; omitted permissions are unavailable to that job. In a production workflow, the issue number should come from a validated event input rather than a fixed example. The example uses a fixed number to make the permission decision visible. The `GH_TOKEN` environment variable is consumed by GitHub CLI, while the secret value is not written into the script body.

The review proceeds from the operation backward. The checker needs repository content and has no reason to create a release. The labeler needs issue write access but does not need to modify repository contents. The team then verifies repository and organization policy, and inspects the actions each job runs. If a later feature needs to publish a package, add only the package permission to the publishing job. Do not change the default for unrelated jobs.

If a request cannot be performed with the built-in token, write down which API or repository boundary causes the gap. Then choose an approved GitHub App or PAT, limit its repository access and permissions, place it in a secret store, and document who rotates it. If a credential leaks, revoke or rotate it promptly and inspect workflow logs and artifacts. A short-lived built-in token still requires careful handling during its run.

### Credential comparison

| Credential | Identity and scope | Typical choice |
|---|---|---|
| `GITHUB_TOKEN` | GitHub Actions app token for the workflow's repository context, with configured job permissions | Routine repository operations within the workflow repository |
| GitHub App installation token | App identity with installation and permission boundaries | Managed automation requiring selected repositories or integrations |
| Personal access token | User-linked credential with configured account or repository access | A specific operation where approved alternatives do not fit |

### Worked diagnostic: separate the two jobs' token authority

The link checker and issue labeler share a workflow, but that does not mean they need the same token permissions. The checker reads tracked files and can use the workflow's contents read baseline. The labeler needs issues write to add its label; it does not need contents write. Review the effective map at both workflow and job scope, because a job-level permissions map changes what that job receives and omitted permissions become none.

Also inspect the code that runs in each job, not just visible token inputs. An action can access github.token even when the workflow does not pass it through with. If an untrusted action runs in the labeler's write-capable job, its access to the job token is part of the risk. Separate the jobs or move the untrusted action into a read-only job before broadening permissions.

:::predict Evidence: check-docs only reads tracked files, while label-issue must add an issue label. The workflow currently grants contents: write and issues: write to both jobs. Which permission change fits the stated work?
Set a read-only contents baseline for the workflow, then grant issues: write only to label-issue. The checker needs no write permission, and the labeler does not need contents: write. Review every action in the write-capable job because it may access github.token through the context.
:::

:::warning Common pitfalls
- **Assuming every job needs the same access.** Set a read-only baseline and grant additional access only to the job that performs a write.
- **Using `write-all` to resolve a permission error.** Identify the failed API operation and grant its specific permission.
- **Believing an action cannot see the token unless it is passed explicitly.** Actions may access `github.token`; treat every action in the job as part of the token's trust boundary.
- **Using a PAT for ordinary same-repository work.** Start with `GITHUB_TOKEN` and configure the minimum required permission.
- **Treating a PAT as a run-scoped token.** It has its own lifecycle, owner, scope, and revocation needs.
- **Assuming workflow YAML overrides enterprise policy.** Organization and repository settings can restrict the permissions available to runs.
:::

:::exam-lens Exam focus
- Explain that `GITHUB_TOKEN` is supplied for workflow operations and is permission-configurable.
- Identify workflow-level and job-level permission maps, including the effect of omitted permissions.
- Match an API operation to its minimum permission, such as `issues: write` for issue changes.
- Distinguish the Actions app token from a user-linked PAT and recognize credential lifecycle risk.
- Remember that actions can access the token through the context even without an explicit input.
:::

## Summary

- Use the run's `GITHUB_TOKEN` for routine operations in its repository when its scope is sufficient.
- Set explicit permissions and give jobs only what their operations require.
- Audit every action in a job because the token may be available through context.
- A PAT is user-linked and managed separately, so reserve it for a justified need.
- Respect organization and repository policies that further constrain workflow token access.
