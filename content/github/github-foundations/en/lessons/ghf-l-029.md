---
id: ghf-l-029
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.4
lang: en
title: Protect repository visibility and important branches
summary: Assess the effects of repository visibility changes and combine review requirements with branch protection
  or rulesets.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories
  checked: '2026-12-13'
  expect:
  - Public repositories are accessible to everyone
  - Private repositories are only accessible
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/managing-repository-settings/setting-repository-visibility
  title: Setting repository visibility
  checked: '2026-12-13'
  expect:
  - public forks
  - automatically unpublished
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets
  title: About rulesets
  checked: '2026-12-13'
  expect:
  - all applicable rules are enforced
  - most restrictive version
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches
  title: About protected branches
  checked: '2026-12-13'
  expect:
  - passing status checks
  - linear commit history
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
A healthcare software team discovers that a repository containing an old test fixture is public, although the fixture was intended for internal use. The repository also accepts direct pushes to its default branch, so reviewers cannot rely on pull request checks. The team must correct access and establish a review path without assuming that one setting repairs both problems.
:::

## What you need to know

### Visibility controls who can view the repository

Repository visibility is a boundary on who can access the repository. Public repositories are available to everyone on the internet. Private repositories are limited to the owner, people explicitly granted access, and certain organization members. Internal visibility is available to repositories owned by an enterprise account on GitHub Enterprise Cloud and makes the repository available within the enterprise under its rules.

Changing visibility deserves impact analysis. Making a private repository public exposes its contents and history to anyone who can visit GitHub. People can fork it, and actions history and logs become public. Push rulesets are disabled when a repository changes from private or internal to public. Stars and watchers are erased by visibility changes. These effects can impact operational history and controls even if the source files themselves are suitable for publication.

Changing a public repository to private does not make existing public forks private. GitHub detaches those forks into a new network. Depending on the plan, features may become unavailable, and a published GitHub Pages site can be unpublished. If a custom domain is attached to that site, DNS should be reviewed before the visibility change to avoid a domain takeover risk. This is why a change request should identify connected services, forks, logs, security settings, and domain ownership.

Visibility is not a substitute for secret handling. If a credential was committed to a public repository, changing the repository to private does not invalidate the credential or remove copies already obtained. Revoke or rotate exposed secrets through the system that issued them, then assess repository history and incident response obligations. GitHub’s visibility control changes who can access the current repository; it cannot reverse prior access.

### Branch protections define merge and push conditions

Branch protection rules can require a pull request, reviews, status checks, code owner review, conversation resolution, signed commits, linear history, or deployment success. They can also restrict pushes, force pushes, and deletion. The selected requirements should address the team’s risk. A small documentation repository may need a different review path than a release branch for a regulated service.

Classic branch protection has a matching rule and only one branch protection rule applies at a time. Patterns can target a named branch or a group of branch names. That single-rule behavior can make exceptions and overlapping patterns hard to reason about. During a review, inspect the matching pattern and verify which branches it actually targets. A rule for `release/*` does not automatically protect `main` unless its pattern also matches.

Rulesets provide a named collection of rules and can target a repository or, on supported plans, multiple repositories in an organization. Multiple rulesets can apply to one branch. Rulesets and branch protection rules can operate together. Applicable requirements are aggregated, and where the same rule is configured differently, the more restrictive version applies. Rulesets also have enforcement statuses, such as active or disabled, so an existing ruleset need not be deleted to stop enforcement temporarily.

This aggregation is useful for organization-wide baselines with repository-specific requirements. It also means reviewers must inspect the full set of applicable rules. Looking at one rule in isolation can miss another rule that adds a review count or status check. Active rulesets are visible to people with read access, which helps developers and auditors understand the controls applied to a branch.

### Visibility and branch controls solve different problems

Repository visibility determines who can reach the repository. Branch controls determine what changes are allowed to land on protected branches. A private repository can still accept unsafe direct pushes from an authorized writer. A public repository can have strong review gates, but its source remains public. Choose each control independently, then check how they interact with plans, forks, Actions, Pages, and organization policy.

## How it works in practice

For the healthcare repository, the owner first identifies whether the test fixture contains regulated data, secrets, or anything else that must be removed. The team preserves evidence according to its incident process, rotates exposed credentials if needed, and reviews forks or published artifacts. Only after the incident response decision does an owner change visibility. The owner checks Pages and custom domain configuration and confirms the desired access list after the change.

Next, an administrator protects the default branch. The settings path is repository **Settings**, then **Branches** under **Code, planning, and automation**. A branch protection rule can require pull requests, a review, and successful CI status checks. The check names should correspond to stable required jobs. If the team has several repositories with the same baseline, an organization ruleset may apply the common requirements, while a repository-level control adds a requirement for a sensitive code path.

```text
Target: main
Require pull request before merging: yes
Required approvals: 2
Require status checks: test, security-scan
Require conversation resolution: yes
Allow force pushes: no
Allow deletions: no

Review before save:
- Do the required check names exist on pull requests?
- Can the right reviewers satisfy the approval rule?
- Do any active rulesets add stricter requirements?
```

The values above are an example policy, not universal defaults. The team should verify what its plan supports and test the rule with a low-risk pull request. It should verify that expected checks appear, a missing check blocks the merge, and a compliant change can merge. For a ruleset, inspect its target, enforcement status, bypass actors, and overlapping rulesets. For branch protection, confirm the matching branch pattern and the one rule that applies.

| Control | Primary purpose | Review before changing |
|---|---|---|
| Public, private, or internal visibility | Set who can access repository content | Forks, Pages, custom domain, Actions logs, feature availability, and data exposure |
| Branch protection rule | Require conditions for pushes or merges to matching branches | Pattern match, status checks, review requirements, bypass behavior, and plan support |
| Repository ruleset | Apply a named set of rules to repository targets | Target selection, enforcement status, bypass list, and other applicable rules |
| Organization ruleset | Apply a baseline across selected repositories | Repository selection and interactions with repository level rules |

:::predict Evidence: a public repository contains an internal test fixture and direct pushes to `main` are allowed; its owner has confirmed the fixture should not be public. Which two separate controls must the team address, and what cannot be repaired by changing visibility alone?
Answer: follow incident handling for the exposed fixture and change repository visibility after impact review, then protect `main` with pull request and required-check rules. Visibility does not revoke a committed credential or erase copies already obtained.
:::

```oca-lab
{
  "id": "ghf-l-029-repository-boundary",
  "type": "branch",
  "title": "Repair repository exposure and review controls",
  "prompt": "Use the synthetic repository evidence to separate audience control from branch change control.",
  "start": "exposure",
  "nodes": {
    "exposure": {
      "prompt": "The public repository contains an internal test fixture. The owner confirms it was not intended for public access. What should happen before and during the visibility correction?",
      "choices": [
        {
          "label": "Switch the repository to private immediately and close the incident because the fixture is no longer visible on the main repository page.",
          "verdict": "avoid",
          "outcome": "Forks, copied data, credentials, and connected services may remain unreviewed.",
          "explain": "Visibility changes need impact analysis and do not reverse prior access."
        },
        {
          "label": "Preserve evidence under the incident process, assess fixture and history exposure, then have an owner change visibility and review forks, logs, Pages, and any affected credentials.",
          "verdict": "best",
          "outcome": "The team handles prior exposure and current audience as separate parts of the incident.",
          "explain": "A visibility change limits future access to the repository but cannot undo prior access or revoke a credential.",
          "next": "branch-control"
        }
      ]
    },
    "branch-control": {
      "prompt": "After the exposure response, `main` still accepts direct pushes and the team wants CI validation before changes merge. Which control fits this second issue?",
      "choices": [
        {
          "label": "Add a branch protection rule or applicable ruleset requiring pull requests, review, and the stable CI checks, then test both blocked and compliant changes.",
          "verdict": "best",
          "outcome": "The default branch gains an explicit review and validation path.",
          "explain": "Branch controls govern changes landing on a branch; repository visibility governs who can access content."
        },
        {
          "label": "Keep the branch open and make the repository private, since private visibility prevents unsafe direct pushes.",
          "verdict": "avoid",
          "outcome": "Authorized writers can still push without the intended review conditions.",
          "explain": "Visibility and branch protection solve different problems."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a private setting as a way to undo public exposure.** Rotate credentials and assess copies, forks, logs, and incident obligations separately.
- **Changing visibility without checking Pages or DNS.** Review the published site and custom domain before making the change.
- **Assuming public forks become private with the source.** Existing public forks remain public and are detached into a new network.
- **Protecting `main` with a pattern that does not match it.** Test the pattern against the exact branch names in use.
- **Inspecting only one of several applicable rulesets.** Evaluate all active rules and branch protection together because requirements aggregate.
- **Requiring a status check that never reports.** Confirm the check name appears on a test pull request before enforcement.
:::

:::exam-lens Exam focus
- Explain public, private, and enterprise internal repository visibility.
- Recognize operational consequences of changing visibility in either direction.
- Select branch requirements such as reviews, checks, linear history, or signed commits for a stated workflow.
- Distinguish the single applicable branch protection rule from layered rulesets.
- Evaluate the combined effect of every rule that targets a protected branch.
:::

## Summary

- Visibility governs who can access repository content and has downstream effects.
- A visibility change does not revoke a leaked credential or privatize public forks.
- Branch protections enforce merge and push conditions on matching branches.
- Multiple rulesets can apply together with branch protection, and the stricter duplicate rule wins.
- Verify patterns, checks, bypasses, Pages, forks, and plan support as part of change review.
