---
id: ghadmin-l-032
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.6
lang: en
title: Choose the narrowest secret scope for a workflow
summary: Match credentials to repositories, environments, and jobs that need them.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - When creating a secret or variable in an organization, you can use a policy to limit access by repository
  - Secrets are not automatically passed to reusable workflows
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Any user with write access to your repository has read access to all secrets configured in your repository
  - You can use required reviewers to protect environment secrets
- url: https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments
  title: Managing environments for deployment (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - These secrets are only available to workflow jobs that use the environment
  - before running or accessing the environment's secrets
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
A company maintains twelve repositories, but only two deploy a service to production. A shared organization secret currently contains a production credential and is available to every repository. The security administrator must narrow access without breaking the approved deployment workflow or assuming that encryption alone prevents misuse.
:::

## What you need to know

### Scope describes where a value can be used

GitHub Actions secrets can be created at repository, environment, or organization scope. A repository secret belongs to one repository and is appropriate when only that repository needs the credential. An environment secret belongs to a named deployment environment, such as `production`, and is exposed only to jobs that reference that environment after its protection rules pass. An organization secret can be shared across selected repositories according to an access policy. Choose the smallest scope that supports the approved workflow.

Scope limits availability. It does not decide which exact line of workflow code will safely handle a value once a job can access it. A job that receives a credential can pass it to a process, action, or network endpoint. Review workflow code and third-party actions as part of the access decision. Repository write access is especially important: GitHub's secure-use guidance notes that users with write access can read all secrets configured for that repository through workflow use. Do not treat the repository boundary as a substitute for trusted contributors and workflow review.

### Organization policies and environment gates

Organization owners can set an organization secret's repository access policy. The policy may target all repositories, selected repositories, or a visibility group. Check the actual policy rather than inferring it from the secret name. A broad setting can silently give new repositories access when they are created. A selected-repository policy is easier to explain in an audit when only a defined set of deployment repositories should receive a shared value.

Environment secrets are useful for credentials tied to a deployment boundary. A production job can reference `environment: production`; configured protection rules must pass before the job can access environment secrets. Required reviewers can add a human gate, and branch or tag deployment rules can restrict eligible refs. These controls affect the job using the environment. They do not make an unsafe workflow safe after approval, so reviewers should also inspect what the job does with the credential.

| Scope | Availability boundary | Typical fit | Key review question |
|---|---|---|---|
| Repository | One repository's workflows | A credential unique to one codebase | Who has write access here? |
| Environment | Jobs that reference that environment, subject to its rules | Production or regulated deployment credential | Which refs and reviewers can release it? |
| Organization | Repositories allowed by the secret policy | Shared non-production integration value | Is each allowed repository still justified? |

### Workflow use changes access behavior

Secrets are accessed through the `secrets` context and commonly passed as an action input or environment variable. They are not directly available in an `if:` conditional. If a workflow needs a condition based on a secret, use a job-level environment variable and evaluate that variable in the step condition as documented. A missing secret evaluates to an empty string, so a workflow should check configuration deliberately and fail safely instead of treating an empty value as valid authentication.

Trigger context matters. Secrets other than `GITHUB_TOKEN` are not passed to a runner for a workflow triggered from a fork. Secrets are not automatically passed into reusable workflows, and Dependabot-triggered workflows do not receive them. A maintainer should not work around these restrictions by exposing a production secret to untrusted pull request code. Validate untrusted changes without deployment credentials, then use a trusted branch or separately approved deployment run.

Secret redaction is a useful safeguard, but not a confidentiality guarantee. Transformations such as encoding can produce a new value that is not automatically recognized for masking. Structured blobs also make exact-match redaction less reliable. Avoid printing values, use individual credentials when practical, and register transformed sensitive values for masking if a workflow must create them. Prefer short-lived identity federation such as OpenID Connect when a cloud provider supports it and the workflow can use that model. This can remove a long-lived cloud credential from GitHub secret storage.

### Separate secret scope from token permissions

`GITHUB_TOKEN` is a workflow token with permissions that can be configured at workflow or job level. Its permissions are distinct from the access policy on a stored repository or organization secret. A workflow may need a narrowly scoped token to publish a package while using no stored secret at all. Grant only the required token permissions for each job. Conversely, a secret with narrow repository access can still be mishandled by a job that sends it to an unintended endpoint. Review both availability and use.

## How it works in practice

The security administrator inventories workflows that reference `PROD_DEPLOY_KEY`, then records the repository, trigger, environment, and destination service for each use. Only `payments-api` and `release-tools` deploy to production. Four other repositories use a test endpoint and can stop using this production value. The administrator asks owners to identify the exact production job and confirms that both repositories have protected default branches and reviewed workflow changes.

The team moves the production credential to a `production` environment secret in each deployment repository. The production deployment job explicitly references the environment. The environment is configured with the approved deployment branch pattern and required reviewers. Reviewers check the job steps and actions before approving a run. The credential is not added to a general organization secret where unrelated repositories can access it.

An example job makes the boundary visible:

```yaml
jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: production
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v4
      - name: Publish release
        env:
          DEPLOY_KEY: ${{ secrets.PROD_DEPLOY_KEY }}
        run: ./scripts/deploy.sh
```

The example uses a placeholder name, not a credential value. The administrator verifies that `deploy.sh` reads the variable without echoing it and that the checkout action is an approved dependency. The team also verifies that the production job runs only from the expected trusted ref. A pull request from a fork should run validation without deployment access.

For `release-tools`, the team decides the workflow needs a separate credential, not the same production key. It creates a repository secret with the minimum permissions supported by the destination service. The secret inventory records an owner, purpose, rotation contact, repository, and last review date. The organization secret policy for unrelated test credentials is changed to the specific repositories that still require them. After a successful deployment test, the old shared credential is revoked at its destination and removed from GitHub. Removing a stored value alone does not invalidate a credential already copied elsewhere.

:::predict A test deployment succeeded, but the production deployment has not started. The production job references the production environment; the environment requires reviewers and holds the deployment secret. The run is waiting for approval, and the workflow has no repository-level copy of that secret. What is the best explanation for the missing value at this point?
The evidence points to the environment approval gate, not to an absent repository secret. Environment secrets are available to jobs that use that environment, subject to its protection rules. Since the run is waiting for approval, the administrator should verify the deployment's approval state and environment association before changing scope. A repository secret copy would broaden availability and could bypass the intended boundary. Once approved, confirm the job proceeds and that the secret is referenced through the secrets context. If it still is not available, inspect the exact environment name and workflow reference, then compare the job's context use. The test job succeeding does not establish that production should use the same secret scope; it may be using a different environment or no protected value at all.
:::

:::warning Common pitfalls
- **Putting every credential at organization scope for convenience.** Use organization scope only when multiple authorized repositories truly need the same value.
- **Assuming encrypted storage limits workflow access.** Review who can write workflow code and which actions receive the value.
- **Using a repository secret for a production-only stage.** An environment secret and protection rule can express the release boundary more clearly.
- **Expecting forked pull requests to receive secrets.** Test untrusted changes without deployment credentials.
- **Assuming reusable workflows inherit secrets.** Pass only the required values explicitly and review the called workflow.
- **Relying entirely on automatic masking.** Avoid printing secrets and account for transformed values.
:::

:::exam-lens Exam focus
- Compare repository, environment, and organization secret boundaries.
- Determine how organization repository-access policies constrain a shared value.
- Explain when environment protection rules gate access to environment secrets.
- Recognize trigger and reusable-workflow cases where secrets are unavailable or not inherited.
- Separate stored-secret scope from `GITHUB_TOKEN` permissions.
:::

## Summary

- Choose scope based on the repositories and deployment jobs that require the value.
- Organization secret access should be limited and reviewed against current need.
- Environment rules can gate access to deployment-specific secrets.
- Workflow write access, triggers, and actions affect how available secrets can be used.
- Redaction helps, but workflows must avoid exposing values in logs or outputs.
