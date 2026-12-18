---
id: ghc-l-3.1
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-3.1]
lang: en
title: "Data handling, flow, and sharing across Copilot plans"
summary: Trace how GitHub Copilot transmits, stores, and retains prompts, code context, and session history across individual, Business, and Enterprise plans.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/4-github-copilot-data
    title: "GitHub Copilot data (Microsoft Learn)"
    checked: 2026-12-18
    expect: ["does not retain any prompts", "28 days", "copilot business and copilot enterprise"]
  - url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/session-data
    title: "About GitHub Copilot session data (GitHub Docs)"
    checked: 2026-12-18
    expect: ["session-state", "ephemeral environment", "cloud sessions"]
  - url: https://docs.github.com/en/copilot/get-started/plans
    title: "Plans for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot free", "copilot business", "copilot enterprise"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During a data-protection review at a European healthcare provider, the Data Protection Officer asks three questions before approving GitHub Copilot Business: does GitHub keep proprietary source snippets sent from VS Code to train future foundation models, why do chat threads on GitHub.com stay visible across days when IDE completions do not, and where does Copilot CLI store local session records on developer laptops. You need a clear data-flow and retention map across plans and surfaces.

## What you need to know

### How data moves and is shared across Copilot surfaces

Every Copilot interaction starts with encrypted **HTTPS** transport from the client (IDE extension, Copilot CLI, Copilot app, GitHub.com, or GitHub Mobile) to GitHub-managed Copilot services and hosted LLM endpoints. What happens to prompts, code snippets, and suggestions afterward depends on two axes: **which Copilot plan** you hold and **which surface** you are using.

- **IDE inline code suggestions**: Across Copilot Business and Copilot Enterprise (and when Individual subscribers opt out of telemetry/training sharing), prompts and code context used to generate inline completions are **discarded immediately** once the suggestion is returned. They are **never used to train GitHub's foundation models**.
- **IDE Copilot Chat and Copilot CLI (Business and Enterprise)**: By default under Copilot Business and Copilot Enterprise, GitHub **does not retain** prompts or responses on its servers once the completion is delivered.
- **Copilot in GitHub.com and GitHub Mobile**: Because web and mobile chat conversations persist across devices and sessions, GitHub retains prompts and suggestions for **up to 28 days** by default under Copilot Business and Copilot Enterprise (subject to enterprise and trust-center policies).
- **Individual plans (Free, Student, Pro, Pro+, Max)**: Individual subscribers can opt out in personal GitHub Copilot settings from sharing prompts and snippets with GitHub for model improvement. Once an individual user joins a Copilot Business or Copilot Enterprise organization, their individual subscription is cancelled and organizational data-handling protections govern their seat automatically.

### Local vs cloud session storage

Modern Copilot workflows track **session data** (prompts, responses, tool calls, and file diffs) so developers can resume, fork, rewind, or inspect work across tasks:

- **Local CLI and Copilot app sessions**: Copilot CLI and the GitHub Copilot app write full local session logs under `~/.copilot/session-state/` alongside a local SQLite session store powering session-history queries and `/chronicle`. IDE chat extensions store local conversation history using editor-specific workspace storage. By default, local CLI/app sessions can sync to your GitHub account for personal continuity; syncing does not share sessions with other users.
- **Cloud sessions on GitHub Actions**: Cloud sessions triggered via issue assignment or `@Copilot` PR mentions run in an **ephemeral environment** hosted by GitHub. When the task finishes, the compute environment is destroyed, while the session log remains visible on GitHub.com to users with repository access.
- **Cloud sessions in cloud sandboxes**: Interactive cloud sandbox sessions run in an isolated GitHub-hosted environment that keeps a state snapshot when stopped so you can resume with files intact. Cloud sandbox sessions remain unshared by default.

### Telemetry and user engagement signals

Separate from prompt code retention, Copilot collects limited operational telemetry (whether a suggestion was accepted, edited, or dismissed, latency metrics, and error diagnostics) to measure reliability and adoption. Organization owners control whether users see **Opt in to user feedback collection** prompts on Copilot Business and Enterprise.

| Plan / surface | Prompt & suggestion retention (default) | Used to train foundation models? | Session persistence model |
| --- | --- | --- | --- |
| Business / Enterprise: IDE inline suggestions | Discarded immediately after response | No | None on server; ephemeral in memory |
| Business / Enterprise: IDE Chat & local CLI | Not retained by GitHub by default | No | Local storage (`~/.copilot/session-state/` for CLI/app) |
| Business / Enterprise: GitHub.com & Mobile | Retained up to `28` days by default | No | Cloud session history or sandbox snapshot |
| Cloud agent on GitHub Actions | Session log kept on repo PR/session view | No | Ephemeral runner destroyed after run; shared with repo readers |
| Individual (Free / Pro / Pro+ / Max) | Subject to personal privacy settings | Configurable via personal opt-out | Local IDE/CLI plus personal account settings |

## How it works in practice

Verify and configure data-sharing and session-storage posture across both organization settings and developer workstations before rollout.

First, verify organizational data controls on GitHub.com:

1. Open **Enterprise > AI controls** or **Organization Settings > Copilot > Policies**.
2. Confirm all developers use seats provisioned under **Copilot Business** or **Copilot Enterprise** (and block personal Copilot endpoints at the corporate proxy/firewall if policy forbids personal accounts on managed laptops).
3. Leave **Opt in to user feedback collection** disabled if compliance prohibits sending explicit thumbs-up/down conversation samples, and keep **Editor preview features** disabled in regulated teams.

Second, inspect local session storage and CLI configuration on a Linux or macOS developer workstation:

```sh
# Inspect local Copilot CLI session-state directory and permissions
ls -la ~/.copilot/session-state/

# Verify which Copilot CLI configuration keys are set
copilot config
```

Third, check endpoint separation on corporate networks. Because Copilot separates endpoints by SKU, network administrators can inspect the Copilot allowlist reference and ensure corporate firewalls route traffic only for enterprise-governed seats rather than personal accounts.

## Common pitfalls

- **Assuming IDE inline completions are stored for 28 days**: Inline suggestions are discarded after returning the suggestion; the 28-day default retention window applies to Copilot in GitHub.com and GitHub Mobile chat history on Business/Enterprise.
- **Assuming local `~/.copilot/session-state/` files are visible in the enterprise audit log**: Local CLI and IDE session files stay on the developer's workstation (or personal synced storage) and do not appear in the enterprise audit log.
- **Letting developers work on personal Copilot Free/Pro accounts inside company repos**: Personal accounts do not inherit corporate zero-training guarantees, content exclusions, or policy locks unless replaced by Business or Enterprise seats.
- **Confusing cloud sandbox sessions with GitHub Actions sessions**: Actions-backed cloud sessions are shared with repository collaborators by default, whereas cloud sandbox sessions are unshared by default.
- **Assuming opting into preview features preserves identical GA SLAs**: Preview features may have distinct terms or behavior; evaluate them before enabling org-wide.

## Exam focus

- Compare data retention across surfaces on **Copilot Business** and **Copilot Enterprise**: IDE suggestions discarded immediately, IDE Chat and CLI not retained by default, GitHub.com and Mobile retained up to **28 days** by default.
- Know that Business and Enterprise prompts and code snippets are **not** used to train GitHub's foundation models, and that Individual subscribers control sharing via personal opt-out settings.
- Distinguish where session data lives (`~/.copilot/session-state/` locally vs ephemeral Actions runners vs resumable cloud sandboxes).
- Understand why corporate governance pairs Business/Enterprise seats with network/firewall controls to block unmanaged personal Copilot plans.

## Summary

- All Copilot traffic travels over HTTPS, while retention and training rules depend on plan tier and surface.
- Under Business and Enterprise, IDE completions are discarded immediately, IDE/CLI chat is not retained by GitHub by default, and web/mobile chat retains up to 28 days by default without training foundation models.
- Local CLI/app sessions store records under `~/.copilot/session-state/`, while cloud sessions run in ephemeral Actions environments or resumable isolated sandboxes.
- Moving developers from Individual to Business/Enterprise seats ensures consistent corporate privacy and policy enforcement.
