---
id: jn-l-3.1
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-3.1]
lang: en
title: "The Junos CLI: operational and configuration modes, the hierarchy and editing commands"
summary: "How to move between operational and configuration mode, how the configuration hierarchy works, and how set, delete, edit, deactivate, rename, copy, insert and annotate change the candidate configuration."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/cli-overview.html
    title: "CLI overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["operational mode", "configuration mode"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/junos-configuration-managing.html
    title: "Manage configurations (Juniper documentation)"
    checked: 2026-11-24
    expect: ["rollback"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A network team is moving from another vendor's routers to Juniper. During the first week, a senior engineer watches a new colleague try to fix an interface description on `core-2`. The colleague types `configure terminal`, gets an error, then types `show running-config`, gets another error, and finally edits the wrong interface because the prompt did not show where they were in the configuration. The team lead opens an internal training ticket: "One hour on Junos CLI modes and editing commands, before anyone touches production." This lesson is that hour.

## What you need to know

### Two CLI modes

The Junos CLI has two modes with different jobs and different prompts.

| Mode | Prompt | Typical commands | Purpose |
|---|---|---|---|
| **Operational mode** | `user@core-2>` | `show`, `monitor`, `ping`, `traceroute`, `request`, `clear`, `file`, `configure` | Monitor and troubleshoot; run system tasks |
| **Configuration mode** | `user@core-2#` | `set`, `delete`, `edit`, `show`, `commit`, `rollback`, `run` | Change the candidate configuration |

You enter configuration mode from operational mode with `configure`. You leave with `exit` at the top level, or `exit configuration-mode` from anywhere. If you log in as root, you land in a UNIX-style shell (`root@core-2%`) and type `cli` to start the CLI.

### Ways to enter configuration mode

- `configure`: shared mode. Several users can edit the same candidate. Junos warns you if other users are editing.
- `configure exclusive`: locks the candidate. Others cannot commit while you hold the lock. Uncommitted changes are discarded when you exit.
- `configure private`: each user gets a private copy of the candidate. Your commit merges only your changes. You cannot enter private mode while the shared candidate has uncommitted changes.

### The configuration hierarchy

The Junos configuration is a tree of statements. The top level has sections such as `system`, `interfaces`, `protocols`, `routing-options`, `policy-options`, `firewall`, `security` (on SRX) and `vlans`. Each section holds deeper levels. The banner `[edit]` above the prompt shows your current position.

- `edit interfaces ge-0/0/1` moves down to that level and shows `[edit interfaces ge-0/0/1]`. If the level does not exist yet, it is created when you add a statement there.
- `up` moves one level up, `up 2` two levels.
- `top` returns to the top level. `top show protocols` runs a command from the top without moving.
- `exit` moves back to the level you came from, and at the top level leaves configuration mode.

### Editing commands

| Command | What it does |
|---|---|
| `set <path> <value>` | Adds a statement or changes a value |
| `delete <path>` | Removes a statement and everything below it |
| `deactivate <path>` | Keeps the statement but marks it `inactive:` so it is ignored at commit |
| `activate <path>` | Reverses a deactivate |
| `rename <old> to <new>` | Renames an identifier, for example an interface unit or term name |
| `copy <old> to <new>` | Copies a branch, useful for similar interfaces |
| `insert <item> before <other>` | Changes order, important for policy and filter terms |
| `annotate <statement> "text"` | Adds a comment that is stored in the configuration |
| `run <command>` | Runs an operational command from configuration mode |

### `show` in configuration mode

In configuration mode, `show` displays the candidate configuration from your current level. In operational mode, `show configuration` displays the active (committed) configuration. This difference matters: after a `set`, the candidate shows the change; the active configuration does not, until you commit.

### Seeing who else is editing

In shared mode, the `status` command in configuration mode lists the users who are in configuration mode right now, with their terminal and how long they have been idle. Run it before a change in a busy NOC. If a colleague has uncommitted edits, talk to them first, because your `commit` would activate their half-finished work together with yours. When a session is stuck and holds an exclusive lock, an administrator can end it from operational mode with `request system logout user <name>`. Both habits avoid the classic surprise of a commit that changes far more than the ticket said.

### Wildcards and ranges

Some tasks touch many objects at once. Junos has a `wildcard delete` command that takes a regular expression, for example to remove several unused interfaces in one step, and configuration groups can match names with wildcards such as `<ge-*>`. Use them with care and always check the result with `show | compare` before commit.

## How it works in practice

### Fixing the interface description the Junos way

```text
user@core-2> configure
Entering configuration mode

[edit]
user@core-2# edit interfaces ge-0/0/1

[edit interfaces ge-0/0/1]
user@core-2# show
description "to dist-4";
unit 0 {
    family inet {
        address 10.1.4.1/30;
    }
}

[edit interfaces ge-0/0/1]
user@core-2# set description "to dist-5 (replaced dist-4, ticket 4471)"

[edit interfaces ge-0/0/1]
user@core-2# top

[edit]
user@core-2# show | compare
[edit interfaces ge-0/0/1]
-   description "to dist-4";
+   description "to dist-5 (replaced dist-4, ticket 4471)";

[edit]
user@core-2# commit and-quit
```

The banner always shows the level. `show | compare` proves only one line changed before commit. `commit and-quit` commits and leaves configuration mode.

### Taking a test interface out of service without losing its settings

```text
[edit]
user@core-2# deactivate interfaces ge-0/0/9
user@core-2# commit
```

The interface statements stay in the file marked `inactive:`, ready for `activate interfaces ge-0/0/9` later. Compare this with `set interfaces ge-0/0/9 disable`, which keeps the configuration active but administratively shuts the port, and with `delete interfaces ge-0/0/9`, which removes it completely.

### Running operational commands without leaving configuration mode

```text
[edit]
user@core-2# run show interfaces ge-0/0/1 terse
```

## Common pitfalls

- **Typing other vendors' commands.** There is no `configure terminal` or `show running-config`. Use `configure` and `show configuration`.
- **Losing track of your level.** Read the `[edit ...]` banner before each `set`. A `set description` at the wrong level changes the wrong object.
- **Confusing `deactivate`, `disable` and `delete`.** Deactivate ignores the statement at commit, disable shuts an interface but keeps its config active, delete removes it.
- **Forgetting that `delete` removes everything below.** `delete interfaces ge-0/0/1` removes all units and addresses too.
- **Ignoring other users in shared mode.** Your commit also commits their uncommitted changes. Use `configure exclusive` or `configure private` for sensitive work.
- **Expecting `show` in configuration mode to show the active config.** It shows the candidate.

## Exam focus

- Identify the mode from the prompt (`>` or `#`) and which commands belong to each mode.
- Choose between `configure`, `configure exclusive` and `configure private`.
- Move through the hierarchy with `edit`, `up`, `top` and `exit`.
- Pick the right editing command: `set`, `delete`, `deactivate`, `rename`, `copy`, `insert` or `annotate`.
- Run an operational command from configuration mode with `run`.

## Summary

- Operational mode (`>`) is for monitoring and system tasks; configuration mode (`#`) is for changes.
- `configure exclusive` locks the candidate; `configure private` gives you your own copy.
- The configuration is a hierarchy; the `[edit]` banner shows where you are.
- `set` and `delete` add and remove; `deactivate` keeps but ignores; `insert` reorders terms.
- In configuration mode `show` displays the candidate; `show configuration` in operational mode shows the active one.
- `run` executes operational commands without leaving configuration mode.
