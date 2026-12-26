---
id: aplus-l-2-4.9
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.9]
lang: en
title: "Remote access technologies"
summary: "How technicians and users connect remotely: RDP, VPN, SSH, VNC, remote monitoring and management tools, screen-sharing and remote assistance tools, and the security considerations for each."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/remote/remote-desktop-services/clients/remote-desktop-clients
    title: "Remote Desktop clients (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["remote desktop"]
  - url: https://learn.microsoft.com/en-us/windows/client-management/client-tools/quick-assist
    title: "Quick Assist (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["quick assist"]
  - url: https://www.rfc-editor.org/rfc/rfc4251
    title: "RFC 4251 The Secure Shell (SSH) Protocol Architecture"
    checked: 2026-11-24
    expect: ["secure shell"]
  - url: https://csrc.nist.gov/pubs/sp/800/46/r2/final
    title: "NIST SP 800-46 Rev. 2 Guide to Enterprise Telework, Remote Access, and BYOD Security"
    checked: 2026-11-24
    expect: ["telework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A company has staff working from home three days a week, a help desk that supports them remotely, a Linux web server in a data center, and an outsourced IT provider that manages its servers. Last month, an attacker got in through a Remote Desktop port left open to the internet "temporarily". The IT manager wants a clear remote access design: which tool for which purpose, and how to secure each one.
:::

## What you need to know

### Remote access tools

| Technology | What it does | Typical use | Default port |
|---|---|---|---|
| RDP (Remote Desktop Protocol) | Full remote desktop session to a Windows PC or server | Admins on servers; users to their office PC | TCP/UDP 3389 |
| VPN (virtual private network) | Encrypted tunnel to the company network | Remote staff reaching internal resources | Varies (IPsec, TLS-based) |
| SSH (Secure Shell) | Encrypted command-line access | Linux, network devices; file copy with SFTP/SCP | TCP 22 |
| VNC (Virtual Network Computing) | Remote desktop sharing, cross-platform | Mixed environments; older tools | TCP 5900 |
| RMM (remote monitoring and management) | Agent-based monitoring, patching, scripting, remote control | Managed service providers, IT teams | Agent connects outbound |
| Remote assistance tools (Quick Assist, vendor tools) | Screen sharing with the user present and approving | Help desk support | Outbound via cloud service |
| Desktop management and MDM | Policies, software deployment, remote wipe | Managing fleets of devices | Agent or cloud |
| Video conferencing and screen-share apps | Share a screen in a meeting | Informal help, training | Cloud |
| File transfer tools | Move files securely | SFTP, managed file transfer | Varies |

### Security considerations

- **Never expose RDP directly to the internet.** Put it behind a VPN or a remote desktop gateway, require **Network Level Authentication (NLA)** and MFA, and limit which users can connect.
- **VPN**: require MFA, keep the appliance patched (VPN devices are a frequent target), use split tunneling only when policy allows, and check device compliance before connecting.
- **SSH**: use key-based authentication, disable password sign-in and direct root login, restrict source addresses, and keep the server updated.
- **VNC**: many implementations have weak or no encryption; tunnel it through SSH or a VPN, or use a more secure tool.
- **RMM tools**: powerful and attractive to attackers; protect the console with MFA, restrict technician permissions and audit sessions. Attackers also install legitimate remote tools on victims' PCs, so watch for unapproved ones.
- **Remote assistance**: the user should start or approve the session and see what happens; end the session when done.
- **Third-party vendors**: give time-limited, monitored access; avoid permanent always-on access.
- **Logging**: record who connected, when and what they did.

### Choosing the right tool

- A staff member needs internal file shares from home: **VPN** (or cloud services that remove the need).
- The help desk needs to see a user's screen: **remote assistance tool** with user consent.
- An admin needs a Windows server: **RDP** through a VPN or gateway.
- An admin manages Linux or network devices: **SSH** with keys.
- An IT provider manages many clients' devices: **RMM** with strong access control.

### Zero trust and modern remote access

Many organizations are moving from "connect to the network with a VPN" to **zero trust network access (ZTNA)**, where each application checks the user's identity, device health and context on every connection, and users never get broad network access. Cloud services, identity providers with conditional access, and application proxies make this possible. For technicians, this changes troubleshooting: when a remote user cannot reach an app, check sign-in logs and device compliance as well as network connectivity.

### Remote work basics for users

Remote staff need clear guidance: use company devices, keep them updated, connect through the approved VPN or apps, avoid public Wi-Fi without the VPN, lock the screen at home, and report lost devices at once. A short remote work policy and a one-page setup guide prevent many tickets and incidents.

### Troubleshoot remote access in layers

Start with the exact tool and failure point. A user who cannot reach a file share over VPN may have a sign-in, MFA, device-compliance, tunnel, DNS, or resource-permission problem. Confirm whether the user can sign in to the VPN, whether the device meets the required policy, and whether other internal resources are reachable. Then test the named file service and review the approved connection logs. Do not treat every remote failure as a firewall issue or disable a security check to make the session work.

For remote desktop or SSH, verify that the destination is online, the account is authorized, and the connection arrives through the approved path. RDP should be limited to the admin VPN or gateway, with NLA and MFA as required. SSH access should use the approved key and source restrictions. A service that is reachable from the office but not from home may be correctly protected from direct internet access; the user's path should go through the approved VPN or gateway. Never add an inbound internet rule as a quick fix.

For help desk screen sharing, confirm the user has initiated or approved the session and can see when control is active. Explain each step, avoid viewing unrelated personal information, and end the session when the task is complete. For a vendor, check the ticket approval, named account, time limit, permissions, and session record before access begins. After the work, revoke temporary access and verify that the intended service works without leaving an unapproved remote tool or permanent account behind.

## How it works in practice

The company's new design:

```text
Remote staff:     VPN client with MFA and device compliance check; files mostly in cloud storage
Help desk:        Quick Assist (or the RMM's remote control); user must approve each session
Windows servers:  RDP only from the admin VPN subnet; NLA on; admins use separate accounts + MFA
Linux web server: SSH keys only; PasswordAuthentication no; PermitRootLogin no; source IP restricted
IT provider:      Named accounts in the RMM; MFA; access approved per ticket; sessions recorded
Firewall:         No inbound 3389 or 5900 from the internet; review rules monthly
```

Connect to a server with RDP over the VPN:

```text
C:\> mstsc /v:srv-app01.corp.example
```

Connect to the Linux server with an SSH key:

```text
$ ssh -i ~/.ssh/id_ed25519 admin@web01.example.net
```

Start a help desk session: the user opens **Quick Assist**, chooses to get help, and reads the security code to the technician, who must be authenticated; the user then approves screen sharing or full control.

### Checking for exposed services

After the incident, check the firewall for any inbound rules that allow remote access ports from the internet, and use an external scan to confirm nothing answers on 3389, 22 or 5900 except where intended. Review sign-in logs on servers for failed attempts from unknown addresses; a high count shows that a service is exposed and being attacked.

Review remote access accounts and vendor permissions every quarter, and remove those that are no longer needed.

Record each review and its outcome so auditors and the IT manager can see that remote access stays under control over time and across staff changes.

:::warning Common pitfalls
- **Opening RDP to the internet** "just for a weekend".
- **Unencrypted VNC** across untrusted networks.
- **Password-only SSH** on internet-facing servers.
- **Permanent vendor access** with shared credentials.
- **Remote support without user consent** or notification.
- **Unpatched VPN appliances.**
:::

:::predict A remote administrator can reach a Windows server over the admin VPN, but cannot connect to RDP directly from home internet. The firewall has no inbound rule for port 3389, as required by policy. Should you add a temporary internet rule for the administrator's address?
No. The blocked direct path is expected. Confirm VPN connectivity, account permission, NLA and the approved gateway path, then use RDP through that route. Record the test and keep the public firewall closed. A temporary exception would expose the service and bypass the design instead of fixing a verified access problem.
:::

:::exam-lens Exam focus
- Compare RDP, VPN, SSH, VNC, RMM, remote assistance tools, desktop management, video conferencing and file transfer tools.
- Choose a remote access method for a scenario.
- Apply security considerations: MFA, gateways, key-based SSH, encryption, consent, vendor access controls, logging.
:::

## Summary

- VPN brings remote users onto the network; RDP and SSH reach specific systems.
- Never expose RDP or VNC directly to the internet.
- Use SSH keys, MFA and restricted sources for admin access.
- Remote assistance should need the user's approval.
- Protect RMM tools carefully; they are powerful for attackers too.
