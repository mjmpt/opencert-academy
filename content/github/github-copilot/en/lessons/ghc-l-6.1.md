---
id: ghc-l-6.1
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-6.1]
lang: en
title: "Managing privacy settings, content exclusions, and editor configuration"
summary: Configure GitHub Copilot privacy policies, content exclusions, and IDE editor settings across personal and organization accounts.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
    title: "Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot settings", "suggestions matching public code", "organization or enterprise"]
  - url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
    title: "Excluding content from GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["content exclusion", "fnmatch", "organization settings"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
    title: "Configuring GitHub Copilot in your environment (GitHub Docs)"
    checked: 2026-12-18
    expect: ["configure advanced settings", "disable completions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineering team mixes individual contributors who used Copilot Free on side projects with enterprise developers receiving Copilot Business seats from the company organization. Security wants a single documented baseline showing which privacy settings live in personal GitHub accounts versus organization policies, how to exclude sensitive directories from Copilot across repositories, and which local IDE editor settings developers can safely tune without weakening compliance.
:::

## What you need to know

### Privacy settings: individual accounts vs Business and Enterprise

Where privacy settings are managed depends on how a developer receives Copilot access:

- **Individual plans (Free, Student, Pro, Pro+, Max)**: Subscribers manage preferences under their GitHub profile (**Profile picture > Copilot settings**). They choose whether to allow or block suggestions matching public code, whether to enable or disable Copilot cloud agent in personal repositories, and whether GitHub may use prompts and suggestions for model improvement (opt-out available in personal settings).
- **Organization-assigned seats (Copilot Business and Copilot Enterprise)**: Once an organization assigns a Copilot seat to a user, **personal settings for policy-controlled features are overridden and locked** by organization or enterprise policies. For example, a developer assigned a seat through an Enterprise Cloud organization cannot override **Suggestions matching public code** from their personal account page. In addition, Business and Enterprise seats never use prompts or completions to train GitHub's foundation models, and admins separately control **Opt in to user feedback collection** and **Opt in to preview features**.

### Configuring content exclusions at repository and organization scope

Content exclusion prevents Copilot from reading or suggesting completions inside sensitive files and directories (Copilot Business and Enterprise only):

- **Organization-wide exclusions**: Configured by organization owners under **Organization Settings > Copilot > Content exclusion**. Every user holding a seat from that organization inherits those rules across repositories they work in, and repository administrators see them as read-only gray boxes.
- **Repository-level exclusions**: Configured by repository administrators under **Repository Settings > Copilot > Content exclusion** (only on organization-owned repositories with Copilot enabled). Rules affect any Copilot user working in that repository.
- **Pattern syntax**: Rules use case-insensitive `fnmatch` path matching (one quoted path per line, with `#` for comments), such as `"/secrets/**"`, `"*.env"`, or `"credentials.*"`.

### Editor settings that govern local behavior

Even under strict enterprise policies, developers configure local IDE ergonomics without weakening privacy boundaries:

- **Per-language enablement**: Disable inline completions for specific file types (such as `markdown`, `plaintext`, or `dotenv`) via the IDE status bar icon or editor settings (`github.copilot.enable` in VS Code; **Settings > Tools > GitHub Copilot** in JetBrains).
- **Inline suggestion display and keybindings**: Adjust how ghost text appears, toggle Next Edit Suggestions, or rebind accept/dismiss shortcuts (`Tab`, `Esc`, partial word/line accept).
- **Proxy and custom certificate settings**: On corporate networks using TLS-inspecting proxies, developers or managed-settings deployments configure HTTP proxy URLs and CA certificates in the IDE so encrypted Copilot connections remain verified rather than disabling certificate checks.

| Setting / control | Configured by | Scope | Locked by Business/Enterprise org? |
| --- | --- | --- | --- |
| Public code matching (`Allow` / `Block`) | Individual or Org/Enterprise admin | User or org-wide | Yes; org/enterprise overrides personal |
| Telemetry / model training opt-out | Individual subscriber | Personal account | Not needed; Business/Enterprise excludes training |
| Feedback & preview feature opt-in | Org or Enterprise owner | Org or enterprise users | Controlled solely by admins |
| Content exclusions (`fnmatch` paths) | Repo admin or Org owner | Org-owned repo or org seat holders | Org rules locked; repo admins can add stricter rules |
| Per-language completion toggle & shortcuts | Developer in IDE | Local editor | Local ergonomics (unless IDE surface disabled by policy) |

## How it works in practice

Implement a clean privacy and editor baseline for a new organization repository.

First, on GitHub.com, configure organization-level privacy defaults under **Organization Settings > Copilot > Policies**:

1. Set **Suggestions matching public code** to **Blocked**.
2. Leave **Opt in to user feedback collection** disabled if internal security policy prohibits sharing prompt/response samples.
3. Under **Organization Settings > Copilot > Content exclusion**, exclude common secret and compliance patterns across all repositories:

```yaml
# Organization-wide Copilot content exclusions
- "*.pem"
- "*.key"
- "*.p12"
- "**/.env*"
- "/compliance/pii-schemas/**"
```

Second, add repository-specific exclusions in **Repository Settings > Copilot > Content exclusion** for paths unique to one service (for example, `"/config/billing-keys.json"`). Notice that inherited organization patterns appear automatically in read-only gray boxes above the repository box.

Third, distribute a recommended `.vscode/settings.json` snippet (or enterprise managed settings) for IDE ergonomics without weakening security:

```json
{
  "github.copilot.enable": {
    "*": true,
    "plaintext": false,
    "markdown": true,
    "scminput": false
  },
  "github.copilot.editor.enableAutoCompletions": true
}
```

Confirm with one developer account that personal Copilot settings on GitHub.com show public-code filtering locked by the organization and that opening `.env.production` inside VS Code shows the diagonal slash across the Copilot status bar icon. Also confirm that developers running Copilot in JetBrains IDEs or Visual Studio apply the matching per-language completion preferences and proxy CA certificates so no team falls back to insecure SSL bypass flags. Recording this baseline configuration in your onboarding checklist prevents individual seat-holders from drifting away from organizational privacy standards when setting up new workstations or switching editors.

### Worked diagnostic: distinguish policy from editor preference

Use scope to diagnose an unexpected result. A team member reports that *.env is listed in an organization content exclusion, but another developer can request suggestions in a Markdown file. This does not show that the exclusion failed: the pattern targets environment files, not Markdown, and local per-language settings control whether inline completions appear for that file type. Confirm the exact path, the rule that should match it, seat and repository context, and editor status indicator before changing policy.

Treat privacy controls and ergonomic controls as separate review items. An organization exclusion is an inherited boundary for the covered seat and repository context. A local language toggle changes whether an editor displays completions for that language. A user preference must not be used to claim sensitive paths are excluded, and a matching exclusion should not be weakened before its owner confirms scope. Check settings and the status tooltip, then test with a harmless path that should and should not match.

When onboarding a second editor, compare effective behavior rather than assuming a settings snippet has identical support in every product. Record which policy is centrally controlled, which preference is local, and how the developer verifies each one. Include the sample path, expected match, and observed status indicator. This makes a later policy change reviewable without copying sensitive source into a support ticket.

:::predict Evidence: organization policy excludes *.env; a developer sees completions in README.md with no exclusion slash, and inline completions are disabled only for Markdown locally. Is the organization exclusion demonstrably broken?
No. README.md does not match the *.env rule, and the Markdown toggle is a separate local preference. Verify the policy against an in-scope environment file and inspect the local language setting independently before concluding either control failed.
:::

:::warning Common pitfalls
- **Assuming a developer's personal GitHub opt-out governs their work laptop**: If the developer signs into a personal Copilot Free/Pro account instead of an org seat, corporate content exclusions and org policies do not apply.
- **Disabling TLS certificate verification in IDE proxy settings**: Setting `http.proxyStrictSSL: false` to bypass a corporate proxy error weakens transport security; install the corporate root CA certificate properly instead.
- **Expecting repository content exclusions to protect personal repositories**: Repo-level content exclusion only exists on organization-owned repositories.
- **Writing case-sensitive exclusions expecting `*.ENV` to remain unexcluded**: `fnmatch` content exclusion patterns in GitHub Copilot are case-insensitive.
- **Turning off Copilot globally in the IDE just to stop noisy Markdown completions**: Use per-language settings (`"plaintext": false`, `"markdown": false`) rather than disabling code languages globally.
:::

:::exam-lens Exam focus
- Distinguish privacy controls managed by **individual subscribers** from policies enforced and locked by **Copilot Business** and **Copilot Enterprise** organizations.
- Know where **content exclusions** are configured (org settings vs org-owned repo settings), that they use case-insensitive `fnmatch` patterns, and how org rules inherit read-only into repositories.
- Recognize safe IDE **editor settings** (per-language completion toggles, shortcut bindings, Next Edit Suggestions, proxy/CA settings).
- Understand why seat assignment cancels personal plans and enforces organizational privacy posture.
:::

## Summary

- Individual subscribers control public-code filtering and training opt-outs personally, whereas Business and Enterprise seats inherit locked organization/enterprise policies and exclude training by default.
- Content exclusions use case-insensitive `fnmatch` patterns at the organization or organization-owned repository level.
- Developers customize local IDE settings (per-language toggles, shortcuts, display preferences, proxy configuration) without overriding organizational safeguards.
- Combining corporate seats, content exclusions, and verified proxy certificates maintains both developer productivity and privacy compliance.
