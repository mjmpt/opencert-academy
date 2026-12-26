---
id: ghadmin-l-025
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.9
lang: en
title: Choose an app model for an integration
summary: Compare GitHub Apps and OAuth Apps by actor, permissions, repository scope, event handling, and lifecycle.
origin: ai-draft
sources:
- url: https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/differences-between-github-apps-and-oauth-apps
  title: Differences between GitHub Apps and OAuth apps
  checked: '2026-12-13'
  expect:
  - GitHub Apps use fine-grained permissions
  - OAuth apps can't use granular permissions
  - Installation access tokens expire after a predefined amount of time
- url: https://docs.github.com/en/apps/using-github-apps/about-using-github-apps
  title: About using GitHub Apps
  checked: '2026-12-13'
  expect:
  - OAuth apps can only act on behalf of a user
  - GitHub Apps can either act on behalf of a user or independently of a user
  - you should suspend or uninstall the app and/or revoke your authorization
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
A release engineering team needs a notifier that reads selected repositories and publishes commit statuses. Its current OAuth integration was created by one developer and asks every user to authorize broad repository access. The developer is transferring teams. The administrator must recommend an app model that meets the automation requirement and document who controls its access over time.
:::

## What you need to know

### Identify the actor

An OAuth App acts on behalf of a user who authorizes it. Its access follows that user’s accessible resources and the granted OAuth scopes. A GitHub App can act independently through an installation, or can request a user access token for a feature that acts on a user’s behalf. These are different operating modes. Installation activity is attributed to the app installation; user-token activity is associated with the authorizing user. Determine which actor the workflow needs before selecting permissions.

A service that runs without a person often fits an installation model. GitHub Apps can continue working when the person who installed the app leaves the organization, provided the installation remains active and its access is still approved. An OAuth App tied to a departing user creates a lifecycle dependency. The organization may need another authorization, and the app’s effective access can change as the user’s access changes. A user-oriented desktop integration has a different need. Acting on behalf of a signed-in user may be the correct behavior for that feature.

### Compare permission models

GitHub Apps request targeted repository and organization permissions. The installation flow shows those requests and lets the installer choose all repositories or a selected subset when repository permissions apply. A status notifier can request repository contents read access and commit statuses write access without requiring broad code write access. Review the exact permission names and the operations they enable. The purpose alone does not justify every grant.

OAuth Apps request scopes. A scope can cover a broader set of operations than the particular feature needs. For example, the GitHub comparison documentation notes that OAuth Apps need the `repo` scope for some repository resources, while a GitHub App can request targeted permissions for separate resource types. Scopes are not inherently unsafe, but administrators should compare their reach with the feature and the organization’s policy. If the required scope is broader than the business purpose, ask whether a GitHub App can provide a narrower grant.

### Review repository selection and organization access

An installation can be limited to repositories selected by the installer. Removing a repository from the installation removes that repository from the app’s accessible set. That boundary is useful for a notifier serving only active product repositories. It also creates a maintenance task when teams add repositories: the integration owner must request or receive the necessary installation update.

OAuth access is tied to the authorizing user’s accessible resources, subject to organization restrictions and the user’s changing access. An OAuth authorization does not provide the same installation-level repository selection. Organization access restrictions can require owner review before an OAuth App reaches organization resources. Distinguish personal-account consent from permission to access organization data. A member can consent to an app for personal resources while the organization continues to withhold its private resources.

### Consider events and credentials

GitHub Apps have a centralized webhook configuration for the repositories and organizations the installation can access. OAuth Apps configure webhooks individually and may request webhook scopes. Revoking an OAuth token does not automatically clean up webhooks the app previously created. A retirement checklist should identify those hooks, tokens, and other integration artifacts. Uninstalling or suspending an app also needs a controlled process so operators can confirm the service no longer receives the intended events.

Installation access tokens are short-lived and scoped to the installation’s permissions and selected repositories. The app must create tokens through its authentication flow and protect the private key used by that flow. OAuth App user access tokens represent a user and are governed by scopes and the authorization lifecycle. Do not copy tokens into source, tickets, or build logs. Use the organization’s approved credential storage and rotation process, then verify the app’s audit identity after a pilot request.

### Select for a concrete operating model

For the release notifier, a GitHub App installation is a strong fit. It can run independently of one engineer, receive relevant events, and have access limited to chosen repositories and the status operation. That choice still requires an owner, a documented permission review, key custody, and a process for permission updates. A product that displays a person’s notifications or creates resources as that person may instead need a user access token. A GitHub App can also use a user access token when the app needs both installation functions and user-directed actions, but the team should record which calls use each identity.

There are cases where an OAuth App remains appropriate. The comparison documentation identifies enterprise-level resources as a case where an OAuth App may be needed because a GitHub App cannot be given permissions against the enterprise object itself. Do not generalize a preference for GitHub Apps into a rule that OAuth Apps are always wrong. Match the available API permissions and the actor to the requirement, then apply organization restrictions where organization data is involved.

### Build an approval record

A useful review record names the integration owner, purpose, actor, data boundary, permissions, events, credential source, and removal steps. Include the repository list or the user population covered. State whether the app runs as an installation or acts for a user. Identify what will break if the person, installation, or permission changes. Keep an unapproved app from production while the owner gathers evidence. A test repository can verify declared reads and writes.

Review future permission changes against the approved purpose. Test behavior after ownership or policy changes, and remove access that is no longer needed.

## How it works in practice

For the notifier, the administrator asks the vendor for an operation list and maps each operation to a permission. The pilot record can use this structure:

```text
Purpose: publish CI commit statuses
Actor: organization-installed GitHub App
Repositories: selected application repositories
Required access: repository metadata and contents read, commit statuses write
Events: installation changes and relevant repository events
Owner: Release Engineering
Credential custodian: Platform Security
Exit: suspend or uninstall, review OAuth authorizations, inspect remaining hooks
```

This is a review worksheet, not an app manifest. The administrator opens the actual installation screen, checks the requested permissions, and chooses the intended repositories. If the app also asks for user authorization, review that request separately. Run a test commit, verify the expected status appears, and confirm the audit event identifies the intended actor. Check that a repository outside the installation set is not accessible. Do not expand the pilot merely because a different feature requested access without a documented reason.

| Decision area | GitHub App installation | OAuth App authorization |
|---|---|---|
| Principal | App installation, or a separate user token | Authorizing user |
| Access shape | Targeted permissions and selected repositories | Scopes over resources visible to the user |
| Event setup | Centralized app webhook | Hooks configured per repository or organization |
| Good fit | Organization automation and selected-repository services | User-facing delegated access or enterprise-level resource needs |
| Retirement review | Suspend or uninstall and rotate app credentials | Revoke authorization and inspect hooks separately |

:::predict The dashboard service needs read-only pull request metadata and event notifications in four named repositories. It must keep operating when an employee leaves. Which identity model and scope best fit?
A data team asks for an integration to keep a dashboard synchronized across four repositories. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

:::warning Common pitfalls
- **Treating a familiar consent screen as least privilege.** Compare every permission or scope with the required operation.
- **Binding a service to one employee.** Prefer an organization-owned installation when the service must continue independently.
- **Assuming an installation sees every repository.** Review the selected repository set and update it through the approved process.
- **Confusing installation and user authorization.** Record which calls use the app identity and which use a user token.
- **Assuming token revocation removes webhooks.** Inspect OAuth-created hooks as part of retirement.
- **Approving permission changes automatically.** Compare updated requests with the original purpose before granting access.
:::

:::exam-lens Exam focus
- Compare installation identity with user-delegated access.
- Match targeted permissions or OAuth scopes to a concrete use case.
- Identify the repository and organization boundary of the grant.
- Account for webhook behavior, credentials, owner continuity, and removal.
:::

## Worked case: evidence to decision

A data team asks for an integration to keep a dashboard synchronized across four repositories. Its draft design uses a developer’s personal token stored in a shared workflow secret. The team says this is easier to debug, while the security reviewer points out that the integration needs independent ownership and should stop accessing repositories when its assignment ends. A GitHub App is a plausible fit because it has an app identity and can be installed with selected repository access. The administrator confirms whether the integration must act for an individual or as an application, then compares permissions, repository scope, event needs, and credential lifecycle. Evidence from the request shows the service only reads pull request metadata and receives relevant events. It does not need write access or every repository. The team documents a GitHub App design with only the required read permission and selected repositories, then tests event delivery and reads in a non-production repository. The app owner and removal procedure are recorded. The personal token proposal is rejected because its person-bound identity would make service continuity depend on an employee and could grant broader access than the integration needs. The decision is revisited if the workload changes, rather than treating today’s permission set as permanent.

## Summary

- GitHub Apps can act as installations or on behalf of a user; OAuth Apps act on behalf of a user.
- Installation permissions and repository selection can narrow an app’s reach.
- OAuth scopes and user access must be reviewed against organization policy.
- Token, webhook, and identity behavior affect both approval and retirement.
- Record an owner, purpose, required access, and removal plan for each integration.
