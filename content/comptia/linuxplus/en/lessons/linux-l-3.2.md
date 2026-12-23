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
  - url: https://firewalld.org/documentation/man-pages/firewall-cmd.html
    title: "firewall-cmd manual (firewalld)"
    checked: 2026-12-12
    expect: ["--permanent"]
  - url: https://manpages.ubuntu.com/manpages/noble/man8/ufw.8.html
    title: "Ubuntu 24.04 LTS ufw manual"
    checked: 2026-12-23
    expect:
      - "just show the changes"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Limit an application port to approved monitoring clients
During the approved firewall change window, the team must allow the monitoring service to reach the application port from the management subnet only, while keeping the port closed to every other source. The host runs firewalld, and the previous administrator left a runtime only rule that disappeared at reboot, causing a repeat outage. The ticket requires the permanent rule, a reload, proof from firewall-cmd list output, and a neighbour test from the management subnet. A second host uses ufw, and the change notes must cover both tools without confusing runtime rules with permanent rules.
:::

## Firewall managers, zone policy and source scope

### Packets, ports and connection state

**Zones and default policy**: firewalld organises rules into zones matched by interface or source subnet, with a default zone policy of rejecting unmatched incoming traffic. A rule added to the wrong zone works for one source and not another, which is why zone selection appears in nearly every firewall scenario. Name the zone and its sources before adding rules.

**Runtime versus permanent**: firewalld keeps runtime rules active now and permanent rules written to configuration for reload and reboot, and --runtime-to-permanent copies the live set into permanent storage. Adding a rule without --permanent creates the disappearing rule symptom from the previous outage. Use --permanent then reload, or save runtime deliberately.

**Services and ports**: Rich rules and service definitions name ports such as 8080/tcp, while the add-service form opens the packaged set for a named service. Port definitions must match protocol as well as number, so 8080/tcp and 8080/udp are different openings. State port and protocol together.

| Action | firewalld | ufw |
|---|---|---|
| Allow port | firewall-cmd --permanent --add-port | ufw allow 8080/tcp |
| Reload or apply | firewall-cmd --reload | ufw reload or enable |
| List rules | firewall-cmd --list-all | ufw status numbered |
| Save permanent | Permanent flag or runtime to permanent | Stored automatically |

### firewalld, nftables and ufw roles

**Rich rules for sources**: A rich rule can restrict a port to a source network, which implements the management only requirement in this ticket. The source address in the rule restricts who may connect, while the target and logging options decide what happens to everyone else. Use rich rules when source matters.

**nftables as the engine**: nftables is the modern kernel packet filtering framework that firewalld and many distributions build on, managed with nft list ruleset to read the live rules. Reading nft output verifies the backend even when the front end tool differs between hosts. Verify with nft list ruleset as a cross check.

**ufw on Debian family hosts**: ufw provides a simpler front end with allow rules expressed by port, protocol, and optional source, storing rules under /etc/ufw. ufw status numbered lists rules with numbers that are handy for deletion, and rules apply immediately once enabled. Use ufw status numbered before deleting rules.

## Apply the restricted rule and test both clients

Add a permanent rich rule that accepts TCP port 8080 only from the management subnet, reload firewalld to activate it, then list the rich rules and cross check the nftables backend.

```bash
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" source address="192.0.2.0/24" port protocol="tcp" port="8080" accept'
sudo firewall-cmd --reload
firewall-cmd --zone=public --list-rich-rules
sudo nft list ruleset | head -n 40
```

The rich rule restricts acceptance to sources inside 192.0.2.0/24, which is the management subnet in the ticket, while other sources are evaluated against the remaining zone rules and policy. The --permanent flag writes the rule to persistent configuration, and the reload replaces runtime policy with permanent configuration and retains connection state according to the firewalld reload behavior. Listing rich rules on the zone proves the rule with its source restriction is present, and nft list ruleset shows the kernel level result regardless of which front end wrote it. A test from a management host should succeed with curl or a TCP check, while a test from an unrelated subnet should time out or be refused according to policy, and both results belong in the ticket. On the ufw host the equivalent is ufw allow from the management source to port 8080 proto tcp, followed by ufw status. The classic failure this lesson prevents is the runtime only rule that vanishes at reboot, plus the overly broad permanent opening to 0.0.0.0/0 that passes the functional test and fails the security review. Exam scenarios therefore ask not only which command opens a port, but where the rule lives, how long it persists, and which sources it admits.

### Preview the equivalent ufw rule on an Ubuntu host

Ubuntu 24.04 LTS's ufw manual provides `--dry-run` to print the proposed changes without applying them. The example uses an IPv4 documentation range for the management source. Run the preview on an Ubuntu host managed by ufw and compare the proposed protocol, source prefix, destination port and rule direction with the security ticket. The existing firewalld host should continue to use its own manager for the same policy requirement.

```console
$ sudo ufw --dry-run allow in proto tcp from 192.0.2.0/24 to any port 8080
```

A correctly scoped allow rule is only one part of an exclusive access policy. Check the default handling of incoming traffic and the presence of broader rules that already accept the same port. A deny on an unrelated interface does not cancel a broader allow in the zone receiving the traffic. If the service is listening on IPv6, the IPv4 source restriction does not establish an IPv6 policy. Inspect both address families and document the intended treatment for each before claiming the port is closed to every other source.

Confirm the listener before applying the firewall change. If the application listens only on loopback or is down, a strict negative test from an unauthorized client will fail for reasons unrelated to that rule. A valid acceptance test uses both an approved client and a denied client on representative paths, with the same destination address and port and a freshly established connection. Record the client addresses as seen at the firewall, because a proxy or translating router may change the observed source.

For the approved policy on firewalld, compare the effective rich rule and the interface's active zone. Treat the runtime listing as evidence for what traffic meets now and the permanent listing as evidence for what will be loaded after reload. Keep a separate management path available during remote firewall changes and verify access again after the approved persistence test.

## Broad allows and incorrect zone assumptions

- **Adding runtime only rules.** They vanish at reload or reboot unless saved as permanent.
- **Opening a port to all sources.** Use rich rules or ufw from source forms for management access.
- **Forgetting the protocol.** TCP and UDP openings are independent.
- **Reloading firewalld without checking permanent rules.** Reload replaces runtime with permanent state.
- **Testing only from the server itself.** Verify from the source subnet the rule is meant to serve.

:::exam-lens Choose the manager that owns the policy
Confirm the right zone and address family before applying a source-restricted rule. Prove permitted and denied paths with representative clients.
:::

## Prove allowed access and expected denial

- Zones and default policy: Name the zone and its sources before adding rules.
- Runtime versus permanent: Use --permanent then reload, or save runtime deliberately.
- Services and ports: State port and protocol together.
- Rich rules for sources: Use rich rules when source matters.
- nftables as the engine: Verify with nft list ruleset as a cross check.
