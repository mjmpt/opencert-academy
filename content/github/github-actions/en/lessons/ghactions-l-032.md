---
id: ghactions-l-032
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-7
lang: en
title: Consume and administer workflow configuration safely
summary: Reference secrets and variables in workflow contexts, constrain their use, and manage them with authenticated
  REST API endpoints.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions
  checked: '2026-12-13'
  expect:
  - "use the secrets context to access secrets you've created in your repository"
  - secrets are not passed to the runner when a workflow is triggered from a fork
- url: https://docs.github.com/en/rest/actions/secrets
  title: REST API endpoints for GitHub Actions Secrets
  checked: '2026-12-13'
  expect:
  - Lists all secrets available in an organization without revealing their encrypted values
  - Encrypt your secret using LibSodium
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A release workflow deploys a signed package to a repository environment. The team has migrated from a repository token to a production environment secret, and now wants to automate secret inventory across an organization. A recent workflow change also printed an unset token as an empty string, so the maintainers need to understand context access, availability, and API limitations before changing the pipeline.

## What you need to know

### Reference values in the correct context

Workflows refer to secrets with the `secrets` context and configuration variables with the `vars` context. The value can be assigned to an action input or an environment variable. Passing a value through an environment variable keeps the expression separate from the shell command text and makes the receiving step easier to identify during review. It does not sanitize an unsafe script or remove the receiving process's ability to disclose the value.

Use the smallest practical scope. A token needed only by the publishing command should not be placed at workflow or job scope if unrelated steps do not need it. Keep the value out of command-line arguments where process listings or logs may expose it. Do not write it to a generated artifact, cache, job summary, or debug output. A secret is a credential, not ordinary configuration.

GitHub does not provide secrets to workflows triggered from forked repositories in the same way it provides them to trusted repository workflows. A workflow should not assume that a secret exists merely because the expression is syntactically valid. When a secret is unset or unavailable, its expression evaluates to an empty string. Validate required configuration without printing it, and fail before a deployment command can proceed with an empty credential.

### Understand context timing and conditions

GitHub evaluates expressions in workflow fields and exposes values to runner steps according to the field's context rules. A value used in a `run` step may be assigned through `env`, then consumed as a shell variable. Avoid placing untrusted event text directly into shell source. Secrets should not be used to hold user input, and input values should be validated separately.

Variables support non-sensitive values and can be accessed with `vars.NAME`. Configuration variable precedence depends on scope. Environment-level variables are available to the runner after the job starts executing, so they do not replace values in workflow fields evaluated earlier. For reusable workflows, the caller's repository variables are used; variables defined only in the called workflow's repository are not automatically made available to the caller. Check where the workflow runs and which context supplies a value.

### Manage the inventory through REST

GitHub's Actions REST API supports listing, creating, updating, and deleting secrets at organization, repository, and environment scopes. List responses provide metadata such as name and timestamps, not the original cleartext secret. An organization secret update requires an encrypted value and key identifier, plus a visibility choice. The API uses LibSodium public-key encryption for secret values. Environment and repository secret endpoints also require encryption inputs.

These APIs manage configuration; they do not reveal a stored secret for backup. If an automation system needs to rotate a credential, it should obtain the new credential from its approved source, encrypt it with the GitHub public key, and submit an update. A successful response does not prove that the intended workflow can use the value. Validate access using a controlled workflow that checks presence without echoing the secret.

For organization secrets, visibility can be `all`, `private`, or `selected`. With `selected`, provide the repository IDs allowed to access the secret. An inventory process should also review the selected repository list, because listing secret names alone does not establish exposure boundaries. API calls require an appropriately authorized token. Grant only the API permissions needed for the specific scope and operation.

| Operation | What the API can establish | What it cannot establish alone |
|---|---|---|
| List secrets | Names and metadata for accessible secrets | The stored cleartext value |
| Update a secret | A new encrypted value was accepted for a scope | That a workflow is safe to receive it |
| Set organization visibility | Which repository access mode was requested | That each allowed repository has trustworthy workflow code |
| List variables | Configuration names and values available to the caller | Whether a value is safe to publish in logs |

## How it works in practice

The release workflow targets a protected environment and passes its token only to the publish step. It checks for a missing token without including the value in output. The deployment command receives the token in its process environment. The team reviews the script, job permissions, and environment rules before enabling the release workflow.

```yaml
jobs:
  release:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Publish signed package
        env:
          RELEASE_TOKEN: ${{ secrets.RELEASE_TOKEN }}
          PACKAGE_NAME: ${{ vars.PACKAGE_NAME }}
        shell: bash
        run: |
          if [[ -z "$RELEASE_TOKEN" ]]; then
            echo "Required release credential is unavailable" >&2
            exit 1
          fi
          ./scripts/publish "$PACKAGE_NAME"
```

The script should read the credential from its environment or a supported credential interface. It should not print environment contents. A check for an empty value catches missing configuration but does not prove that a token is valid. A controlled release or an API health check can confirm the credential works without displaying it.

For inventory, an administrator can use an authenticated request to list organization secret metadata. An automation that updates a secret first retrieves the organization's public key, encrypts the new value with the documented LibSodium method, and sends the encrypted value and key ID. The update request also sets repository visibility. Store the automation credential in a secure runner or external credential service, not in the repository being administered. Record the secret name, scope, allowed repositories, owner, and rotation date in an access-controlled inventory, but never record the value.

After changing scope, review a test workflow in one allowed repository and one repository that should not have access. Confirm the deployment step receives a value only in the intended environment. Keep workflow logs free of credentials, and remove access when a repository is archived or no longer deploys.

## Common pitfalls

- **Echoing a secret to confirm it exists.** Test only whether it is empty, and never print the value or transformed variants.
- **Assuming a successful API update proves runtime access.** Verify through a minimal workflow in the intended repository and scope.
- **Expecting REST list operations to return secret values.** API responses expose metadata, not recoverable cleartext.
- **Using an organization secret with broad visibility for convenience.** Use selected repository access when only specific repositories require it.
- **Passing a credential to every step in a job.** Scope it to the step that needs it and reduce the code that can read it.
- **Treating an unset expression as a usable credential.** An unavailable secret can evaluate to an empty string. Validate required presence and stop safely.

## Exam focus

- Use the `secrets` and `vars` contexts for their respective value types.
- Recognize that unavailable secrets can evaluate to empty strings and are restricted for fork-triggered workflows.
- Describe the secret REST API's encrypted update process and metadata-only listing behavior.
- Choose organization visibility and selected repository access deliberately.
- Verify runtime use without printing credentials.

## Summary

- Reference confidential values with `secrets` and non-sensitive settings with `vars`.
- Pass credentials only to the step that needs them and avoid logging them.
- Check availability before deployment because an unset secret can be empty.
- REST API secret updates use encrypted values and a public key; list results do not reveal cleartext.
- Organization secrets can be limited to selected repositories.
- Validate the result with a controlled workflow and an access review.
