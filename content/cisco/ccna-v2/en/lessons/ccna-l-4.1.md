---
id: ccna-l-4.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.1]
lang: en
title: "Device management access: local users and AAA with TACACS+ and RADIUS"
summary: "Securing device logins with local accounts and SSH, centralizing them with AAA, choosing TACACS+ or RADIUS, and keeping a working login when the central server is down."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc8907
    title: "RFC 8907, The TACACS+ Protocol (IETF)"
    checked: 2026-11-25
    expect: ["TACACS+"]
  - url: https://www.rfc-editor.org/rfc/rfc2865
    title: "RFC 2865, Remote Authentication Dial In User Service (RADIUS) (IETF)"
    checked: 2026-11-25
    expect: ["RADIUS"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, The Secure Shell (SSH) Transport Layer Protocol (IETF)"
    checked: 2026-11-25
    expect: ["SSH"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A company has 120 switches and routers, each with the same local "admin" password shared by six engineers. An engineer left last month, and nobody is sure where the password was written down. The security team opens a ticket with three requirements: every engineer gets an individual login, every configuration command is logged with the user's name, and engineers can still log in during an outage of the central authentication server. You must design the change, test it on two devices and then roll it out.

## What you need to know

### Why shared passwords fail

A shared account gives no accountability. Logs show "admin" changed a VLAN, not which person did it. When someone leaves, every device must be changed. The fix has two parts: individual accounts, and a central place to manage them.

### Local users and SSH

Even with a central server, every device needs a secure local setup, because the local account is the fallback.

```text
hostname core-sw1
ip domain name corp.example
username netops privilege 15 algorithm-type scrypt secret <password>
crypto key generate rsa modulus 3072
ip ssh version 2
line vty 0 15
 login local
 transport input ssh
 exec-timeout 10 0
```

- Use `secret` (stored as a hash), not `password`.
- SSH needs a hostname, a domain name and an RSA key pair.
- `transport input ssh` blocks Telnet, which sends credentials in clear text.
- `exec-timeout 10 0` closes idle sessions after ten minutes.
- `login block-for 120 attempts 3 within 60` slows password guessing by blocking logins for 120 seconds after three failures within 60 seconds.

### Privilege levels

IOS has privilege levels 0 to 15. Level 1 is user EXEC (limited show commands), level 15 is privileged EXEC (full access). A user created with `privilege 15` lands directly in privileged mode. Central authorization can assign levels per user.

### AAA

AAA stands for:

- **Authentication**: who are you?
- **Authorization**: what may you do?
- **Accounting**: what did you do?

With AAA, devices ask a central server, such as Cisco ISE or another TACACS+ or RADIUS server, to check credentials and permissions. Adding or removing an engineer happens in one place.

### TACACS+ and RADIUS

| | TACACS+ | RADIUS |
|---|---|---|
| Transport | TCP port 49 | UDP 1812 authentication, 1813 accounting (older 1645/1646) |
| Encryption | Whole packet body | Only the password field |
| AAA functions | Separate; supports per-command authorization | Authentication and authorization combined |
| Main use | **Device administration** | **Network access**: 802.1X, VPN, Wi-Fi |
| Standard | RFC 8907 | RFC 2865 and related RFCs |

For engineer logins with per-command logging, TACACS+ fits best.

### Method lists and fallback

A method list names the sources to try, in order. `group ADMIN-AAA local` means: ask the TACACS+ servers first, and use the local database **only if no server answers**. If a server answers and rejects the login, the device does not try local. That rule protects you: an attacker cannot bypass a central rejection by guessing a local password, yet engineers can still log in when the servers are down.

### Accounting records in practice

Command accounting turns the AAA server into an audit trail. Each record holds the device, the user, the time, the privilege level and the command text, for example a `vlan 30` entered by user dana on core-sw1 at 14:02. When a change causes an outage, the team searches these records instead of guessing who did what. Keep the records on the server for as long as your audit policy requires, and protect them like any other security log.

## How it works in practice

### The TACACS+ configuration

```text
aaa new-model
tacacs server ISE1
 address ipv4 10.0.0.60
 key <shared-secret>
tacacs server ISE2
 address ipv4 10.0.1.60
 key <shared-secret>
aaa group server tacacs+ ADMIN-AAA
 server name ISE1
 server name ISE2
 ip tacacs source-interface Loopback0
aaa authentication login default group ADMIN-AAA local
aaa authorization exec default group ADMIN-AAA local
aaa authorization commands 15 default group ADMIN-AAA local
aaa accounting exec default start-stop group ADMIN-AAA
aaa accounting commands 15 default start-stop group ADMIN-AAA
```

- `aaa new-model` turns on AAA. From that moment, the default method lists apply to VTY lines.
- Two servers give redundancy; the device tries the second if the first does not answer.
- The source interface makes requests come from a fixed loopback address, which the server has as its client entry.
- Command accounting at level 15 sends every privileged command, with the user name, to the server.

### Protecting the console

Many teams keep the console on local authentication so a broken AAA setup can never lock them out:

```text
aaa authentication login CONSOLE local
line con 0
 login authentication CONSOLE
```

### The RADIUS equivalent

Where only RADIUS is available, the structure is the same:

```text
radius server RAD1
 address ipv4 10.0.0.61 auth-port 1812 acct-port 1813
 key <shared-secret>
aaa group server radius NET-AAA
 server name RAD1
aaa authentication login default group NET-AAA local
```

RADIUS does not offer per-command authorization like TACACS+, so the command logging requirement points to TACACS+.

### Testing before rollout

Keep a second SSH session open while you change AAA, so a mistake does not lock you out. Then test:

```text
core-sw1# test aaa group ADMIN-AAA netops <password> new-code
User was successfully authenticated.
core-sw1# show aaa servers
```

`show aaa servers` shows each server's state and request counters. To test fallback, block TCP 49 to both servers from the test switch in a lab, then confirm the local account still works.

### Rolling out

After testing on two devices, the team pushes the same block to all 120 devices with an automation tool, removes the shared "admin" account, and keeps one local emergency account whose secret is stored in the company password vault.

## Common pitfalls

- **Enabling `aaa new-model` without a method list or local user.** You can lock yourself out of the VTY lines.
- **Expecting fallback to local after a rejection.** Fallback happens only when servers do not respond.
- **Using RADIUS for per-command authorization.** TACACS+ is the protocol that separates and controls commands.
- **Leaving Telnet open.** Use `transport input ssh` on VTY lines.
- **Using `password` instead of `secret`.** Store credentials as hashes.

## Exam focus

- Configure local users with secrets, SSH version 2 and VTY lines limited to SSH.
- Explain authentication, authorization and accounting.
- Compare TACACS+ and RADIUS by transport, encryption and typical use.
- Read an AAA method list and predict fallback behavior.
- Configure a device as a TACACS+ or RADIUS client for management logins.

## Summary

- Individual accounts and AAA replace shared passwords and give accountability.
- Local users with hashed secrets and SSH remain the fallback.
- TACACS+ uses TCP 49, encrypts the whole body and supports command authorization.
- RADIUS uses UDP 1812 and 1813, encrypts only the password and is common for network access.
- `group NAME local` falls back to local accounts only when the servers are unreachable.
