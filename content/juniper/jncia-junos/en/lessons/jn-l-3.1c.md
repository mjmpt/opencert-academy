---
id: jn-l-3.1c
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-3.1]
lang: en
title: "Candidate and active configuration: commit options, rollback, compare, load, save and J-Web"
summary: "How changes move from the candidate to the active configuration, the commit variants that make changes safer, how to compare and roll back, how to load and save configuration files, and where J-Web fits."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/junos-configuration-commit.html
    title: "Commit a configuration (Juniper documentation)"
    checked: 2026-11-24
    expect: ["commit confirmed", "10 minutes"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/junos-configuration-managing.html
    title: "Manage configurations (Juniper documentation)"
    checked: 2026-11-24
    expect: ["rollback", "49"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/junos-config-files-loading.html
    title: "Load configuration files (Juniper documentation)"
    checked: 2026-11-24
    expect: ["load merge", "load override", "load replace"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A branch router in a remote warehouse three hours' drive away needs a new firewall filter on its WAN interface. The change is approved for 22:00. Last month a different engineer pushed a similar filter, cut off SSH, and someone had to drive out at midnight to reach the console. The change manager adds a condition to the ticket: "Show how the change can be reviewed before commit and how the router recovers by itself if access is lost." The engineer prepares a plan using the candidate configuration, `show | compare`, `commit check`, `commit confirmed` and rollback.

## What you need to know

### Candidate and active configuration

Junos never applies a configuration line as you type it. All edits go into the **candidate configuration**. The **active configuration** is the one the device runs. The `commit` command checks the candidate for syntax and consistency and, if it passes, makes it active. Until then, the device behaves exactly as before. This model gives you time to review, and it means a half-typed change cannot take effect by accident.

### Commit variants

| Command | Effect |
|---|---|
| `commit` | Validates and activates the candidate |
| `commit check` | Validates only, does not activate |
| `commit confirmed` | Activates, then rolls back automatically after 10 minutes unless confirmed |
| `commit confirmed 5` | Same, with a 5 minute window |
| `commit comment "text"` | Records a reason in the commit history |
| `commit at "22:30"` | Schedules the commit for a later time |
| `commit and-quit` | Commits and leaves configuration mode |
| `commit synchronize` | On a device with two Routing Engines, commits on both |

To confirm a `commit confirmed`, run `commit` (or `commit check`) again inside the window. If you do not, Junos loads the previous configuration and commits it automatically.

### Rollback files

Junos keeps the active configuration as rollback 0 and up to 49 earlier committed configurations, rollback 1 through rollback 49. Every commit shifts the list by one.

- `rollback 1` in configuration mode loads the previous configuration into the candidate. It does **not** activate it; you must `commit`.
- `rollback 0` throws away uncommitted changes and returns the candidate to the active configuration.
- `show system commit` in operational mode lists recent commits with user, time, method and comment.
- `show system rollback 3` shows the content of rollback 3.

### Comparing

- `show | compare` in configuration mode shows the difference between the candidate and the active configuration, with `+` and `-` lines.
- `show | compare rollback 3` compares the candidate with rollback 3.
- `show system rollback 3 compare 0` in operational mode compares two committed versions.

### Loading and saving files

| Command | What it does |
|---|---|
| `save <file>` | Writes the configuration at the current level to a file |
| `load override <file>` | Replaces the entire candidate with the file |
| `load merge <file>` | Merges the file into the candidate; new statements are added, conflicting values replaced |
| `load replace <file>` | Replaces only the parts of the candidate that the file marks with the `replace:` tag |
| `load set <file>` | Loads a file of `set` commands |
| `load merge terminal` | Paste configuration into the session; end with Ctrl+D |
| `load factory-default` | Loads the factory-default configuration into the candidate |

After any `load`, check with `show | compare` and commit as usual.

### J-Web

J-Web is the web interface of Junos devices, available on many platforms, for example SRX and EX. It offers a dashboard, configuration pages, monitoring and troubleshooting tools. J-Web uses the same candidate and commit model as the CLI: changes are made, reviewed and then committed. It must be enabled under `system services web-management`, preferably over HTTPS only.

## How it works in practice

### The 22:00 change plan

```text
[edit]
user@wh-branch# load merge terminal
firewall {
    family inet {
        filter WAN-IN {
            term ALLOW-MGMT { from { source-address { 10.0.0.0/24; } } then accept; }
            term BLOCK-SMB  { from { protocol tcp; destination-port 445; } then discard; }
            term DEFAULT    { then accept; }
        }
    }
}
^D
load complete

[edit]
user@wh-branch# set interfaces ge-0/0/0 unit 0 family inet filter input WAN-IN

[edit]
user@wh-branch# show | compare
[edit interfaces ge-0/0/0 unit 0 family inet]
+     filter {
+         input WAN-IN;
+     }
[edit]
+  firewall {
...

[edit]
user@wh-branch# commit check
configuration check succeeds

[edit]
user@wh-branch# commit confirmed 5 comment "CHG-2291 WAN-IN filter"
commit confirmed will be automatically rolled back in 5 minutes unless confirmed
commit complete

# test SSH from a new session, test business traffic, then:
[edit]
user@wh-branch# commit comment "CHG-2291 confirmed"
commit complete
```

If the new SSH session had failed, the engineer would simply wait. After five minutes the router reverts to rollback 1 and access returns.

### Backing out the next morning

If a problem appears hours later, the engineer can run:

```text
[edit]
user@wh-branch# rollback 1
load complete
[edit]
user@wh-branch# show | compare
user@wh-branch# commit comment "CHG-2291 backout"
```

The comparison shows exactly what the rollback removes before it takes effect.

## Common pitfalls

- **Thinking `rollback 1` restores immediately.** It only loads the candidate. Nothing changes until `commit`.
- **Forgetting to confirm a `commit confirmed`.** The device rolls back at the end of the window, and a working change disappears.
- **Using `load override` with a partial file.** Override replaces everything. A file that holds only a firewall filter would erase interfaces and routing.
- **Skipping `show | compare` after a load.** A merge can change values you did not expect.
- **Assuming J-Web changes apply instantly.** J-Web also needs a commit.
- **Expecting more than 50 saved configurations.** Rollback 0 to 49 is the limit; archive to a server for longer history.

## Exam focus

- Explain the candidate and active configuration model.
- Choose a commit option for a situation: check, confirmed, comment, scheduled, and-quit.
- Know the default `commit confirmed` time (10 minutes) and the number of rollback files (0 to 49).
- Pick the right `load` option: override, merge, replace, set or terminal.
- Use `show | compare` to review changes and `show system commit` to see history.

## Summary

- Edits go to the candidate; `commit` validates and activates them.
- `commit confirmed` rolls back automatically after 10 minutes, or the time you give, unless confirmed.
- Junos keeps rollback 0 (active) to rollback 49; `rollback n` then `commit` restores one.
- `show | compare` shows candidate changes; `show system commit` shows who committed what.
- `load override` replaces all, `load merge` combines, `load replace` swaps tagged sections, `load set` reads set commands.
- J-Web uses the same candidate and commit model as the CLI.
