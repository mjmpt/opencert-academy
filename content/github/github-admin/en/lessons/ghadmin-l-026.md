---
id: ghadmin-l-026
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.10
lang: en
title: Review and decide app access requests
summary: Apply organization app policy to OAuth authorization and GitHub App installation requests.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-oauth-access-to-your-organizations-data
  title: Managing OAuth access to your organization’s data
  checked: '2026-12-13'
  expect:
  - organization owners can approve or deny the request
  - If an organization no longer requires a previously authorized OAuth app
- url: https://docs.github.com/en/organizations/managing-programmatic-access-to-your-organization/limiting-oauth-app-and-github-app-access-requests-and-installations
  title: Limiting OAuth app and GitHub App access requests and installations
  checked: '2026-12-13'
  expect:
  - For GitHub Apps this is a request for installation
  - For OAuth apps this is a request to allow the app through the About OAuth app access restrictions
- url: https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party
  title: Installing a GitHub App from a third party
  checked: '2026-12-13'
  expect:
  - review the permissions that the app is requesting
  - select All repositories or Only select repositories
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
A developer requests an integration that can label issues across two repositories. A second request is for an OAuth App that wants access to private organization repositories. The security policy requires an owner to review every app that reaches organization data. The administrator must distinguish the request types, compare access with policy, and approve or deny each one with a reason.
:::

## What you need to know

### Separate personal consent from organization approval

A user can authorize an OAuth App for personal resources while the organization restricts access to organization data. When OAuth app access restrictions are enabled, a member or outside collaborator must request organization approval before an app can reach protected organization resources. An organization owner reviews the request and can approve or deny it. Personal consent does not bypass this control.

An approved OAuth App receives access within the granted authorization and the user’s accessible resources. If that user loses access to a repository, the OAuth token’s access can change too. Owners should therefore inspect both the requested scopes and the request context. Ask what feature needs organization data, which resources are affected, and whether a narrower integration model can meet the use case. Approving an app for organization resources is a separate governance decision from an individual clicking authorize.

### Treat GitHub App requests as installation reviews

A GitHub App access request is a request for an installation. The installation grants the app direct access to the organization within the permissions approved and repositories selected. The request is therefore distinct from an OAuth App request, which allows the app to access organization resources after it has signed in a user. The distinction affects the principal in audit records, how scope is bounded, and what the organization must remove later.

Before installing a third-party GitHub App, review its owner, requested organization and repository permissions, and the repositories it needs. The installation flow shows the permission request. When repository permissions apply, choose only selected repositories if that meets the purpose. Some installation requests require an organization owner’s approval. Repository administrators may be permitted to install apps that request no organization permissions or repository administration, depending on organization settings. A stricter policy can limit app installation to organization owners and route other requests through approval.

### Use the policy settings deliberately

Organization owners control whether members and outside collaborators can make app access requests and whether repository administrators can install GitHub Apps. The app request policy affects intake volume. Disabling requests can stop new requests from those groups, but it does not itself revoke access that was already approved. A separate review and removal process is needed for existing grants.

OAuth restrictions control which OAuth Apps can access organization resources. Disabling those restrictions has a significant effect: members may authorize OAuth Apps for personal accounts and thereby allow organization resource access under the documented behavior. Treat policy removal as a security-impacting change. Record the business reason, affected applications, communications, and compensating controls. If the organization needs to change policy temporarily for a migration, set an owner and an end date, then restore and verify the intended setting.

### Evaluate the request against the policy

Use a repeatable checklist. Confirm the requester and organization, identify whether the app is OAuth or GitHub App, and read the complete requested scopes or permissions. Map each item to a business operation. For a GitHub App, list the repositories it will access. For OAuth, identify the resources exposed through the user authorization and whether organization restriction is active. Check whether the app owner is trusted and whether the requested behavior matches the vendor’s documentation. An app name or Marketplace listing is not a substitute for this review.

Require a named owner and a removal plan. Check whether the app creates webhooks or other resources that may persist after access changes. Explain what evidence or design change could support a later request.

### Remove or change an existing approval safely

If an OAuth App is no longer needed, organization owners can remove the app’s access to organization resources. This action addresses organization access; it does not necessarily mean every user’s personal authorization or every app-created artifact has been removed. Coordinate with the app owner and check the relevant resources, such as webhooks that OAuth Apps may have configured. Record the affected repositories and validate that the application can no longer reach organization data.

For a GitHub App, review whether to suspend the installation, change the selected repositories, or uninstall it. Removal should be deliberate because it may interrupt automation. Before an access change, identify dependent workflows and schedule the change with service owners. Afterward, test both sides of the boundary: approved repositories should behave as intended, while an out-of-scope repository should remain inaccessible. Preserve the request and decision in the organization’s governance record.

### Distinguish an app request from other access requests

GitHub organizations also control programmatic access by personal access tokens. A fine-grained token request is not an OAuth App request or a GitHub App installation request. Its review screen and policy are different. Do not approve a token merely because it appears in the same broad access-governance area. Confirm the credential type, requested permissions, repository selection, and policy that applies to it. This prevents a reviewer from applying an app decision to a different credential class.

When a request is unclear, pause and ask for evidence rather than granting broad access as a test. Use a disposable repository or a staging organization to validate integration behavior where possible. If the app cannot work without permissions outside policy, deny it or request a safer design. The reviewer is deciding whether the organization accepts the requested boundary, not whether the application can technically connect.

## How it works in practice

For the issue-labeling request, the owner first identifies the app type. If it is a GitHub App, the owner checks the installation permissions, selects the two approved repositories, and verifies that the app does not receive unnecessary organization access. If the request is for an OAuth App, the owner checks that organization restrictions are enabled, reviews the requested scopes and the requester’s business case, then grants or denies organization access using the policy workflow.

The change record can capture the decision without storing tokens:

```text
Request: issue-labeling integration
App type: GitHub App installation
Requester: Repository Operations
Permissions: read metadata, write issues
Repositories: service-a, service-b
Decision: approve selected-repository installation
Owner: Developer Productivity
Review date: next quarterly access review
Validation: label test issue; confirm unrelated repository is not available
Removal: suspend or uninstall installation after dependency review
```

For a denied OAuth request, record the missing evidence or excessive scope, notify the requester, and leave the organization restriction in force. If an existing approval is removed, ask the app owner to confirm migration or shutdown. Review organization audit events and test that the app no longer reaches protected organization resources. A successful connection to a personal account is not proof that organization access remains blocked.

| Review question | OAuth App request | GitHub App request |
|---|---|---|
| What is being requested? | Approval to access organization resources through a user authorization | Installation and direct access within approved permissions |
| Primary scope control | Organization OAuth restriction and requested scopes | Requested permissions and selected repositories |
| Typical reviewer | Organization owner | Organization owner or authorized installer under policy |
| Removal action | Remove organization access and review user authorization and artifacts | Suspend, narrow, or uninstall the installation |

:::predict The GitHub App request names one repository and asks for issue read plus checks write. The stated task is issue triage, and the requester cannot explain checks write. What should the organization owner decide now?
An organization owner sees two app requests. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

```oca-lab
{
  "id": "github-admin-026-case-branch",
  "type": "branch",
  "title": "Review the app permission request",
  "prompt": "Read the complete evidence at each node before choosing. Each decision has one best action and one action to avoid.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The GitHub App asks for issue read and checks write in one named repository. The request says its purpose is issue triage, and the requester cannot explain checks write. Choose the review decision.",
      "choices": [
        {
          "label": "Do not approve the request as submitted. Ask for a justified permission set or deny it, retaining only the documented issue access need.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The installation waits for a narrower request.",
          "explain": "Repository selection narrows where access applies but does not justify an unrelated write permission."
        },
        {
          "label": "Approve all requested permissions because the app is limited to one repository.",
          "verdict": "avoid",
          "outcome": "The app receives unnecessary permissions on the selected repository.",
          "explain": "The permission lacks a task justification, so repository scope alone is insufficient."
        }
      ]
    },
    "verify": {
      "prompt": "The requester revises the request to issue read only, identifies the repository owner, and explains the triage workflow. What is the next review step?",
      "choices": [
        {
          "label": "Verify the revised permission and repository against organization policy, then approve only if the stated owner and need are confirmed.",
          "verdict": "best",
          "outcome": "The approved access matches both scope and policy.",
          "explain": "The revised scope is more appropriate, but approval still requires policy and business need review."
        },
        {
          "label": "Approve without checking policy because the requested permission is now read only.",
          "verdict": "avoid",
          "outcome": "Read access may still violate the organization policy.",
          "explain": "A read-only permission can still expose organization data, so policy review remains necessary."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating personal authorization as organization approval.** Check the organization’s OAuth restriction and request status.
- **Confusing OAuth approval with GitHub App installation.** Identify the app type before reviewing scope.
- **Approving every repository by default.** Choose the smallest repository set that supports the approved purpose.
- **Disabling policy to clear a queue.** Review requests individually or adjust request intake without opening organization data.
- **Assuming denial of a new request revokes an existing grant.** Review previously approved apps separately.
- **Forgetting app-created resources during removal.** Check webhooks and dependencies with the app owner.
:::

:::exam-lens Exam focus
- Identify the app type and the organization access policy that governs it.
- Compare requested access with the business purpose and repository boundary.
- Distinguish request intake settings from existing approvals.
- Choose an appropriate approve, deny, restrict, suspend, or remove action.
:::

## Worked case: evidence to decision

An organization owner sees two app requests. A GitHub App asks to be installed in one repository and lists read access to issues plus write access to checks. An OAuth App request asks to pass the organization’s access restriction and includes a developer’s explanation that it is needed for a personal editor. These requests are not equivalent: one concerns installation and repository selection, while the other concerns authorization under the organization’s OAuth policy. The owner checks the requested permissions against the business task and confirms which repository the GitHub App needs. The issue triage team needs issue reads, but no evidence supports write access to checks, so the owner requests clarification or denies the installation as submitted. The OAuth request has no team owner, approved use case, or evidence that organization data is needed. It is denied under the organization policy, with a concise reason and direction to submit a scoped business request if the need is legitimate. The owner records the decision and checks whether any existing authorization should be removed. No approval is granted merely because a developer already authorized an app personally; personal consent does not replace organization approval. The review remains focused on documented permissions and scope, not the vendor’s marketing claims.

## Summary

- OAuth approval and GitHub App installation are distinct organization decisions.
- Organization restrictions can protect organization resources while users use apps personally.
- Review permissions, scopes, repositories, ownership, and lifecycle before granting access.
- Changing request settings does not automatically remove previous approvals.
- Validate that approved access works and unapproved resources remain blocked.
