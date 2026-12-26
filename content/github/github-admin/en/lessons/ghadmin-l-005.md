---
id: ghadmin-l-005
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.5
lang: en
title: Separate GitHub authentication from authorization
summary: Choose the right credential for browser, Git, API, and automation access, then constrain what it can do.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/authentication/keeping-your-account-and-data-secure/about-authentication-to-github
  title: About authentication to GitHub (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - supports different modes of authentication
  - use a fine-grained personal access token instead
  - You can grant permissions to the GITHUB_TOKEN
- url: https://docs.github.com/en/enterprise-cloud@latest/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens
  title: Managing your personal access tokens (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - fine-grained personal access tokens instead of personal access tokens (classic)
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
A finance software team reports that a developer can sign in to GitHub in a browser but receives a permission error when a deployment script reads a private repository. The administrator must determine whether the failure is authentication, SAML credential authorization, or repository permission, then choose a credential and grant only the needed access.
:::

## What you need to know

### Authentication establishes an identity

Authentication is the process of proving which account is making a request. GitHub supports different methods depending on the access channel. A person may use a browser session, GitHub Desktop, the API, or the command line. The credential used for one channel is not automatically suitable for another. Browser authentication may use an account password or passkey and, where required, a second factor or IdP session. Command-line access uses HTTPS or SSH, each with its own credential flow.

For Git operations over HTTPS, GitHub removed password-based Git authentication. A user can use GitHub CLI or a personal access token flow, or a credential manager. For SSH, the user registers a public key and proves possession of its matching private key. Neither a successful browser session nor a registered SSH key automatically grants repository access. They prove or represent an identity, which GitHub evaluates against the resource's permissions and policies.

### Authorization determines permitted actions

Authorization asks whether an authenticated identity may perform a requested action on a resource. A member can authenticate successfully yet lack read access to a private repository. A token may be valid but lack the permission needed for a specific API endpoint. An SSH key may work for one repository but not another. Debug by identifying the target resource and operation, then checking identity, credential scope or permissions, SAML authorization when relevant, and the person's or app's GitHub role.

Organization SAML adds a credential authorization step for Git and API access to protected resources. A user may first authenticate through the IdP, then need to authorize a personal access token or SSH key for that organization. This authorization is distinct from granting the user repository read or write permission. The token can be authorized for SSO and still be unable to read a repository if its owner lacks access or the token's permissions are insufficient.

### Select a credential by workload

For personal API use, GitHub recommends a fine-grained personal access token instead of a classic token when possible. Fine-grained tokens specify a resource owner, selected repositories, and granular permissions. Keep token lifetime and ownership aligned to policy, and avoid using a person's long-lived credential for unattended automation. A token is a bearer secret: anyone who obtains it can use its granted permissions until it expires or is revoked.

For an integration acting on behalf of an organization or another user, GitHub recommends a GitHub App. Apps have explicit installation and permission models, and can obtain installation tokens for installed resources. OAuth Apps can also create OAuth tokens, but GitHub recommends GitHub Apps for better control over app access and permissions. Do not select an app type based only on the fact that both can access APIs.

For a GitHub Actions workflow accessing resources within its own repository, start with the built-in `GITHUB_TOKEN` and declare only required permissions in the workflow. It is scoped to the repository containing the workflow. Access to resources outside that repository may require a GitHub App or personal access token, subject to organizational policy. An SSH deploy key is another repository-oriented option; its private key remains a sensitive credential and access can outlive an individual's organization membership if it is not removed.

### Diagnose the layer before changing it

| Symptom | Likely layer to inspect | Appropriate check |
|---|---|---|
| Browser cannot sign in | Authentication | Account sign-in method, 2FA, IdP or SAML session |
| Browser works, Git HTTPS fails | Credential authentication | Confirm HTTPS credential flow and token validity; passwords are not accepted for Git operations |
| Git or API credential works elsewhere but fails for SAML organization | SSO credential authorization | Authorize the token or SSH key for the organization |
| Credential is accepted but repository returns forbidden | Authorization | Check repository role, token permissions, app installation, and organization policy |
| Workflow token cannot access another repository | Credential scope | `GITHUB_TOKEN` is limited to its workflow repository; evaluate an approved cross-repository mechanism |

The diagnosis should preserve evidence. Record the resource owner, repository, API endpoint or Git operation, identity type, credential type, and exact error. Do not paste token values into tickets or logs. A token's prefix may help identify its type, but the secret itself must remain protected.

## How it works in practice

In the scenario, the developer's browser session succeeds, so the first factor and any browser SAML flow worked. The failing deployment script uses a fine-grained token. The administrator checks that the token is not expired, was created for the correct resource owner, includes the repository, and has the minimum read permission required by the script. Because the organization enforces SAML, the user also checks whether the token is authorized for that organization. Finally, the team verifies that the user's account has read access to the repository.

If the script runs inside the same repository's Actions workflow, a different design may be safer. The workflow can start with `GITHUB_TOKEN`, grant only read access to contents, and avoid storing a personal credential. A simple permission block looks like this:

```yaml
permissions:
  contents: read

steps:
  - uses: actions/checkout@v4
```

This example shows a permission decision, not a universal workflow template. Pin actions according to the organization's supply-chain policy. If the workflow must read another repository, confirm the required resource and approved integration method. Do not assume that increasing permissions on the local token will cross its repository boundary.

For an organization-wide integration, an administrator should evaluate a GitHub App. Define the app's required repository permissions, install it only on approved repositories, and have the integration obtain a short-lived installation token through its supported flow. Keep the app's private key or other authentication material in an approved secret store. Review installation scope when repositories change ownership or sensitivity. If an app only needs read access to issues, granting repository administration is excessive.

Use a ticket checklist that distinguishes the layers:

```text
Identity: account or app making the request
Channel: browser, HTTPS Git, SSH Git, API, or Actions
Credential: passkey/session, PAT, SSH key, app token, or GITHUB_TOKEN
SSO: required organization authorization present?
Scope: correct resource owner, repository, and token permissions?
Role: does the identity have the repository permission for this action?
Policy: do enterprise or organization controls permit the credential?
```

Revoke credentials that are exposed or no longer needed. For a suspected leak, treat a token or private key as compromised, rotate it, inspect relevant audit information, and remove unnecessary access. Explain which layer failed so the replacement fixes the cause instead of broadening access.

A developer says “GitHub login is broken” after a command line operation fails. Browser access to the repository works, but the terminal request reports an authentication error. The help desk has two plausible explanations: the account lacks repository authorization, or the command line is presenting credentials that do not authenticate the intended account. Ask which channel failed and preserve the exact error. Verify the signed-in browser account and the repository role separately from the credential method used by the command line. A successful browser session is evidence for browser authentication only; it does not prove that a command line credential is valid. Conversely, an authentication error does not prove that the repository role is insufficient. Confirm the organization’s required SSO authorization for the credential path and check whether the user is targeting the intended repository. Do not ask for passwords, tokens, or secret values in a ticket. Have the user follow the approved credential setup and rotation process, then retry a read operation against the same repository. If authentication now succeeds but access is denied, examine authorization and role. The resolution report should name the failed layer and the evidence that changed it, without exposing credential material.

:::predict A developer can view the repository in a browser but the command line fails to authenticate. Should you increase repository permissions?
Browser authentication and command line authentication are separate. Verify the intended account and credential path without exposing secrets, then check role only after authentication succeeds.
:::

:::warning Common pitfalls
- **Calling every access failure an authentication problem.** A valid identity may lack authorization to the target repository or action.
- **Assuming browser SAML authenticates a Git credential automatically.** Authorize personal tokens and SSH keys for the organization where required.
- **Using account passwords for HTTPS Git.** Use a supported token, GitHub CLI flow, or credential manager.
- **Using a personal token for organization automation by default.** Consider a GitHub App with explicit permissions and installation scope.
- **Assuming `GITHUB_TOKEN` reaches other repositories.** It is limited to the repository that contains the workflow.
- **Sharing secrets in logs or support tickets.** Share credential type and metadata, never the secret value.
:::

:::exam-lens Exam focus
- Distinguish authentication, SAML credential authorization, and resource authorization.
- Match browser, HTTPS, SSH, API, and Actions access to the appropriate credential type.
- Explain when a fine-grained PAT, GitHub App, or built-in workflow token is suitable.
- Diagnose scope and permission errors without granting broader access than needed.
:::

## Summary

- Authentication proves an identity; authorization permits an action on a resource.
- Browser login does not guarantee Git, API, or repository access.
- SAML organizations may require separate authorization of tokens or SSH keys.
- Use fine-grained personal tokens for suitable personal API use and GitHub Apps for integrations.
- The workflow `GITHUB_TOKEN` is limited to its repository and should receive explicit permissions.
- Diagnose the identity, channel, credential, SSO state, resource scope, role, and policy separately.
