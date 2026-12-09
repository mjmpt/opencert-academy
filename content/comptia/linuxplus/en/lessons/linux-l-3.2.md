---
id: linux-l-3.2
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.2]
lang: en
title: "Configuring firewalls with firewalld, nftables, and ufw"
summary: "Open and restrict ports with firewalld, nftables, and ufw, persist rules safely, and verify reachability from the correct zone."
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

During the approved firewall change window, the team must allow the monitoring service to reach the application port from the management subnet only, while keeping the port closed to every other source. The host runs firewalld, and the previous administrator left a runtime only rule that disappeared at reboot, causing a repeat outage. The ticket requires the permanent rule, a reload, proof from firewall-cmd list output, and a neighbour test from the management subnet. A second host uses ufw, and the change notes must cover both tools without confusing runtime rules with permanent rules.

## What you need to know

### Core ideas for this ticket


**Zones and default policy**: firewalld organises rules into zones matched by interface or source subnet, with a default zone policy of rejecting unmatched incoming traffic. A rule added to the wrong zone works for one source and not another, which is why zone selection appears in nearly every firewall scenario. Name the zone and its sources before adding rules.

**Runtime versus permanent**: firewalld keeps runtime rules active now and permanent rules written to configuration for reload and reboot, and --runtime-to-permanent copies the live set into permanent storage. Adding a rule without --permanent creates the disappearing rule symptom from the previous outage. Use --permanent then reload, or save runtime deliberately.

**Services and ports**: Rich rules and service definitions name ports such as 8080/tcp, while the add-service form opens the packaged set for a named service. Port definitions must match protocol as well as number, so 8080/tcp and 8080/udp are different openings. State port and protocol together.

| Action | firewalld | ufw |
|---|---|---|
| Allow port | firewall-cmd --permanent --add-port | ufw allow 8080/tcp |
| Reload or apply | firewall-cmd --reload | ufw reload or enable |
| List rules | firewall-cmd --list-all | ufw status numbered |
| Save permanent | Permanent flag or runtime to permanent | Stored automatically |

### How the pieces fit together

**Rich rules for sources**: A rich rule can restrict a port to a source network, which implements the management only requirement in this ticket. The source address in the rule restricts who may connect, while the target and logging options decide what happens to everyone else. Use rich rules when source matters.

**nftables as the engine**: nftables is the modern kernel packet filtering framework that firewalld and many distributions build on, managed with nft list ruleset to read the live rules. Reading nft output verifies the backend even when the front end tool differs between hosts. Verify with nft list ruleset as a cross check.

**ufw on Debian family hosts**: ufw provides a simpler front end with allow rules expressed by port, protocol, and optional source, storing rules under /etc/ufw. ufw status numbered lists rules with numbers that are handy for deletion, and rules apply immediately once enabled. Use ufw status numbered before deleting rules.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Add a permanent rich rule that accepts TCP port 8080 only from the management subnet, reload firewalld to activate it, then list the rich rules and cross check the nftables backend.

```bash
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" source address="192.0.2.0/24" port protocol="tcp" port="8080" accept'
sudo firewall-cmd --reload
firewall-cmd --zone=public --list-rich-rules
sudo nft list ruleset | head -n 40
```

The rich rule restricts acceptance to sources inside 192.0.2.0/24, which is the management subnet in the ticket, while other sources fall through to the zone default policy. The --permanent flag writes the rule to persistent configuration, and the reload applies permanent rules to the runtime set without dropping existing connections unnecessarily. Listing rich rules on the zone proves the rule with its source restriction is present, and nft list ruleset shows the kernel level result regardless of which front end wrote it. A test from a management host should succeed with curl or a TCP check, while a test from an unrelated subnet should time out or be refused according to policy, and both results belong in the ticket. On the ufw host the equivalent is ufw allow from the management source to port 8080 proto tcp, followed by ufw status. The classic failure this lesson prevents is the runtime only rule that vanishes at reboot, plus the overly broad permanent opening to 0.0.0.0/0 that passes the functional test and fails the security review. Exam scenarios therefore ask not only which command opens a port, but where the rule lives, how long it persists, and which sources it admits.

## Common pitfalls

- **Adding runtime only rules.** They vanish at reload or reboot unless saved as permanent.
- **Opening a port to all sources.** Use rich rules or ufw from source forms for management access.
- **Forgetting the protocol.** TCP and UDP openings are independent.
- **Reloading firewalld without checking permanent rules.** Reload replaces runtime with permanent state.
- **Testing only from the server itself.** Verify from the source subnet the rule is meant to serve.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For configuring firewalls with firewalld, nftables, and ufw, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Zones and default policy: Name the zone and its sources before adding rules.
- Runtime versus permanent: Use --permanent then reload, or save runtime deliberately.
- Services and ports: State port and protocol together.
- Rich rules for sources: Use rich rules when source matters.
- nftables as the engine: Verify with nft list ruleset as a cross check.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
