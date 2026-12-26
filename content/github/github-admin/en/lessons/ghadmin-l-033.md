---
id: ghadmin-l-033
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.7
lang: en
title: Configure and verify Actions secrets
summary: Create repository and organization secrets with explicit access policies and workflow references.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - To add a secret for an organization, use the gh secret set subcommand
  - From the Repository access dropdown list, choose an access policy
- url: https://cli.github.com/manual/gh_secret_set
  title: gh secret set (GitHub CLI manual)
  checked: '2026-12-13'
  expect:
  - Secret values are locally encrypted before being sent to GitHub
  - Organization and user secrets can optionally be restricted to only be available to specific repositories
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - If you are setting a secret or sensitive value, such as a password or token, you must set secrets using the
    secrets context
  - Sets variables for steps to use in the runner environment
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
A release engineering team is moving a package publication credential out of workflow files. The credential belongs to one repository today, while a signing service credential is shared by three approved repositories. The administrator must create both secrets, connect them to the intended jobs, and verify access without exposing either value during the change.
:::

## What you need to know

### Repository secrets

A repository secret is available to workflows in its repository, subject to event-related restrictions and the workflow's use of the `secrets` context. For an organization-owned repository, the person adding a secret needs write access. In the web interface, open the repository, choose Settings, then under Security select Secrets and variables and Actions. Open Secrets and choose New repository secret. Enter a stable name that describes purpose rather than embedding a value, then submit the secret through the protected form.

The GitHub CLI can set a repository secret interactively with `gh secret set SECRET_NAME`. The CLI prompts for a value when one is not provided. This avoids placing the raw value in the command text. The command can also read a value from standard input. Avoid adding secret values to shell history, workflow YAML, issue text, or debug output. A secure update process begins with a protected source for the value and ends with verifying the secret name and scope, not by printing the value back.

Repository secret management is different from repository variables. Variables hold configuration values that are not sensitive, while secrets are intended for sensitive values. Do not store a secret as a variable simply because its name is inconvenient. Likewise, do not place a sensitive identifier or endpoint password in a workflow file, even if the repository is private. Treat all commits and workflow logs as durable records with broader visibility than a single job.

### Organization secrets

Organization owners can create organization-level secrets. The web page is under organization Settings, Security, Secrets and variables, Actions, and then Secrets. After naming and entering the value, choose a repository access policy. The organization settings list also lets administrators review which policies apply. Revisit this policy when repositories are renamed, transferred, archived, or no longer need the integration.

With `gh`, an organization secret is set using `--org ORG_NAME`. Repository access can be limited to a selected list using `--repos`, or configured by visibility. The default CLI authentication scopes are not sufficient for organization secret administration; the GitHub documentation instructs users to authorize the `admin:org` scope. Request that capability only for an administrator account that needs it, and follow the organization's normal authentication policy.

| Configuration need | Web interface | GitHub CLI pattern |
|---|---|---|
| Repository-scoped value | Repository Settings, Actions secrets | `gh secret set NAME` |
| Environment-scoped value | Repository Settings, Environments | `gh secret set --env ENV NAME` |
| Organization value | Organization Settings, Actions secrets | `gh secret set --org ORG NAME` |
| Restrict organization value | Select repository access policy | `gh secret set --org ORG NAME --repos repo-a,repo-b` |

The examples show syntax only. They do not contain or imply a credential. Use the CLI's prompt or a protected input source. If supplying the value through an environment variable or file, protect that source and ensure the shell does not echo it. A CI system that provisions GitHub secrets must itself be treated as a sensitive administrator because it can change which workflows receive values.

### Reference secrets in workflow YAML

The workflow uses `${{ secrets.NAME }}` to reference a secret by its configured name. A workflow can pass the expression to an action input or place it in an environment variable for a step. Prefer an environment variable for a shell process so the value is not embedded directly into a command string. Quote shell expansions according to the shell in use, and avoid commands that print their environment or arguments.

Secrets are not directly available in an `if:` expression. If a conditional decision genuinely depends on a secret, use the documented environment-variable approach. A missing secret evaluates to an empty string. Validate that the secret is present in a way that does not reveal its content, and fail closed if a required credential is absent. A job that cannot use a secret because of its trigger should report an understandable configuration issue without trying to retrieve the value from another location.

## How it works in practice

The administrator starts with an approved change ticket containing the names `PACKAGE_PUBLISH_TOKEN` and `SIGNING_SERVICE_TOKEN`, their owners, target systems, and repository boundaries. The package token is required only by `packages/client`. The signing integration is needed by `release/client`, `release/agent`, and `release/installer`. The ticket contains no secret values. The security team has delivered the values through an approved secret transfer channel.

For the package token, the administrator opens the `packages/client` repository settings and creates a new repository secret named `PACKAGE_PUBLISH_TOKEN`. For the signing credential, an organization owner creates `SIGNING_SERVICE_TOKEN` in the organization Actions secret settings and selects only the three release repositories. The administrator confirms the displayed policy after saving. In a CLI workflow, the equivalent forms are:

```sh
gh secret set PACKAGE_PUBLISH_TOKEN
gh secret set SIGNING_SERVICE_TOKEN --org acme-platform --repos release/client,release/agent,release/installer
```

The first command targets the selected repository and prompts for input. The second sets organization scope and an explicit repository list. The administrator verifies the CLI's current repository context before using the first command. Values are entered only when prompted through the approved terminal session, never appended to the command line.

The release workflow references the credential at the step that needs it:

```yaml
jobs:
  publish:
    runs-on: ubuntu-latest
    steps:
      - name: Publish package
        env:
          PUBLISH_TOKEN: ${{ secrets.PACKAGE_PUBLISH_TOKEN }}
        run: ./scripts/publish.sh
```

The workflow does not print the variable. Before merging the change, a reviewer checks that `publish.sh` uses the token only for the intended service, the job's permissions are minimal, and the action dependencies are approved. The reviewer also checks trigger behavior: a forked pull request should run tests without receiving the publishing credential. A trusted release run can perform publication after branch and review controls pass.

The administrator validates configuration by listing secret names and scopes, not by trying to read values. A controlled workflow run can confirm that a required secret exists by testing for a non-empty environment variable and emitting only a pass or fail result. The run log is then reviewed for accidental output. If the destination reports authentication failure, rotate or re-enter the value through the approved channel rather than adding a debug `echo`. Finally, record the owner, scope, permitted repositories, workflow reference, and next review date in the credential inventory.

:::predict A deployment workflow in repository `release-api` reports an empty value for `secrets.DEPLOY_KEY`. The organization secret exists, its repository access policy lists `release-api`, and a separate allowed repository resolves the same secret reference. The failing workflow is a reusable workflow called by a job. What should the administrator verify before recreating or widening the secret?
Verify explicit secret passing at the reusable workflow call. Secrets are not automatically passed to reusable workflows, so organization policy and the valid reference alone do not prove the called workflow receives the value. Compare the caller's `secrets` mapping with the called workflow's expected secret name, then inspect the run configuration without printing or exposing the value. Recreating the secret risks replacing a correct value, and widening organization access increases exposure without addressing the handoff. The other repository's successful use is evidence that the stored secret and organization policy can work, but it does not prove that this caller passes it. Make the smallest mapping correction, rerun the approved deployment path, and verify successful consumption without logging the secret itself.
:::

```oca-lab
{
  "id": "github-admin-033-case-branch",
  "type": "branch",
  "start": "handoff",
  "nodes": {
    "handoff": {
      "prompt": "Evidence: organization secret exists, policy allows `release-api`, another allowed repository resolves it, but a reusable workflow called by `release-api` receives an empty value. What should be checked first?",
      "choices": [
        {
          "label": "Change the organization secret policy to allow every repository.",
          "outcome": "The change broadens exposure without addressing the missing reusable-workflow handoff.",
          "verdict": "avoid",
          "explain": "The current repository is already allowed, so policy breadth does not explain the empty value."
        },
        {
          "label": "Inspect the caller's explicit secret mapping to the reusable workflow and match the expected secret name.",
          "next": "verify",
          "outcome": "The check targets the missing handoff while preserving the existing secret and access policy.",
          "verdict": "best",
          "explain": "Reusable workflows do not automatically receive secrets. Existing policy and another successful caller make recreation premature."
        }
      ]
    },
    "verify": {
      "prompt": "Evidence: the caller mapping now names the existing secret, and the deployment run completes without revealing the value in logs. Which verification is appropriate?",
      "choices": [
        {
          "label": "Print the secret in a diagnostic step to prove the value is correct.",
          "outcome": "The diagnostic would disclose sensitive material and is unnecessary.",
          "verdict": "avoid",
          "explain": "Successful consumption can be verified without displaying the credential."
        },
        {
          "label": "Record successful consumption and confirm the secret value was not emitted in logs.",
          "outcome": "The fix is verified while preserving confidentiality.",
          "verdict": "best",
          "explain": "A successful run confirms the handoff; checking logs confirms the value was not exposed."
        }
      ]
    }
  },
  "title": "Trace a secret through a reusable workflow"
}
```

:::warning Common pitfalls
- **Typing the value into a command argument.** Use the interactive prompt or another protected input method.
- **Forgetting the CLI repository context.** Confirm the active repository before setting a repository-level secret.
- **Granting an organization secret to all repositories by default.** Choose and verify the smallest supported repository access policy.
- **Referencing a misspelled secret name.** Validate the configured name and fail safely when the value is empty.
- **Printing environment variables to debug a job.** Emit a presence check or sanitized status instead.
- **Assuming successful encryption means appropriate access.** Review who can write workflows and which repositories can receive the value.
:::

:::exam-lens Exam focus
- Select the correct UI location or `gh secret set` scope for repository and organization secrets.
- Configure and verify an organization secret's repository access policy.
- Use a secret reference in a job or step without printing the value.
- Diagnose a missing or unavailable secret from its name, scope, and triggering event.
:::

## Summary

- Repository secrets fit values used by one repository's workflows.
- Organization secrets need an explicit, reviewed repository access policy.
- GitHub CLI prompts or standard input avoid placing raw values in command text.
- Workflow YAML references configured secret names through the `secrets` context.
- Verify presence and scope without displaying the credential.
