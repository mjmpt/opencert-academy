---
id: ghc-l-4.2b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-4.2]
lang: en
title: "Prompt process flow and managing chat history"
summary: Manage conversation threads, context window usage, chat history, and context variables in GitHub Copilot to improve relevance and control AI credit usage.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/tutorials/optimize-chat-usage
    title: "Optimize GitHub Copilot Chat context to reduce AI credit usage (GitHub Docs)"
    checked: 2026-12-18
    expect: ["continue a conversation", "start a new conversation", "ai credits usage"]
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/context-management
    title: "Managing context for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["/context", "context window", "conversation history"]
  - url: https://docs.github.com/en/copilot/reference/chat-cheat-sheet
    title: "GitHub Copilot Chat cheat sheet (GitHub Docs)"
    checked: 2026-12-18
    expect: ["/clear", "/new", "@ mentions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A developer opens a single Copilot Chat window on Monday morning to debug a Redis timeout, keeps using the exact same thread in the afternoon to write Terraform IAM policies, and then asks Copilot on Tuesday morning to refactor a React table component. By Tuesday, Copilot responses mysteriously include Redis retry terminology in React component names, feel sluggish, and burn through monthly AI credits twice as fast as teammates' sessions. You need to explain how the prompt process flow uses chat history and how to manage threads cleanly.

## What you need to know

### How prompt process flow uses chat history

Every time you submit a message in Copilot Chat (in an IDE, Copilot CLI, Copilot app, or on GitHub.com), Copilot does not read only your newest sentence. Its prompt builder packages:

1. **System instructions and tool definitions** (fixed overhead).
2. **Active custom instructions** (personal, repository, path-specific).
3. **Accumulated conversation history** (prior user prompts, Copilot responses, and tool call results from earlier turns in the same thread).
4. **Explicit attachments and context variables** (`@` mentions, `#file`, `#selection`, or active editor selection).
5. **Your new prompt**.

That combined bundle travels through the Azure proxy and safety filters to the model on **every subsequent turn**. As a thread grows longer, more tokens are re-processed on each prompt, which directly affects three operational metrics:

- **Relevance and signal-to-noise ratio**: Stale code, earlier error traces, or abandoned designs from previous turns stay inside the context window and bias new answers (known as context pollution).
- **Context window exhaustion**: Once the thread approaches the model's token limit, earlier turns are compacted or dropped, or Copilot loses focus on initial constraints.
- **AI credits and latency**: Longer conversation threads require more tokens to be processed per prompt, which can increase both response latency and GitHub AI credit consumption.

### When to continue a thread vs start fresh

GitHub provides clear operational guidance on chat thread lifecycle:

- **Continue the same conversation** when your next prompt genuinely depends on earlier messages in that thread: refining code Copilot just generated, iterating on one bug trace, or updating a shared design/test plan.
- **Start a new conversation (`/new` or `/clear`)** as soon as you switch tasks or problems: finishing one feature and starting another, shifting from backend code to release documentation, or noticing the thread carries outdated failed attempts.
- **Check context capacity proactively**: Run `/context` in Copilot CLI or the GitHub Copilot app, or watch the context usage circle near the VS Code chat input box. In long sessions, summarize confirmed decisions into a clean artifact or plan file, then start a fresh thread referencing only that artifact.

### Precision context injection (`@` mentions, `#` variables, and subagents)

Rather than pasting entire files into chat history or hoping Copilot remembers them from 15 turns ago, attach targeted context only when needed:

- **Slash commands for thread hygiene**: Use `/new` to start a clean conversation, `/clear` to wipe chat history, `/rename` to label a useful thread you plan to revisit, and `/delete` to remove obsolete threads.
- **`@` mentions and `#` variables**: Attach exact files, issues, pull requests, or workspace participants (`@workspace`, `#file:path`, `#selection`) so Copilot pulls current file state on demand rather than relying on stale chat copies.
- **Offload noisy research to subagents (`#runSubagent`)**: When a task requires reading huge logs or multiple files, delegate that lookup to an isolated subagent so raw file dumps never bloat your main chat history.

| Situation | Recommended action | Command / control | Why it helps |
| --- | --- | --- | --- |
| Iterating on the same bug or function | Continue current thread | Reply in thread | Keeps error context without re-explaining background |
| Switching to a different feature or repo area | Start a fresh thread | `/new` or `/clear` | Eliminates stale bias and cuts processed tokens per turn |
| Thread feels slow or approaches token limit | Inspect context usage; summarize & reset | `/context` (CLI/app) or IDE circle indicator | Prevents silent instruction truncation |
| Need exact current code without stale copies | Attach live file or selection | `#file:...`, `#selection`, or `@` mention | Supplies authoritative state without extra turns |
| Heavy log parsing or multi-file audit | Delegate to isolated context | `#runSubagent` or `/fleet` | Keeps raw tool outputs out of main chat history |

## How it works in practice

Use a clean thread-hygiene workflow during a multi-task sprint day so chat history stays sharp and token costs stay low.

Suppose you just finished diagnosing a Redis timeout in Thread A. Before starting Terraform IAM work:

1. If you want to save the Redis diagnosis for later reference, rename it instead of reusing it:

```text
/rename Redis timeout root cause
```

2. Open a fresh conversation so Redis retry logic never leaks into IAM policy generation:

```text
/new
```

3. Inject only the exact files needed for the new task using `#file` variables (in VS Code) or `@` file paths (in Copilot CLI), plus a focused prompt:

```text
Review #file:infra/iam/copilot-runner.tf and #file:docs/least-privilege-policy.md.
Propose the minimal IAM permissions needed for read-only S3 artifact downloads, and list any overly broad wildcards to remove.
```

4. During a long debugging session in Copilot CLI or the Copilot app, monitor token pressure before quality degrades:

```text
/context
```

If `/context` shows the window filling up with verbose compiler logs, ask Copilot to summarize confirmed findings into a short checklist, start `/new`, and paste or reference that concise checklist as the clean starting state.

## Common pitfalls

- **Using one endless chat thread for an entire week**: Mixing unrelated tasks pollutes attention across domains, triggers irrelevant code suggestions, and inflates AI credit usage per turn.
- **Pasting 500-line log files repeatedly into chat history**: Large pasted logs consume thousands of tokens on every single follow-up prompt; attach only the relevant failing lines or delegate to a subagent.
- **Forgetting that stale code snippets remain in history after you edit the file**: If you manually refactor a file in the editor, older turns in chat still contain the old version unless you reference the updated `#file` or start fresh.
- **Starting `/new` right in the middle of iterative debugging**: Abandoning a thread when you actually want Copilot to fix an error from the previous step forces you to re-explain all prior context from scratch.
- **Ignoring `/context` indicators until Copilot "forgets" constraints**: Waiting until rules vanish leads to subtle regressions; reset proactively when switching phases.

## Exam focus

- Understand how **chat history** enters the prompt process flow on every subsequent turn alongside system instructions, custom instructions, and tool results.
- Explain why long, multi-topic threads increase token processing and **AI credit usage** while introducing context pollution.
- Decide accurately between **continuing a conversation** (iterative refinement/debugging on one problem) and **starting a new conversation** (`/new` or `/clear` on task switch).
- Identify tools for checking and isolating context (`/context`, IDE context window indicator, `#file`/`@` mentions, `#runSubagent`).

## Summary

- Every follow-up prompt in Copilot Chat re-processes relevant conversation history, instructions, and attached context through the prompt pipeline.
- Continuing a thread helps iterative debugging and refinement, while switching tasks calls for `/new` or `/clear` to keep context clean and reduce AI credit usage.
- Inspect token capacity with `/context` or the IDE context indicator, and attach live files with `#file` or `@` mentions instead of pasting stale code blocks.
- Delegating noisy file searches to subagents preserves main chat history for high-level decisions.
