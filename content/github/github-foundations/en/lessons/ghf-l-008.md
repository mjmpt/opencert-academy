---
id: ghf-l-008
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.1
lang: en
title: Give repository files distinct operational jobs
summary: Use README, LICENSE, CONTRIBUTING, CODEOWNERS, and SECURITY files to explain a project, set expectations, route reviews, and report vulnerabilities.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes
  title: About files and directories in a repository
  checked: '2026-12-13'
  expect:
  - A README is often the first item a visitor will see when visiting your repository
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners
  title: About code owners
  checked: '2026-12-13'
  expect:
  - Code owners are automatically requested for review when someone opens a pull request
- url: https://docs.github.com/en/code-security/getting-started/adding-a-security-policy-to-your-repository
  title: Adding a security policy to your repository
  checked: '2026-12-13'
  expect:
  - You can give instructions for how to report a security vulnerability in your project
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
A software cooperative is preparing a public repository for an internal tool that may later accept outside contributions. New users can find the source code, but they do not know how to install it, what permissions its license grants, where to report vulnerabilities, or which team reviews a change. The maintainer needs a small set of repository files that answer those questions in the place contributors already look.
:::

## What you need to know

### A repository is more than a code folder

A GitHub repository contains files and their revision history. It can also hold collaboration context, including issues and pull requests. A repository’s files are versioned with the project, so a change to contributor guidance can be reviewed and tracked like a code change. The common metadata files each solve a different problem. They are useful together, but one does not replace another.

A README introduces the project and gives readers the practical first steps. It can describe purpose, prerequisites, installation, basic use, support routes, and links to deeper documentation. A README should quickly answer whether the project is relevant and how to get started. It is not a binding license grant, a complete security incident process, or an exhaustive contributor policy.

A LICENSE file communicates the terms under which others may use, modify, and distribute the project. Without a clearly selected license, visitors should not infer permission to reuse copyrighted material merely because the repository is public. The maintainer should select a license appropriate to the project and organization, and include the license text as required by that license. A README sentence such as “feel free to use this” is not a substitute for choosing and publishing the actual terms.

CONTRIBUTING guidance explains how to propose changes. It may cover issue reporting, branch and pull request expectations, tests, coding conventions, documentation, and review. It lowers friction by making the expected process discoverable before a contributor submits work. The guidance should reflect the project’s real workflow. A stale instruction to run a nonexistent test command makes contribution harder and undermines trust.

### Ownership and security have separate purposes

A CODEOWNERS file identifies people or teams responsible for code paths. GitHub can use this information to request reviews from code owners when a pull request changes covered files, subject to repository configuration and branch protection. It is a routing mechanism. It does not itself grant write access, approve a change, or guarantee that a reviewer is available. Keep patterns and team names aligned with actual ownership, and avoid giving a single overloaded team responsibility for every path without an operational reason.

A SECURITY file, commonly named SECURITY.md, tells people how to report a vulnerability. It can direct reporters to a private reporting channel and set expectations for responsible disclosure. A public issue is often an unsuitable place to disclose an unpatched vulnerability because the details may expose users before a fix is ready. A security policy should give a working route and be maintained when the response team or process changes. It does not prove that the project is secure, replace secure development, or promise a response time unless the maintainers can meet it.

| File | Primary reader question | What it does not replace |
|---|---|---|
| README | What is this project and how do I start? | License terms or detailed security reporting policy |
| LICENSE | What reuse permissions and conditions apply? | Installation instructions or contributor workflow |
| CONTRIBUTING | How should I propose and validate a change? | Access control or an automatic approval |
| CODEOWNERS | Who should review changes to these paths? | Repository roles or branch protection |
| SECURITY | How can I report a vulnerability responsibly? | Security testing or incident response capability |

These files can link to one another. The README can link to the license, contribution guide, and security policy. A contributing guide can explain that CODEOWNERS are automatically requested, while noting that required approval is configured separately. Links should use paths that work from the repository root and should be checked when files move.

## How it works in practice

The cooperative creates a review checklist for the repository’s first release. The README states that the tool collects service health checks, names supported platforms, and gives a safe local setup path. It links to the deployment guide rather than duplicating every operational detail. The LICENSE file contains the selected license text after the organization confirms it has authority to publish that choice. CONTRIBUTING explains how to open an issue, create a branch, run formatting and tests, and submit a pull request.

The team owns `src/api/`, while the platform team owns `deploy/`. A CODEOWNERS file can express those paths and teams, for example:

```text
/src/api/       @cooperative/api-maintainers
/deploy/        @cooperative/platform
```

The exact team slugs must exist and be visible to the repository. The administrator checks that the repository’s review settings require the intended approval if that is a policy goal. Merely adding CODEOWNERS does not turn every requested review into a required approval. The team then adds SECURITY.md with a private reporting route that it monitors. Before publishing, maintainers test every link and confirm that the security contact does not expose a personal or abandoned mailbox.

This setup gives different readers a useful first action. A user reads the README. A developer seeking reuse reads LICENSE. A contributor follows CONTRIBUTING. A reviewer understands ownership from CODEOWNERS. A security researcher uses SECURITY. It also provides an audit trail: changes to these files appear in ordinary commits and can be reviewed during a pull request.

### Keep guidance truthful

Review the files during ownership changes, major releases, and process changes. For example, when a repository moves to a monorepo, old CODEOWNERS patterns can silently stop matching intended paths. When a project changes test tooling, update the contribution command. If the response channel changes, update SECURITY.md before removing the old route. Each file should describe a process that someone can actually follow today.

:::predict A contributor needs build instructions, the project’s review process and a private reporting channel for a suspected vulnerability. Where should they look first for each?
Start with the README for setup, CONTRIBUTING for the contribution process and SECURITY for the reporting route. Follow the project’s stated disclosure procedure before sharing sensitive details.
:::

```oca-lab
{
  "id": "ghf-008-review",
  "type": "branch",
  "title": "Route a documentation change",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The setup guide works, but new contributors cannot find instructions for proposing changes. Where should the team put the process?",
      "choices": [
        {
          "label": "Append the process to LICENSE.",
          "verdict": "avoid",
          "outcome": "The instructions are hidden among legal terms.",
          "explain": "License terms and contribution procedures answer different questions."
        },
        {
          "label": "Describe it in CONTRIBUTING and link to it from the README.",
          "verdict": "best",
          "outcome": "Contributors can find the process from the project overview.",
          "explain": "The overview directs readers to the detailed contribution instructions.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The documentation team wants review requests routed by file path. Which file should the maintainer inspect?",
      "choices": [
        {
          "label": "Check CODEOWNERS for a matching path and the intended team.",
          "verdict": "best",
          "outcome": "The maintainer can verify the review routing rule.",
          "explain": "Ownership patterns associate files with reviewers. Required approval depends on the applicable repository rules."
        },
        {
          "label": "List the reviewers only in the setup example.",
          "verdict": "avoid",
          "outcome": "The names are visible but no path rule exists.",
          "explain": "A prose example does not configure review routing."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating public visibility as a license.** Publish an explicit license when reuse is intended.
- **Putting all setup detail in the README.** Keep the introduction useful and link to maintained technical guides.
- **Assuming CODEOWNERS enforces approval by itself.** Configure repository review protections for required approvals.
- **Publishing a security policy with no monitored route.** Verify that the private reporting channel reaches an accountable team.
- **Copying contribution instructions from another project.** Validate commands and expectations against this repository’s real workflow.
:::

:::exam-lens Exam focus
- Distinguish the audience and purpose of README, LICENSE, CONTRIBUTING, CODEOWNERS, and SECURITY.
- Recognize that CODEOWNERS routes review requests while repository settings control required approvals.
- Identify why public visibility does not grant reuse rights without license terms.
- Match vulnerability reporting guidance to SECURITY.md rather than a general contribution process.
:::

## Summary

- Repository metadata files answer different user, legal, contributor, ownership, and security questions.
- Keep each file concise, accurate, and linked from the README where helpful.
- CODEOWNERS supports review routing; it does not grant access or enforce approval alone.
- SECURITY.md should provide a usable private vulnerability reporting route.
