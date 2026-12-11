---
id: rhcsa-l-6.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-6.2]
lang: en
title: "Hostname resolution"
summary: "Configure hostname resolution through the hostname, /etc/hosts, DNS settings, and the name service switch order."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip manual page (man7.org)"
    checked: 2026-12-11
    expect: ["address", "show"]
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Clients reach the server by IP but not by name, and the server resolves its own name to the wrong address after a move. Resolution involves the static hostname, the hosts file, DNS servers from NetworkManager, and glibc switching order. Each layer can silently override the others. The administrator must make local name, short name, and fully qualified name all resolve correctly for local processes and remote clients alike.

## What you need to know

### The static hostname anchors local identity

hostnamectl set-hostname writes /etc/hostname, the static name read at boot. Short names and fully qualified domain names both derive from it. The name should be valid DNS label structure and match DNS records to avoid split-brain identity. Local processes, sudo, and mail tools embed the hostname in behaviour. Changing the hostname at runtime with the hostname command alone does not persist. Exam verification reads hostnamectl output and /etc/hostname together. A server that cannot name itself correctly breaks Kerberos, certificates, and cluster membership in ways that present as application faults.

Static hostname persists in /etc/hostname. Runtime-only changes evaporate.

### /etc/hosts provides local overrides

The hosts file maps names to addresses for local resolution before DNS in default switching order. Entries for the server's own FQDN and short name pointing at its primary address prevent slow or wrong self-resolution. The 127.0.0.1 localhost line and ::1 ip6-localhost conventions have their own semantics. Stale hosts entries after IP changes are a classic outage cause, overriding correct DNS with confident wrong answers. Verification uses getent hosts, which follows the same NSS paths applications use, rather than ping alone which may shortcut differently.

Hosts entries override DNS locally. Stale lines beat fresh records every time.

### NSS order decides which source wins

The hosts line in /etc/nsswitch.conf orders sources such as files, dns, and mdns per database. Files before dns means local overrides win. myhostname synthesises local identity answers. Changing order changes resolution behaviour system-wide, a powerful and risky edit. getent hosts name demonstrates the effective order empirically. Exam tasks may plant resolution faults in hosts files or switching configuration, graded by getent output. Reading nsswitch before editing hosts prevents fixing the wrong layer.

Order in nsswitch.conf decides winners. Read it before blaming records.

### DNS settings flow from NetworkManager

Connection profiles carry ipv4.dns and ipv6.dns servers into /etc/resolv.conf through NetworkManager management. resolvectl on systemd-resolved systems shows per-link DNS state where resolved is in play. Name resolution for the server's own services depends on these servers plus search domains. Testing with dig or host queries the DNS layer specifically, separated from hosts overrides. The complete fix sets hostname, hosts entries, DNS servers in the profile, and verifies each layer: getent for NSS path, dig for DNS truth, and remote client resolution for the published name.

Test layers separately: getent for NSS, dig for DNS, remote query for publication.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the moved server name resolution and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Make a moved server resolve correctly locally and remotely.

1. Set the static hostname correctly and verify with hostnamectl.
2. Correct /etc/hosts entries for FQDN, short name, and localhost lines.
3. Set DNS servers in the NetworkManager profile and apply.
4. Verify with getent hosts, dig against the DNS server, and nsswitch order review.
5. Confirm remote resolution of the published name from a client viewpoint.

```bash
hostnamectl set-hostname appserver1.example.com
hostnamectl --static
cat /etc/hosts
getent hosts appserver1.example.com
nmcli connection modify prod ipv4.dns "10.20.0.53 10.20.0.54"
grep hosts /etc/nsswitch.conf
resolvectl status | head -20
```

Static hostname persistence is proven through hostnamectl reading /etc/hostname. Hosts entries are inspected for stale overrides before DNS is blamed. getent follows the NSS switching path applications actually use, while the profile DNS change feeds resolv.conf through NetworkManager. Layer by layer verification replaces hopeful single fixes.

| Layer | Answers locally? | Change by |
|---|---|---|
| Static hostname | Own identity yes | hostnamectl set-hostname |
| /etc/hosts files | Yes, first by default | Edit entries, remove stale lines |
| DNS servers | Via resolv.conf | NM profile dns fields |
| NSS order | Decides winners | /etc/nsswitch.conf hosts line |

## Common pitfalls

- **Runtime hostname only.** Reboot restores /etc/hostname. Persist statically.
- **Stale hosts entries overriding DNS.** Confident wrong answers beat fresh records. Audit the file.
- **Blaming DNS for NSS faults.** getent and dig answer different layers. Test separately.
- **Forgetting self-resolution entries.** Servers resolving their own FQDN wrong break Kerberos and TLS. Add both names.
- **Editing resolv.conf directly.** NetworkManager regenerates it. Change DNS in the profile.

## Exam focus

- Set static hostnames persistently with hostnamectl.
- Manage /etc/hosts for local resolution overrides correctly.
- Understand NSS order and verify with getent.
- Configure DNS servers through connection profiles and verify per layer.

## Summary

- The moved server name resolution comes first: read the current state before changing anything.
- **The static hostname anchors local identity**: hostnamectl set-hostname writes /etc/hostname, the static name read at boot.
- **/etc/hosts provides local overrides**: The hosts file maps names to addresses for local resolution before DNS in default switching order.
- **NSS order decides which source wins**: The hosts line in /etc/nsswitch.
- **DNS settings flow from NetworkManager**: Connection profiles carry ipv4.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
