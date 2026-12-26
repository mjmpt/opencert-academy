---
id: ghc-l-2.2b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.2]
lang: en
title: "Interactive sessions, script generation, and file management in Copilot CLI"
summary: Run trusted interactive sessions in GitHub Copilot CLI, roll back edits, generate scripts programmatically, and enforce least-privilege tool approvals.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/overview
    title: "Using GitHub Copilot CLI (GitHub Docs)"
    checked: 2026-12-18
    expect: ["trust the files", "permission prompts", "copilot"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-cli/automate-copilot-cli/run-cli-programmatically
    title: "Running GitHub Copilot CLI programmatically (GitHub Docs)"
    checked: 2026-12-18
    expect: ["--allow-tool", "--no-ask-user", "--assisted-approval"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/roll-back-changes
    title: "Rolling back changes in GitHub Copilot CLI (GitHub Docs)"
    checked: 2026-12-18
    expect: ["/undo", "/rewind", "esc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A release engineer uses GitHub Copilot CLI to triage failing CI builds, generate log-rotation shell scripts, and edit deployment manifests across a repository. Yesterday, Copilot modified three YAML files in the wrong direction during a complex refactor, and the engineer also wants to automate nightly release-note summaries in a shell script without granting Copilot unrestricted shell access on the build runner. You need to master interactive session trust, rollback controls, programmatic script generation, and safe permission flags.
:::

## What you need to know

### Interactive sessions and directory trust

When you run `copilot` inside a project directory, Copilot CLI first asks whether you trust the files in that folder, because Copilot may read, modify, and execute files in and below that location:

1. **Yes**: Trusts the directory for the current session only.
2. **Yes, and remember this folder for future sessions**: Saves trust persistently for future runs (only appropriate for repositories you fully control).
3. **No (`Esc`)**: Exits immediately.

Inside an active session, you interact via natural-language prompts, `@path` file references, and slash commands:

- **`/plan` or `Shift + Tab` (Plan mode)**: Prompts Copilot to analyze the repo, ask clarifying questions, and present an implementation plan before modifying files.
- **`/autopilot` or `Shift + Tab` (Autopilot mode)**: Runs multi-step edits and checks autonomously until the requested outcome and test checks finish.
- **`/context` and `/chronicle`**: Inspects token context window usage or queries past local session history stored under `~/.copilot/session-state/`.
- **`/permissions show` and `/permissions manual`**: Views or enforces manual tool-approval prompts.

When a tool proposes modifying a file or running commands (`touch`, `chmod`, `node`, `sed`, `git`), Copilot prompts you to allow it once, allow it for the current session, or remember the approval for that repository/directory.

### Canceling operations and rolling back file changes

Copilot CLI separates stopping in-flight work from undoing completed file edits:

- **Cancel in-flight work**: Press `Esc` once for a reminder and twice to interrupt an active operation cleanly (or once to close a dialog / deny a permission prompt). Press `Ctrl + C` for immediate cancellation.
- **Roll back completed changes**: When Copilot is idle, press `Esc` twice or enter `/undo` (alias `/rewind`). You can choose to rewind only the conversation history or **both the conversation and the files that Copilot changed**. Rewind works in any directory, even outside Git repositories, and restores only files modified by Copilot.

### Programmatic mode, script generation, and file management

For scripts, cron jobs, and CI workflows, pass a single prompt with `-p` (`--prompt`) or pipe standard input (`echo "..." | copilot`). Note that piped input is ignored if `-p` is also provided.

Key flags for safe, deterministic automation include:

- **`-s`**: Silent mode that suppresses session stats and banner decoration, returning only the response text for clean shell piping.
- **`--no-ask-user`**: Disables interactive clarifying-question prompts when no human is present at the terminal.
- **`--model`**: Pins a specific AI model for consistent output across CI runs.
- **`--allow-tool=TOOL` and `--allow-url=URL`**: Grants least-privilege access to specific tools (for example `'shell(git log)'`) or domains instead of blanket access.
- **`--assisted-approval`**: Uses a model-based safety review to approve eligible low-risk requests when you cannot enumerate every tool ahead of time, while still denying requests that require human sign-off in unattended runs.
- **`--allow-all` (`--yolo`)**: Combines `--allow-all-tools`, `--allow-all-paths`, and `--allow-all-urls`. Reserve this strictly for isolated sandboxes or ephemeral containers.
- **`--add-dir=DIRECTORY`**: Allows read/write access to an additional directory outside the current working directory.

| Task or safety need | Interactive CLI control | Programmatic CLI flag / pattern |
| --- | --- | --- |
| Prevent unreviewed file edits | Switch to Plan mode (`/plan`) first | Omit `--allow-all`; review output with `-s` |
| Undo unwanted file changes | Press `Esc` twice or run `/undo` / `/rewind` | Run inside a clean Git branch and `git diff` |
| Restrict shell commands | Choose manual approval (`Yes` once) or `/permissions manual` | `--allow-tool='shell(git log)'` or `--assisted-approval` |
| Capture clean script output | Copy response or redirect session artifact | `copilot -p "..." -s --no-ask-user` |
| Resume an interrupted run | Resume from local session store | `copilot --resume=SESSION-ID` printed on exit |

## How it works in practice

Suppose you need to generate a validated log-rotation script interactively and then automate weekly release-note summaries safely in CI.

First, start an interactive session in your repository and plan before editing:

```text
$ copilot
> /plan Create scripts/rotate-logs.sh to compress logs older than 7 days in /var/log/app, verify syntax with shellcheck, and add a dry-run flag.
```

Review the proposed steps, approve the file creation when prompted, and inspect the generated `scripts/rotate-logs.sh`. If Copilot accidentally modifies an unrelated config file while adjusting paths, roll back immediately without losing your entire workspace:

```text
> /undo
```

Select the option to rewind both the conversation and Copilot-modified files, then refine your prompt to target only `scripts/rotate-logs.sh`.

Second, run a programmatic command in a shell script or CI pipeline to generate a changelog summary without granting write or arbitrary shell permissions:

```sh
# Generate a clean Markdown summary using read-only git log access
NOTES=$(copilot -p 'Summarize commits since v2.4.0 grouped by feat and fix in Markdown' \
  -s \
  --no-ask-user \
  --allow-tool='shell(git log)')

printf "%s\n" "$NOTES" > RELEASE_NOTES_DRAFT.md
```

Notice the single quotes around the prompt to prevent bash variable or backtick expansion, the `-s` flag for clean stdout capture, `--no-ask-user` so CI never hangs waiting for input, and `--allow-tool='shell(git log)'` to enforce least privilege.

### Use trust, cancellation, and rollback as separate controls

Directory trust answers whether the CLI may work with the files in and below a location. Choose session-only trust when the repository is not a durable personal workspace or when the task is a one-time review. Remembered trust is more convenient for a repository the operator controls, but it should not be used to sidestep normal filesystem permissions. Before starting an agent task, verify the current directory and the repository status so the scope is clear.

Cancellation and rollback solve different problems. Cancel an operation that is still in flight when its plan or proposed command is wrong. When the CLI is idle, `/undo` or `/rewind` can reverse Copilot's own completed file changes. Inspect the resulting diff immediately. The feature is not a general version-control backup and does not restore edits made by a person or another process. A clean branch and ordinary Git history remain useful safeguards for work that needs a broader recovery path.

Programmatic output should have an explicit contract. If a scheduled job expects Markdown, specify the headings and grouping and send the generated response to a draft file for review. Do not let a generated summary directly publish a release or make an operational change. `-s` reduces terminal decoration, while `--no-ask-user` avoids an unattended prompt; neither flag validates the answer. Scoped `--allow-tool` permissions should name only commands required by the task, and a write step performed by the surrounding script remains a separate action that must be reviewed.

Review tool approvals after the session. A remembered approval can outlive the immediate command and apply to later prompts in that directory. Use `/permissions show` to inspect the effective rules and return to manual approval if the task changes. Never use blanket `--allow-all` merely to make a CI job stop waiting. If a job cannot operate with a narrow allowlist and an auditable output path, keep it supervised or redesign the task before automating it.

:::predict Evidence: an interactive session changed three unrelated YAML files, while the nightly job needs only a Markdown summary from `git log`. Which recovery and permission choices fit these tasks?
Answer: use `/undo` or `/rewind` for Copilot completed edits and inspect the diff; in the job, use a narrow `shell(git log)` allowlist and draft output without blanket approval.
:::

:::warning Common pitfalls
- **Passing both piped stdin and `-p`**: When both are supplied, Copilot CLI ignores piped input and reads only `-p`.
- **Using `--allow-all` (`--yolo`) on a shared workstation**: Blanket approval disables tool, path, and URL checks and should only be used inside isolated sandboxes.
- **Omitting `-s` and `--no-ask-user` in CI scripts**: Without `-s`, session banners and metadata pollute stdout; without `--no-ask-user`, unattended runs can stall or fail on clarifying questions.
- **Thinking `/undo` requires Git**: `/undo` (or `/rewind`) tracks Copilot's own file edits and restores them even in non-Git folders, though it only reverts files Copilot changed.
- **Forgetting to check `/permissions show` after approving tools for a repo**: Persistent directory approvals remain active across future sessions in that folder until reset.
:::

:::exam-lens Exam focus
- Know the directory trust options when starting `copilot` and how tool permission prompts scope approvals (once, session, or directory/repository).
- Distinguish canceling an active task (`Esc` twice or `Ctrl + C`) from rolling back completed file changes (`/undo`, `/rewind`, or `Esc` twice when idle).
- Recognize programmatic flags: `-p`/`--prompt`, `-s`, `--no-ask-user`, `--allow-tool`, `--allow-url`, `--assisted-approval`, `--add-dir`, and why `--allow-all` belongs only in sandboxes.
- Understand how Copilot CLI enforces least-privilege script generation and file management.
:::

## Summary

- Interactive Copilot CLI sessions begin with explicit directory trust and offer Plan, Ask/Execute, and Autopilot modes.
- `/undo` (`/rewind`) restores files changed by Copilot and works even outside Git repositories.
- Programmatic runs use `-p` or piped stdin, `-s` for clean output, `--no-ask-user` for unattended execution, and scoped `--allow-tool` / `--allow-url` permissions.
- Reserve `--allow-all` for isolated sandboxes and use `--assisted-approval` or explicit allowlists in production automation.
