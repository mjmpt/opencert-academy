---
id: ghc-l-2.3b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.3]
lang: en
title: "Code review, Spaces, Spark, custom instructions, and prompt files"
summary: Standardize repository quality with Copilot code review, Spaces, PR summaries, custom instructions, prompt files, and chat slash commands while understanding Spark's lifecycle.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-code-review
    title: "Using GitHub Copilot code review (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot code review", "fix with copilot", "comment"]
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/spaces
    title: "About GitHub Copilot Spaces (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot spaces", "evergreen expert", "copilot free"]
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/custom-instructions
    title: "Custom instructions for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["personal instructions", "repository custom instructions", "organization custom instructions"]
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-files
    title: "Prompt files for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: [".prompt.md", ".github/prompts/", "standalone markdown templates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineering team wants consistent pull request reviews, faster onboarding for new hires reading legacy microservices, and standardized test-generation prompts across VS Code and GitHub.com. Currently, developers paste the same style rules into Copilot Chat every morning, write vague PR descriptions, and ask how Copilot Spaces differs from normal chat or how GitHub Spark fits into prototyping. You need to standardize the team's Copilot workflow using code review, Spaces, PR summaries, custom instructions, prompt files, and Chat commands.
:::

## What you need to know

### Copilot code review and Pull Request summaries

On GitHub.com (and inside supported IDEs), **Copilot code review** analyzes pull request diffs and metadata in under 30 seconds on average, leaving inline comments tagged with **High**, **Medium**, or **Low** severity and clickable suggested fixes. Two exam details stand out:

- **Review state**: By default, Copilot posts a `Comment` review rather than `Approve` or `Request changes`, so it does not satisfy required human approvals unless explicitly configured otherwise. Clicking **Fix with Copilot** on a review comment drafts a pull request comment delegating the fix to Copilot cloud agent (when enabled).
- **Custom review standards**: Copilot code review honors repository custom instructions (unless disabled by personal preference), enabling teams to enforce accessibility, security, or logging checklists automatically on every PR.

For pull request authors, **Copilot pull request summaries** generate an overview directly inside a PR description or comment via the Copilot icon (`Summary`). Because Copilot ignores existing text in the description field when generating a summary, start from a blank description and edit the result before publishing.

### Copilot Spaces and GitHub Spark

- **Copilot Spaces**: Spaces are curated, shareable knowledge containers available to any Copilot license (including Copilot Free). A Space bundles repositories, code files, pull requests, issues, free-text notes/transcripts, images, and uploaded files into grounded context for Copilot Chat. GitHub-based sources inside a Space sync automatically as the repo changes, turning the Space into an evergreen subject-matter assistant for onboarding, incident runbooks, or cross-repo architecture. Organization-owned spaces support role-based sharing (`admin`, `editor`, `viewer`, or `no access`), while personal spaces can stay private, be shared with named users, or be shared publicly (view-only).
- **GitHub Spark**: GitHub Spark was introduced as a natural-language micro-app builder for creating and previewing full-stack web prototypes ("sparks") with managed storage and inference before exporting to a GitHub repository. As of August 2026, GitHub announced the retirement of the standalone Spark experience on `github.com` (disabling new Spark creation on August 4, 2026 and ending dashboard exports on August 31, 2026), shifting natural-language app prototyping directly into GitHub Copilot workflows in VS Code, Copilot CLI, and the GitHub Copilot app. For GH-300, understand Spark's concept (rapid natural-language app prototyping backed by repository export) alongside modern Copilot agent workflows.

### Custom instructions vs prompt files

Teams customize Copilot behavior using two complementary Markdown mechanisms:

- **Custom instructions (always-on context)**: Automatically injected into Copilot interactions within their scope. GitHub supports **Personal instructions** (user preferences on GitHub.com or local CLI), **Repository custom instructions** (`.github/copilot-instructions.md` repo-wide, `.github/instructions/*.instructions.md` with path `applyTo` globs, and `AGENTS.md` for agents), and **Organization custom instructions** (org-wide security/compliance standards). When both repo-wide and matching path-specific instructions exist, both are applied.
- **Prompt files (`.github/prompts/*.prompt.md`)**: Reusable, standalone Markdown templates invoked manually on demand in chat (supported in VS Code, Visual Studio, JetBrains IDEs, and Xcode). Prompt files can accept input variables, declare allowed `tools` (such as `runSubagent`), and standardize repeatable workflows like API security reviews or React form scaffolding.

### Copilot Chat limits, options, feedback, and commands

Copilot Chat is designed for coding, debugging, testing, and repository workflows (not general non-coding topics; English is the primary supported language). Users attach targeted context with **`@` mentions** (files, issues, PRs, repositories, extensions) or `#` variables (`#file`, `#selection`), and accelerate common tasks with **`/` slash commands** such as `/new`, `/clear`, `/delete`, and `/rename` on GitHub.com (or IDE commands such as `/tests`, `/fix`, `/explain`, and `/doc` where supported). When organization policy enables **Opt in to user feedback collection**, users can submit thumbs-up/down ratings on responses, while model selection dropdowns and usage allowances govern credit consumption per request.

| Feature | Trigger / location | Scope / persistence | Best used for |
| --- | --- | --- | --- |
| `.github/copilot-instructions.md` | Automatic | Entire repository | Tech stack, build/test commands, coding conventions |
| `.github/instructions/*.instructions.md` | Automatic by path glob | Matching files in repo | Language-specific or directory-specific rules |
| `.github/prompts/*.prompt.md` | Manual selection in Chat | Single invoked task | Repeatable checklists, test generation, API reviews |
| Copilot Spaces | Open or query Space on GitHub / IDE | Synced cross-repo knowledge container | Onboarding, architecture Q&A, shared team runbooks |
| Copilot code review | Request `Copilot` reviewer on PR | Pull request diff and metadata | Automated severity-labeled review comments and fixes |

## How it works in practice

Standardize repository instructions, path-specific review standards, and a reusable prompt file in `.github/`.

First, create `.github/copilot-instructions.md` for always-on build and style rules:

```markdown
# Project Standards
- Language: TypeScript 5 with strict mode enabled.
- Build and verify changes with `npm run lint && npm test`.
- Never log raw authorization headers, JWTs, or user email addresses.
```

Second, add `.github/instructions/sql-review.instructions.md` so Copilot code review and IDE Chat apply database rules whenever touching SQL or repository layers:

```markdown
---
applyTo: "src/db/**/*.ts"
---
- Enforce parameterized queries on every database call.
- Require explicit query timeouts and transaction rollback handling on multi-step writes.
```

Third, create `.github/prompts/api-security-review.prompt.md` for on-demand security checks:

```markdown
---
mode: ask
---
Review the selected endpoint or #file for:
1. Authentication and authorization enforcement before data access.
2. Input schema validation and safe error responses without stack traces.
3. Rate-limiting or pagination guards on list endpoints.
```

Finally, create an organization-owned **Copilot Space** named `Payments Architecture`, attach the core service repositories plus your incident runbook Markdown notes, and grant `viewer` access to the engineering organization so new hires ask grounded questions against live synced files instead of interrupting senior engineers.

### Give each collaboration surface a clear job

Repository custom instructions are best for stable rules that should apply repeatedly, such as the supported runtime, build command, logging restrictions, and how to add dependencies. Path-specific instruction files can tailor those rules to a subset of files. A prompt file is better for an on-demand checklist such as reviewing an API endpoint or generating a test plan. It should declare the task inputs clearly and avoid embedding sensitive examples. Neither mechanism should be treated as enforcement: branch protections, CI, permissions, and human review remain the controls that determine what can merge.

A Copilot Space can collect selected repositories and notes as a shared context for a topic. For an onboarding Space, choose source repositories and runbooks that the intended audience is allowed to see, then verify that the attached sources are current and that sharing is limited to the intended viewers. The Space can make repeated questions easier to ground in team material, but it does not replace checking a claim in the source file or obtaining approval for a production change.

Review comments and pull request summaries are also inputs to a human workflow. A generated summary should be checked against the actual diff before publication. Review comments should be evaluated for correctness and relevance, including whether they identify a real defect or merely restate a style preference. Authors should keep the final description accurate and reviewers should retain the approval responsibility required by the repository.

Spark is mentioned in this lesson as a product lifecycle topic. When teaching a lifecycle status, use the dates and official announcement already cited in the course source rather than presenting a historical status as current without verification. For routine practice, focus on the durable distinctions covered here: a Space supplies curated context, instructions provide recurring guidance, prompt files provide reusable task templates, and code review or summaries assist a pull request workflow. Keep those roles separate so a convenience feature does not silently become the team's security boundary.

:::predict Evidence: the team repeats the same SQL rules in chat, wants an on-demand endpoint checklist, and asks whether an AI pull request summary can satisfy a required approval. Which tools map to these needs?
Answer: put recurring rules in repository or path-specific custom instructions, use a prompt file for the endpoint checklist, and keep human approval because a generated summary or review comment does not replace it.
:::

:::warning Common pitfalls
- **Putting task-specific prompts into `.github/copilot-instructions.md`**: Packing every one-off template into always-on instructions bloats every chat prompt and dilutes guidance; move on-demand tasks to `.github/prompts/*.prompt.md`.
- **Typing a partial PR description before clicking Copilot Summary**: Copilot ignores existing text in the PR description field during summary generation; start with an empty field or generate first, then add notes.
- **Mixing multiple organizations' private repos into one Space**: Mixing data across different organizations or private/org boundaries in a Space can break chat compatibility in Copilot in the cloud.
- **Assuming Copilot code review blocks merges by default**: Because Copilot posts `Comment` reviews by default, repository branch protections still require human approval rules.
- **Using Copilot Chat for non-coding trivia or unverified facts**: Chat is scoped to coding tasks and subject to non-determinism and model limits.
:::

:::exam-lens Exam focus
- Distinguish **custom instructions** (always-on, automatic: personal, repo-wide `.github/copilot-instructions.md`, path-specific `.github/instructions/*.instructions.md`, `AGENTS.md`, organization) from **prompt files** (`.github/prompts/*.prompt.md`, manually invoked).
- Know how **Copilot code review** works (severity labels, default `Comment` review status, `Fix with Copilot`, custom instruction support) and how **PR summaries** ignore existing description text.
- Understand **Copilot Spaces** (synced multi-source context containers available on all plans including Free, org vs personal sharing roles) and **GitHub Spark** (natural-language app prototyping concept and its transition into Copilot workflows).
- Identify Copilot Chat context mechanisms (`@` mentions, `/` slash commands, model choices, feedback collection).
:::

## Summary

- Copilot code review provides severity-labeled feedback and `Fix with Copilot` suggestions while respecting repository custom instructions.
- Copilot Spaces combine repositories, PRs, issues, docs, and notes into auto-syncing, shareable team context.
- Custom instructions apply automatically across personal, repository, path, and organization scopes, whereas `.prompt.md` files provide reusable on-demand prompt templates.
- Copilot Chat supports `@` context mentions, `/` slash commands, model selection, and optional feedback while remaining bounded by plan limits and coding focus.
