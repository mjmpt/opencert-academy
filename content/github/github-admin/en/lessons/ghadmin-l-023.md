---
id: ghadmin-l-023
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.7
lang: en
title: Configure personal access tokens
summary: Scope personal access tokens to the required owner, repositories, permissions, and lifetime.
origin: ai-draft
sources:
- url: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens
  title: Managing your personal access tokens
  checked: '2026-12-13'
  expect:
  - Treat your access tokens like passwords
  - Each token is limited to access resources owned by a single user or organization
  - You should choose the minimal repository access that meets your needs
- url: https://docs.github.com/en/organizations/managing-programmatic-access-to-your-organization/setting-a-personal-access-token-policy-for-your-organization
  title: Setting a personal access token policy for your organization
  checked: '2026-12-13'
  expect:
  - Require administrator approval
  - Setting this policy does not revoke or disable these tokens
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
A software company finds that a contractor's personal access token is used by a nightly inventory script. The script reads two private repositories, but the token also works across resources the contractor can access. The security team wants a safer credential arrangement without breaking the scheduled report. The GitHub administrator must select the token type, narrow access, apply organization policy, and coordinate a controlled replacement.
:::

## What you need to know

### A PAT represents a person

A personal access token authenticates to GitHub in place of a password for command line or API use. It acts on behalf of the user who created it. Its effective capabilities are bounded by the user's own access and by the token's scopes or fine-grained permissions. A token cannot grant its owner rights they do not possess. If the owner loses access to a resource, the token becomes inactive for that resource.

This identity model matters for automation. A script tied to an employee or contractor can fail when that person's access changes or account is disabled. For long-lived integrations or work performed on behalf of an organization, GitHub recommends considering a GitHub App. A PAT can still be appropriate for a short administrative task or an API feature that currently requires one, but ownership, expiration, storage, and replacement must be explicit.

### Choose between token types

GitHub supports fine-grained PATs and classic PATs. Use a fine-grained token when the needed operation is supported. It can be limited to a resource owner, selected repositories, and specific permissions. Organization owners can require approval for fine-grained tokens. This creates a review point before private organization access.

Fine-grained tokens do not support every feature. For example, documentation lists gaps involving some collaborator access, multiple organizations, Packages, Checks API, and certain projects. Check the endpoint or feature documentation before concluding that a permission is missing due to an administrator error. A classic token may be needed for a documented compatibility gap, but it is less restrictive and can reach a broader set of repositories associated with the user. Record why a classic token is necessary and how its use will be limited.

### Apply least privilege at each layer

For a fine-grained token, choose the correct resource owner, then select only the repositories required. Set only the permissions needed by the API operations. Read-only inventory does not justify write permission. Keep the token expiration within organizational or enterprise policy. Organization-level settings can restrict PAT access, require administrator approval for fine-grained tokens, and set maximum lifetimes. An approval requirement applies to fine-grained tokens, not classic tokens. Classic PATs can access organization resources without prior approval unless classic token access is restricted.

Policy enforcement has an important operational nuance. Setting a maximum lifetime does not automatically revoke or disable existing non-compliant tokens. A non-compliant token belonging to an organization member can be blocked from organization access when used. Communicate the policy change, review affected integrations, and migrate them before enforcement when practical. Otherwise, a scheduled process may fail at its next API request.

### Protect creation and use

Treat tokens like passwords. Do not place one in source, shell history, issue comments, screenshots, or shared documents. Use a managed credential store or an approved secret mechanism. For GitHub Actions, determine whether the built-in `GITHUB_TOKEN` can perform the task with the required permissions. For command-line use, GitHub CLI or Git Credential Manager may avoid manual PAT handling.

A token should have a named owner and purpose. Inventory should include token type, resource owner, repositories, permissions, expiration, consumer, storage location, approval state, and rotation contact. Never record the token value itself. Monitor the job that consumes it and maintain a revocation path. The most useful replacement process is tested before the old credential is removed, with rollback limited to a short and approved window.

### Govern lifecycle, not just creation

A complete PAT lifecycle includes request, approval, use, periodic review, rotation, and revocation. Owners should confirm that the original task still exists and that access remains necessary. When a contractor leaves, transfer or retire the integration rather than preserving a person's credential indefinitely. A GitHub App can provide an application identity with installation-scoped access and independent lifecycle management. That migration requires an app owner, permission review, installation scope, and operational support.

| Decision | Fine-grained PAT | Classic PAT |
|---|---|---|
| Repository scope | Selected repositories for one resource owner | Broad user and organization access according to scopes and membership |
| Permission model | Specific repository, organization, or account permissions | Coarser scopes |
| Organization approval | Can be required by policy | Not covered by fine-grained approval policy |
| Compatibility | Preferred when the feature supports it | Use only for a documented feature gap or need |

## How it works in practice

The inventory script only calls repository metadata and reads file listings in `ops-runbooks` and `asset-catalog`. The administrator verifies that the API endpoints support fine-grained tokens. The contractor creates a fine-grained token with the organization as resource owner, selects only those two repositories, grants the required read permissions, and requests an expiration that meets policy.

1. The administrator confirms the organization allows fine-grained tokens and requires owner approval. If the organization is unavailable as a resource owner, check organization policy rather than broadening the token.
2. The token request includes a short purpose and the two repository names. An owner compares requested permissions with the script's actual API calls before approval.
3. The contractor stores the value in the approved secret store. The job reads it at runtime; the value is not committed to its repository.
4. The team runs the report in a test window, confirms expected metadata is returned, and checks that write operations are not possible with the selected permissions.
5. After a successful scheduled run, the administrator revokes the old credential, records its retirement, and monitors the next scheduled execution.

If a required endpoint does not support fine-grained tokens, do not immediately issue a broad classic token. First determine whether the task can use a GitHub App or another supported authentication method. If classic access is unavoidable, document the exact gap, restrict organization access where possible, use the narrowest supported scopes, set an expiration policy, and monitor the consumer. Revisit the exception when the API support changes.

:::predict The workflow now references the newly issued token, and a controlled request confirms the token is valid. Its audit details show repository access but omit the documented organization permission required for the operation. What should the owner request?
A finance automation stops reading invoices after its personal access token was rotated. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

:::warning Common pitfalls
- **Confusing token permission with user authority.** A token cannot exceed the rights of its creator.
- **Using a classic token because it is familiar.** Verify endpoint support and prefer repository-level restrictions when available.
- **Assuming approval policy covers both token types.** Fine-grained PATs are subject to approval; classic PATs need separate restriction policy.
- **Expecting a lifetime policy to revoke old tokens immediately.** Identify and migrate non-compliant consumers.
- **Storing a token in the repository that consumes it.** Inject it from a protected secret store at runtime.
:::

:::exam-lens Exam focus
- Select a token type based on required capability and supported endpoint behavior.
- Configure resource owner, repository selection, permissions, approval, and expiration deliberately.
- Explain why PAT access follows the generating user's authority and lifecycle.
- Plan policy enforcement and credential replacement to avoid unplanned service interruption.
:::

## Worked case: evidence to decision

A finance automation stops reading invoices after its personal access token was rotated. The workflow log shows an authorization failure, and the token owner confirms that the replacement token was issued with repository access but not the organization resource permission required by this integration. A second hypothesis is that the organization has restricted the token or that the workflow is still using the expired value. The administrator compares the configured secret reference, token owner, token type, expiration, and required access with the organization’s policy. They do not ask the owner to paste the credential into a ticket or broaden every scope until the job passes. A controlled test uses the intended identity and a minimal operation against the approved repository. The test confirms the secret reference is current and the missing permission is the blocker. The owner requests only that permission, subject to the organization’s approval process, then verifies a read-only invoice metadata operation. The old token is revoked after the replacement is confirmed. The workflow’s owner and rotation date are recorded so the next failure can be traced to a lifecycle event rather than guessed from a generic 401. The incident illustrates that token validity, policy approval, resource selection, and requested permissions are separate checks.

## Summary

- A PAT represents its creator and cannot add authority the user lacks.
- Fine-grained tokens offer tighter resource, repository, and permission scope when supported.
- Organization approval applies to fine-grained PATs, while classic token access needs its own policy.
- Store token values securely and document purpose and ownership without recording the secret.
- Review and migrate automation toward a durable application identity where appropriate.
