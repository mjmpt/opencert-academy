---
id: ghactions-l-026
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-1
lang: en
title: Governing shared workflows across an organization
summary: Set organization policy and repository access so shared automation is reusable within explicit boundaries.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization
  title: Disabling or limiting GitHub Actions for your organization
  checked: '2026-12-13'
  expect:
  - You can enable, disable, and limit GitHub Actions for an organization
  - organization owners can enable, disable, and limit GitHub Actions
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/share-with-your-organization
  title: Sharing actions and workflows with your organization
  checked: '2026-12-13'
  expect:
  - You can share an action or reusable workflow with your organization without publishing the action or workflow
    publicly
  - To grant access to other private repositories in the organization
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
A healthcare software organization keeps deployment workflows in a private platform repository. Product teams need to call the approved workflow, while security requires a narrow list of external actions. One team reports that its call fails even though the workflow file is valid. The platform administrator must distinguish organization policy from the private workflow repository's sharing setting.
:::

## What you need to know

### Organization policy sets the broad boundary

Organization owners can enable, disable, or limit GitHub Actions for an organization. At the organization settings level, administrators can choose whether all repositories may run Actions and what actions or reusable workflows callers may use. A restrictive policy can allow only local components or components in the organization, or permit selected external components. This setting answers which automation is eligible to run across repositories.

The policy applies independently from whether a specific workflow file is accessible. For example, an organization may allow only actions owned by `acme`, yet a workflow in a private repository may still be unavailable to a caller until its repository access policy is configured. Conversely, sharing a private workflow does not override an organization policy that blocks it. Diagnose both layers instead of changing the caller YAML repeatedly.

Organization settings may be constrained by enterprise policy. If a control is unavailable or changes do not take effect, check whether a higher-level enterprise rule governs the organization. The repository-level page also notes that an organization or enterprise policy can override local choices. Administrators should record the level where the effective policy is set and route a requested exception to its owner.

### Private components need an access grant

An action or reusable workflow can live in a private repository and be shared without making that repository public. Its owner opens the repository's Actions settings and sets the Access choice to allow other private repositories in the organization. This is a separate access decision from the organization's allowed-actions policy. The called workflow must also be referenced in a supported way by the caller.

GitHub warns that outside collaborators on caller repositories may indirectly access a shared private repository through workflow runs. They can view logs when those private components are used. GitHub provides a scoped installation token to the runner so it can download the component. The token has read access to that repository and expires automatically after one hour. Therefore, sharing is not equivalent to granting every caller direct browsing rights, but workflow logs and execution still create a meaningful access path.

Before enabling access, identify the caller repositories and their collaborators. Avoid placing confidential values in action output, logs, or error messages. Review what the shared workflow checks out, uploads, and prints. Use a dedicated repository for shared automation when its access boundary differs from application source. Remove access when the workflow is retired or the caller no longer needs it.

### Reusable workflows and actions solve different reuse problems

A reusable workflow packages job-level orchestration. A caller invokes it from a job with `uses`, and the called workflow can define jobs, permissions, and runner selection subject to the workflow rules. A custom action packages step-level behavior. A job calls the action from an individual step. Choose the component whose boundary matches the code being shared. A repository template instead gives teams a starting copy that they can change independently. It does not stay centrally updated like a shared component.

Reusable workflows are files under `.github/workflows` in the called repository. The repository must expose the workflow to the caller under its visibility and access rules. Private repositories need an explicit access policy. The caller's organization must permit use of that component. A template does not invoke another workflow at runtime, and sharing a repository does not make an arbitrary workflow reusable unless its workflow declaration supports calls.

### Narrow policies and maintenance

Allowing only selected actions reduces the set of third-party code that workflows can execute. A policy can allow actions from specified owners or individual repositories, and can impose reference requirements such as full commit SHA pinning. Tightening policy can block previously working workflows, so inventory dependencies and test representative repositories before enforcement. Keep an exception process for a justified dependency and periodically remove entries that no workflow uses.

Reusable workflow access should follow the same least-access principle. Grant access to the intended organization or enterprise boundary, then verify the caller list. Organization-level restrictions and repository-level sharing complement each other. An organization allowlist expresses which components may be used. The called repository's Access setting expresses which other repositories may retrieve its private contents.

| Control | Owner or location | Question it answers |
|---|---|---|
| Organization Actions policy | Organization Settings, Actions, General | Which actions and reusable workflows may run? |
| Private repository Access setting | Called repository Settings, Actions, General | Which repositories may access this private component? |
| Caller workflow reference | Caller workflow file | Which component and ref does this job invoke? |
| Enterprise policy | Enterprise settings | Can the organization or repository narrow or change the inherited rule? |

## How it works in practice

The platform team publishes `.github/workflows/deploy.yml` in a private `acme/automation` repository. A product repository calls it from a job:

```yaml
jobs:
  deploy:
    uses: acme/automation/.github/workflows/deploy.yml@v3
    with:
      environment_name: staging
```

The reference identifies the owner, repository, workflow path, and ref. The called repository must grant access to the relevant private repositories. The organization policy must also allow this reusable workflow. The platform team documents the input contract and maintains the `v3` ref according to its release process.

For a failure, the administrator checks in this order. First, inspect the run message and confirm that Actions is enabled for the caller. Second, inspect the effective organization or enterprise policy for the reusable workflow. Third, inspect the called repository's Actions General settings and Access section. Fourth, verify the workflow path, ref, and call syntax. This sequence separates authorization failures from a malformed reference or workflow error.

An organization owner can inspect Settings, Actions, General, then Policies to see the organization's allowed components. If a company allows only owned actions but needs a vendor action, the owner can add a narrowly scoped exception after review. Enabling all public actions just to fix one missing dependency expands the trust boundary unnecessarily. If enterprise policy overrides the setting, escalate the change to the enterprise policy owner rather than editing each repository.

The platform repository owner then grants access only to the intended organization. Before saving, the owner reviews whether outside collaborators on caller repositories could see logs from runs using the shared component. The maintainers ensure secrets are not echoed and avoid returning sensitive internal paths in output. The team tests from a representative private caller and checks the run logs for the expected source workflow.

When the component is no longer needed, remove its access grant and update callers to a maintained alternative. Then review organization policy entries for stale allowlist rules. Keep a short record of the repository, component path, supported ref, owning team, and review date. This makes later audits and incident response more direct.

:::predict Evidence: organization policy allows only organization-owned actions, one reviewed vendor action is needed, and a private shared action repository must serve only two internal repositories. What should administrators change?
Answer: add a narrowly scoped vendor exception after review and grant the private component access only to the intended organization or repositories under the supported access settings.
:::

:::warning Common pitfalls
- **Changing only the caller file.** A valid `uses` line cannot bypass organization or enterprise policy. Inspect effective settings before editing references.
- **Assuming private means inaccessible to callers.** An access grant enables retrieval, and outside collaborators may see run logs. Review the indirect visibility path.
- **Granting access to a broader boundary than needed.** Share with the intended organization or enterprise and validate the callers.
- **Allowing every public action to solve one blocked dependency.** Use a reviewed, narrow allowlist entry where policy permits it.
- **Confusing a template with a reusable workflow.** Templates create independent copies; reusable workflows are called during a run and remain centrally maintained.
- **Ignoring enterprise overrides.** Organization controls may be constrained above the organization. Find the effective owner before attempting a local exception.
:::

:::exam-lens Exam focus
- Distinguish organization action policy from private component sharing access.
- Identify which repository setting grants private workflow access to other repositories.
- Explain how enterprise policy can constrain organization settings.
- Choose between a reusable workflow, a custom action, and a repository template based on the reuse boundary.
- Account for workflow logs and scoped download access when sharing private automation.
:::

## Summary

- Organization policy controls which actions and reusable workflows may run.
- A private shared component also needs an Access grant in its own repository.
- Enterprise settings can override or constrain organization choices.
- Private workflow sharing creates an indirect path through runners and logs that needs review.
- Templates, reusable workflows, and actions have different runtime and maintenance behavior.
