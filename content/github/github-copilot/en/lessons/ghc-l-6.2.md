---
id: ghc-l-6.2
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-6.2]
lang: en
title: "Configuring suggestions matching public code filtering"
summary: Enable and configure GitHub Copilot public code matching filters across personal and organization policies and inspect public code reference logs when allowed.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
    title: "Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)"
    checked: 2026-12-18
    expect: ["150 characters", "block", "allow"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/copilot-for-common-tasks/find-matching-code
    title: "Finding public code that matches GitHub Copilot suggestions (GitHub Docs)"
    checked: 2026-12-18
    expect: ["[public code references]", "license type", "log file"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An open-source compliance lead discovers a snippet of `fizzbuzz.js` in a pull request that matches a GPL-3.0 public repository on GitHub. She asks how GitHub Copilot checks completions against public code, why the snippet appeared in a developer's JetBrains IDE when another team thought matching code was blocked, and how engineers can inspect exact repository URLs and license types when matching code is permitted. You need to configure public code filtering properly and show how to audit `[Public Code References]`.
:::

## What you need to know

### How suggestions matching public code filtering works

During outbound post-processing, GitHub Copilot can compare candidate code suggestions against a massive index of publicly available code on GitHub:

- **Comparison window (~150 characters)**: In most Copilot products, the duplication detector checks the generated code suggestion together with its surrounding code covering roughly **150 characters** against public repositories on GitHub.
- **Two policy modes (`Block` vs `Allow`)**:
  - **`Block` (Disabled for matching public code)**: When a match or near match is detected, the suggestion is **discarded/not shown** to the user. This is the recommended setting for proprietary commercial codebases and a required mitigation for commercial IP indemnification.
  - **`Allow` (Enabled for matching public code)**: Matching suggestions are shown to the developer. In supported IDEs, Copilot records **code references** listing matching public repository URLs and detected open-source licenses (such as `MIT`, `GPL-3.0`, or `NOASSERTION` when no license file is detected).
- **Short idiomatic snippets**: Very short snippets below the ~150-character comparison threshold or ubiquitous trivial expressions are not treated as substantial matches, preventing false positives on basic syntax like `for (let i = 0; i < n; i++)`.

### Where the policy is configured and precedence rules

- **Individual subscribers**: Configured under **Profile picture > Copilot settings > Suggestions matching public code** (`Allow` or `Block`). Note that changes apply across surfaces where the user signs in, unless overridden by an organization.
- **Organization and Enterprise accounts**: Configured under **Enterprise > AI controls** or **Organization Settings > Copilot > Policies > Suggestions matching public code**. If an enterprise locks the setting, organization owners cannot change it, and any user assigned a seat by an organization has their personal account setting overridden and locked to the organization's choice.
- **Products that do not support `Block` mode**: If a specific Copilot surface or client does not support `Block` mode, Copilot falls back to displaying/logging public code references where code referencing is supported (check the Copilot Feature Matrix: VS Code, Visual Studio, JetBrains IDEs, and Eclipse support code referencing, whereas Xcode and Neovim do not).

### Inspecting `[Public Code References]` in IDE logs

When `Suggestions matching public code` is set to `Allow` (or when using a supported surface without `Block` enforcement), accepting a suggestion that matches public code writes a **`[Public Code References]`** entry to the IDE log:

- In **JetBrains IDEs**: Open **Help > Show Log in Finder/Explorer** (for example `idea.log`) and search for `[Public Code References]`.
- In **Visual Studio Code**: Open the **GitHub Copilot** output panel or **GitHub Copilot Log** and look for `[Public Code References]` entries (and clickable reference links in chat/code referencing UI).

Each log entry records:
1. Timestamp when you accepted the suggestion.
2. Target file path, line number, and column number.
3. A numbered list of matching public GitHub URLs with permanent commit SHAs and the repository's SPDX license label (for example `[GPL-3.0]` or `[NOASSERTION]`).

| Mode / scenario | Behavior on ~150-char public match | Developer visibility | Best suited for |
| --- | --- | --- | --- |
| `Block` (org/enterprise or personal) | Suggestion is suppressed before rendering | No match shown; clean original/shorter completions only | Commercial proprietary development and compliance |
| `Allow` in supported IDE (VS Code, JetBrains, VS, Eclipse) | Suggestion renders; references logged on acceptance | `[Public Code References]` shows URL, commit SHA, and license | Open-source exploration or teams auditing license compatibility |
| Unsupported `Block` surface | Falls back to reference display where supported | Check Copilot Feature Matrix for code referencing support | Teams standardizing on supported full-feature IDEs |

## How it works in practice

Verify and lock public code filtering across an enterprise or organization, and practice auditing `[Public Code References]` in a test sandbox where `Allow` is intentionally permitted.

First, to **block** matching public code across an organization on GitHub.com:

1. Navigate to **Organizations > Your Organization > Settings > Copilot > Policies** (or **Enterprise > AI controls** to lock across all orgs).
2. Locate **Suggestions matching public code**.
3. Select **Disabled** (or **Blocked** depending on the UI control) and confirm **Save**.
4. Verify in a member's personal **Copilot settings** that the dropdown now displays as inherited/disabled by the organization.

Second, in an open-source research organization that sets **Suggestions matching public code** to **Allowed**, inspect the IDE log after accepting a classic algorithm completion (such as `fizzBuzz`):

```text
2026-12-18 09:22:12,045 [5581906] INFO - #copilot - [Public Code References] Text found matching public code in file:///Users/dev/repos/sample/fizzbuzz.js [Ln 1, Col 10] near fizzBuzz() ...:
1) [NOASSERTION] https://github.com/example-org/todos/blob/ae427a721c7784da64a619ba17f60637fe1cc819/Loops/fizzbuzz/fizzbuzz.js
2) [GPL-3.0] https://github.com/example-dev/algocasts/blob/34b423517486f908ca167b390d3b8bd05653829f/exercises/fizzbuzz/index.js
```

Reading that log entry lets the engineer immediately see that match #2 carries a `[GPL-3.0]` copyleft license and match #1 has `[NOASSERTION]` (all rights reserved by default when no license file exists), prompting the developer to rewrite the logic cleanly or replace it before opening a pull request.

### Worked diagnostic: route a public-code reference through review

A Public Code References log is evidence to inspect, not an automatic legal conclusion. In the supplied example, an accepted suggestion is associated with two repository URLs: one labeled GPL-3.0 and one NOASSERTION. Preserve the timestamp, file location, commit references, and license labels in the review record so the team can identify the exact accepted block. Do not describe NOASSERTION as permission to copy; the lesson says the detector did not identify a standard license file.

If organization policy is Block, verify the effective organization or enterprise setting and the developer's seat assignment before deciding that a matching suggestion should have appeared. If the sandbox intentionally uses Allow, inspect references before merge and route license compatibility to established review. A short common expression below the stated comparison window may not produce a reference, so absence of a log entry is not proof every line is unique. The filter and its references are one control, not a complete provenance analysis.

When a match is material, pause the proposed block, compare the team's requirement with implementation options, and ask an authorized reviewer to decide whether to rewrite, replace, or proceed under an applicable license. Keep that decision tied to exact code and policy state. Do not paste matched repository code into a new prompt asking Copilot to reproduce it; that would defeat the review purpose and conflict with prompting safeguards.

:::predict Evidence: in an Allow sandbox, an accepted suggestion's log names one GPL-3.0 repository and a second NOASSERTION repository at the recorded file location. Can the developer treat the second reference as free to copy and merge without review?
No. NOASSERTION means no standard license was identified, not that copying is permitted. Preserve both references, pause the block, and use the team's license-compatibility review to decide whether to rewrite, replace, or proceed under applicable terms.
:::

```oca-lab
{
  "id": "ghc-6-2-public-reference-review",
  "type": "branch",
  "title": "Review public-code references before merge",
  "prompt": "Synthetic case: in an Allow sandbox, a suggestion accepted into src/fizzbuzz.js has a Public Code References log with two repository URLs, one marked GPL-3.0 and one NOASSERTION. A developer proposes merging because the second label looks unrestricted. Choose the evidence response, then the follow-up.",
  "trademark": "Illustrative GitHub Copilot workflow exercise using synthetic team evidence.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "What should the reviewer do with the two recorded references?",
      "choices": [
        {
          "label": "Treat NOASSERTION as public-domain permission and merge.",
          "verdict": "avoid",
          "outcome": "The label does not establish permission, and the GPL-3.0 reference also needs review.",
          "explain": "Do not infer a grant from missing identification."
        },
        {
          "label": "Delete the log and ask Copilot to reproduce the same implementation.",
          "verdict": "avoid",
          "outcome": "That discards provenance and conflicts with prompting safeguards.",
          "explain": "Do not use a new prompt to evade review."
        },
        {
          "label": "Preserve exact log details and pause the block for license-compatibility review.",
          "verdict": "best",
          "outcome": "The location and labels let the team route the exact material for review.",
          "explain": "Keep provenance evidence with the change.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The review is underway. Which next action fits the evidence?",
      "choices": [
        {
          "label": "Assume the filter performed complete license analysis.",
          "verdict": "avoid",
          "outcome": "The filter and references are safeguards, not a full provenance decision.",
          "explain": "Check policy and compatibility separately."
        },
        {
          "label": "Assume no log means future lines are unique.",
          "verdict": "avoid",
          "outcome": "Short common snippets may not trigger a reference.",
          "explain": "Treat the log as evidence with stated limits."
        },
        {
          "label": "Ask an authorized reviewer whether to rewrite, replace, or proceed under applicable terms.",
          "verdict": "best",
          "outcome": "This leaves the decision with the established license review process.",
          "explain": "Tie the decision to exact code and policy state."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming `Allow` mode leaves zero trace of open-source license matches**: Even when `Allow` is chosen, supported IDEs log `[Public Code References]` with exact repository URLs and license tags so teams can audit matches.
- **Expecting a 20-character one-liner to trigger the ~150-character filter**: Short boilerplate statements below the comparison window are not blocked, because basic language syntax is universal.
- **Trying to change the public-code setting in personal GitHub settings while using an org seat**: Org and enterprise policies override and lock personal preferences.
- **Using an unsupported editor like Neovim and assuming code referencing logs exist**: Per the Copilot Feature Matrix, code referencing is supported in VS Code, Visual Studio, JetBrains IDEs, and Eclipse, not Xcode or Neovim.
- **Treating `[NOASSERTION]` as "public domain / free to copy"**: `[NOASSERTION]` simply means GitHub's license detector could not identify a standard license file, which legally defaults to all rights reserved unless verified otherwise.
:::

:::exam-lens Exam focus
- Know the **~150-character** comparison window used by Copilot's public code matching filter during outbound post-processing.
- Contrast **`Block`** (suppresses matching or near-matching suggestions before display; required for commercial IP protection) with **`Allow`** (displays suggestions and generates **`[Public Code References]`** with repo URLs and license identifiers).
- Recall how personal settings are overridden by organization/enterprise policies when a user holds an org-assigned seat.
- Recognize `[NOASSERTION]` vs explicit SPDX licenses (such as `[GPL-3.0]`) in IDE reference logs.
:::

## Summary

- GitHub Copilot's public code filter checks suggestions and ~150 characters of surrounding code against public GitHub repositories.
- Setting the policy to `Block` discards matches and near matches before display and satisfies a key safeguard for commercial IP protection.
- Setting the policy to `Allow` (or using a surface without `Block` mode) lets developers inspect `[Public Code References]` logs showing matching URLs and license types.
- Organization and enterprise policies override individual subscriber preferences for all org-assigned seats.
