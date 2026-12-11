---
id: rhcsa-l-8.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.1]
lang: en
title: "Firewalld zones, services, and persistent rules"
summary: "Restrict network access using firewalld and firewall-cmd with zones, services, runtime and permanent configuration."
origin: ai-draft
sources:
  - url: https://firewalld.org/documentation/man-pages/firewall-cmd.html
    title: "firewall-cmd manual (firewalld.org)"
    checked: 2026-12-11
    expect: ["manage the runtime and permanent configurations", "Print default zone"]
  - url: https://firewalld.org/documentation/man-pages/firewalld.zone.html
    title: "firewalld.zone manual (firewalld.org)"
    checked: 2026-12-11
    expect: ["A firewalld zone configuration file contains", "firewalld.zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server must expose HTTPS to the office network, keep SSH available only from the jump host, and block everything else. The administrator assigns the interface to the correct zone, opens the https service permanently, adds a rich rule for SSH from the jump host address, and proves the ruleset survives reload and reboot. Firewall configuration that lives only in runtime memory evaporates at the worst possible moment.

## What you need to know

### Zones classify interfaces by trust level

Each connection and interface belongs to one zone: public, internal, trusted, dmz, block, drop, home, work, or custom zones. Zones define default policies for ingress traffic. firewall-cmd --get-active-zones shows assignments. Assigning the interface to a zone changes which services are reachable without touching individual rules. The default zone is public unless changed deliberately. Zone assignment through NetworkManager connection zone settings persists across reboots, while runtime-only zone binding with firewall-cmd --zone --change-interface covers the session. Graded persistence checks the connection profile zone or permanent zone configuration accordingly.

Zone assignment is the coarse policy. Services and rules refine it per zone.

### Services open named ports coherently

Predefined services bundle ports and protocols: https opens 443/tcp, ssh opens 22/tcp. Adding a service to the current zone opens its ports together. Removing closes them together. Runtime additions apply immediately and vanish on reload. Permanent additions with --permanent write the persistent configuration and require a reload to take effect. Exam verification parses firewall-cmd --list-services output under the correct zone and checks permanent files after reboot. The scenario opens https permanently in the internal zone while leaving the default public zone untouched for this interface role.

Permanent means reload to apply. Runtime means apply until reload. Name which you changed.

### Rich rules restrict by source and action

Rich rules match source addresses, destinations, services, ports, and actions such as accept, reject, or drop with precision beyond service lists. The SSH restriction to the jump host address is a rich rule: family ipv4, source address, service ssh, action accept, placed in the interface zone. Ordering and logging options exist for audit needs. Rich rules persist permanently with the same runtime and permanent split. Verification lists rich rules explicitly because service listings alone hide them. Source-restricted access is the professional default for administrative ports.

Rich rules are where source restrictions live. List them explicitly during verification.

### Reload and reboot prove persistence

firewall-cmd --reload replaces runtime configuration with permanent configuration, discarding runtime-only changes. This is both the activation step for permanent edits and the destroyer of runtime experiments. Reboot loads permanent configuration from the start. The administrator sequence for durable changes is permanent edit, reload, list verification, then reboot proof through active zones, services, and rich rules. Exam graders inspect permanent configuration files under /etc/firewalld after reboot, so runtime-only brilliance scores zero. Persistence discipline mirrors every other service lesson in this course.

Permanent, reload, verify, reboot. Four steps or the rule is temporary.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the jump-host-only SSH restriction and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Restrict a server to HTTPS for the office and SSH from the jump host only, persistently.

1. Identify the interface, its connection, and its current zone assignment.
2. Assign the interface zone persistently through the connection profile.
3. Open the https service permanently in that zone and reload.
4. Add the source-restricted SSH rich rule permanently and reload again.
5. Verify services and rich rules, reboot, and prove the ruleset persists.

```bash
firewall-cmd --get-active-zones
nmcli connection show prod | grep zone
firewall-cmd --permanent --zone=internal --add-service=https
firewall-cmd --permanent --zone=internal --add-rich-rule='rule family="ipv4" source address="10.20.0.10" service name="ssh" accept'
firewall-cmd --reload
firewall-cmd --zone=internal --list-services
firewall-cmd --zone=internal --list-rich-rules
```

Zone assignment through the connection profile persists the boundary decision. The https service and SSH rich rule are written permanently, reload activates them, and explicit listings prove services and rich rules separately because each listing hides the other category. Reboot verification afterwards is the persistence grade.

| Operation | Runtime | Permanent |
|---|---|---|
| Add service | Applies now, lost on reload | --permanent plus reload |
| Rich rule | Applies now if added live | --permanent plus reload |
| Zone assignment | firewall-cmd change-interface session | NM connection zone field |
| Reload | Discards runtime-only edits | Activates permanent configuration |

## Common pitfalls

- **Runtime-only rules.** Reload and reboot erase them. Write permanent and reload.
- **Permanent edits without reload.** Inert until reload. Activate deliberately.
- **Wrong zone edits.** Rules apply per zone. Confirm active zone for the interface first.
- **Opening SSH to all sources.** Rich rules restrict by source. Default deny elsewhere.
- **Verifying services only.** Rich rules hide from service listings. List rich rules explicitly.

## Exam focus

- Assign interfaces to firewall zones persistently.
- Open services permanently and activate with reload.
- Restrict administrative access with source rich rules.
- Prove rulesets survive reload and reboot.

## Summary

- The jump-host-only ssh restriction comes first: read the current state before changing anything.
- **Zones classify interfaces by trust level**: Each connection and interface belongs to one zone: public, internal, trusted, dmz, block, drop, home, work, or custom zones.
- **Services open named ports coherently**: Predefined services bundle ports and protocols: https opens 443/tcp, ssh opens 22/tcp.
- **Rich rules restrict by source and action**: Rich rules match source addresses, destinations, services, ports, and actions such as accept, reject, or drop with precision beyond service lists.
- **Reload and reboot prove persistence**: firewall-cmd --reload replaces runtime configuration with permanent configuration, discarding runtime-only changes.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
