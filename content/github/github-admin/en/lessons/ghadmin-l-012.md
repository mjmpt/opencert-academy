---
id: ghadmin-l-012
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-2.3
lang: en
title: Set repeatable standards for developer work
summary: Set repeatable standards for developer work. Learn the administration decisions through a concrete enterprise
  scenario.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-github/github-flow
  title: GitHub flow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - GitHub flow is a lightweight, branch-based workflow
- url: https://docs.github.com/en/pull-requests/concepts/writing-code-for-a-project
  title: Writing code for a project
  checked: '2026-12-13'
  expect:
  - branches, forks, commits, and pull requests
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
A financial services platform team has grown from four engineers to six product squads. Pull requests vary widely: some go directly to the default branch, review expectations are unclear, and releases cannot be traced consistently to approved changes. The administrator must recommend a practical process standard without imposing one tool-specific workflow on every repository.
:::

## What you need to know

### Standardize outcomes and minimum controls
A developer process standard describes how a change moves from an idea to reviewed, tested, and releasable code. It should make work traceable and reduce avoidable risk. The standard does not need to prescribe every editor command. Define the minimum outcomes: work is isolated, changes are committed with useful context, proposals are reviewed, required checks report status, and releases can be connected to the change that produced them.

Branches provide a contained space for work. A branch lets a contributor make changes without changing the default branch until ready. For repositories where a contributor lacks write access, a fork can provide an isolated copy. Commits create reviewable checkpoints. A pull request proposes changes and provides a place to discuss them. These concepts support a shared workflow, but the exact branching model depends on delivery needs. A team shipping continuously may use short-lived branches; a product with scheduled releases may also maintain release branches. The standard should specify branch protections and merge conditions appropriate to the repository’s risk.

### Make review meaningful
A pull request should state the problem, intended behavior, risk, and validation performed. Reviewers need enough context to assess the change. Require review from appropriate owners for sensitive areas, and require automated checks where they provide dependable evidence. A green check does not prove correctness, and a reviewer approval does not replace tests. The two controls answer different questions.

For a small documentation correction, one reviewer and a link check may be proportionate. A change to authentication or payment handling may need code-owner review, broader tests, and an explicit security assessment. The process should avoid both extremes: no meaningful review and a universal set of heavyweight checks that teams learn to bypass. Repositories can have stricter rules where data sensitivity or service impact warrants them.

### Connect source changes to releases
A release standard should define how a team identifies the source revision, validates the artifact, communicates deployment, and records rollback or recovery steps. Tags, release notes, build results, and deployment records can connect a shipped version to its source. State which branch or tag is deployable and who may authorize a production release. Automate repeatable checks, but retain a human approval where the organization’s risk model requires one.

Developer standards also need ownership and exceptions. Name who maintains the template and how teams request a temporary exception. Exceptions should have an owner, reason, expiry or review date, and compensating control. Without an expiry, exceptions become undocumented permanent policy. Measure whether the standard helps: review delay, failed builds, repeated production defects, or untraceable releases can reveal gaps. Avoid metrics that reward superficial activity, such as raw commit counts.

## How it works in practice

The platform team publishes a repository baseline with a default branch, branch naming guidance, pull request template, required status checks, and review ownership for sensitive paths. A repository administrator applies branch protection or rulesets consistent with the baseline. Teams document any release branch or emergency hotfix path they need. The baseline requires the release record to identify the source commit and validation result.

A pull request template might prompt authors for the minimum information:

```markdown
## Change

What problem does this solve?

## Risk

What could break, and who is affected?

## Validation

Which checks ran? Link results where available.

## Operations

Does deployment need a sequence, notice, or rollback step?
```

For an ordinary change, the author creates a branch, commits related work, opens a pull request, responds to review, and merges only after the required checks pass. The release workflow then builds from the approved revision and records the version. An emergency fix can use a documented expedited path, but it still needs an incident record, post-change review, and normal controls restored afterward.

The administrator should test the baseline on representative repositories before broad rollout. Check a service repository, a library, and a documentation-only repository. Confirm that required checks actually run and that nominated reviewers are available. If a required check is renamed or removed, the repository should not remain in a confusing state where merges are blocked indefinitely. Publish an owner and escalation path for policy failures. Train maintainers to distinguish a deliberate exception from a disabled control.

### Decision comparison

| Process element | Minimum standard | Why it helps |
|---|---|---|
| Work isolation | Use a branch or fork appropriate to write access | Keeps unfinished work away from the default branch |
| Change record | Use related commits with clear context | Makes review and later diagnosis easier |
| Proposal | Open a pull request with purpose, risk, and validation | Gives reviewers a focused decision point |
| Review | Require the right owners for the change area | Routes sensitive changes to accountable reviewers |
| Validation | Require relevant automated checks and inspect their result | Catches repeatable defects before merge |
| Release traceability | Record source revision, artifact, and deployment result | Connects production behavior to approved source |

A standard is successful when teams can follow it during normal work and understand the exception route during urgent work. Keep shared requirements small and explicit. Use repository-level configuration for additional controls where a project has higher risk or unusual release needs. Review the standard after significant incidents, platform changes, or recurring delays.

### Evidence review: a blocked pull request

During a quarterly review, a service team says the new repository baseline is preventing routine fixes. The administrator examines three recent pull requests. One has an approval but a required status check is still pending. One has all checks complete but no review from the owner of a sensitive path. A documentation only change merged successfully under the same baseline. The team’s claim that “the rules are broken” is therefore too broad. The records show two different unmet conditions and one successful case.

The first explanation is that the baseline is working as configured and the code change simply has not produced the required check result. The second is that a check was renamed or removed, leaving a required check that can never report. The third is that review ownership is misconfigured or unavailable. The admin compares the check names in repository settings with the checks actually reported on the pull request, then checks the sensitive path’s owner assignment and current reviewer availability. The successful documentation pull request is useful evidence that the baseline is not blocking every change, but it does not prove that the service repository’s checks are healthy.

The team resolves the first pull request by waiting for the real check result and investigating its run if it fails. For the second, the repository administrator confirms whether the configured requirement matches a check that still exists before changing protection. For the missing review, the owner path is corrected or an authorized reviewer is assigned. No one disables every requirement to restore throughput. The exception route remains documented for a genuine emergency, with an incident record and follow up review.

The standard is adjusted only after the evidence identifies a repeatable defect. The platform team records the repository, expected check, observed state, responsible owner, and change made. This turns the complaint into actionable maintenance data. A useful standard must be strict enough to preserve review and validation while remaining operable when checks or teams change. The administrator measures blocked time and failed checks, then uses those records to improve the baseline rather than judging it by raw merge speed.

:::predict ghadmin-l-012-predict Which evidence should the administrator compare first to decide whether the first pull request is blocked by a broken required check or is still waiting for a real result?
Compare the required check name in repository protection with the check names and status actually reported on that pull request. A matching check that is pending or failed is different from a required name that never reports. Do not remove the requirement until that distinction is established.
:::

:::warning Common pitfalls
- Requiring identical checks for every repository. Scale controls to the risk and purpose of the code.
- Treating approval as proof that tests passed. Review and automated validation provide separate evidence.
- Allowing direct default-branch updates to become the routine path. Require a reviewed proposal except through a documented emergency process.
- Using vague pull request descriptions. Ask for problem, risk, validation, and operational impact.
- Leaving emergency exceptions open-ended. Record an owner, reason, expiry, and follow-up review.
- Measuring productivity by commit volume. Track outcomes such as review health and release traceability instead.
:::

:::exam-lens Exam focus
- Recommend a workflow that isolates changes and proposes them through pull requests.
- Match review ownership and required checks to the change risk.
- Explain the distinct purposes of reviewer approval and automated validation.
- Connect releases to an identifiable source revision and deployment record.
- Define a controlled exception process and maintain ownership of the standard.
:::

## Summary

- Branches and forks provide a place to develop without immediately changing the default branch.
- Commits and pull requests make changes reviewable and discussable.
- Review requirements and automated checks should fit the repository’s risk.
- Release records should identify the approved source and validation evidence.
- Exceptions need an owner and follow-up date so they do not become invisible policy.
