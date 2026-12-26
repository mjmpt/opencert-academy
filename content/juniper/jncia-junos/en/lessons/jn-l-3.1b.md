---
id: jn-l-3.1b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-3.1]
lang: en
title: "Getting help, completing commands and filtering output in the Junos CLI"
summary: "Context help with the question mark, command completion, help topic and help reference, keyboard shortcuts, and the pipe options that turn long output into the lines you need."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/online-help.html
    title: "Getting online help from the CLI (Juniper documentation)"
    checked: 2026-11-24
    expect: ["help"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/filtering-operational-command.html
    title: "Filtering operational mode command output (Juniper documentation)"
    checked: 2026-11-24
    expect: ["match"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/cli-overview.html
    title: "CLI overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["operational mode"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
It is 02:10 during an outage bridge. A distribution router has 400 interfaces, and the incident lead asks: "Which interfaces are down right now, and how many errors are on the uplinks?" The on-call engineer runs `show interfaces` and gets thousands of lines scrolling past, with a `---(more)---` prompt every screen. Two minutes later the lead asks again. The engineer needs to know how to ask the CLI for help on an unfamiliar command and how to filter output down to the few lines that answer the question. This lesson covers the CLI's built-in help and the pipe.
:::

## What you need to know

### Context help with `?`

Typing `?` at any point shows what can come next, with a short description of each option. It works for commands (`show ?`), for arguments (`show interfaces ?`) and in configuration mode for statements (`set protocols ospf ?`). You do not need to press Enter. The CLI keeps what you typed, so you can continue the command after reading the list.

### Command completion

- **Space** completes a command or keyword that is unique so far. `sh int te` followed by space completes to `show interfaces terse`.
- **Tab** completes command names and also names you defined, such as filter names, policy names, interface names and file names.
- If the start is ambiguous, the CLI lists the possible completions.

Completion is also a check: if a keyword will not complete, it probably does not exist at that level or on this platform.

### Help commands

| Command | Shows |
|---|---|
| `help topic <topic>` | Usage guidelines for a configuration topic |
| `help reference <statement>` | Syntax and options for a configuration statement |
| `help apropos <word>` | Commands and statements that contain a word |
| `help syslog <tag>` | Meaning of a system log message tag |

`help apropos` is the fastest way to answer "I know the word, but where does it live in the hierarchy?"

### Keyboard shortcuts

The CLI uses Emacs-style editing keys: Ctrl+A moves to the start of the line, Ctrl+E to the end, Ctrl+W deletes the word before the cursor, Ctrl+U deletes the whole line, and the up and down arrows (or Ctrl+P and Ctrl+N) move through command history. Ctrl+C aborts a command that is running, such as a long ping.

### The pipe

Adding `|` after a command sends its output through a filter. Several pipes can be chained.

| Pipe option | Effect |
|---|---|
| `match <pattern>` | Shows only lines that match a pattern (regular expressions allowed; quote patterns that contain spaces or alternatives) |
| `except <pattern>` | Hides lines that match |
| `find <pattern>` | Starts output at the first line that matches |
| `count` | Counts the lines instead of showing them |
| `last <n>` | Shows the last n lines |
| `no-more` | Prints everything without the more prompt |
| `save <file>` | Writes the output to a file on the device |
| `display set` | Shows configuration as `set` commands |
| `display inheritance` | Shows configuration with inherited group statements expanded |
| `compare` | Compares configurations (candidate against active, or against a rollback) |
| `resolve` | Turns IP addresses into host names where possible |
| `trim <n>` | Removes the first n characters of each line |

### The more prompt

Long output stops at each screen with a more prompt. At the prompt, space shows the next page, Enter shows the next line and `q` quits. To avoid paging through output at all, filter it with a pipe before it reaches the screen.

### Filtering configuration, not only operational output

The pipe works in configuration mode too. `show | display set | match ospf` lists every OSPF-related set command in the candidate, which is a quick way to audit one feature. `show | compare | count` tells you how big a pending change is before you review it line by line. In operational mode, `show configuration | display set | match "ge-0/0/14"` collects every line that mentions one interface, across interfaces, protocols and VLANs. Combine these with `save` to attach a clean excerpt to the change ticket instead of a full configuration dump.

## How it works in practice

### Answering the incident lead

```text
user@dist-3> show interfaces terse | match down
ge-0/0/14               up    down
ge-0/0/14.0             up    down inet     10.30.14.1/30
xe-1/0/2                up    down

user@dist-3> show interfaces terse | match "^(ge|xe|et)-[0-9/]+ +up +down" | count
Count: 2 lines

user@dist-3> show interfaces xe-1/0/0 extensive | match "errors|CRC|drops"
    Input errors:
      Errors: 0, Drops: 0, Framing errors: 1204, Runts: 0, Policed discards: 0,
    Output errors:
      Carrier transitions: 3, Errors: 0, Drops: 0, Collisions: 0, Aged packets: 0,
```

The first command shows every interface whose admin status is up and link status is down. The second counts only physical interfaces in that state. The third pulls error counters from the uplink. The rising framing errors point to an optic or cable problem.

### Saving evidence for the ticket

```text
user@dist-3> show interfaces xe-1/0/0 extensive | save /var/tmp/xe-1-0-0-0210.txt
Wrote 212 lines of output to '/var/tmp/xe-1-0-0-0210.txt'
```

### Finding where a statement lives

```text
[edit]
user@dist-3# help apropos rpf-check
set interfaces <interface-name> unit <n> family inet rpf-check
...
```

Run in configuration mode, `help apropos` lists configuration paths that contain the word. The exact output varies by release, but it shows where to configure the feature.

### Reading configuration as set commands

```text
user@dist-3> show configuration interfaces xe-1/0/0 | display set
set interfaces xe-1/0/0 description "uplink to core-1"
set interfaces xe-1/0/0 unit 0 family inet address 10.0.1.2/30
```

`display set` output can be pasted into another device, which makes it useful for documentation and change scripts.

### Turn a large output into a useful handoff

The first command returns interface rows whose administrative state is `up` and whose link state is `down`. The chained expression narrows that output to physical interface names and counts those rows, so `Count: 2 lines` is not a count of errors or packets. It tells the incident lead how many physical links match that state at the time of the command. If the count is unexpected, keep the filtered lines as well as the count so the team can identify the interfaces.

The third command queries `xe-1/0/0`, not the down links shown above. Its framing-error value of 1204 and carrier transitions of 3 point to a possible physical connection issue on that uplink, but a single snapshot does not show whether errors are increasing now. Repeat the same focused command after a known interval or compare with an earlier saved capture. Check the optic, cable, and peer-side evidence through the normal maintenance process. Save a concise output excerpt with the command and timestamp; do not attach an unfiltered configuration dump when a few counters answer the question.

:::predict `show interfaces terse | match "^(ge|xe|et)-[0-9/]+ +up +down" | count` returns two lines, while `show interfaces xe-1/0/0 extensive | match "errors|CRC|drops"` shows 1,204 framing errors. What does the output support, and what should be checked next?

**Answer:** Two physical interfaces have administrative state up and link state down. The framing-error count on `xe-1/0/0` points to a physical-layer path such as its optic or cable; inspect that link and correlate the counter trend instead of treating the count as proof of a routing failure.
:::

:::warning Common pitfalls
- **Not quoting patterns.** `match error|CRC` without quotes can be misread. Use `match "error|CRC"`.
- **Forgetting that `match` is case sensitive in some patterns.** Check the exact text in a sample output first.
- **Using `| no-more` on huge output in a slow session.** It prints everything at once. Filter first, then remove paging.
- **Relying on memory instead of `?`.** Keywords differ between platforms and releases. `?` shows what this device supports.
- **Confusing `find` and `match`.** `find` starts output at the first match and shows everything after it; `match` shows only matching lines.
:::

:::exam-lens Exam focus
- Use `?` and completion to discover commands and options.
- Choose the right help command: `help topic`, `help reference` or `help apropos`.
- Pick the pipe option for a task: `match`, `except`, `count`, `find`, `last`, `no-more`, `save` or `display set`.
- Know that `display set` shows the configuration as set commands.
:::

## Summary

- `?` lists valid next words at any point without losing what you typed.
- Space completes commands; Tab also completes names you configured.
- `help topic`, `help reference` and `help apropos` show documentation on the device.
- Pipes filter output; `match`, `except`, `count`, `last`, `find` and `save` are the daily ones.
- `| display set` turns configuration into set commands you can reuse.
- Filter long output first, then save it as evidence for the ticket.
