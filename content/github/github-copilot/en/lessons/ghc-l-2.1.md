---
id: ghc-l-2.1
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.1]
lang: en
title: "Enabling GitHub Copilot in the IDE and triggering suggestions"
summary: Install and enable GitHub Copilot across supported IDEs and trigger inline completions, Next Edit Suggestions, chat modes, integrated CLI, and agent mode.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-in-ides
    title: "GitHub Copilot in IDEs (GitHub Docs)"
    checked: 2026-12-18
    expect: ["code suggestions", "agent mode", "jetbrains"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/chat-in-ide
    title: "Asking GitHub Copilot questions in your IDE (GitHub Docs)"
    checked: 2026-12-18
    expect: ["ask mode", "agent mode", "plan mode"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
    title: "Configuring GitHub Copilot in your environment (GitHub Docs)"
    checked: 2026-12-18
    expect: ["enable or disable github copilot", "status icon"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise platform team supports developers split across Visual Studio Code, IntelliJ IDEA, Visual Studio, and Xcode. After assigning Copilot Business seats, helpdesk tickets arrive: one developer wants to turn off completions only for Markdown files, another does not see the `Agent` option in the chat mode selector, and a third wants to know when to use inline ghost text versus chat versus integrated CLI. You need a clean onboarding guide covering IDE enablement, settings, and every trigger surface.
:::

## What you need to know

### Supported IDEs and enabling GitHub Copilot

GitHub Copilot integrates into major desktop editors through official extensions or plugins, including Visual Studio Code, Visual Studio, JetBrains IDEs (such as IntelliJ IDEA, PyCharm, WebStorm, GoLand, Rider, and Android Studio), Eclipse, Xcode, and Neovim. Feature depth differs across editors as documented in the GitHub Copilot feature matrix: VS Code and Visual Studio support the broadest set of capabilities, while Neovim focuses on code completion.

Enabling Copilot in an IDE requires four prerequisites:

1. An active Copilot entitlement: either Copilot Free (subject to monthly completion and credit limits), Copilot Student, an individual paid plan (Pro, Pro+, Max), or a seat assigned by a Copilot Business or Copilot Enterprise organization.
2. A supported, up-to-date IDE version. Older IDE extensions can fail to communicate with Copilot backend endpoints.
3. The official GitHub Copilot extension or plugin installed from the IDE marketplace.
4. OAuth authentication to GitHub.com (or your enterprise GHE.com subdomain for Enterprise Managed Users) inside the editor, provided organization policies allow that IDE.

Once signed in, the Copilot status icon in the editor's bottom status bar shows live state. Clicking the status icon lets you toggle completions globally or disable completions solely for the current file's language (for example, turning off autocomplete in `markdown` or `plaintext` while keeping Python and TypeScript enabled). In JetBrains IDEs, advanced preferences live under **Settings > Tools > GitHub Copilot**; in VS Code, settings live under the `github.copilot.*` and `chat.*` namespaces.

### Triggering Copilot across IDE surfaces

Developers interact with Copilot in the IDE through five distinct trigger mechanisms, each suited to a different scope of work.

- **Inline code suggestions (ghost text)**: As you type code or natural-language comments (`// find all images without alternate text`), Copilot displays grayed-out completions at the cursor. Press `Tab` to accept the entire suggestion, accept word-by-word or line-by-line via editor shortcuts, dismiss with `Esc`, or cycle alternatives when available.
- **Next Edit Suggestions (NES)**: Rather than predicting only text at your cursor, Copilot predicts both *where* your next edit belongs in the file and *what* that edit should be (insertions, modifications, or deletions), letting you jump through follow-up edits such as updating callers after changing a function signature.
- **Copilot Chat (Ask mode and Inline Chat)**: Open the dedicated Chat panel to ask questions about open files and workspace architecture, or open Inline Chat directly at a selected block to refactor or explain code in place. In the chat mode selector, **Ask mode** answers questions and suggests code without modifying files automatically.
- **Plan mode and Agent mode**: Switching the mode selector to **Plan mode** instructs Copilot to inspect the codebase with read-only tools and draft a structured implementation plan before touching files. Switching to **Agent mode** lets Copilot autonomously decide which files to read and edit, stream multi-file changes, run terminal commands (pending your approval unless configured otherwise), and iterate until tests pass. If **Agent** is missing from the dropdown, an organization or enterprise administrator has disabled that policy or the IDE version needs an update.
- **Integrated terminal and Copilot CLI**: Within the IDE's integrated terminal, developers can launch `copilot` directly for terminal-native agent workflows alongside the editor, tests, and debugger.

| IDE trigger surface | How you trigger it | Best suited for | Who applies changes |
| --- | --- | --- | --- |
| Inline suggestions | Type code or natural-language comments; press `Tab` | Single lines, boilerplate, repetitive patterns, quick TDD | Developer accepts or ignores immediately |
| Next Edit Suggestions | Accept predicted edit location and diff | Propagating signature or type edits across a file | Developer steps through and accepts edits |
| Inline Chat | Select code and invoke inline chat shortcut | Targeted refactor, docstring, or fix on one block | Developer reviews inline diff |
| Chat View (Ask / Plan) | Open Chat sidebar; select `Ask` or `Plan` | Codebase Q&A, architecture trade-offs, pre-edit plans | Developer copies snippets or approves plan |
| Agent mode | Select `Agent` in chat dropdown | Multi-step tasks requiring edits and terminal runs | Copilot edits; developer reviews and approves commands |
| Integrated Copilot CLI | Run `copilot` in IDE terminal | Script generation, shell troubleshooting, Git/PR tasks | Copilot CLI prompts for directory and tool trust |

## How it works in practice

Follow this step-by-step setup and trigger verification flow when onboarding a developer in Visual Studio Code or a JetBrains IDE.

First, install the extension and sign in:

```sh
# Install the GitHub Copilot Chat extension in VS Code from the command line
code --install-extension GitHub.copilot-chat
```

In JetBrains IDEs, open **Settings > Plugins**, search for **GitHub Copilot**, install the plugin, restart the IDE, and complete the browser OAuth flow from the bottom-right Copilot status icon.

Second, customize per-language enablement in VS Code `settings.json` so prose files stay distraction-free while code files keep inline suggestions active:

```json
{
  "github.copilot.enable": {
    "*": true,
    "markdown": false,
    "plaintext": false,
    "yaml": true
  },
  "github.copilot.nextEditSuggestions.enabled": true
}
```

Third, verify all trigger paths on a small module:

1. **Inline completion**: Open a source file, type a descriptive comment above an empty function (`// Parse ISO-8601 timestamps and return UTC epoch seconds`), pause briefly, and press `Tab` when ghost text appears.
2. **Inline chat and Ask mode**: Highlight a function, open Inline Chat to ask for explicit error handling, or open the Chat view in **Ask** mode and reference `#file` to ask how callers invoke it.
3. **Agent mode**: Switch the chat mode dropdown to **Agent**, ask Copilot to add input validation and run the project test suite, confirm each proposed terminal command before it executes, and inspect the streamed file diffs before keeping them.
4. **Integrated terminal CLI**: Open the IDE terminal and run `copilot` to confirm terminal access works under the same subscription.

If `Agent` does not appear in the mode dropdown, inspect both the IDE extension version and your organization's **Copilot Policies** page on GitHub.com before troubleshooting local settings.

:::predict Evidence: one developer wants suggestions disabled only in Markdown, while another cannot see Agent mode after signing in. Which checks distinguish the two issues?
Answer: disable completions for the Markdown language rather than globally; for Agent mode, verify the IDE and extension version and ask the administrator to check the organization policy.
:::

```oca-lab
{
  "id": "ghc-l-2.1-ide-onboarding",
  "type": "branch",
  "title": "Resolve two IDE onboarding reports",
  "prompt": "Use the synthetic developer reports to choose the narrow setting and the correct escalation.",
  "start": "language",
  "nodes": {
    "language": {
      "prompt": "A developer wants inline suggestions in TypeScript but not Markdown. Which setting scope matches the request?",
      "choices": [
        {
          "label": "Turn off Copilot globally from the status icon.",
          "verdict": "avoid",
          "outcome": "Suggestions stop in TypeScript too.",
          "explain": "Global disable is broader than the user requested."
        },
        {
          "label": "Disable Copilot completions for the Markdown language while leaving other language settings enabled.",
          "verdict": "best",
          "outcome": "Markdown is quiet while TypeScript suggestions remain available.",
          "explain": "A per-language control matches the requested scope.",
          "next": "agent"
        },
        {
          "label": "Uninstall the extension and reinstall it for every language.",
          "verdict": "avoid",
          "outcome": "The targeted preference is not configured.",
          "explain": "Use the language-specific enablement control."
        }
      ]
    },
    "agent": {
      "prompt": "A second developer is signed in, but Agent is absent from the chat mode selector. What should helpdesk check before changing unrelated settings?",
      "choices": [
        {
          "label": "Assume authentication failed and ask for the developer’s access token.",
          "verdict": "avoid",
          "outcome": "Sensitive credentials are requested without evidence.",
          "explain": "The developer is already signed in; inspect client support and policy instead."
        },
        {
          "label": "Check that the IDE and Copilot extension are current, then ask the administrator to verify the organization policy.",
          "verdict": "best",
          "outcome": "The client and policy causes are checked directly.",
          "explain": "A hidden mode can reflect a client version or administrator policy."
        },
        {
          "label": "Enable all terminal tools so the Agent option appears.",
          "verdict": "avoid",
          "outcome": "A broad permission change does not establish why the mode is missing.",
          "explain": "Tool permission and mode availability are distinct controls."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Running an outdated IDE or Copilot extension**: Older extension releases lose compatibility with Copilot endpoints and lack newer surfaces such as Agent mode or Next Edit Suggestions.
- **Disabling Copilot globally instead of per language**: Clicking **Disable Completions** globally turns off suggestions everywhere when you only wanted to silence Markdown or plain-text notes.
- **Using Agent mode for trivial one-line edits**: Agent mode orchestrates multi-step tool calls and consumes AI credits faster than inline completions; use inline ghost text or Ask mode for small localized edits.
- **Confusing missing Agent mode with a local bug**: Organization and enterprise policies can hide Agent mode or MCP tools even when the extension is installed and signed in.
- **Ignoring enterprise GHE.com authentication differences**: Developers using Enterprise Managed Users on `*.ghe.com` must configure the enterprise host endpoint before signing in rather than authenticating to personal `github.com`.
:::

:::exam-lens Exam focus
- Know the supported IDEs (VS Code, Visual Studio, JetBrains IDEs, Eclipse, Xcode, Neovim) and recognize that feature availability varies by editor.
- Distinguish how to toggle Copilot globally versus for a specific language using the status icon or IDE settings.
- Match each IDE trigger surface (inline suggestions, Next Edit Suggestions, Ask mode, Plan mode, Agent mode, integrated CLI) to the right task scope.
- Identify why `Agent` mode might be absent from the IDE chat dropdown (administrator policy restriction or outdated client).
:::

## Summary

- GitHub Copilot runs in VS Code, Visual Studio, JetBrains IDEs, Eclipse, Xcode, and Neovim, authenticated to a personal or enterprise account.
- Status bar controls and editor configuration allow toggling completions globally or per language.
- Developers choose among inline suggestions, Next Edit Suggestions, Ask mode, Plan mode, Agent mode, and integrated terminal CLI based on task complexity.
- Feature availability depends on both the IDE matrix and organization or enterprise policies.
