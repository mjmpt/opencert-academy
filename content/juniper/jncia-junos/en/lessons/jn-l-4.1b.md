---
id: jn-l-4.1b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-4.1]
lang: en
title: "User accounts, login classes and authentication methods"
summary: "How Junos defines local users, what the predefined login classes allow, how custom classes and permission flags work, and how RADIUS, TACACS+ and the authentication order fit together."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/user-access/topics/topic-map/junos-os-login-class-overview.html
    title: "Login classes overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["super-user", "operator", "read-only", "unauthorized"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/user-access/topics/topic-map/junos-os-user-accounts.html
    title: "User accounts (Juniper documentation)"
    checked: 2026-11-24
    expect: ["user account"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An internal audit finds that everyone in the network team logs in to the core routers as `root` with the same password, and that the outsourced monitoring company has an account with full rights. The audit report gives the team 30 days to fix three findings: named accounts for every engineer, read-only access for the monitoring company, and central authentication through the corporate TACACS+ servers, with a local fallback if those servers are down. The network lead assigns the ticket and asks for a design that is simple to review.
:::

## What you need to know

### Local user accounts

Users are defined under `[edit system login]`. Each user has:

- a **name**, such as `jsmith`;
- a **class**, which decides what the user may do;
- **authentication**: an encrypted password, one or more SSH public keys, or both;
- optional details such as `full-name` and `uid`.

```text
set system login user jsmith full-name "J. Smith, network team"
set system login user jsmith class super-user
set system login user jsmith authentication plain-text-password
set system login user jsmith authentication ssh-rsa "ssh-rsa AAAA...key... jsmith@laptop"
```

The `root` account is special. Its credentials are set under `system root-authentication`, not under `system login`. Root should be used only at the console for recovery.

### Predefined login classes

| Class | What it allows |
|---|---|
| `super-user` | All permissions: configure, commit, view, run any command |
| `operator` | Monitoring and basic operational actions such as clear, reset, trace and network commands like ping and traceroute; no configuration changes |
| `read-only` | View only: show commands, no changes and no clearing |
| `unauthorized` | No permissions; the user can log in but do almost nothing |

For the monitoring company, `read-only` fits: it can run `show` commands but cannot clear counters, change the configuration or reboot.

### Custom login classes

A custom class is built from **permission flags**, such as `view`, `view-configuration`, `clear`, `network`, `interface`, `configure`, `maintenance`, `routing`, `security` and `all`. You can then fine-tune it with regular expressions:

- `allow-commands` adds operational commands the flags would not allow;
- `deny-commands` removes commands the flags would allow;
- `allow-configuration` and `deny-configuration` do the same for configuration hierarchies.

Other useful class settings are `idle-timeout` (minutes before an idle session is logged out) and `login-alarms`.

### Authentication methods

| Method | Where credentials live | Notes |
|---|---|---|
| Local password (`password`) | On the device | Always available; used for fallback |
| RADIUS | Central RADIUS server | Common with corporate identity systems; UDP based |
| TACACS+ | Central TACACS+ server | Separates authentication, authorization and accounting; TCP based |

The statement `authentication-order` lists the methods to try, in order. For example `[ tacplus password ]` tries the TACACS+ servers first, then the local database. If the remote servers do not respond, Junos falls back to local authentication, so keep at least one local emergency account with a strong password stored in the team's vault.

### Template accounts for remote users

Users who authenticate on a RADIUS or TACACS+ server do not need a local account each. Junos maps them to a **template user**. By default it uses a local user called `remote`; the server can also return the name of another local template, such as `noc-ro`. The template's class decides the permissions. This keeps the device configuration short while access is managed centrally.

### SSH keys instead of passwords

Engineers who log in many times a day should use SSH public keys. The public key is stored in the user's `authentication` block, and the private key never leaves the engineer's laptop. Keys are harder to guess or phish than passwords, and removing a user's key removes their access at once. Many teams allow keys for daily work and keep a password only on the local emergency account. Review the list of keys during each access audit, because old keys of people who left the team are a common finding.

## How it works in practice

### The audit fix, step by step

```text
[edit system]
user@core-1# set login class NOC-VIEW permissions [ view view-configuration ]
user@core-1# set login class NOC-VIEW idle-timeout 15
user@core-1# set login user remote class NOC-VIEW
user@core-1# set login user netadmin class super-user
user@core-1# set login user ops-break-glass class super-user authentication plain-text-password
New password:
Retype new password:
user@core-1# set tacplus-server 10.0.0.41 source-address 10.0.0.1
user@core-1# set tacplus-server 10.0.0.42 source-address 10.0.0.1
user@core-1# set authentication-order [ tacplus password ]
user@core-1# set services ssh root-login deny
user@core-1# top
user@core-1# show | compare
user@core-1# commit confirmed 10 comment "AUDIT-77 named users and TACACS+"
```

The TACACS+ shared secret is set with a `secret` option on each server statement. It is typed at the CLI and stored encrypted, and it must never be written into tickets or documents. Engineers log in with their corporate accounts. The TACACS+ server tells the router which local template to use: `netadmin` for the network team, or the default `remote` template, which has the `NOC-VIEW` class.

### Testing before confirming

Open a second SSH session with a test user from each group, run `show configuration` and try a harmless `clear` command as the monitoring user. It should be refused. Then confirm with `commit`.

### Who is logged in

```text
netadmin@core-1> show system users
 9:41AM  up 41 days,  3 users, load averages: 0.08, 0.05, 0.03
USER     TTY      FROM                              LOGIN@  IDLE WHAT
jsmith   pts/0    10.0.0.71                         9:12AM      2 cli
mon01    pts/1    10.20.0.15                        9:30AM     11 cli
```

### Review the effective identity and permission path

An account audit has two separate questions: who authenticates the session, and what the resulting local class permits. Central authentication can confirm a corporate identity while a Junos template account supplies device permissions. The review should therefore trace the complete mapping from the user returned by TACACS+ or RADIUS to the local template and then to its class. A successful login alone does not demonstrate that the monitoring company received view-only access.

Use the narrowest class that satisfies the stated task. The predefined `read-only` class fits a request to inspect status and configuration without changing the device. `operator` is broader because it can perform operational actions such as clearing counters or resetting services. A custom class can be useful when the work needs a carefully chosen subset, but each permission flag and regular expression becomes part of the access contract. Review the complete resulting permissions, not just the class name, and test the allowed and refused command categories in an approved test session.

Authentication order also needs a deliberate check. With `[ tacplus password ]`, central TACACS+ is tried before the local password database. That order is useful only if the central servers are reachable from the device and a controlled local fallback remains available for an outage. Confirm that at least one named, authorized local emergency account has the intended class. Store its credential through the organization's approved secret handling process, never in the ticket or a shared command transcript. Root remains a distinct account with separate configuration and should not become the everyday fallback identity.

A safe rollout uses a second session before the existing administrative path is closed. Confirm that a named engineer can log in, inspect the assigned scope, and that a monitoring test account cannot perform a change. Check `show system users` to identify active sessions before and after the access change. Keep the approved rollback path and an authorized console contact available during the window. Once the tests pass, document the identity source, template mapping, class, and evidence without recording passwords, shared secrets, or private SSH key material.

:::predict Evidence: the audit requires the monitoring company to view only; TACACS+ is first in `[ tacplus password ]`, the remote template maps to a local class, and an authorized local fallback must remain. Which access checks should be complete before confirming the change?
Answer: verify the remote template resolves to a view-only class, test an approved remote session and refused change commands, and confirm the named local fallback remains available without exposing its credentials.
:::

```oca-lab
{
  "id": "jn-l-4.1b-access-review",
  "type": "branch",
  "title": "Review the monitoring access path",
  "prompt": "Use the audit requirements and the synthetic session evidence. Do not place credentials or shared secrets in the change record.",
  "start": "class",
  "nodes": {
    "class": {
      "prompt": "The monitoring account resolves through its template to `operator`. The approved request says view only, and the class can clear counters. What should the access owner change?",
      "choices": [
        {
          "label": "Map the monitoring template to `read-only`, then verify show access and a refused clear command in an approved test session.",
          "verdict": "best",
          "outcome": "The tested scope matches the view-only request.",
          "explain": "A successful login does not prove that its class is sufficiently restricted.",
          "next": "fallback"
        },
        {
          "label": "Leave `operator` because monitoring staff need to see interface counters.",
          "verdict": "avoid",
          "outcome": "The account still has operational permissions beyond viewing.",
          "explain": "Use the narrower class when the work does not require actions such as clearing."
        },
        {
          "label": "Set every remote user to `super-user` so the template cannot block diagnostics.",
          "verdict": "avoid",
          "outcome": "The change grants broad configuration authority to the monitoring identity.",
          "explain": "Permission should follow the approved task scope."
        }
      ]
    },
    "fallback": {
      "prompt": "TACACS+ is first in `[ tacplus password ]`. The change owner confirms the local named emergency account exists, but has not tested its authorized login. What completes the fallback review?",
      "choices": [
        {
          "label": "Test the approved local fallback path with the authorized operator, verify expected access, and record the result without the credential.",
          "verdict": "best",
          "outcome": "The team has evidence that remote authentication failure has a controlled local path.",
          "explain": "The order and account presence alone do not prove that fallback works."
        },
        {
          "label": "Put the local password and TACACS+ shared secret in the ticket for the next shift.",
          "verdict": "avoid",
          "outcome": "Sensitive authentication material is exposed in an operational record.",
          "explain": "Record the test result and ownership, not the credential."
        },
        {
          "label": "Remove local authentication because TACACS+ is configured on two servers.",
          "verdict": "avoid",
          "outcome": "A central service outage can remove the approved remote fallback.",
          "explain": "Keep the explicitly required local emergency account controlled and tested."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Sharing the root account.** It cannot be audited per person. Use named accounts and keep root for console recovery.
- **Giving `operator` when `read-only` was asked for.** Operator can clear counters and reset some services.
- **Forgetting the local fallback account.** If the TACACS+ servers are down and no local account works, nobody can log in remotely.
- **Mixing up the order.** `[ password tacplus ]` checks the local database first, which defeats central control for users who also exist locally.
- **Writing a custom class regex that is too broad.** Test `deny-commands` patterns with a real session before relying on them.
- **Storing shared secrets in documentation.** They belong only in the encrypted configuration and the vault.
:::

:::exam-lens Exam focus
- Name the four predefined login classes and what each allows.
- Choose a class for a requirement, such as view only or full access.
- Explain how `authentication-order` decides the sequence of RADIUS, TACACS+ and local password.
- Recognize where root credentials are configured compared with other users.
- Describe what a template account such as `remote` does for centrally authenticated users.
:::

## Summary

- Local users live under `system login user`, each with a class and authentication.
- Root credentials live under `system root-authentication`.
- Predefined classes: `super-user` (all), `operator` (monitor and basic actions), `read-only` (view), `unauthorized` (nothing).
- Custom classes combine permission flags with allow and deny regular expressions.
- `authentication-order` lists RADIUS, TACACS+ and password in the order to try.
- Remote users map to local template accounts; keep a local emergency account.
