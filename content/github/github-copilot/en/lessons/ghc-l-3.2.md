---
id: ghc-l-3.2
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-3.2]
lang: en
title: "Code suggestion lifecycle from trigger to editor delivery"
summary: Visualize the end-to-end lifecycle of a GitHub Copilot suggestion from keystroke trigger and context assembly through model routing, filtering, rendering, and telemetry.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/3-github-copilot-user-prompt-process-flow
    title: "GitHub Copilot user prompt process flow (Microsoft Learn)"
    checked: 2026-12-18
    expect: ["suggestion delivery", "feedback loop", "outbound flow"]
  - url: https://docs.github.com/en/copilot/concepts/models/overview
    title: "Models in GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot fusion", "auto model selection", "low latency"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/copilot-for-common-tasks/get-ide-code-suggestions
    title: "Getting code suggestions in your IDE with GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["grayed text", "tab", "inline suggestions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A senior developer notices that inline completions sometimes pause for half a second, occasionally disappear mid-typing, and behave differently when asking a complex architecture question in Chat versus completing a boilerplate loop. She asks how a single keystroke turns into ghost text on screen, how Copilot decides which model handles a request, and what telemetry loops back when she accepts or edits a suggestion. You need to walk through the complete code suggestion lifecycle.
:::

## What you need to know

### End-to-end lifecycle of an inline code suggestion

Visualizing the code suggestion lifecycle shows how client responsiveness, safety filters, and model routing interact in milliseconds:

1. **Trigger and debounce in the client**: As you type code, pause on a new line, or write a descriptive comment, the IDE extension waits through a brief debounce interval so it does not fire a network request on every single keystroke. If the active file matches a **content exclusion** rule or has completions disabled for that language, the lifecycle stops immediately on the client without transmitting code.
2. **Local context extraction**: The extension collects the active file's prefix and suffix around the cursor (for FIM), file name/language, relevant symbols or snippets from neighboring open tabs (skipping excluded files), and any applicable custom instructions or Next Edit Suggestions state.
3. **Encrypted HTTPS transport**: The request travels over TLS/HTTPS to GitHub's Copilot proxy endpoint (`copilot-proxy.githubusercontent.com` for completions or `api.githubcopilot.com` for chat/agent endpoints).
4. **Proxy verification and inbound safety filtering**: The proxy verifies your license entitlement, organization policies (such as allowed models and public-code policy), blocks prompt-manipulation attempts, and applies inbound toxicity and personal-data checks.
5. **Model routing and inference**: Copilot selects the execution model based on the surface, your plan, administrator policies, and user selection:
   - Inline completions prioritize **low-latency** completion models so ghost text feels instantaneous.
   - Chat and agents support explicit model selection (such as reasoning or coding-specialized models), **Auto model selection** (which chooses an appropriate allowed model automatically), or **Copilot Fusion** (a runtime model router and orchestrator that picks models and execution patterns for a task).
   - **Utility models** also run automatically in the background for helper tasks such as summarization or routing, while **base and LTS models** give Business and Enterprise teams extended model stability.
6. **Outbound post-processing**: Before returning tokens, the safety layer strips harmful text, checks for common security flaws (such as XSS or SQL injection), and runs the ~150-character public-code matching filter when blocking is enabled.
7. **Client rendering and developer action**: The IDE renders the surviving completion as grayed-out **ghost text** (or a Next Edit Suggestion jump marker). The developer presses `Tab` to accept all, accepts word-by-word/line-by-line, edits the accepted snippet, or keeps typing to dismiss it.
8. The client can send engagement telemetry. GitHub does not train models on Business or Enterprise data under its standard policy. Check the surface-specific retention rules separately.

### How Chat and Agent lifecycles extend the loop

Unlike single-turn inline completions, **Copilot Chat** and **Agent mode** execute a multi-turn or iterative lifecycle. In Chat, conversation history, `@` mentions, `#file` variables, and workspace index results enter the prompt builder alongside the user's message. In Agent mode or Copilot CLI, the lifecycle becomes a loop: the model can return a **tool call** (read file, search codebase, run tests, call an MCP server) instead of a final answer; after the user or allowlist approves execution, the tool output re-enters the context window and triggers another inference pass until the task finishes.

| Lifecycle phase | Inline suggestion | Chat (Ask mode) | Agent mode / CLI |
| --- | --- | --- | --- |
| Trigger | Keystroke pause or comment | Explicit message submit | High-level goal submit |
| Latency target | Sub-second low-latency model | Interactive streaming tokens | Multi-step iterative execution |
| Context sources | Prefix/suffix (FIM), open tabs, file type | Thread history, `@`/`#` refs, instructions | Repo search, tool outputs, MCP, instructions |
| Iteration loop | Single-pass (re-triggers on next edit) | Multi-turn user-driven follow-ups | Autonomous tool-call and test-fix loop |
| Input and output retention | Business and Enterprise IDE inputs and outputs are not retained by default | Check current policy for the selected surface | Session storage and model training are separate |

## How it works in practice

Trace a concrete lifecycle event when a developer writes a Go helper in VS Code and inspects what happens if a completion disappears or fails to show.

```go
package retry

import "time"

// RetryWithBackoff retries fn up to maxAttempts with exponential backoff starting at baseDelay.
func RetryWithBackoff(maxAttempts int, baseDelay time.Duration, fn func() error) error {
	// cursor pauses here
}
```

Follow the lifecycle checkpoints if you want to verify behavior or diagnose latency:

1. **Client check**: Confirm the bottom status bar icon is active (no diagonal content-exclusion slash and no per-language disablement for `go`).
2. **Trigger & context**: On pause inside `RetryWithBackoff`, VS Code sends the function signature, comment, `package retry`, and `import "time"` over HTTPS to `copilot-proxy.githubusercontent.com`.
3. **Model & filter pass**: The low-latency completion model generates the `for attempt := 0; attempt < maxAttempts; attempt++` loop; outbound checks confirm no XSS/SQLi or blocked ~150-char public-code match.
4. **Ghost text & partial accept**: Ghost text renders inline. If you only want the loop header, use partial accept (`Ctrl + Right` on Windows/Linux or `Command + Right` on macOS) to accept word-by-word, or `Tab` for the full block.
5. **Cancel / re-trigger**: Typing a character that diverges from the ghost text immediately cancels or replaces the suggestion and starts a fresh debounce cycle.

Developers can also inspect the **GitHub Copilot** output channel in VS Code (`View > Output > GitHub Copilot` or `GitHub Copilot Chat`) to observe request timing, cancellation logs when typing rapidly, and model selection details without exposing code outside the workstation.

:::predict A Go completion pauses at the cursor and later appears as ghost text; typing a conflicting character cancels the suggestion, while a repository-excluded file sends no completion request. Which lifecycle stages explain these observations?

**Answer:** The client debounces the trigger and stops locally for an excluded file. Otherwise it gathers context, sends a request for model processing, and renders an eligible response as ghost text; typing that diverges cancels the older suggestion and can trigger a new cycle.
:::

:::warning Common pitfalls
- **Typing continuously without pausing and wondering why ghost text flashes**: Rapid typing cancels in-flight debounced requests before rendering completes; pause briefly after a function header or comment.
- **Expecting inline suggestions to behave like Agent mode**: Inline completions perform a single-pass FIM prediction from open context and cannot run shell commands or search closed repositories.
- **Ignoring model choice vs latency**: Selecting a heavy reasoning model for interactive coding raises response time and AI credit consumption compared to auto model selection or low-latency coding models.
- **Forgetting that excluded files halt the lifecycle locally**: When a file matches content exclusion, no completion request is sent for that file and its content is omitted from other tabs' requests.
- **Confusing cancellation telemetry with errors**: Fast typing generates normal request cancellations in IDE logs as older keystroke snapshots are superseded by newer ones.
:::

:::exam-lens Exam focus
- Trace all steps of the **code suggestion lifecycle**: client trigger and exclusion check -> local context extraction (FIM, open tabs) -> HTTPS transport -> Azure proxy and inbound safety filters -> model selection/inference -> outbound post-processing -> editor rendering -> accept/reject feedback loop.
- Explain how **model routing** works (`Auto` model selection, **Copilot Fusion**, low-latency completion models, reasoning models, utility models, and Business/Enterprise LTS models).
- Contrast single-pass inline completion lifecycles with multi-turn Chat and iterative tool-calling Agent lifecycles.
- Know why rapid typing cancels prior in-flight requests during debounce.
:::

## Summary

- Every inline suggestion follows a structured lifecycle from editor trigger and local context assembly through proxy filtering, model inference, post-processing, rendering, and feedback telemetry.
- Copilot chooses or routes among low-latency, reasoning, utility, and LTS models depending on surface, plan, and admin policy.
- Outbound filtering validates safety and public-code rules before ghost text ever appears in the editor.
- Chat and Agent modes extend the lifecycle with conversation history, workspace/MCP tools, and iterative execution loops.
