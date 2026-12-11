---
id: rhcsa-l-6.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-6.1]
lang: en
title: "IPv4 and IPv6 address configuration"
summary: "Configure IPv4 and IPv6 addresses on interfaces with NetworkManager and ip tools, persistently and at runtime."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip manual page (man7.org)"
    checked: 2026-12-11
    expect: ["address", "show"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss manual page (man7.org)"
    checked: 2026-12-11
    expect: ["socket", "statistics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server loses production connectivity after a network change. The administrator must inspect current addressing, correct the IPv4 address and gateway, add the required IPv6 address, and make the configuration survive reboot through NetworkManager connection profiles. Guessing gateways or editing runtime state only produces connectivity that evaporates at the next boot, which on a performance exam is scored identically to not configuring anything.

## What you need to know

### nmcli manages persistent connection profiles

NetworkManager stores connection profiles under /etc/NetworkManager/system-connections with addresses, gateways, DNS, and autoconnect behaviour. nmcli connection show lists profiles and their devices. nmcli connection modify changes ipv4.addresses, ipv4.gateway, ipv4.method, ipv6 settings, and dns servers persistently. nmcli connection up applies the profile at runtime. Editing runtime-only state with ip addr add proves reachability during diagnosis but vanishes at reboot, the central trap. Exam grading after reboot keys on profile correctness, so every runtime fix must be mirrored into the profile and reapplied.

Persist in the connection profile, then activate. Runtime-only fixes are rehearsal, not configuration.

### ip addr and ip route inspect the living state

ip addr show displays interfaces, addresses, scopes, and flags for IPv4 and IPv6. ip route shows the routing table with defaults, gateways, and metrics. ip -6 route covers IPv6 destinations including link-local addresses. These read only views diagnose mismatches between profile intent and kernel reality faster than any configuration reading. A profile can be perfect while the device is down, disconnected, or bound to another profile. The scenario diagnosis reads addresses and routes first, names the discrepancy, then fixes the profile that owns it.

Read kernel truth with ip before editing profiles. Intent and reality diverge exactly here.

### Static and DHCPv4/DHCPv6 methods differ in rendering

ipv4.method auto requests DHCPv4 addressing, dns handling, and routes. Manual method requires explicit addresses, gateway, and DNS servers. IPv6 method auto expects router advertisements with optional DHCPv6 for configuration, while manual, link-local only, and ignore are distinct registrations. Dual stack hosts commonly run IPv4 manual with IPv6 auto. Changing methods without setting the companion fields leaves half-configured profiles that activate partially. Exam tasks state the method implicitly through required addresses and gateways, which the administrator translates into complete profile settings rather than single field edits.

Set method and its companion fields together. Half-profiles activate partially and confuse grading.

### Link-local and global scopes explain reachability

IPv6 link-local addresses beginning fe80:: exist per interface without configuration and reach on-link neighbours only. Global unicast addresses route across the network through the default router learned from advertisements. IPv4 private ranges route within private networks through their gateways. Diagnosing reachability means matching address scope, route presence, and gateway reachability in order. Adding a global IPv6 address without a default route reaches nothing beyond the link. The scenario fix adds the address and confirms the IPv6 default route in the same change, then proves end to end ping to a global destination.

Address without route reaches neighbours only. Verify the default route for each family.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the dual-stack connectivity loss and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Correct a server's broken dual-stack configuration persistently.

1. Inspect addresses and routes for both families to localise the fault.
2. Read the active connection profile and identify wrong or missing fields.
3. Modify IPv4 manual settings and IPv6 address settings in the profile.
4. Reactivate the connection and verify addresses and default routes.
5. Reboot and prove addresses persist from the profile.

```bash
ip addr show
ip route show
ip -6 route show
nmcli connection show
nmcli connection show prod | grep -E "ipv4|ipv6" | head -20
nmcli connection modify prod ipv4.addresses 10.20.0.15/24 ipv4.gateway 10.20.0.1 ipv4.method manual
nmcli connection modify prod ipv6.addresses 2001:db8::15/64 ipv6.method manual
nmcli connection up prod
```

Kernel views with ip come first so the fault is named in reality rather than guessed from configuration. Profile modification sets method and companion fields together for both families, activation applies them, and the reboot proof afterwards is the graded persistence evidence. The global address pairs with route verification in the same breath.

| Question | Command | Proves |
|---|---|---|
| What addresses exist? | ip addr show | Kernel address state per interface |
| What is the default route? | ip route show | Gateway and metric per family |
| What will boot configure? | nmcli connection show NAME | Persistent profile fields |
| Did reboot keep it? | ip addr after reboot | Profile persistence |

## Common pitfalls

- **Runtime ip addr fixes only.** They vanish at reboot. Mirror into the NM profile.
- **Address without gateway.** Local reachability masks global failure. Verify default routes both families.
- **Method changed without companions.** Manual without addresses activates partially. Set fields together.
- **Debugging profiles without kernel views.** ip shows reality profiles intend. Read both.
- **Forgetting DNS fields.** Reachability without resolution fails applications. Configure DNS with addresses.

## Exam focus

- Inspect IPv4 and IPv6 state with ip tools.
- Configure addressing persistently through NetworkManager profiles.
- Distinguish static, DHCP, and link-local behaviours per family.
- Verify configuration survives reboot with kernel proof.

## Summary

- The dual-stack connectivity loss comes first: read the current state before changing anything.
- **nmcli manages persistent connection profiles**: NetworkManager stores connection profiles under /etc/NetworkManager/system-connections with addresses, gateways, DNS, and autoconnect behaviour.
- **ip addr and ip route inspect the living state**: ip addr show displays interfaces, addresses, scopes, and flags for IPv4 and IPv6.
- **Static and DHCPv4/DHCPv6 methods differ in rendering**: ipv4.
- **Link-local and global scopes explain reachability**: IPv6 link-local addresses beginning fe80:: exist per interface without configuration and reach on-link neighbours only.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
