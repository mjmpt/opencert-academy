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

:::brief Scenario
A branch router in a remote warehouse three hours' drive away needs a new firewall filter on its WAN interface. The change is approved for 22:00. Last month a different engineer pushed a similar filter, cut off SSH, and someone had to drive out at midnight to reach the console. The change manager adds a condition to the ticket: "Show how the change can be reviewed before commit and how the router recovers by itself if access is lost." The engineer prepares a plan using the candidate configuration, `show | compare`, `commit check`, `commit confirmed` and rollback.
:::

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

### Review a change without applying it

A warehouse label changed from packing to shipping. Operations wants to review the resulting diff before the next maintenance window. Use the operational prompt to read the active description, then work in configuration mode. The comparison uses a Junos display filter.

```oca-lab
{
  "id": "jn-l-3.1c-candidate",
  "type": "terminal",
  "guidedCLI": true,
  "title": "Check a candidate interface description",
  "prompt": "Guided simulation. The lab starts with a clean candidate, no pending confirmed commit and no other editors. Only the current step is available. The ticket permits staging and validation only.",
  "hostTitle": "user@wh-branch",
  "envBadge": "Junos OS simulation",
  "welcome": "Guided simulation. The lab starts with a clean candidate, no pending confirmed commit and no other editors. Only the current step is available. The ticket permits staging and validation only.",
  "placeholder": "Enter the current Junos command",
  "inputLabel": "Junos CLI command",
  "tasks": [
    {
      "id": "step1",
      "prompt": "Read the committed description of ge-0/0/1 using show configuration.",
      "promptText": "user@wh-branch>",
      "hint": "show configuration interfaces ge-0/0/1 description",
      "accept": [
        "^show\\s+configuration\\s+interfaces\\s+ge\\-0/0/1\\s+description$"
      ],
      "output": "description packing;"
    },
    {
      "id": "step2",
      "prompt": "Enter configuration mode.",
      "promptText": "user@wh-branch>",
      "hint": "configure",
      "accept": [
        "^configure$"
      ],
      "output": "Entering configuration mode\n\n[edit]"
    },
    {
      "id": "step3",
      "prompt": "Stage the approved description shipping for ge-0/0/1.",
      "promptText": "user@wh-branch#",
      "hint": "set interfaces ge-0/0/1 description shipping",
      "accept": [
        "^set\\s+interfaces\\s+ge\\-0/0/1\\s+description\\s+shipping$"
      ],
      "output": "[edit]"
    },
    {
      "id": "step4",
      "prompt": "Compare the candidate with the active configuration.",
      "promptText": "user@wh-branch#",
      "hint": "show | compare",
      "accept": [
        "^show\\s+\\|\\s+compare$"
      ],
      "output": "[edit interfaces ge-0/0/1]\n-   description packing;\n+   description shipping;\n\n[edit]"
    },
    {
      "id": "step5",
      "prompt": "Validate the candidate without activating it.",
      "promptText": "user@wh-branch#",
      "hint": "commit check",
      "accept": [
        "^commit\\s+check$"
      ],
      "output": "configuration check succeeds\n\n[edit]"
    },
    {
      "id": "step6",
      "prompt": "Run the original operational command from configuration mode to read the active description again.",
      "promptText": "user@wh-branch#",
      "hint": "run show configuration interfaces ge-0/0/1 description",
      "accept": [
        "^run\\s+show\\s+configuration\\s+interfaces\\s+ge\\-0/0/1\\s+description$"
      ],
      "output": "description packing;\n\n[edit]"
    }
  ]
}
```

The minus line identifies the active description and the plus line identifies the candidate value. A successful check alone leaves the old description active in this session. The last read verifies that distinction. On a shared device, coordinate cleanup of your pending change before leaving the session. Reset clears this simulation.

### Preserve the change evidence

A successful `commit check` proves that Junos accepts the candidate’s syntax and consistency checks. It does not prove that the intended SSH path, filter behavior, or business traffic works. The five-minute confirmed window provides a recovery guard while the engineer checks those operational outcomes from a new session. If the test fails or the engineer cannot confirm the commit, the prior active configuration returns automatically when the timer expires. The timer is a safety mechanism, not a substitute for an explicit test plan.

For the change record, retain the approved ticket, the candidate comparison, the successful check result, the confirmed-commit time, and the result of the new SSH and business-traffic checks. The confirming `commit comment` links the active configuration to the change. If the next morning reveals an issue, `rollback 1` loads the previous committed state into the candidate; the operator still needs to compare it and commit the backout. This makes the recovery reviewable rather than treating rollback as an invisible undo.

:::predict At 22:00, `commit check` succeeds and the engineer runs `commit confirmed 5`. A new SSH session works and business traffic passes. What action keeps the change active, and what happens if that action is omitted?

**Answer:** Run `commit` again within the five-minute window to confirm the candidate. If it is not confirmed, Junos automatically loads and commits the prior configuration after the timer expires.
:::

:::warning Common pitfalls
- **Thinking `rollback 1` restores immediately.** It only loads the candidate. Nothing changes until `commit`.
- **Forgetting to confirm a `commit confirmed`.** The device rolls back at the end of the window, and a working change disappears.
- **Using `load override` with a partial file.** Override replaces everything. A file that holds only a firewall filter would erase interfaces and routing.
- **Skipping `show | compare` after a load.** A merge can change values you did not expect.
- **Assuming J-Web changes apply instantly.** J-Web also needs a commit.
- **Expecting more than 50 saved configurations.** Rollback 0 to 49 is the limit; archive to a server for longer history.
:::

:::exam-lens Exam focus
- Explain the candidate and active configuration model.
- Choose a commit option for a situation: check, confirmed, comment, scheduled, and-quit.
- Know the default `commit confirmed` time (10 minutes) and the number of rollback files (0 to 49).
- Pick the right `load` option: override, merge, replace, set or terminal.
- Use `show | compare` to review changes and `show system commit` to see history.
:::

## Summary

- Edits go to the candidate; `commit` validates and activates them.
- `commit confirmed` rolls back automatically after 10 minutes, or the time you give, unless confirmed.
- Junos keeps rollback 0 (active) to rollback 49; `rollback n` then `commit` restores one.
- `show | compare` shows candidate changes; `show system commit` shows who committed what.
- `load override` replaces all, `load merge` combines, `load replace` swaps tagged sections, `load set` reads set commands.
- J-Web uses the same candidate and commit model as the CLI.
