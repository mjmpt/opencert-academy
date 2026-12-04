---
id: aplus-l-2-1.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.6]
lang: en
title: "Windows client networking: domains, shares, mapped drives, VPN and proxy"
summary: "How to join a Windows PC to a domain or workgroup, share folders and printers, map network drives, set static IP and DNS, configure VPN and proxy settings, and choose the right network profile and firewall settings."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/identity/ad-ds/get-started/virtual-dc/active-directory-domain-services-overview
    title: "Active Directory Domain Services overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["active directory"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/file-server/file-server-smb-overview
    title: "SMB overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smb"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/network-security/windows-firewall/
    title: "Windows Firewall overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A dental group opens a new branch with eight PCs. Each PC must join the company domain, map the shared "Patients" drive as P:, use the branch's static DNS servers, and connect to head office over VPN when staff work from home. One PC at reception must share a label printer with two others. On the first test, a PC cannot find the domain and another says "Windows cannot access \\fs01\patients". This lesson covers the client-side network settings behind these tasks.

## What you need to know

### Workgroups and domains

- A **workgroup** is a peer-to-peer group of PCs, each with its own local accounts. Fine for very small offices; hard to manage at scale.
- A **domain** uses a central directory, such as **Active Directory Domain Services**, to manage users, computers and policies. Users sign in with domain accounts on any joined PC, and Group Policy applies settings centrally. Joining requires Windows Pro or higher, DNS that can find the domain controllers, and an account allowed to join computers.
- Cloud-managed devices may instead be joined to **Microsoft Entra ID** and managed with MDM.

### Shared resources

- **File shares** use SMB. Share a folder with **Properties > Sharing > Advanced Sharing**, set share permissions, and set NTFS permissions on the Security tab. The effective access is the most restrictive of the two.
- **Administrative shares** such as `C$` and `ADMIN$` exist by default for administrators.
- **Printer sharing**: in printer properties, share the printer so others can connect to `\\pcname\printer`.
- **Mapped drives** give a share a drive letter: `net use P: \\fs01\patients /persistent:yes`, File Explorer's **Map network drive**, or Group Policy drive maps.

### IP settings

Clients normally use DHCP. For servers, printers or special cases, set a static IP in **Settings > Network & internet > Ethernet > IP assignment > Edit** or in `ncpa.cpl` adapter properties: IP address, subnet mask (prefix length), gateway and DNS servers. In domains, clients must use internal DNS servers that know the domain, not a public DNS service.

### Network profiles

Windows assigns each network a profile:

- **Public**: for untrusted networks; discovery and sharing are off; stricter firewall rules.
- **Private**: for trusted home or office networks; discovery can be on.
- **Domain**: detected automatically when a domain controller is reachable.

A wrongly set Public profile blocks file and printer sharing on an office network.

### VPN, proxy and metered connections

- **VPN**: add a connection in **Settings > Network & internet > VPN** (built-in client) or install the vendor's client. Settings include server address, type (IKEv2, SSTP, L2TP/IPsec or vendor-specific) and authentication (certificate, username and password, MFA).
- **Proxy**: set in **Settings > Network & internet > Proxy**, either automatic (script or detection) or manual (address and port, with exceptions).
- **Metered connection**: limits background data use on cellular or hotspot connections.

### Firewall

Windows Defender Firewall has separate settings per profile. Allow an app through the firewall in **Windows Security > Firewall & network protection > Allow an app**, or create detailed rules in **Windows Defender Firewall with Advanced Security** (`wf.msc`).

### NTFS and share permissions together

Share permissions apply only when the folder is reached over the network; NTFS permissions apply both locally and over the network. Share permissions are simple: Read, Change and Full Control. NTFS permissions are more detailed: Read, Read & execute, List folder contents, Write, Modify and Full Control, plus special permissions. A common, manageable design gives the share "Full Control" or "Change" to authenticated users and does the real control with NTFS groups, so there is one place to manage access. Permissions inherit from parent folders by default; breaking inheritance on many subfolders makes access hard to audit. Assign permissions to groups, not individual users, so a new hire needs only a group membership. When a user reports access denied, check the effective access on the folder's **Security > Advanced > Effective Access** tab, which shows the combined result of all groups.

## How it works in practice

**PC cannot find the domain.**

```text
C:\> ipconfig /all
   DNS Servers . . . . . . . . . . . : 8.8.8.8
C:\> nslookup dental.local
*** can't find dental.local: Non-existent domain
```

Public DNS cannot resolve the internal domain. Set DNS to the branch DNS servers (or fix the DHCP option), then join:

```text
PS> Set-DnsClientServerAddress -InterfaceAlias "Ethernet" -ServerAddresses 10.30.0.10,10.30.0.11
PS> Add-Computer -DomainName dental.local -Credential dental\it.join -Restart
```

**"Windows cannot access \\fs01\patients".**

```text
C:\> ping fs01           -> replies
PS> Test-NetConnection fs01 -Port 445   -> TcpTestSucceeded : True
C:\> net use P: \\fs01\patients
System error 5 has occurred. Access is denied.
```

The network path works; access is denied. The user is not in the "Patients-RW" group. Add the user, sign out and back in to refresh group membership, map the drive again.

**Sharing the reception label printer.** Printer properties > Sharing > Share as "Labels". Set the network profile to Private or Domain, confirm "File and printer sharing" is allowed in the firewall, then connect from the other PCs to `\\reception01\Labels`. A better long-term fix is to move the printer to the network or a print server so it does not depend on one PC.

### Checking the network profile

```text
PS> Get-NetConnectionProfile
Name             : dental.local
NetworkCategory  : DomainAuthenticated
```

If it shows Public on the office network, the PC cannot reach a domain controller or the network was misclassified. Fix DNS and connectivity first; for non-domain networks, change it in Settings.

Record each PC's join date, IP settings and mapped drives in the branch documentation.

## Common pitfalls

- **Public DNS on domain clients.** Domain join and sign-in fail; use internal DNS.
- **Public network profile in the office.** Sharing and discovery stop working.
- **Share permissions and NTFS permissions out of step.** Users get less access than expected.
- **Mapping drives with a user's saved credentials** for another account. Clear with `net use * /delete` and map again.
- **Sharing printers from a user's PC.** It goes offline whenever that PC sleeps.

## Exam focus

- Join a PC to a domain or workgroup and know the requirements.
- Share files and printers and map network drives.
- Configure IP addressing, DNS, gateways, network profiles, proxy, VPN and metered connections.
- Allow applications through the Windows firewall.

## Summary

- Domains centralize accounts and policy; workgroups do not.
- Domain clients must use internal DNS.
- Effective share access is the more restrictive of share and NTFS permissions.
- Network profile (Public, Private, Domain) changes firewall and sharing behavior.
- Configure VPN and proxy in Settings or with vendor clients.
