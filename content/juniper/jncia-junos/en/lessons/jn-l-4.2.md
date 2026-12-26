---
id: jn-l-4.2
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-4.2]
lang: en
title: "Lab: building a basic Junos configuration step by step"
summary: "A guided initial build of a branch router: system identity, users, an interface address, a default route, NTP, syslog, SNMP and SSH, checked and committed safely with a rescue configuration saved at the end."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/task/routing-engine-single-initial-configuration.html
    title: "Initial configuration on a device with a single Routing Engine (Juniper documentation)"
    checked: 2026-11-24
    expect: ["host-name"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/user-access/topics/topic-map/junos-os-user-accounts.html
    title: "User accounts (Juniper documentation)"
    checked: 2026-11-24
    expect: ["user account"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-fundamentals/topics/topic-map/logical-interfaces.html
    title: "Logical interfaces (Juniper documentation)"
    checked: 2026-11-24
    expect: ["unit"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/time-mgmt/topics/concept/ntp-time-servers.html
    title: "NTP time servers (Juniper documentation)"
    checked: 2026-11-24
    expect: ["NTP"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/network-mgmt/topics/topic-map/configure-snmp-in-junos-os.html
    title: "Configure SNMP in Junos OS (Juniper documentation)"
    checked: 2026-11-24
    expect: ["SNMP"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
You have console access to a factory-fresh branch router, `branch-07`, in a small regional office. The change ticket CHG-3105 lists the build: hostname, root password, an admin account for the network team, address 192.0.2.1/24 on `ge-0/0/0` toward the provider, a default route to 192.0.2.254, NTP from 10.0.0.10, syslog to 10.0.0.20, a read-only SNMP community for the NMS at 10.0.0.50, and SSH with root login denied. The office opens tomorrow. You will build everything in one candidate, review it, commit with a safety net, verify, and save a rescue configuration.
:::

## What you need to know

### Why build in one candidate

Junos lets you stage the whole build before anything takes effect. That has two benefits on a new device. You can review the full change with `show | compare` before the first commit, and the first commit validates everything together, so a missing dependency shows up as one clear error instead of a half-working device.

### The order of work

The order below is a habit, not a rule. Identity and access first, so you never lose the device; interfaces and routing next; services last; then review, commit and verify.

| Step | Area | Key statements |
|---|---|---|
| 1 | Access the CLI | `cli`, `configure` |
| 2 | Identity and access | `host-name`, `root-authentication`, `login user`, `services ssh` |
| 3 | Interfaces | `interfaces ge-0/0/0 unit 0 family inet address` |
| 4 | Routing | `routing-options static route 0.0.0.0/0` |
| 5 | Services | `ntp`, `syslog`, `snmp`, `name-server` |
| 6 | Review and commit | `show` piped to `compare`, `commit check`, `commit confirmed` |
| 7 | Protect | `request system configuration rescue save` |

### Hashed passwords

When you use `plain-text-password`, Junos prompts for the password and stores an encrypted hash, shown as `encrypted-password "$6$..."` in the configuration. If you copy a configuration between devices, the hash moves with it and the password still works, without the clear text ever appearing.

### Choosing the management path

This build manages the router in band, through the WAN address. Larger sites often use a dedicated out-of-band management interface, such as `fxp0` or `em0`, connected to a separate management network. Out-of-band access keeps working when the production network is broken, which is exactly when you need it most. If the device has such a port, give it an address in the management subnet and make sure the NOC can reach it before the production cabling goes live.

### What the first commit checks

When you commit, Junos checks syntax and consistency for the whole candidate. Typical errors on a first build are a missing root password, a reference to a filter or policy that does not exist, and a statement that the platform does not support. The error message names the hierarchy level, for example `[edit system]`, so you can go straight to the line. Fix it, run `commit check` again, and only then commit for real. A clean `commit check` before a change window saves time, because you can prepare and validate the candidate days in advance with a saved file and `load merge`.

### Keeping the build reusable

Once the build works, save it as a template. `show configuration | display set | save /var/tmp/branch-template.txt` writes it as set commands. Remove the device-specific lines, such as hostname and addresses, and the file becomes the starting point for the next branch.

## How it works in practice

### Step 1: enter the CLI

```text
login: root
root@% cli
root> configure
Entering configuration mode
[edit]
root#
```

### Step 2: identity and access

```text
set system host-name branch-07
set system root-authentication plain-text-password
set system login user netadmin class super-user authentication plain-text-password
set system services ssh root-login deny
```

### Step 3: interface

```text
set interfaces ge-0/0/0 description "WAN to provider, circuit 88-1021"
set interfaces ge-0/0/0 unit 0 family inet address 192.0.2.1/24
```

The description is a physical property. The address belongs to unit 0, family inet.

### Step 4: default route

```text
set routing-options static route 0.0.0.0/0 next-hop 192.0.2.254
```

The next hop is on the directly connected 192.0.2.0/24, so the route can resolve and become active.

### Step 5: services

```text
set system name-server 10.0.0.53
set system ntp server 10.0.0.10
set system syslog host 10.0.0.20 any notice
set system syslog file messages any notice
set snmp community nms-ro authorization read-only
set snmp community nms-ro clients 10.0.0.50/32
```

The SNMP lines are an SNMPv2c example limited to one NMS address. Where the NMS supports SNMPv3, use it instead.

### Step 6: review and commit

```text
[edit]
root# show | compare
root# commit check
configuration check succeeds
root# commit confirmed 10 comment "CHG-3105 initial build"
commit confirmed will be automatically rolled back in 10 minutes unless confirmed
commit complete
```

Now open an SSH session from the NOC as `netadmin`. If it works, confirm:

```text
root# commit comment "CHG-3105 confirmed"
root# exit
```

### Step 7: verify and protect

```text
netadmin@branch-07> show interfaces ge-0/0/0 terse
netadmin@branch-07> show route 0.0.0.0/0
netadmin@branch-07> show ntp associations
netadmin@branch-07> ping 10.0.0.20 count 3
netadmin@branch-07> show system commit
netadmin@branch-07> request system configuration rescue save
```

`show route` should show the static default route as active (`*`). `show ntp associations` should show the server; it can take a few minutes to synchronize. `show system commit` gives evidence for the ticket, with both commits and their comments.

### Validate dependencies, then validate behavior

A successful `commit check` establishes that Junos accepts the candidate's syntax and supported configuration relationships. It does not prove that a cable reaches the intended provider, that an NTP server responds, or that the NOC can open an SSH session. Keep those evidence types separate in the ticket. Configuration review answers whether the candidate matches the requested design; operational checks answer whether the deployed device behaves as expected.

For this build, the route depends on the interface address being present on the same connected network as `192.0.2.254`. If the gateway is changed in the ticket, review the interface prefix and the route together. A valid-looking static route can remain inactive if its next hop is not reachable through an active connected route. `show route 0.0.0.0/0` is the appropriate way to inspect whether the default route became active. Do not treat successful management login as proof that every service destination is reachable; test each approved endpoint separately.

The `commit confirmed` timer protects a remote change when management access might be lost. It is not a substitute for a review or a verification plan. Before the timer expires, open the second NOC session, confirm the expected hostname, and check the interface, route, NTP and logging path. The follow-up `commit` confirms the candidate; if the engineer does not confirm in time, Junos reverts it. Keep the console available when possible, and tell the change owner exactly which checks are required before confirmation.

A rescue save belongs after the intended configuration is active and verified. Saving too early can preserve an incomplete baseline. Save after the team has confirmed that the device is reachable and the requested services work, then note the change identifier and time in the record. A reusable template should omit device-specific values and should be reviewed before loading on a new platform. The hostname, provider address, next hop, SNMP client, and interface description all need to be supplied from that branch's approved plan rather than copied blindly.

:::predict Evidence: `192.0.2.1/24` is on `ge-0/0/0.0`, the proposed next hop is `192.0.2.254`, and the remote change uses `commit confirmed 10`. What must be checked before confirming the commit?
Answer: confirm the candidate and reachable next hop, then use a second NOC session to verify management access and the requested route and services before issuing the confirming commit.
:::

:::warning Common pitfalls
- **Committing without a root password.** The first commit on a factory-default device fails until root authentication exists.
- **Typing the password on the command line.** Use `plain-text-password` and answer the prompt, so the clear text is never stored or logged.
- **Using a next hop that is not on a connected subnet.** The static route stays inactive. Check `show route 0.0.0.0/0` and `show route hidden` if it does not appear.
- **Forgetting to confirm `commit confirmed`.** The device rolls back after the timer and the build seems to vanish.
- **Skipping the rescue save.** Without it, `rollback rescue` has nothing to load later.
- **Leaving SNMP open to any client.** Limit communities with `clients` and prefer SNMPv3.
:::

:::exam-lens Exam focus
- Configure system identity, users, an interface address and a static default route with correct `set` syntax.
- Place an IPv4 address under `unit <n> family inet address`.
- Review with `show | compare` and validate with `commit check` before commit.
- Use `commit confirmed` as a safety net and know it must be confirmed.
- Save a rescue configuration after a successful build.
:::

## Summary

- Build the whole configuration in one candidate, then review and commit once.
- Identity and access come first: hostname, root password, named admin, SSH with root login denied.
- Interface addresses go on units; physical details like descriptions go on the interface.
- A static default route needs a reachable next hop.
- `commit confirmed` protects remote access; confirm it with a second commit.
- Save a rescue configuration when the build is verified.
