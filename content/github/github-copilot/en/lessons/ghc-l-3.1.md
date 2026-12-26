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
    checked: 2026-12-23
    expect: ["depends on your copilot plan and settings", "retention periods can change"]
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

:::brief Scenario
During a data-protection review at a European healthcare provider, the Data Protection Officer asks three questions before approving GitHub Copilot Business: does GitHub keep proprietary source snippets sent from VS Code to train future foundation models, why do chat threads on GitHub.com stay visible across days when IDE completions do not, and where does Copilot CLI store local session records on developer laptops. You need a clear data-flow and retention map across plans and surfaces.
:::

## What you need to know

### How data moves and is shared across Copilot surfaces

Every Copilot interaction starts with encrypted **HTTPS** transport from the client (IDE extension, Copilot CLI, Copilot app, GitHub.com, or GitHub Mobile) to GitHub-managed Copilot services and hosted LLM endpoints. What happens to prompts, code snippets, and suggestions afterward depends on two axes: **which Copilot plan** you hold and **which surface** you are using.

- **IDE inline code suggestions (Business and Enterprise)**. GitHub does not retain IDE inputs or outputs by default. Its policy describes targeted, time-limited exceptions for investigating confirmed violations or protecting the service.
- **IDE Chat, Copilot app and Copilot CLI (Business and Enterprise)**. The default treatment of service inputs and outputs is separate from local session records and engagement data. Review each kind of storage independently.
- **GitHub.com and Mobile**. Retention and history depend on the surface, plan, settings, and type of data. Check the current [GitHub Copilot Trust Center](https://copilot.github.trust.page/faq) before approving a use case.
- **Personal plans**. Check the plan and the current data settings. GitHub may use interactions from Free, Pro, Pro+, and Max for AI training unless the user opts out. GitHub does not use Copilot Business or Enterprise customer data for model training under its standard policy.

### Local vs cloud session storage

Modern Copilot workflows track **session data** (prompts, responses, tool calls, and file diffs) so developers can resume, fork, rewind, or inspect work across tasks:

- **Local CLI and Copilot app sessions**: Copilot CLI and the GitHub Copilot app write full local session logs under `~/.copilot/session-state/` alongside a local SQLite session store powering session-history queries and `/chronicle`. IDE chat extensions store local conversation history using editor-specific workspace storage. By default, local CLI/app sessions can sync to your GitHub account for personal continuity; syncing does not share sessions with other users.
- **Cloud sessions on GitHub Actions**: Cloud sessions triggered via issue assignment or `@Copilot` PR mentions run in an **ephemeral environment** hosted by GitHub. When the task finishes, the compute environment is destroyed, while the session log remains visible on GitHub.com to users with repository access.
- **Cloud sessions in cloud sandboxes**: Interactive cloud sandbox sessions run in an isolated GitHub-hosted environment that keeps a state snapshot when stopped so you can resume with files intact. Cloud sandbox sessions remain unshared by default.

### Telemetry and user engagement signals

Separate from prompt code retention, Copilot collects limited operational telemetry (whether a suggestion was accepted, edited, or dismissed, latency metrics, and error diagnostics) to measure reliability and adoption. Organization owners control whether users see **Opt in to user feedback collection** prompts on Copilot Business and Enterprise.

| Plan / surface | Prompt & suggestion retention (default) | Used to train foundation models? | Session persistence model |
| --- | --- | --- | --- |
| Business / Enterprise: IDE inline suggestions | No default service retention for inputs and outputs, with limited policy exceptions | No under the standard policy | Verify local editor data separately |
| Business / Enterprise: IDE Chat and local CLI | No default service retention for inputs and outputs, with limited policy exceptions | No under the standard policy | Local storage and optional session features are separate |
| Business / Enterprise: GitHub.com and Mobile | Depends on the feature and current policy | No under the standard policy | Check history in the chosen surface |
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

:::predict A developer’s Business IDE completion is not retained by default under the stated policy, but `~/.copilot/session-state/` contains local CLI records and an Actions-backed cloud session log remains visible to repository readers. Which of these observations contradicts the no-training statement?

**Answer:** None. Model training, service prompt retention, local session storage, and repository-visible cloud session logs are separate data categories. Business and Enterprise data is not used to train foundation models under the standard policy, but that does not mean every session record is absent.
:::

```oca-lab
{
  "id": "ghc-l-3.1-session-retention-review",
  "type": "branch",
  "title": "Separate data training from session storage",
  "prompt": "Classify each supplied record by data category before answering the privacy review.",
  "trademark": "Illustrative GitHub Copilot administration and workflow exercise using synthetic evidence.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A Business user has an IDE completion with no default service retention, a local CLI session file under `~/.copilot/session-state/`, and a GitHub Actions-backed cloud session log visible to repository readers. Which statement should the reviewer make?",
      "choices": [
        {
          "label": "The local and Actions session records prove Business data is used to train foundation models.",
          "verdict": "avoid",
          "outcome": "Session persistence and model training are different data questions, so these records do not establish training use.",
          "explain": "Keep training, service retention, and session records as separate categories."
        },
        {
          "label": "No session record exists because IDE completions are not retained by default.",
          "verdict": "avoid",
          "outcome": "That statement incorrectly applies an IDE completion retention rule to local and cloud session storage.",
          "explain": "Check the surface and record type for each item."
        },
        {
          "label": "The records can exist under the described storage rules while Business and Enterprise data remains outside training under the standard policy.",
          "verdict": "best",
          "outcome": "This conclusion preserves the stated distinction without claiming that all session data is absent.",
          "explain": "The policy statement concerns training; local and cloud session persistence has separate rules.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The DPO asks whether local CLI prompts will appear in the enterprise audit log. What should the rollout guidance say?",
      "choices": [
        {
          "label": "Search the audit log for the prompt text and treat no result as proof that no local file exists.",
          "verdict": "avoid",
          "outcome": "The audit log does not capture local prompts, so a search cannot establish whether workstation session files exist.",
          "explain": "Use the storage location and controls relevant to the surface."
        },
        {
          "label": "Open the session file and paste its contents into the audit ticket.",
          "verdict": "avoid",
          "outcome": "Session content can contain prompts and code; copying it into a ticket creates unnecessary exposure.",
          "explain": "Document the location and applicable controls without reproducing sensitive session content."
        },
        {
          "label": "Do not expect local CLI prompts in that audit log; inspect local session storage separately and apply the stated workstation controls.",
          "verdict": "best",
          "outcome": "This matches the boundary between local session files and enterprise audit events.",
          "explain": "Audit logs, local session state, and cloud session history are distinct records."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Applying an IDE rule to all other surfaces**. Identify the plan, feature, and data category before assigning a retention rule. Check the current policy for web and mobile history.
- **Assuming local `~/.copilot/session-state/` files are visible in the enterprise audit log**: Local CLI and IDE session files stay on the developer's workstation (or personal synced storage) and do not appear in the enterprise audit log.
- **Letting developers work on personal Copilot Free/Pro accounts inside company repos**: Personal accounts do not inherit corporate zero-training guarantees, content exclusions, or policy locks unless replaced by Business or Enterprise seats.
- **Confusing cloud sandbox sessions with GitHub Actions sessions**: Actions-backed cloud sessions are shared with repository collaborators by default, whereas cloud sandbox sessions are unshared by default.
- **Assuming opting into preview features preserves identical GA SLAs**: Preview features may have distinct terms or behavior; evaluate them before enabling org-wide.
:::

:::exam-lens Exam focus
- Compare the default treatment of IDE inputs and outputs, other surfaces, local session state, and engagement data for Business and Enterprise.
- Know that Business and Enterprise prompts and code snippets are **not** used to train GitHub's foundation models, and that Individual subscribers control sharing via personal opt-out settings.
- Distinguish where session data lives (`~/.copilot/session-state/` locally vs ephemeral Actions runners vs resumable cloud sandboxes).
- Understand why corporate governance pairs Business/Enterprise seats with network/firewall controls to block unmanaged personal Copilot plans.
:::

## Summary

- All Copilot traffic travels over HTTPS, while retention and training rules depend on plan tier and surface.
- Business and Enterprise data is not used for model training under GitHub’s standard policy. Verify retention by feature, surface and data category.
- Local CLI/app sessions store records under `~/.copilot/session-state/`, while cloud sessions run in ephemeral Actions environments or resumable isolated sandboxes.
- Moving developers from Individual to Business/Enterprise seats ensures consistent corporate privacy and policy enforcement.
