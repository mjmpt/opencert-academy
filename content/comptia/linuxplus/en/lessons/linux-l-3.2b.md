---
id: linux-l-3.2b
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.2]
lang: en
title: "Advanced firewalls: change windows, zones, and verification"
summary: "Run a safe firewall change window with firewalld zones, rich rules, runtime and permanent separation, and neighbour verification."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/iptables.8.html
    title: "iptables manual page (man7.org)"
    checked: 2026-12-09
    expect: ["iptables"]
  - url: https://man7.org/linux/man-pages/man8/iptables.8.html
    title: "iptables manual page (man7.org)"
    checked: 2026-12-09
    expect: ["iptables"]
  - url: https://man7.org/linux/man-pages/man8/iptables.8.html
    title: "iptables manual page (man7.org)"
    checked: 2026-12-09
    expect: ["iptables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The quarterly firewall change window allows only thirty minutes, and the last window caused an outage when a runtime rule was applied but never saved, then lost at the following reload. This ticket is the rehearsed plan: identify the host zone bindings, add a source restricted permanent rule for the new monitoring port, reload, prove the rule in firewall-cmd and nft output, and test from both an allowed and a denied network. The plan also covers rollback by listing the exact delete commands and the runtime to permanent decision point, so a second administrator can execute or revert the change without guessing.

## What you need to know

### Core ideas for this ticket


**Zone binding**: firewalld binds interfaces and source subnets to zones, and the most specific match wins for incoming traffic. The public zone in this ticket serves the production interface, while a trusted or internal zone must never be assigned to that interface by mistake. Print zone bindings with get-active-zones first.

**Default target**: Zone targets decide the fate of unmatched traffic, commonly reject for incoming interfaces, and rich rule targets override per rule. Knowing the default target predicts whether denied sources see a refusal or a silent drop timeout. State the zone target in the change plan.

**Change sequencing**: The safe sequence is inspect, add permanent, reload, list, test from allowed and denied sources, then document. Adding runtime first and testing creates confidence that evaporates at reload if the permanent copy was forgotten. Permanent first, reload second, test third.

| Step | Check | Evidence |
|---|---|---|
| Inspect | get-active-zones | Interface in correct zone |
| Apply | permanent rich rule plus reload | Rule listed in zone |
| Prove optimistically | Test from allowed source | Connection succeeds |
| Prove negatively | Test from denied source | Refused or timeout per target |

### How the pieces fit together

**Rollback commands**: Removing a rich rule uses the same identifying text with --remove-rich-rule and --permanent, followed by reload and a repeat listing. Rehearsing rollback text in the ticket prevents a hurried operator inventing a broader delete during an incident. Write the remove command before applying.

**Backend verification**: nft list ruleset shows the kernel ruleset created through firewalld, proving the front end translated correctly. A mismatch between firewall-cmd output and nft output means another tool also manages tables on the host, which must be resolved before proceeding. Cross check firewalld with nft output.

**Logging denied traffic**: Rich rules can log rejected packets at a chosen level, which helps prove denied tests in the journal without flooding logs. Logging decisions belong in the change plan because rate limited logging is a production consideration, not an afterthought. Log denies sparingly and review counts.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Inspect active zones, apply the permanent source restricted rule, reload, list rich rules, and test the service port. The test runs from the allowed monitoring network in the real window.

```bash
firewall-cmd --get-active-zones
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" source address="198.51.100.0/24" port protocol="tcp" port="9100" accept'
sudo firewall-cmd --reload
firewall-cmd --zone=public --list-rich-rules
curl -sS -m 5 -o /dev/null -w '%{http_code}\n' http://192.0.2.20:9100/metrics || true
```

get-active-zones proves the production interface sits in the intended zone before any rule is written, because a perfect rule in the wrong zone protects nothing. The permanent rich rule accepts TCP 9100 only from the monitoring source network, and reload moves permanent rules into the runtime set in one controlled step. Listing rich rules then confirms the source restriction survived translation, and nft output in the full procedure cross checks the kernel result. The curl test from the allowed network proves both the service listener and the path, while a parallel test from a denied network must fail according to the zone target, giving negative evidence that the restriction works. Rollback is the mirror image: remove the identical rich rule permanently, reload, list again, and retest from the allowed source to prove the opening is gone. Writing both directions into the ticket before the window starts is the habit this lesson teaches. Exam scenarios in this area reward source restricted permanent rules over broad runtime openings, and they punish selecting the trusted zone for a production interface or testing only from localhost, where loopback traffic never traverses the input rules being changed.

## Common pitfalls

- **Applying rules to the wrong zone.** Check get-active-zones and the interface binding first.
- **Testing only from allowed sources.** Denied source tests prove the restriction actually works.
- **Runtime only changes in a change window.** Permanent plus reload is the auditable sequence.
- **No written rollback.** Mirror commands belong in the plan before execution.
- **Testing from localhost.** Loopback does not prove input firewall behaviour for network clients.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For advanced firewalls: change windows, zones, and verification, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Zone binding: Print zone bindings with get-active-zones first.
- Default target: State the zone target in the change plan.
- Change sequencing: Permanent first, reload second, test third.
- Rollback commands: Write the remove command before applying.
- Backend verification: Cross check firewalld with nft output.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
