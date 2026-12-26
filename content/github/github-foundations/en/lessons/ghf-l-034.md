---
id: ghf-l-034
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.4
lang: en
title: GitHub Marketplace as a controlled extension point
summary: Marketplace helps teams discover GitHub extensions.
origin: ai-draft
sources:
- url: https://docs.github.com/en/apps/github-marketplace/github-marketplace-overview/about-github-marketplace-for-apps
  title: About GitHub Marketplace for apps
  checked: '2026-12-13'
  expect:
  - GitHub Marketplace connects you to developers who want to extend and improve their GitHub workflows
- url: https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-github-marketplace-for-your-organizations
  title: Installing a GitHub App from GitHub Marketplace for your organizations
  checked: '2026-12-13'
  expect:
  - During the installation process, GitHub will tell you which permissions the GitHub App requested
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
A software operations team wants a code scanning integration from GitHub Marketplace. The security lead asks which repositories it can reach and who approves the installation. The team must understand Marketplace as a way to discover tools and the installation flow as an access decision.
:::

## What you need to know

### Marketplace purpose

GitHub Marketplace is a catalog where developers can discover extensions for GitHub workflows. Its app listings include GitHub Apps and OAuth apps, while Actions are reusable automation components. A Marketplace listing helps a team find a tool and review its description, publisher, and setup details. It does not certify that the tool is appropriate for every organization. The buyer remains responsible for evaluating the publisher, requested access, data handling, support, and fit with policy. A listing is a discovery and distribution channel, not a substitute for technical review.

### Apps and Actions

A GitHub App integrates with GitHub through an installation on an account or organization. Installation grants the app the permissions shown during setup and can limit repository access. An OAuth app follows an authorization model that lets it act on behalf of a user within the granted scopes. A GitHub Action is code used in workflow automation, often referenced from a workflow file. These products can all extend work on GitHub, but their setup, identity, and permissions differ. A team looking for a workflow step may evaluate an Action; a service that reacts to repository events may be a GitHub App.

### Marketplace does not replace governance

Organization policy determines who can install or approve tools. A person who can browse a listing may lack permission to install it. For an organization installation, the installer selects an account, reviews pricing and terms if applicable, chooses all or selected repositories where offered, and inspects requested permissions. An app may request organization permissions as well as repository permissions. Review the full permission set and intended use before approval. Grant access to only the repositories needed for the use case when the installation flow supports that choice.

### Operational review

Treat an integration as a dependency with an owner. Identify what events it receives, what data it can read, what writes it can perform, and how its access is removed. Check whether the vendor documents retention and incident handling. Establish a renewal or periodic review date for paid plans and permissions. If the integration is no longer needed, uninstall it and verify any associated credentials or webhooks are retired. Marketplace discovery makes comparison easier, but it does not operate the organization’s change process.

### Fit and limits

Marketplace is useful when a team wants to find a maintained extension with a documented GitHub integration path. It can reduce the work required to discover tools, compare setup options, and manage some purchases. It does not guarantee security, compatibility, uptime, or vendor support. Features can change and plans can differ. The relevant decision is whether the tool’s function and requested access match a documented need. Prefer a narrowly scoped integration and a named service owner over broad installation for convenience.

## How it works in practice

A security engineer is asked to install a code review app for a pilot. The request names three repositories, but the installation screen offers access to all repositories or a selected subset. The engineer records the business owner, then compares the app’s requested read and write permissions with the pilot task. If the app only needs to report findings, a write permission unrelated to reporting requires an explanation before approval.

The operator opens the listing, reads the publisher and setup details, chooses the organization account, and reviews the requested permissions. The operator selects only the pilot repositories where that option is available. The team then records the installation owner and review date. After the pilot, the owner checks whether the integration remains necessary and removes access if the test ends. This flow turns Marketplace discovery into a controlled installation decision.

| Need | Suitable GitHub feature | Relationship to source |
|---|---|---|
| Find an extension | Marketplace listing | Discovery and setup channel |
| Automate a workflow step | GitHub Action | Referenced by workflow configuration |
| Integrate an external service | GitHub App | Installed with reviewed permissions |

### Marketplace as procurement context

Marketplace can also place purchasing and setup in a recognizable workflow. A listing may offer a free plan or paid plan, and a purchase may be associated with an account. A team should identify whether a proposed installation creates a recurring dependency or financial commitment. The technical owner and budget owner may be different people. Record both responsibilities before a pilot becomes a production integration. The catalog is useful for comparing available extensions, but it does not determine the organization’s procurement threshold or approval chain.

A reviewer should also distinguish the listing owner from the organization that installs the app. The publisher maintains the product. The installing organization chooses its account context, repository scope, and granted access. If the vendor changes its product or permission requirements, the organization needs a way to reevaluate the decision. A short inventory entry can include the listing, installation owner, repositories, approved purpose, and date reviewed. That makes future removal or scope changes easier to plan.

### A permission review example

Suppose a pull request assistant asks to read code and write pull request comments. Those permissions might align with inline review feedback. If it also requests access to organization members or repository administration, the reviewer should ask what product function requires those capabilities. The answer should be specific and documented. If the explanation does not match the requested permission, pause and seek a narrower configuration or an alternative tool. A user’s enthusiasm for a feature is not evidence that broad access is necessary.

Some integrations request access to all repositories because that makes setup simpler. Convenience needs to be weighed against exposure. A selected-repository installation can reduce the blast radius if an app is misconfigured or compromised. Start with a pilot repository, verify expected behavior, and expand only after the owner has evidence that additional access is required. This is a general administrative control, not a claim that every app supports every scope option.

### Account context matters

A personal installation is not interchangeable with an organization installation. The installation target determines which account’s repositories and settings are in scope. For an organization, a person may need suitable organization authority to install the app. Billing and approval policies may also differ from personal use. Verify the account selector before completing setup. A correct app installed in the wrong account can still create an access or billing problem.

For an OAuth app, the authorization step grants the app the ability to act on behalf of the user within requested scopes. An app may be installed without authorization, and it may be authorized without being installed. Keep the distinction clear when investigating an integration request. Ask which resources the integration needs and whether it is operating as an installation or as a user. This prevents a team from treating every Marketplace setup screen as the same permission model.

:::predict Evidence: a proposed pull request assistant needs to read code and write review comments, but its listing also requests organization member and repository administration access with no stated product need. The pilot covers three repositories. What is the sound installation decision?
Answer: pause to verify the publisher and request a specific justification or narrower permission configuration, then scope an approved installation to the three pilot repositories if supported. Do not equate Marketplace presence with a security certification.
:::

:::warning Common pitfalls
- **Assuming a listing guarantees safety.** Review publisher and permissions before installation.
- **Granting every repository by default.** Scope access to the task where possible.
- **Confusing install with user authorization.** Review each access step separately.
- **Leaving an integration ownerless.** Assign a team and review date.
:::

:::exam-lens Exam focus
- Identify Marketplace as a catalog for GitHub Apps and Actions.
- Distinguish app installation from authorization.
- Assess repository scope and requested permissions.
:::

## Summary

- Marketplace helps teams discover GitHub extensions.
- Listings do not replace security and policy review.
- Installation scope and permissions should match the task.
- Assign an owner to review ongoing access.
