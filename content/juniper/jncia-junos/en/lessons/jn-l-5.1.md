---
id: jn-l-5.1
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-5.1]
lang: en
title: "Monitoring tools: show and monitor commands, interface statistics, logs and network utilities"
summary: "How to check the health of a Junos device, read interface counters and errors, watch interfaces and logs live, capture host-bound packets, and test reachability with ping, traceroute and SSH."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/monitor-interface.html
    title: "monitor interface (Juniper CLI reference)"
    checked: 2026-11-24
    expect: ["monitor interface"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-monitoring-tools.html
    title: "Junos OS monitoring tools (Juniper documentation)"
    checked: 2026-11-24
    expect: ["ping", "traceroute"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-fundamentals/topics/topic-map/monitoring-interfaces.html
    title: "Monitoring interfaces (Juniper documentation)"
    checked: 2026-11-24
    expect: ["interface"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Users at a distribution warehouse complain that nightly file transfers to the head office take twice as long as last month. The NOC graph shows the warehouse uplink at only 30 percent load, so bandwidth is not the cause. The ticket goes to the on-call engineer with a short note: "Find out what is wrong with the link or the router, and attach evidence." The engineer has SSH access to the warehouse router `wh-rtr-1` and 20 minutes before the next transfer starts. This lesson covers the tools used to answer that ticket: the device health commands, interface statistics, live monitoring, logs and the network utilities built into the Junos CLI.
:::

## What you need to know

### Health of the device itself

Before blaming a link, check that the device is healthy. A small set of commands answers most questions.

| Command | What it shows |
|---|---|
| `show version` | Hostname, model and Junos release |
| `show system uptime` | Current time, boot time, last configuration change |
| `show chassis alarms` and `show system alarms` | Active hardware and software alarms |
| `show chassis hardware` | Installed components and serial numbers |
| `show chassis environment` | Temperatures, fans, power supplies |
| `show chassis routing-engine` | Routing Engine CPU, memory and load |
| `show system storage` | Free space on the file systems |
| `show system processes extensive` | Processes and their CPU use |

An alarm for a failed fan or a full file system explains many strange symptoms. Storage matters too: if `/var` is full, logs stop being written and upgrades fail.

### Interface status and statistics

`show interfaces` comes in four levels of detail. `terse` gives one line per interface with Admin and Link state and addresses. `brief` adds basic settings. `detail` adds traffic statistics. `extensive` adds every counter, including input and output **errors**, CRC and framing errors, drops, carrier transitions and, for Ethernet, MAC statistics.

How to read the counters in a slow-link case:

- **CRC or framing errors** rising on input mean frames arrive damaged. Typical causes are a dirty fiber, a failing optic or a bad cable.
- **Carrier transitions** count how often the link went down and up. A rising number means flapping.
- **Drops** on output mean the queue was full. That points to congestion or a CoS setting, not a damaged link.
- A **speed or duplex mismatch** shows up as errors on one side and late collisions or very poor throughput.

Counters accumulate from boot or from the last clear. To measure a current problem, clear them with `clear interfaces statistics ge-0/0/1`, wait, and look again. Note the time in the ticket so others know the counters were reset.

### Watching in real time

- `monitor interface ge-0/0/1` shows live counters and rates for one interface, refreshed about once a second. Keys in the display let you switch interfaces and freeze or clear the view; `q` quits.
- `monitor interface traffic` shows a live summary table of all interfaces.
- `monitor start messages` prints new lines of the `messages` log as they are written. `monitor stop` ends it, and `monitor list` shows what is being monitored.
- `monitor traffic interface ge-0/0/1` captures and decodes packets on that interface. It shows traffic to and from the Routing Engine, not all transit traffic, because transit packets never leave the PFE. Use `no-resolve` to avoid DNS lookups and `matching` with an expression to filter.

### Logs

`show log messages` displays the main system log file. Combine it with pipes: `show log messages | last 50` for the newest lines, or `show log messages | match ge-0/0/1` for one interface. Messages about the link going down and up, or about optics alarms, confirm what the counters suggest.

### Network utilities

The CLI includes standard tools, run from operational mode:

- `ping <host>` with options such as `count`, `rapid`, `size`, `do-not-fragment`, `source` and `routing-instance`.
- `traceroute <host>` to see each hop on the path.
- `ssh <host>` and `telnet <host>` to reach another device or test a TCP service.
- `show arp` and `show ipv6 neighbors` for the local address tables.

`ping 10.0.0.1 rapid count 1000 size 1400` sends many large packets quickly and reports loss as a percentage, a quick test for a link that drops under load.

## How it works in practice

### Working the ticket

```text
user@wh-rtr-1> show chassis alarms
No alarms currently active

user@wh-rtr-1> show interfaces ge-0/0/1 extensive | match "error|CRC|transitions|Drops"
  Link-level type: Ethernet, MTU: 1514, Speed: 1000mbps, Duplex: Full-Duplex
    Errors: 0, Drops: 0, Framing errors: 18233, Runts: 0, Policed discards: 0,
    Carrier transitions: 1, Errors: 0, Drops: 0, Collisions: 0, Aged packets: 0,
    CRC/Align errors                     18233                0

user@wh-rtr-1> clear interfaces statistics ge-0/0/1
user@wh-rtr-1> ping 10.0.0.1 rapid count 2000 size 1400 source 10.40.0.1
...
2000 packets transmitted, 1960 packets received, 2% packet loss

user@wh-rtr-1> show interfaces ge-0/0/1 extensive | match CRC
    CRC/Align errors                       41                0
```

The CRC count rises again after clearing, and the rapid ping loses about 2 percent of packets. TCP slows down sharply with even small loss, which explains long transfers on a lightly loaded link. The engineer saves the outputs with `| save`, asks the site to clean or replace the fiber patch and optic, and books a recheck.

### Which tool for which question

| Question | Tool |
|---|---|
| Is the link up right now? | `show interfaces terse` |
| Are frames arriving damaged? | `show interfaces extensive` (CRC, framing) |
| What is the live rate and error trend? | `monitor interface` |
| What did the device log about it? | `show log messages`, `monitor start messages` |
| Is there loss end to end? | `ping` with `rapid` and `count` |
| Where on the path is the problem? | `traceroute` |
| What packets reach the RE? | `monitor traffic interface` |

### Build a before and after record

A counter is most useful when its observation window is known. In the example, the engineer records the existing CRC total, clears the interface statistics, sends a bounded test, and reads the counter again. The increase of 41 CRC or alignment errors is evidence that damaged frames appeared during that interval. It is stronger than a large total with no baseline, because the total might have accumulated over months. Note the clear time, test duration, interface, source address and packet size in the ticket so a second engineer can repeat the observation.

Loss and physical errors can coexist, but a ping result does not by itself identify the failing component. The low utilization graph makes simple saturation less likely, while renewed CRC errors make the physical link a sensible next investigation. Inspect the patch path, optic seating and far-end interface with the site team, then compare the router's counters after the approved repair. Avoid changing queue or CoS settings simply because a transfer is slow; output drops would support a congestion hypothesis, while CRC errors point elsewhere.

Choose a tool that answers the question being asked. `show chassis alarms` checks reported hardware or software alarms. `show interfaces extensive` exposes detailed counters. `monitor interface` follows live interface rates, while `monitor start messages` follows new syslog entries. `monitor traffic interface` is a narrow view of packets handled by the Routing Engine, not a general capture of transit traffic. `ping` checks reachability and loss to a target; `traceroute` shows responding hops but can be affected by low-priority replies.

Protect the diagnostic session and the integrity of its evidence. Stop a running monitor when its observation is complete. Do not leave repeated counter clears undocumented, since they erase the baseline another engineer may be using. Save only the output needed to support the ticket and avoid collecting unrelated payload or sensitive data. The final update should distinguish the observed facts, the likely cause, the action requested from the site, and the next measurement that will confirm whether the link has improved.

:::predict Evidence: after clearing `ge-0/0/1`, the router records 41 new CRC or alignment errors and a bounded ping loses 2 percent, while the link graph shows 30 percent utilization. What is the best next investigation?
Answer: investigate the physical path with the site team, including the patch and optic, preserve the counter interval and ping result, then repeat the same measurement after the repair.
:::

```oca-lab
{
  "id": "jn-l-5.1-counter-triage",
  "type": "branch",
  "title": "Turn a slow transfer report into a testable link finding",
  "prompt": "Use bounded synthetic measurements and preserve their observation window in the ticket.",
  "start": "baseline",
  "nodes": {
    "baseline": {
      "prompt": "After a recorded clear, `ge-0/0/1` adds 41 CRC or alignment errors; a 2,000-packet test loses 2 percent, and utilization is 30 percent. What is the best next step?",
      "choices": [
        {
          "label": "Preserve the timed results and ask the site to inspect the approved physical path, including patch and optic, before repeating the test.",
          "verdict": "best",
          "outcome": "The likely physical fault is investigated using evidence that can be compared after repair.",
          "explain": "New CRC errors and packet loss support a physical-path check more than a bandwidth-only explanation.",
          "next": "retest"
        },
        {
          "label": "Increase bandwidth immediately because any packet loss proves the link is saturated.",
          "verdict": "avoid",
          "outcome": "The proposed change is unsupported by the current utilization and error evidence.",
          "explain": "Loss can result from damaged frames; check the error class before changing capacity."
        },
        {
          "label": "Clear counters repeatedly and report the latest total without times.",
          "verdict": "avoid",
          "outcome": "The baseline and observation interval are lost.",
          "explain": "A counter delta needs a known start time and a bounded interval."
        }
      ]
    },
    "retest": {
      "prompt": "The site reports that the approved patch and optic inspection is complete. What evidence should the engineer collect next?",
      "choices": [
        {
          "label": "Repeat the same bounded counter and ping checks, record the new interval, and compare CRC growth and loss with the original.",
          "verdict": "best",
          "outcome": "The before and after results can show whether the observed symptom changed.",
          "explain": "Use comparable measurements and keep the interval visible in the ticket."
        },
        {
          "label": "Assume the repair worked because utilization remains below half capacity.",
          "verdict": "avoid",
          "outcome": "The original error and loss symptoms remain unverified.",
          "explain": "Low utilization does not show that frame errors stopped."
        },
        {
          "label": "Run `monitor traffic interface` and treat it as a capture of all transit flows.",
          "verdict": "avoid",
          "outcome": "The selected tool cannot establish that general transit view.",
          "explain": "The command displays packets handled by the Routing Engine, not all PFE transit traffic."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Reading counters without a baseline.** Totals since boot can be months old. Clear, wait and re-read.
- **Expecting `monitor traffic` to show transit flows.** It shows host-bound and RE-generated traffic only.
- **Judging a link by load alone.** A link at 30 percent with 1 percent loss performs far worse than a busy clean link.
- **Leaving `monitor start` running.** It keeps printing into your session; run `monitor stop`.
- **Trusting traceroute delays as link delays.** Routers answer traceroute from the RE, at low priority, so one slow hop may be normal.
- **Clearing counters without telling anyone.** Note it in the ticket so other engineers do not misread the numbers.
:::

:::exam-lens Exam focus
- Choose the right `show` command for device health, alarms, storage and interface detail.
- Interpret interface error counters such as CRC, framing, drops and carrier transitions.
- Distinguish `monitor interface`, `monitor traffic interface` and `monitor start`.
- Use `ping` and `traceroute` options to test a specific path or load.
:::

## Summary

- Start with device health: version, alarms, environment, RE load and storage.
- `show interfaces extensive` holds the error counters that explain slow links.
- `monitor interface` shows live rates; `monitor start messages` follows the log.
- `monitor traffic interface` captures host-bound packets, not transit traffic.
- `ping` options like `rapid`, `count`, `size` and `source` test real paths and loss.
- Clear counters before measuring, and save evidence to the ticket.
